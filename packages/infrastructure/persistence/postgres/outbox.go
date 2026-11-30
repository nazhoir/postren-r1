package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
	"postren/packages/infrastructure/worker"
)

// OutboxEvent is the worker's delivery unit, aliased so both sides name one type.
type OutboxEvent = worker.OutboxEvent

// claimLease keeps a freshly claimed row out of the next poll; a crashed worker's
// row becomes claimable again once the lease elapses.
const claimLease = time.Minute

// OutboxRepository claims and finalizes outbox rows without touching immutable
// columns (id, foundation_id, event_type, payload, created_at). Retention is an
// existing DDL/scheduler concern; this repository never purges rows.
type OutboxRepository struct {
	manager *Manager
}

func NewOutboxRepository(pool *pgxpool.Pool) *OutboxRepository {
	return &OutboxRepository{manager: NewManager(pool)}
}

// setTenantIfPresent scopes tenant pools through RLS. The worker uses the
// platform pool (BYPASSRLS) without a tenant in ctx, so no GUC is set there.
func setTenantIfPresent(ctx context.Context, tx pgx.Tx) error {
	err := SetTenant(ctx, tx)
	if err != nil && !errors.Is(err, domain.ErrTenantMissing) {
		return err
	}
	return nil
}

// ClaimDue claims the oldest due rows with FOR UPDATE SKIP LOCKED in one
// statement. next_attempt_at is moved to a short future lease so a second
// claim cannot pick up the same batch.
func (r *OutboxRepository) ClaimDue(ctx context.Context, limit int, now time.Time) ([]OutboxEvent, error) {
	var claimed []OutboxEvent
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := setTenantIfPresent(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			UPDATE outbox_event AS o
			SET status = 'processing',
			    attempts = o.attempts + 1,
			    last_error = NULL,
			    next_attempt_at = $3
			FROM (
				SELECT id FROM outbox_event
				WHERE status IN ('pending', 'processing')
				  AND (next_attempt_at IS NULL OR next_attempt_at <= $1)
				ORDER BY created_at, id
				LIMIT $2
				FOR UPDATE SKIP LOCKED
			) AS due
			WHERE o.id = due.id
			RETURNING o.id, o.foundation_id, o.event_type, o.payload, o.attempts`, now, limit, now.Add(claimLease))
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var ev OutboxEvent
			if err := rows.Scan(&ev.ID, &ev.FoundationID, &ev.EventType, &ev.Payload, &ev.Attempts); err != nil {
				return err
			}
			claimed = append(claimed, ev)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("claim due outbox events: %w", err)
	}
	return claimed, nil
}

// MarkDelivered finalizes a successfully delivered row.
func (r *OutboxRepository) MarkDelivered(ctx context.Context, id string, now time.Time) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := setTenantIfPresent(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE outbox_event
			SET status = 'delivered', processed_at = $2, next_attempt_at = NULL
			WHERE id = $1`, id, now)
		return err
	})
}

// ScheduleRetry keeps a failed row claimable from next, recording the error.
func (r *OutboxRepository) ScheduleRetry(ctx context.Context, id, errText string, next time.Time) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := setTenantIfPresent(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE outbox_event
			SET status = 'pending', last_error = $2, next_attempt_at = $3
			WHERE id = $1`, id, errText, next)
		return err
	})
}

// DeadLetter stops retrying a row that exhausted its attempts.
func (r *OutboxRepository) DeadLetter(ctx context.Context, id, errText string) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := setTenantIfPresent(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE outbox_event
			SET status = 'dead_letter', last_error = $2
			WHERE id = $1`, id, errText)
		return err
	})
}

// Cleanup purges expired outbox and idempotency rows. The platform pool skips
// tenant GUCs; the outbox trigger rejects deletion before expires_at.
func (r *OutboxRepository) Cleanup(ctx context.Context) (int64, error) {
	var affected int64
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := setTenantIfPresent(ctx, tx); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM outbox_event WHERE expires_at < now()`)
		if err != nil {
			return err
		}
		affected = tag.RowsAffected()
		tag, err = tx.Exec(ctx, `DELETE FROM idempotency_key WHERE expires_at < now()`)
		if err != nil {
			return err
		}
		affected += tag.RowsAffected()
		return nil
	})
	return affected, err
}
