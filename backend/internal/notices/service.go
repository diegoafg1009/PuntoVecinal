// Package notices is the API module for following reports, the notices of an
// account (Avisos), its notification settings and "Mi zona", web push
// subscriptions, and the public email unsubscribe link. A background worker
// (worker.go) turns the news the database records into notices, pushes and
// emails.
package notices

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	platformauth "github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/auth"
)

const (
	defaultPageSize = 20
	maxPageSize     = 50
	// maxEndpointLength and maxKeyLength bound a push subscription.
	maxEndpointLength = 2048
	maxKeyLength      = 256
)

// Repository is the storage the service needs.
type Repository interface {
	// ReportExists tells whether the report exists.
	ReportExists(ctx context.Context, id uuid.UUID) (bool, error)
	Follow(ctx context.Context, reportID, userID uuid.UUID) error
	Unfollow(ctx context.Context, reportID, userID uuid.UUID) error
	// ListNotices returns the user's notices, newest update first.
	ListNotices(ctx context.Context, userID uuid.UUID, params ListParams) ([]Notice, error)
	CountUnread(ctx context.Context, userID uuid.UUID) (int, error)
	// MarkRead marks the user's own notice read, or returns ErrNotFound when it
	// is unknown or belongs to someone else.
	MarkRead(ctx context.Context, id, userID uuid.UUID) error
	// GetSettings returns ErrNotFound when the user has no settings row, which
	// only accounts have.
	GetSettings(ctx context.Context, userID uuid.UUID) (Settings, error)
	// UpdateSettings returns ErrNotFound when the user has no settings row.
	UpdateSettings(ctx context.Context, userID uuid.UUID, update SettingsUpdate) error
	// DisableEmail turns notice emails off for the user.
	DisableEmail(ctx context.Context, userID uuid.UUID) error
	// SetZone returns ErrNotFound when the user has no settings row.
	SetZone(ctx context.Context, userID uuid.UUID, zone Location) error
	ClearZone(ctx context.Context, userID uuid.UUID) error
	// AddPushSubscription stores the subscription; an endpoint stored for
	// another user moves to userID.
	AddPushSubscription(ctx context.Context, userID uuid.UUID, sub PushSubscription) error
	RemovePushSubscription(ctx context.Context, userID uuid.UUID, endpoint string) error
}

// Options are the settings of the service.
type Options struct {
	// WebPushKey is the public VAPID key shown to the frontend; empty when web
	// push is not configured.
	WebPushKey string
	// UnsubscribeSecret verifies the unsubscribe links of emails.
	UnsubscribeSecret []byte
}

type Service struct {
	repo Repository
	opts Options
}

func NewService(repo Repository, opts Options) *Service {
	return &Service{repo: repo, opts: opts}
}

// caller is the verified user of the request.
type caller struct {
	ID        uuid.UUID
	Anonymous bool
}

func callerFrom(ctx context.Context) (caller, error) {
	claims, ok := platformauth.ClaimsFrom(ctx)
	if !ok {
		return caller{}, ErrNoCaller
	}
	id, err := uuid.Parse(claims.UserID)
	if err != nil {
		return caller{}, fmt.Errorf("token subject is not a uuid: %w", err)
	}
	return caller{ID: id, Anonymous: claims.IsAnonymous}, nil
}

// account returns the caller, or ErrAccountRequired for a guest.
func account(ctx context.Context) (caller, error) {
	c, err := callerFrom(ctx)
	if err != nil {
		return caller{}, err
	}
	if c.Anonymous {
		return caller{}, ErrAccountRequired
	}
	return c, nil
}

// Follow makes the caller, with an account or not, follow the report.
func (s *Service) Follow(ctx context.Context, reportID string) error {
	c, id, err := s.followTarget(ctx, reportID)
	if err != nil {
		return err
	}
	if err := s.repo.Follow(ctx, id, c.ID); err != nil {
		return fmt.Errorf("follow report: %w", err)
	}
	return nil
}

// Unfollow stops the caller from following the report.
func (s *Service) Unfollow(ctx context.Context, reportID string) error {
	c, id, err := s.followTarget(ctx, reportID)
	if err != nil {
		return err
	}
	if err := s.repo.Unfollow(ctx, id, c.ID); err != nil {
		return fmt.Errorf("unfollow report: %w", err)
	}
	return nil
}

