package notices

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/mailer"
	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/webpush"
)

const (
	fanOutInterval  = 10 * time.Second
	emailInterval   = 60 * time.Second
	cleanupInterval = 24 * time.Hour
	eventBatch      = 100
	emailQuiet      = 5 * time.Minute
	emailMaxWait    = 15 * time.Minute
	emailLease      = 10 * time.Minute
	emailGroupLimit = 50
	emailMaxTries   = 5
	retention       = 30 * 24 * time.Hour
)

// retryDelays is the wait after the first, second, ... failed delivery.
var retryDelays = []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 30 * time.Minute}

// WorkerStore is the storage the worker needs.
type WorkerStore interface {
	// FanOut processes up to limit events in one transaction and returns how
	// many it took and the notices created or updated.
	FanOut(ctx context.Context, limit int, enqueueEmail bool) (int, []uuid.UUID, error)
	PushTargets(ctx context.Context, noticeIDs []uuid.UUID) ([]PushTarget, error)
	DeletePushSubscription(ctx context.Context, endpoint string) error
	ClaimEmails(ctx context.Context, p ClaimEmailsParams) ([]QueuedEmail, error)
	MarkEmailsSent(ctx context.Context, ids []int64, now time.Time) error
	MarkEmailsFailed(ctx context.Context, ids []int64, next time.Time, maxAttempts int, now time.Time) error
	DeleteOlderThan(ctx context.Context, before time.Time) error
}

// Pusher sends web push notifications.
type Pusher interface {
	Configured() bool
	Send(ctx context.Context, sub webpush.Subscription, payload []byte) error
}

// Mailer sends emails.
type Mailer interface {
	Configured() bool
	Send(ctx context.Context, msg mailer.Message) error
}

// WorkerOptions are the settings of the worker.
type WorkerOptions struct {
	AppURL            string
	APIURL            string
	UnsubscribeSecret []byte
	// Now is the clock; time.Now when nil.
	Now func() time.Time
}

// Worker turns recorded events into notices, pushes and emails.
type Worker struct {
	store WorkerStore
	mail  Mailer
	push  Pusher
	log   *slog.Logger
	opts  WorkerOptions
}

func NewWorker(store WorkerStore, m Mailer, p Pusher, log *slog.Logger, opts WorkerOptions) *Worker {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	return &Worker{store: store, mail: m, push: p, log: log, opts: opts}
}

// RunWorker runs the worker until ctx is done.
func RunWorker(ctx context.Context, store WorkerStore, m Mailer, p Pusher, log *slog.Logger, opts WorkerOptions) {
	w := NewWorker(store, m, p, log, opts)
	if !m.Configured() {
		log.Warn("SMTP_HOST is empty: notice emails are disabled")
	}
	if !p.Configured() {
		log.Warn("WEBPUSH keys are empty: web notifications are disabled")
	}
	var lastEmail, lastCleanup time.Time
	tick := time.NewTicker(fanOutInterval)
	defer tick.Stop()
	for {
		w.ProcessEvents(ctx)
		now := w.opts.Now()
		if now.Sub(lastEmail) >= emailInterval {
			lastEmail = now
			w.SweepEmails(ctx)
		}
		if now.Sub(lastCleanup) >= cleanupInterval {
			lastCleanup = now
			if err := store.DeleteOlderThan(ctx, now.Add(-retention)); err != nil {
				log.Error("notices cleanup", "error", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// ProcessEvents fans out pending events and pushes the resulting notices.
func (w *Worker) ProcessEvents(ctx context.Context) {
	var ids []uuid.UUID
	for i := 0; i < 10; i++ {
		n, created, err := w.store.FanOut(ctx, eventBatch, w.mail.Configured())
		if err != nil {
			w.log.Error("notices fan-out", "error", err)
			break
		}
		ids = append(ids, created...)
		if n < eventBatch {
			break
		}
	}
	w.pushNotices(ctx, ids)
}

type pushPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
}

func (w *Worker) pushNotices(ctx context.Context, ids []uuid.UUID) {
	if len(ids) == 0 || !w.push.Configured() {
		return
	}
	seen := map[uuid.UUID]bool{}
	uniq := ids[:0:0]
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			uniq = append(uniq, id)
		}
	}
	targets, err := w.store.PushTargets(ctx, uniq)
	if err != nil {
		w.log.Error("notices push targets", "error", err)
		return
	}
	for _, t := range targets {
		tag := t.NoticeID.String()
		if t.Kind == KindComments {
			tag = "comments-" + t.ReportID.String()
		}
		payload, _ := json.Marshal(pushPayload{
			Title: t.ReportTitle,
			Body:  noticeText(t.Kind, t.Count, t.Status, t.AuthorName),
			URL:   "/reports/" + t.ReportID.String() + "?notice=" + t.NoticeID.String(),
			Tag:   tag,
		})
		err := w.push.Send(ctx, webpush.Subscription{Endpoint: t.Subscription.Endpoint, P256dh: t.Subscription.P256dh, Auth: t.Subscription.Auth}, payload)
		switch {
		case errors.Is(err, webpush.ErrGone):
			if derr := w.store.DeletePushSubscription(ctx, t.Subscription.Endpoint); derr != nil {
				w.log.Error("delete gone push subscription", "error", derr)
			}
		case err != nil:
			w.log.Warn("send push", "error", err)
		}
	}
}

// SweepEmails sends one email per due group; a failure delays only its group.
func (w *Worker) SweepEmails(ctx context.Context) {
	if !w.mail.Configured() {
		return
	}
	now := w.opts.Now()
	items, err := w.store.ClaimEmails(ctx, ClaimEmailsParams{
		Now: now, QuietBefore: now.Add(-emailQuiet), OldestBefore: now.Add(-emailMaxWait),
		LeaseUntil: now.Add(emailLease), GroupLimit: emailGroupLimit,
	})
	if err != nil {
		w.log.Error("claim emails", "error", err)
		return
	}
	for start := 0; start < len(items); {
		end := start + 1
		for end < len(items) && items[end].UserID == items[start].UserID && items[end].ReportID == items[start].ReportID {
			end++
		}
		group := items[start:end]
		start = end

		ids := make([]int64, len(group))
		attempts := 0
		for i, it := range group {
			ids[i] = it.ID
			attempts = max(attempts, it.Attempts)
		}
		msg := buildEmail(group, w.opts.AppURL, w.opts.APIURL, w.opts.UnsubscribeSecret)
		if err := w.mail.Send(ctx, msg); err != nil {
			w.log.Warn("send notice email", "error", err, "attempts", attempts+1)
			next := now.Add(retryDelays[min(attempts, len(retryDelays)-1)])
			if merr := w.store.MarkEmailsFailed(ctx, ids, next, emailMaxTries, now); merr != nil {
				w.log.Error("mark emails failed", "error", merr)
			}
			continue
		}
		if err := w.store.MarkEmailsSent(ctx, ids, now); err != nil {
			w.log.Error("mark emails sent", "error", err)
		}
	}
}
