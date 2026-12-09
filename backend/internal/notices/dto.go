package notices

import (
	"time"

	"github.com/google/uuid"
)

// Services take and return DTOs, never domain entities.

// ListNoticesInput is a request for a page of the caller's notices.
type ListNoticesInput struct {
	Cursor string
	// Limit is the page size; 0 means the default.
	Limit int
}

// NoticeDTO is one notice as the handler maps it.
type NoticeDTO struct {
	ID             uuid.UUID
	Kind           string
	ReportID       uuid.UUID
	ReportTitle    string
	ReportCategory string
	ReportMine     bool
	Count          int
	Status         string
	AuthorName     string
	DistanceM      *int
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Read           bool
}

// NoticePageDTO is a page of notices with the unread total.
type NoticePageDTO struct {
	Items       []NoticeDTO
	UnreadCount int
	// NextCursor is empty on the last page.
	NextCursor string
}

// LocationDTO is a point on the map.
type LocationDTO struct {
	Latitude  float64
	Longitude float64
}

// SettingsDTO is the notification settings of the caller.
type SettingsDTO struct {
	EmailEnabled   bool
	WebPushEnabled bool
	WebPushAsked   bool
	NearbyEnabled  bool
	HasEmail       bool
	Zone           *LocationDTO
	// WebPushKey is the public VAPID key; empty when web push is not
	// configured.
	WebPushKey string
}

// SettingsUpdateDTO changes the settings that are not nil.
type SettingsUpdateDTO struct {
	EmailEnabled   *bool
	WebPushEnabled *bool
	WebPushAsked   *bool
	NearbyEnabled  *bool
}

// PushSubscriptionDTO is the web push subscription of a browser.
type PushSubscriptionDTO struct {
	Endpoint string
	P256dh   string
	Auth     string
}