// followTarget resolves the caller and the report to follow; a malformed id is
// an unknown report.
func (s *Service) followTarget(ctx context.Context, reportID string) (caller, uuid.UUID, error) {
	c, err := callerFrom(ctx)
	if err != nil {
		return caller{}, uuid.Nil, err
	}
	id, err := uuid.Parse(reportID)
	if err != nil {
		return caller{}, uuid.Nil, ErrNotFound
	}
	exists, err := s.repo.ReportExists(ctx, id)
	if err != nil {
		return caller{}, uuid.Nil, fmt.Errorf("check report: %w", err)
	}
	if !exists {
		return caller{}, uuid.Nil, ErrNotFound
	}
	return c, id, nil
}

// ListNotices returns a page of the caller's notices and how many are unread.
func (s *Service) ListNotices(ctx context.Context, in ListNoticesInput) (NoticePageDTO, error) {
	c, err := account(ctx)
	if err != nil {
		return NoticePageDTO{}, err
	}
	limit := in.Limit
	switch {
	case limit == 0:
		limit = defaultPageSize
	case limit < 1 || limit > maxPageSize:
		return NoticePageDTO{}, ErrInvalidLimit
	}
	params := ListParams{Limit: limit + 1} // one more tells whether there is a next page
	if in.Cursor != "" {
		after, id, err := decodeCursor(in.Cursor)
		if err != nil {
			return NoticePageDTO{}, err
		}
		params.HasAfter, params.AfterUpdated, params.AfterID = true, after, id
	}

	rows, err := s.repo.ListNotices(ctx, c.ID, params)
	if err != nil {
		return NoticePageDTO{}, fmt.Errorf("list notices: %w", err)
	}
	unread, err := s.repo.CountUnread(ctx, c.ID)
	if err != nil {
		return NoticePageDTO{}, fmt.Errorf("count unread notices: %w", err)
	}

	page := NoticePageDTO{UnreadCount: unread}
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		page.NextCursor = encodeCursor(last.UpdatedAt, last.ID)
	}
	page.Items = make([]NoticeDTO, len(rows))
	for i, n := range rows {
		page.Items[i] = NoticeDTO(n)
	}
	return page, nil
}

// MarkNoticeRead marks one of the caller's notices read. A notice that is not
// theirs is unknown to them.
func (s *Service) MarkNoticeRead(ctx context.Context, noticeID string) error {
	c, err := account(ctx)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(noticeID)
	if err != nil {
		return ErrNotFound
	}
	return s.repo.MarkRead(ctx, id, c.ID)
}

// GetSettings returns the notification settings of the caller's account.
func (s *Service) GetSettings(ctx context.Context) (SettingsDTO, error) {
	c, err := account(ctx)
	if err != nil {
		return SettingsDTO{}, err
	}
	return s.settings(ctx, c.ID)
}

// UpdateSettings changes the settings that are given and returns all of them.
func (s *Service) UpdateSettings(ctx context.Context, in SettingsUpdateDTO) (SettingsDTO, error) {
	c, err := account(ctx)
	if err != nil {
		return SettingsDTO{}, err
	}
	update := SettingsUpdate(in)
	if update.Empty() {
		return SettingsDTO{}, ErrNothingToUpdate
	}
	if err := s.repo.UpdateSettings(ctx, c.ID, update); err != nil {
		return SettingsDTO{}, noSettings(err)
	}
	return s.settings(ctx, c.ID)
}

func (s *Service) settings(ctx context.Context, userID uuid.UUID) (SettingsDTO, error) {
	st, err := s.repo.GetSettings(ctx, userID)
	if err != nil {
		return SettingsDTO{}, noSettings(err)
	}
	dto := SettingsDTO{
		EmailEnabled:   st.EmailEnabled,
		WebPushEnabled: st.WebPushEnabled,
		WebPushAsked:   st.WebPushAsked,
		NearbyEnabled:  st.NearbyEnabled,
		HasEmail:       st.HasEmail,
		WebPushKey:     s.opts.WebPushKey,
	}
	if st.Zone != nil {
		zone := LocationDTO(*st.Zone)
		dto.Zone = &zone
	}
	return dto, nil
}

