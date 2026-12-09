package notices

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	// ErrNoCaller is returned when the request carries no verified caller.
	ErrNoCaller = errors.New("no authenticated caller")
	// ErrAccountRequired is returned when a guest uses an operation that is
	// only for accounts.
	ErrAccountRequired = errors.New("an account is required")
	// ErrNotFound is returned for an unknown report or notice, or a notice
	// that belongs to another neighbor.
	ErrNotFound = errors.New("not found")
	// ErrInvalidCursor is returned for a cursor the API did not issue.
	ErrInvalidCursor = errors.New("invalid cursor")
	// ErrInvalidLimit is returned for a page size out of range.
	ErrInvalidLimit = errors.New("invalid limit")
	// ErrNothingToUpdate is returned when a settings update changes nothing.
	ErrNothingToUpdate = errors.New("nothing to update")
	// ErrInvalidLocation is returned for coordinates out of range.
	ErrInvalidLocation = errors.New("invalid location")
	// ErrInvalidSubscription is returned for a malformed push subscription.
	ErrInvalidSubscription = errors.New("invalid push subscription")
	// ErrInvalidToken is returned for an unsubscribe token the API did not
	// issue.
	ErrInvalidToken = errors.New("invalid token")
)

// Kinds of notice, as stored.
const (
	KindAporte   = "aporte"
	KindStatus   = "status"
	KindComments = "comments"
	KindSupport  = "support"
	KindNearby   = "nearby"
)

// Kinds of report event, as recorded by the database triggers.
const (
	EventPublished = "published"
	EventStatus    = "status"
	EventSupport   = "support"
	EventAporte    = "aporte"
	EventComment   = "comment"
)

// Notice is one line of Avisos.
type Notice struct {
	ID          uuid.UUID
	Kind        string
	ReportID    uuid.UUID
	ReportTitle string
	// ReportCategory is the label of the report's category.
	ReportCategory string
	// ReportMine tells whether the caller published the report.
	ReportMine bool
	// Count is the comments grouped in the notice, or the affected count for
	// support; 1 otherwise.
	Count int
	// Status is the new status, for kind status; empty otherwise.
	Status string
	// AuthorName is the public name of the author of an aporte; empty when
	// there is none.
	AuthorName string
	// DistanceM is the distance in meters from the zone, for kind nearby;
	// nil otherwise.
	DistanceM *int
	CreatedAt time.Time
	UpdatedAt time.Time
	Read      bool
}

// Settings are the notification settings of an account.
type Settings struct {
	EmailEnabled   bool
	WebPushEnabled bool
	WebPushAsked   bool
	NearbyEnabled  bool
	HasEmail       bool
	// Zone is "Mi zona"; nil when not set.
	Zone *Location
}

// SettingsUpdate changes the settings that are not nil.
type SettingsUpdate struct {
	EmailEnabled   *bool
	WebPushEnabled *bool
	WebPushAsked   *bool
	NearbyEnabled  *bool
}

// Empty tells whether the update changes nothing.
func (u SettingsUpdate) Empty() bool {
	return u.EmailEnabled == nil && u.WebPushEnabled == nil && u.WebPushAsked == nil && u.NearbyEnabled == nil
}

// Location is a point on the map.
type Location struct {
	Latitude  float64
	Longitude float64
}

// PushSubscription is the web push subscription of one browser.
type PushSubscription struct {
	Endpoint string
	P256dh   string
	Auth     string
}

// ListParams is one page of notices: up to Limit, continuing after the
// (UpdatedAt, ID) key when HasAfter is set.
type ListParams struct {
	Limit        int
	HasAfter     bool
	AfterUpdated time.Time
	AfterID      uuid.UUID
}

// Event is news of a report recorded by a database trigger, waiting to become
// notices.
type Event struct {
	ID       int64
	ReportID uuid.UUID
	Kind     string
	// ActorID is who caused it; the zero value when nobody did (a status
	// change).
	ActorID uuid.UUID
	// ContributionID is set for aporte events.
	ContributionID uuid.UUID
	// Status is the new status, for status events.
	Status string
}
