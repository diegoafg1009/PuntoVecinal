package notices

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/mailer"
	"github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/webpush"
)

type fakeStore struct {
	ids     []uuid.UUID
	targets []PushTarget
	deleted []string
}

func (s *fakeStore) FanOut(context.Context, int, bool) (int, []uuid.UUID, error) {
	return 1, s.ids, nil
}
func (s *fakeStore) PushTargets(context.Context, []uuid.UUID) ([]PushTarget, error) {
	return s.targets, nil
}
func (s *fakeStore) DeletePushSubscription(_ context.Context, e string) error {
	s.deleted = append(s.deleted, e)
	return nil
}
func (s *fakeStore) ClaimEmails(context.Context, ClaimEmailsParams) ([]QueuedEmail, error) {
	return nil, nil
}
func (s *fakeStore) MarkEmailsSent(context.Context, []int64, time.Time) error { return nil }
func (s *fakeStore) MarkEmailsFailed(context.Context, []int64, time.Time, int, time.Time) error {
	return nil
}
func (s *fakeStore) DeleteOlderThan(context.Context, time.Time) error { return nil }

type fakePusher struct {
	sent map[string][]byte
	gone map[string]bool
}

func (p *fakePusher) Configured() bool { return true }
func (p *fakePusher) Send(_ context.Context, sub webpush.Subscription, payload []byte) error {
	if p.gone[sub.Endpoint] {
		return webpush.ErrGone
	}
	p.sent[sub.Endpoint] = payload
	return nil
}

type noMail struct{}

func (noMail) Configured() bool                           { return false }
func (noMail) Send(context.Context, mailer.Message) error { return nil }

func TestPushPayloadTagAndGoneSubscriptions(t *testing.T) {
	n1, n2 := uuid.New(), uuid.New()
	store := &fakeStore{ids: []uuid.UUID{n1, n1, n2}, targets: []PushTarget{
		{NoticeID: n1, ReportID: reportX, ReportTitle: "Poste", Kind: KindComments, Count: 3, Subscription: PushSubscription{Endpoint: "https://a"}},
		{NoticeID: n2, ReportID: reportX, ReportTitle: "Poste", Kind: KindAporte, Count: 1, AuthorName: "Rosa", Subscription: PushSubscription{Endpoint: "https://b"}},
		{NoticeID: n2, ReportID: reportX, ReportTitle: "Poste", Kind: KindAporte, Count: 1, Subscription: PushSubscription{Endpoint: "https://dead"}},
	}}
	pusher := &fakePusher{sent: map[string][]byte{}, gone: map[string]bool{"https://dead": true}}
	w := NewWorker(store, noMail{}, pusher, slog.New(slog.NewTextHandler(io.Discard, nil)), WorkerOptions{})

	w.ProcessEvents(context.Background())

	var a, b pushPayload
	if err := json.Unmarshal(pusher.sent["https://a"], &a); err != nil {
		t.Fatal(err)
	}
	_ = json.Unmarshal(pusher.sent["https://b"], &b)
	if a.Tag != "comments-"+reportX.String() || a.Body != "3 comentarios nuevos" || a.Title != "Poste" {
		t.Errorf("comments payload = %+v", a)
	}
	if b.Tag != n2.String() || b.Body != "Nuevo aporte de Rosa" || b.URL != "/reports/"+reportX.String()+"?notice="+n2.String() {
		t.Errorf("aporte payload = %+v", b)
	}
	if len(store.deleted) != 1 || store.deleted[0] != "https://dead" {
		t.Errorf("deleted = %v, want the gone subscription", store.deleted)
	}
}