// SetZone saves the caller's "Mi zona".
func (s *Service) SetZone(ctx context.Context, in LocationDTO) error {
	c, err := account(ctx)
	if err != nil {
		return err
	}
	if !validCoordinate(in.Latitude, 90) || !validCoordinate(in.Longitude, 180) {
		return ErrInvalidLocation
	}
	return noSettings(s.repo.SetZone(ctx, c.ID, Location(in)))
}

// ClearZone removes the caller's "Mi zona".
func (s *Service) ClearZone(ctx context.Context) error {
	c, err := account(ctx)
	if err != nil {
		return err
	}
	if err := s.repo.ClearZone(ctx, c.ID); err != nil {
		return fmt.Errorf("clear zone: %w", err)
	}
	return nil
}

// AddPushSubscription registers the caller's browser for web notifications.
func (s *Service) AddPushSubscription(ctx context.Context, in PushSubscriptionDTO) error {
	c, err := account(ctx)
	if err != nil {
		return err
	}
	if !validEndpoint(in.Endpoint) || in.P256dh == "" || in.Auth == "" ||
		len(in.P256dh) > maxKeyLength || len(in.Auth) > maxKeyLength {
		return ErrInvalidSubscription
	}
	if err := s.repo.AddPushSubscription(ctx, c.ID, PushSubscription(in)); err != nil {
		return fmt.Errorf("add push subscription: %w", err)
	}
	return nil
}

// RemovePushSubscription removes the caller's subscription for endpoint.
func (s *Service) RemovePushSubscription(ctx context.Context, endpoint string) error {
	c, err := account(ctx)
	if err != nil {
		return err
	}
	if endpoint == "" || len(endpoint) > maxEndpointLength {
		return ErrInvalidSubscription
	}
	if err := s.repo.RemovePushSubscription(ctx, c.ID, endpoint); err != nil {
		return fmt.Errorf("remove push subscription: %w", err)
	}
	return nil
}

// UnsubscribeEmail turns notice emails off for the account the token was issued
// to. The token is the credential, so no session is needed.
func (s *Service) UnsubscribeEmail(ctx context.Context, token string) error {
	userID, err := VerifyUnsubscribeToken(s.opts.UnsubscribeSecret, token)
	if err != nil {
		return err
	}
	if err := s.repo.DisableEmail(ctx, userID); err != nil {
		return fmt.Errorf("disable email: %w", err)
	}
	return nil
}

// noSettings turns "no settings row" into ErrAccountRequired: only accounts
// have one, so whoever has none cannot use settings.
func noSettings(err error) error {
	if errors.Is(err, ErrNotFound) {
		return ErrAccountRequired
	}
	return err
}

func validCoordinate(v, limit float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= -limit && v <= limit
}

// validEndpoint accepts an https URL of at most maxEndpointLength characters.
func validEndpoint(endpoint string) bool {
	if endpoint == "" || len(endpoint) > maxEndpointLength {
		return false
	}
	u, err := url.Parse(endpoint)
	return err == nil && u.Scheme == "https" && u.Host != ""
}

// encodeCursor builds the opaque cursor that continues after a notice: its
// last update and id.
func encodeCursor(updatedAt time.Time, id uuid.UUID) string {
	raw := updatedAt.UTC().Format(time.RFC3339Nano) + "|" + id.String()
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// decodeCursor is the inverse of encodeCursor; anything else is
// ErrInvalidCursor.
func decodeCursor(cursor string) (time.Time, uuid.UUID, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, uuid.Nil, ErrInvalidCursor
	}
	ts, idText, ok := strings.Cut(string(raw), "|")
	if !ok {
		return time.Time{}, uuid.Nil, ErrInvalidCursor
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, ts)
	if err != nil {
		return time.Time{}, uuid.Nil, ErrInvalidCursor
	}
	id, err := uuid.Parse(idText)
	if err != nil {
		return time.Time{}, uuid.Nil, ErrInvalidCursor
	}
	return updatedAt, id, nil
}
