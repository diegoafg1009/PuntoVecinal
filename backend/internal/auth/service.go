// Package auth is the API module that tells callers who they are and moves
// what a guest did to the account they sign in to.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"

	platformauth "github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/auth"
)

const (
	// ticketBytes is the randomness of a guest transfer ticket.
	ticketBytes = 32
	// maxTicketLength is the longest ticket the contract accepts.
	maxTicketLength = 128
)

// Repository stores the guest transfer tickets. Tickets are only ever stored
// and looked up by their hash.
type Repository interface {
	// CreateTransfer stores a ticket for the anonymous user userID and returns
	// when it expires, as set by the database.
	CreateTransfer(ctx context.Context, hash []byte, userID uuid.UUID) (time.Time, error)
	// ClaimTransfer uses the ticket and moves its user's reports, aportes and
	// support to target, all or nothing. It returns ErrTransferNotFound for an
	// unknown, used or expired ticket.
	ClaimTransfer(ctx context.Context, hash []byte, target uuid.UUID) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service { return &Service{repo: repo} }

// Me returns the caller identified by the verified token in ctx.
func (s *Service) Me(ctx context.Context) (CallerDTO, error) {
	claims, ok := platformauth.ClaimsFrom(ctx)
	if !ok {
		return CallerDTO{}, ErrNoCaller
	}
	id, err := uuid.Parse(claims.UserID)
	if err != nil {
		return CallerDTO{}, err
	}
	caller := Caller{ID: id, IsAnonymous: claims.IsAnonymous}
	return CallerDTO(caller), nil
}

// CreateGuestTransfer issues a single-use ticket tied to the anonymous caller.
func (s *Service) CreateGuestTransfer(ctx context.Context) (GuestTransferDTO, error) {
	caller, err := s.Me(ctx)
	if err != nil {
		return GuestTransferDTO{}, err
	}
	if !caller.IsAnonymous {
		return GuestTransferDTO{}, ErrHasAccount
	}
	random := make([]byte, ticketBytes)
	if _, err := rand.Read(random); err != nil {
		return GuestTransferDTO{}, fmt.Errorf("generate ticket: %w", err)
	}
	ticket := base64.RawURLEncoding.EncodeToString(random)
	expiresAt, err := s.repo.CreateTransfer(ctx, hashTicket(ticket), caller.ID)
	if err != nil {
		return GuestTransferDTO{}, fmt.Errorf("create transfer: %w", err)
	}
	return GuestTransferDTO{Ticket: ticket, ExpiresAt: expiresAt}, nil
}

// ClaimGuestTransfer moves the activity of the ticket's anonymous user to the
// caller's account.
func (s *Service) ClaimGuestTransfer(ctx context.Context, ticket string) error {
	caller, err := s.Me(ctx)
	if err != nil {
		return err
	}
	if caller.IsAnonymous {
		return ErrAnonymousCaller
	}
	if ticket == "" || len(ticket) > maxTicketLength {
		return ErrInvalidTicket
	}
	if err := s.repo.ClaimTransfer(ctx, hashTicket(ticket), caller.ID); err != nil {
		return fmt.Errorf("claim transfer: %w", err)
	}
	return nil
}

func hashTicket(ticket string) []byte {
	sum := sha256.Sum256([]byte(ticket))
	return sum[:]
}
