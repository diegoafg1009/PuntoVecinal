package auth

import (
	"time"

	"github.com/google/uuid"
)

// CallerDTO is the caller as the service hands it to the handler. Services
// take and return DTOs, never domain entities.
type CallerDTO struct {
	ID          uuid.UUID
	IsAnonymous bool
}

// GuestTransferDTO is a freshly issued guest transfer ticket.
type GuestTransferDTO struct {
	Ticket    string
	ExpiresAt time.Time
}
