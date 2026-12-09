// Package repository is the database access of the notices module. The sqlc/
// folder is generated; this file adapts it to the module's domain.
//
// GetReport in the reports module reads report_follows, and the guest transfer
// of the auth module moves follows: both through their own queries.
package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/notices"
	"github.com/diegoafg1009/PuntoVecinal/backend/internal/notices/repository/sqlc"
)

// PgRepository stores follows, notices, settings, push subscriptions and the
// email queue in PostgreSQL through the sqlc queries. It satisfies
// notices.Repository and notices.WorkerStore, which the module defines.
type PgRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewPgRepository(pool *pgxpool.Pool) *PgRepository {
	return &PgRepository{pool: pool, queries: sqlc.New(pool)}
}

func (r *PgRepository) ReportExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return r.queries.ReportExists(ctx, pgUUID(id))
}

func (r *PgRepository) Follow(ctx context.Context, reportID, userID uuid.UUID) error {
	return r.queries.FollowReport(ctx, sqlc.FollowReportParams{ReportID: pgUUID(reportID), UserID: pgUUID(userID)})
}

func (r *PgRepository) Unfollow(ctx context.Context, reportID, userID uuid.UUID) error {
	return r.queries.UnfollowReport(ctx, sqlc.UnfollowReportParams{ReportID: pgUUID(reportID), UserID: pgUUID(userID)})
}

func (r *PgRepository) ListNotices(ctx context.Context, userID uuid.UUID, params notices.ListParams) ([]notices.Notice, error) {
	arg := sqlc.ListNoticesParams{UserID: pgUUID(userID), RowLimit: int32(params.Limit)}
	if params.HasAfter {
		arg.AfterUpdatedAt = pgtype.Timestamptz{Time: params.AfterUpdated, Valid: true}
		arg.AfterID = pgUUID(params.AfterID)
	}
	rows, err := r.queries.ListNotices(ctx, arg)
	if err != nil {
		return nil, err
	}
	out := make([]notices.Notice, len(rows))
	for i, row := range rows {
		out[i] = notices.Notice{
			ID:             row.ID.Bytes,
			Kind:           row.Kind,
			ReportID:       row.ReportID.Bytes,
			ReportTitle:    row.ReportTitle,
			ReportCategory: row.ReportCategory,
			ReportMine:     row.ReportMine,
			Count:          int(row.Count),
			Status:         statusText(row.Status),
			AuthorName:     row.AuthorName.String,
			DistanceM:      pgIntPtr(row.DistanceM),
			CreatedAt:      row.CreatedAt.Time,
			UpdatedAt:      row.UpdatedAt.Time,
			Read:           row.IsRead,
		}
	}
	return out, nil
}

func (r *PgRepository) CountUnread(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := r.queries.CountUnreadNotices(ctx, pgUUID(userID))
	return int(n), err
}

