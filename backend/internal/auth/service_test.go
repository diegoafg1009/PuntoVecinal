package auth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	platformauth "github.com/diegoafg1009/PuntoVecinal/backend/internal/platform/auth"
)

// fakeRepo records what the service asks it to store and claim.
type fakeRepo struct {
	expiresAt time.Time
	createErr error
	claimErr  error

	created, claimed int
	hash             []byte
	userID           uuid.UUID
}

func (f *fakeRepo) CreateTransfer(_ context.Context, hash []byte, userID uuid.UUID) (time.Time, error) {
	f.created++
	f.hash, f.userID = hash, userID
	return f.expiresAt, f.createErr
}

func (f *fakeRepo) ClaimTransfer(_ context.Context, hash []byte, target uuid.UUID) error {
	f.claimed++
	f.hash, f.userID = hash, target
	return f.claimErr
}

func callerContext(anonymous bool) context.Context {
	return platformauth.WithClaims(context.Background(), platformauth.Claims{UserID: testUserID, IsAnonymous: anonymous})
}

func TestServiceCreateGuestTransfer(t *testing.T) {
	repo := &fakeRepo{expiresAt: time.Date(2001, 2, 3, 4, 5, 6, 7, time.UTC)}
	s := NewService(repo)

	first, err := s.CreateGuestTransfer(callerContext(true))
	if err != nil {
		t.Fatal(err)
	}
	random, err := base64.RawURLEncoding.DecodeString(first.Ticket)
	if err != nil || len(random) != 32 {
		t.Fatalf("ticket %q is not 32 bytes in base64url: %v", first.Ticket, err)
	}
	sum := sha256.Sum256([]byte(first.Ticket))
	if !bytes.Equal(repo.hash, sum[:]) {
		t.Error("the stored hash is not the sha256 of the ticket")
	}
	if repo.userID.String() != testUserID {
		t.Errorf("user = %s", repo.userID)
	}
	if !first.ExpiresAt.Equal(repo.expiresAt) {
		t.Errorf("expiresAt = %v, want the repository's %v", first.ExpiresAt, repo.expiresAt)
	}

	second, err := s.CreateGuestTransfer(callerContext(true))
	if err != nil || second.Ticket == first.Ticket {
		t.Errorf("tickets must differ: %q, %v", second.Ticket, err)
	}
}

func TestServiceCreateGuestTransferErrors(t *testing.T) {
	repo := &fakeRepo{}
	if _, err := NewService(repo).CreateGuestTransfer(callerContext(false)); !errors.Is(err, ErrHasAccount) {
		t.Errorf("account caller: err = %v", err)
	}
	if _, err := NewService(repo).CreateGuestTransfer(context.Background()); !errors.Is(err, ErrNoCaller) {
		t.Errorf("no caller: err = %v", err)
	}
	if repo.created != 0 {
		t.Error("a ticket was stored")
	}
	boom := errors.New("boom")
	if _, err := NewService(&fakeRepo{createErr: boom}).CreateGuestTransfer(callerContext(true)); !errors.Is(err, boom) {
		t.Errorf("repository failure: err = %v", err)
	}
}

func TestServiceClaimGuestTransfer(t *testing.T) {
	repo := &fakeRepo{}
	ticket := strings.Repeat("a", 128)
	if err := NewService(repo).ClaimGuestTransfer(callerContext(false), ticket); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(ticket))
	if !bytes.Equal(repo.hash, sum[:]) || repo.userID.String() != testUserID {
		t.Error("claimed with the wrong hash or target")
	}
}

func TestServiceClaimGuestTransferErrors(t *testing.T) {
	for name, tt := range map[string]struct {
		ctx    context.Context
		ticket string
		want   error
	}{
		"anonymous": {callerContext(true), "abc", ErrAnonymousCaller},
		"no caller": {context.Background(), "abc", ErrNoCaller},
		"empty":     {callerContext(false), "", ErrInvalidTicket},
		"too long":  {callerContext(false), strings.Repeat("a", 129), ErrInvalidTicket},
	} {
		t.Run(name, func(t *testing.T) {
			repo := &fakeRepo{}
			if err := NewService(repo).ClaimGuestTransfer(tt.ctx, tt.ticket); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if repo.claimed != 0 {
				t.Error("the repository was called")
			}
		})
	}
	err := NewService(&fakeRepo{claimErr: ErrTransferNotFound}).ClaimGuestTransfer(callerContext(false), "abc")
	if !errors.Is(err, ErrTransferNotFound) {
		t.Errorf("unusable ticket: err = %v", err)
	}
}
