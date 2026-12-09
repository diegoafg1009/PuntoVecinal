// Package repository is the database access of the auth module. The sqlc/
// folder is generated; this file adapts it to the module's domain.
//
// Claiming a guest transfer writes the report tables (reports, aportes and
// support) from here, because the move has to happen in the same transaction
// that consumes the ticket.
package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/diegoafg1009/PuntoVecinal/backend/internal/auth"
	"github.com/diegoafg1009/PuntoVecinal/backend/internal/auth/repository/sqlc"
)

// PgRepository stores guest transfer tickets in PostgreSQL through the sqlc
// queries. It satisfies auth.Repository, which the service defines.
type PgRepository struct {
	pool    *pgxpool.Pool
	queries *sqlc.Queries
}

func NewPgRepository(pool *pgxpool.Pool) *PgRepository {
	return &PgRepository{pool: pool, queries: sqlc.New(pool)}
}

// CreateTransfer stores the hash of a ticket for userID and returns the expiry
// the database gave it.
func (r *PgRepository) CreateTransfer(ctx context.Context, hash []byte, userID uuid.UUID) (time.Time, error) {
	expiresAt, err := r.queries.CreateGuestTransfer(ctx, sqlc.CreateGuestTransferParams{
		TokenHash: hash,
		UserID:    pgUUID(userID),
	})
	if err != nil {
		return time.Time{}, err
	}
	return expiresAt.Time, nil
}

// ClaimTransfer uses the ticket and moves its user's activity to target in one
// transaction: any failure leaves everything as it was, the ticket included.
// It returns auth.ErrTransferNotFound for an unknown, used or expired ticket.
func (r *PgRepository) ClaimTransfer(ctx context.Context, hash []byte, target uuid.UUID) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := r.queries.WithTx(tx)
		source, err := q.ConsumeGuestTransfer(ctx, hash)
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.ErrTransferNotFound
		}
		if err != nil {
			return fmt.Errorf("consume ticket: %w", err)
		}
		to := pgUUID(target)
		if source == to {
			return nil
		}

		// Nobody may end up counted twice: the guest's support the account
		// already has goes first, and the account's support on the reports it
		// now authors goes right after the move.
		if err := q.DeleteDuplicateGuestSupports(ctx, sqlc.DeleteDuplicateGuestSupportsParams{Source: source, Target: to}); err != nil {
			return fmt.Errorf("delete duplicate support: %w", err)
		}
		if err := q.MoveReportSupports(ctx, sqlc.MoveReportSupportsParams{Source: source, Target: to}); err != nil {
			return fmt.Errorf("move support: %w", err)
		}
		if err := q.MoveReports(ctx, sqlc.MoveReportsParams{Source: source, Target: to}); err != nil {
			return fmt.Errorf("move reports: %w", err)
		}
		if err := q.DeleteAccountSupportsOnOwnReports(ctx, to); err != nil {
			return fmt.Errorf("delete support on own reports: %w", err)
		}
		if err := q.MoveReportContributions(ctx, sqlc.MoveReportContributionsParams{Source: source, Target: to}); err != nil {
			return fmt.Errorf("move aportes: %w", err)
		}
		if err := q.MoveReportComments(ctx, sqlc.MoveReportCommentsParams{Source: source, Target: to}); err != nil {
			return fmt.Errorf("move comments: %w", err)
		}
		if err := q.MoveReportFollows(ctx, sqlc.MoveReportFollowsParams{Source: source, Target: to}); err != nil {
			return fmt.Errorf("move follows: %w", err)
		}
		return nil
	})
}

func pgUUID(id uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }

var _ auth.Repository = (*PgRepository)(nil)
