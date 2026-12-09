package notices

import (
	"time"

	"github.com/google/uuid"
)

// PushTarget is one browser to notify about one notice.
type PushTarget struct {
	NoticeID     uuid.UUID
	ReportID     uuid.UUID
	ReportTitle  string
	Kind         string
	Count        int
	Status       string
	AuthorName   string
	Subscription PushSubscription
}

// QueuedEmail is one aporte or status news waiting to be emailed.
type QueuedEmail struct {
	ID          int64
	UserID      uuid.UUID
	ReportID    uuid.UUID
	ReportTitle string
	Kind        string
	Status      string
	AuthorName  string
	CreatedAt   time.Time
	Attempts    int
	// Email is the address of the account.
	Email string
}

// ClaimEmailsParams says which email groups are due. A group is due when
// nothing new arrived since QuietBefore, or its oldest item is older than
// OldestBefore. The claimed items are leased until LeaseUntil.
type ClaimEmailsParams struct {
	Now          time.Time
	QuietBefore  time.Time
	OldestBefore time.Time
	LeaseUntil   time.Time
	GroupLimit   int
}