func (r *PgRepository) MarkRead(ctx context.Context, id, userID uuid.UUID) error {
	_, err := r.queries.MarkNoticeRead(ctx, sqlc.MarkNoticeReadParams{ID: pgUUID(id), UserID: pgUUID(userID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return notices.ErrNotFound
	}
	return err
}

func (r *PgRepository) GetSettings(ctx context.Context, userID uuid.UUID) (notices.Settings, error) {
	row, err := r.queries.GetNotificationSettings(ctx, pgUUID(userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return notices.Settings{}, notices.ErrNotFound
	}
	if err != nil {
		return notices.Settings{}, err
	}
	st := notices.Settings{
		EmailEnabled:   row.EmailEnabled,
		WebPushEnabled: row.WebPushEnabled,
		WebPushAsked:   row.WebPushAsked,
		NearbyEnabled:  row.NearbyEnabled,
		HasEmail:       row.HasEmail,
	}
	if row.HasZone {
		st.Zone = &notices.Location{Latitude: row.ZoneLatitude, Longitude: row.ZoneLongitude}
	}
	return st, nil
}

func (r *PgRepository) UpdateSettings(ctx context.Context, userID uuid.UUID, u notices.SettingsUpdate) error {
	n, err := r.queries.UpdateNotificationSettings(ctx, sqlc.UpdateNotificationSettingsParams{
		UserID:         pgUUID(userID),
		EmailEnabled:   pgBool(u.EmailEnabled),
		WebPushEnabled: pgBool(u.WebPushEnabled),
		WebPushAsked:   pgBool(u.WebPushAsked),
		NearbyEnabled:  pgBool(u.NearbyEnabled),
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return notices.ErrNotFound
	}
	return nil
}

func (r *PgRepository) DisableEmail(ctx context.Context, userID uuid.UUID) error {
	return r.queries.DisableEmail(ctx, pgUUID(userID))
}

func (r *PgRepository) SetZone(ctx context.Context, userID uuid.UUID, zone notices.Location) error {
	n, err := r.queries.SetZone(ctx, sqlc.SetZoneParams{
		UserID:    pgUUID(userID),
		Latitude:  zone.Latitude,
		Longitude: zone.Longitude,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return notices.ErrNotFound
	}
	return nil
}

func (r *PgRepository) ClearZone(ctx context.Context, userID uuid.UUID) error {
	return r.queries.ClearZone(ctx, pgUUID(userID))
}

func (r *PgRepository) AddPushSubscription(ctx context.Context, userID uuid.UUID, sub notices.PushSubscription) error {
	return r.queries.UpsertPushSubscription(ctx, sqlc.UpsertPushSubscriptionParams{
		Endpoint: sub.Endpoint,
		UserID:   pgUUID(userID),
		P256dh:   sub.P256dh,
		Auth:     sub.Auth,
	})
}

func (r *PgRepository) RemovePushSubscription(ctx context.Context, userID uuid.UUID, endpoint string) error {
	return r.queries.DeleteUserPushSubscription(ctx, sqlc.DeleteUserPushSubscriptionParams{
		Endpoint: endpoint,
		UserID:   pgUUID(userID),
	})
}

// --- Worker ---

// eventPayload is what the triggers put in report_events.payload.
type eventPayload struct {
	Status         string `json:"status"`
	ContributionID string `json:"contribution_id"`
}

// FanOut claims up to limit unprocessed events and creates their notices in one
// transaction, so an event is processed once even with several workers: events
// another worker holds are skipped. With enqueueEmail, aporte and status
// notices also queue an email for accounts that want them. It returns how many
// events it processed and the ids of the notices created or updated.
func (r *PgRepository) FanOut(ctx context.Context, limit int, enqueueEmail bool) (int, []uuid.UUID, error) {
	var (
		processed int
		ids       []uuid.UUID
	)
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		events, err := q.ClaimEvents(ctx, int32(limit))
		if err != nil {
			return fmt.Errorf("claim events: %w", err)
		}
		processed = len(events)
		done := make([]int64, 0, len(events))
		for _, e := range events {
			created, err := fanOutEvent(ctx, q, e, enqueueEmail)
			if err != nil {
				return fmt.Errorf("fan out event %d (%s): %w", e.ID, e.Kind, err)
			}
			ids = append(ids, created...)
			done = append(done, e.ID)
		}
		if len(done) == 0 {
			return nil
		}
		return q.MarkEventsProcessed(ctx, done)
	})
	if err != nil {
		return 0, nil, err
	}
	return processed, ids, nil
}

func fanOutEvent(ctx context.Context, q *sqlc.Queries, e sqlc.ClaimEventsRow, enqueueEmail bool) ([]uuid.UUID, error) {
	var payload eventPayload
	if len(e.Payload) > 0 {
		if err := json.Unmarshal(e.Payload, &payload); err != nil {
			return nil, fmt.Errorf("decode payload: %w", err)
		}
	}
	var (
		created []pgtype.UUID
		err     error
	)
	switch e.Kind {
	case notices.EventAporte:
		contribution, perr := uuid.Parse(payload.ContributionID)
		if perr != nil {
			return nil, fmt.Errorf("aporte event without contribution id: %w", perr)
		}
		created, err = q.FanOutAporte(ctx, sqlc.FanOutAporteParams{
			ContributionID: pgUUID(contribution),
			ReportID:       e.ReportID,
			ActorID:        e.ActorID,
			EnqueueEmail:   enqueueEmail,
		})
	case notices.EventStatus:
		created, err = q.FanOutStatus(ctx, sqlc.FanOutStatusParams{
			Status:       sqlc.ReportStatus(payload.Status),
			ReportID:     e.ReportID,
			EnqueueEmail: enqueueEmail,
		})
	case notices.EventComment:
		created, err = q.FanOutComment(ctx, sqlc.FanOutCommentParams{ReportID: e.ReportID, ActorID: e.ActorID})
	case notices.EventSupport:
		created, err = q.FanOutSupport(ctx, sqlc.FanOutSupportParams{ReportID: e.ReportID, ActorID: e.ActorID})
	case notices.EventPublished:
		created, err = q.FanOutNearby(ctx, e.ReportID)
	default:
		// An event kind this version does not know: leave it processed rather
		// than blocking the queue.
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]uuid.UUID, len(created))
	for i, id := range created {
		out[i] = id.Bytes
	}
	return out, nil
}

// PushTargets returns the browsers to notify about the given notices.
func (r *PgRepository) PushTargets(ctx context.Context, noticeIDs []uuid.UUID) ([]notices.PushTarget, error) {
	if len(noticeIDs) == 0 {
		return nil, nil
	}
	ids := make([]pgtype.UUID, len(noticeIDs))
	for i, id := range noticeIDs {
		ids[i] = pgUUID(id)
	}
	rows, err := r.queries.ListPushTargets(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]notices.PushTarget, len(rows))
	for i, row := range rows {
		out[i] = notices.PushTarget{
			NoticeID:     row.NoticeID.Bytes,
			ReportID:     row.ReportID.Bytes,
			ReportTitle:  row.ReportTitle,
			Kind:         row.Kind,
			Count:        int(row.Count),
			Status:       statusText(row.Status),
			AuthorName:   row.AuthorName.String,
			Subscription: notices.PushSubscription{Endpoint: row.Endpoint, P256dh: row.P256dh, Auth: row.Auth},
		}
	}
	return out, nil
}

// DeletePushSubscription removes a subscription the push service reported gone.
func (r *PgRepository) DeletePushSubscription(ctx context.Context, endpoint string) error {
	return r.queries.DeletePushSubscriptionByEndpoint(ctx, endpoint)
}

// ClaimEmails leases the items of the email groups that are due.
func (r *PgRepository) ClaimEmails(ctx context.Context, p notices.ClaimEmailsParams) ([]notices.QueuedEmail, error) {
	rows, err := r.queries.ClaimEmailItems(ctx, sqlc.ClaimEmailItemsParams{
		Now:          pgTime(p.Now),
		QuietBefore:  pgTime(p.QuietBefore),
		OldestBefore: pgTime(p.OldestBefore),
		LeaseUntil:   pgTime(p.LeaseUntil),
		GroupLimit:   int32(p.GroupLimit),
	})
	if err != nil {
		return nil, err
	}
	out := make([]notices.QueuedEmail, len(rows))
	for i, row := range rows {
		out[i] = notices.QueuedEmail{
			ID:          row.ID,
			UserID:      row.UserID.Bytes,
			ReportID:    row.ReportID.Bytes,
			ReportTitle: row.ReportTitle,
			Kind:        row.Kind,
			Status:      statusText(row.Status),
			AuthorName:  row.AuthorName.String,
			CreatedAt:   row.CreatedAt.Time,
			Attempts:    int(row.Attempts),
			Email:       row.Email.String,
		}
	}
	return out, nil
}

func (r *PgRepository) MarkEmailsSent(ctx context.Context, ids []int64, now time.Time) error {
	return r.queries.MarkEmailsSent(ctx, sqlc.MarkEmailsSentParams{Ids: ids, Now: pgTime(now)})
}

func (r *PgRepository) MarkEmailsFailed(ctx context.Context, ids []int64, next time.Time, maxAttempts int, now time.Time) error {
	return r.queries.MarkEmailsFailed(ctx, sqlc.MarkEmailsFailedParams{
		Ids:           ids,
		NextAttemptAt: pgTime(next),
		MaxAttempts:   int32(maxAttempts),
		Now:           pgTime(now),
	})
}

// DeleteOlderThan removes processed events and email queue entries older than
// before.
func (r *PgRepository) DeleteOlderThan(ctx context.Context, before time.Time) error {
	if err := r.queries.DeleteOldEvents(ctx, pgTime(before)); err != nil {
		return fmt.Errorf("delete old events: %w", err)
	}
	if err := r.queries.DeleteOldEmails(ctx, pgTime(before)); err != nil {
		return fmt.Errorf("delete old emails: %w", err)
	}
	return nil
}

func pgUUID(id uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }

func pgTime(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func pgBool(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}

func statusText(s sqlc.NullReportStatus) string {
	if !s.Valid {
		return ""
	}
	return string(s.ReportStatus)
}

var (
	_ notices.Repository  = (*PgRepository)(nil)
	_ notices.WorkerStore = (*PgRepository)(nil)
)

// ClaimEmailsForTest claims due groups as the worker does, at a given time.
func (r *PgRepository) ClaimEmailsForTest(now time.Time) ([]notices.QueuedEmail, error) {
	return r.ClaimEmails(context.Background(), notices.ClaimEmailsParams{
		Now: now, QuietBefore: now.Add(-5 * time.Minute), OldestBefore: now.Add(-15 * time.Minute),
		LeaseUntil: now.Add(10 * time.Minute), GroupLimit: 50,
	})
}

// pgIntPtr maps a nullable integer column to a pointer, nil for NULL.
func pgIntPtr(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int32)
	return &n
}
