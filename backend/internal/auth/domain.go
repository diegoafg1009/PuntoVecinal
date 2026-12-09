package auth

import (
	"errors"

	"github.com/google/uuid"
)

var (
	// ErrNoCaller is returned when the request carries no verified caller.
	ErrNoCaller = errors.New("no authenticated caller")
	// ErrHasAccount is returned when a caller with an account asks for a
	// guest transfer ticket.
	ErrHasAccount = errors.New("only anonymous sessions can create a transfer ticket")
	// ErrAnonymousCaller is returned when an anonymous caller claims a ticket.
	ErrAnonymousCaller = errors.New("an account is required to claim a transfer ticket")
	// ErrInvalidTicket is returned for an empty or too long ticket.
	ErrInvalidTicket = errors.New("invalid ticket")
	// ErrTransferNotFound is returned for an unknown, used or expired ticket.
	ErrTransferNotFound = errors.New("transfer ticket not found")
)

// Caller is the user behind a request.
type Caller struct {
	ID          uuid.UUID
	IsAnonymous bool
}
