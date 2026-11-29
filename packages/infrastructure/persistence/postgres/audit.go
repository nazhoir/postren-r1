package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

// AuditRepository appends to the audit_log table (Q4 append-only).
type AuditRepository struct {
	manager *Manager
}

func NewAuditRepository(pool *pgxpool.Pool) *AuditRepository {
	return &AuditRepository{manager: NewManager(pool)}
}

func (r *AuditRepository) Append(ctx context.Context, entry *domain.AuditEntry) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO audit_log (id, foundation_id, actor_id, action, entity,
			                       entity_id, reason, before, after, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
			entry.ID, entry.FoundationID, nullIfEmpty(entry.ActorID), entry.Action, entry.Entity,
			nullIfEmpty(entry.EntityID), nullIfEmpty(entry.Reason), entry.Before, entry.After,
			entry.CreatedAt, nullIfZeroTime(entry.ExpiresAt))
		return err
	})
}
