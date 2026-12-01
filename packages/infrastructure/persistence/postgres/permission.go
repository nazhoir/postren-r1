package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

// PositionPermissionRepository stores granular RBAC rules and active role
// assignments inside the tenant RLS boundary.
type PositionPermissionRepository struct {
	manager *Manager
}

func NewPositionPermissionRepository(pool *pgxpool.Pool) *PositionPermissionRepository {
	return &PositionPermissionRepository{manager: NewManager(pool)}
}

func ensureTenantMatch(ctx context.Context, foundationID string) error {
	tenantID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return err
	}
	if foundationID != "" && tenantID != foundationID {
		return domain.ErrTenantMissing
	}
	return nil
}

func (r *PositionPermissionRepository) ListByPosition(ctx context.Context, foundationID, positionID string) ([]domain.PositionPermission, error) {
	if err := ensureTenantMatch(ctx, foundationID); err != nil {
		return nil, err
	}
	var out []domain.PositionPermission
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, foundation_id, position_id, action, scope, effect, created_at, updated_at, deleted_at
			FROM position_permission
			WHERE foundation_id = $1 AND position_id = $2 AND deleted_at IS NULL
			ORDER BY action, scope`, foundationID, positionID)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByName[domain.PositionPermission])
		return err
	})
	return out, err
}

func (r *PositionPermissionRepository) ListByFoundation(ctx context.Context, foundationID string) ([]domain.PositionPermission, error) {
	if err := ensureTenantMatch(ctx, foundationID); err != nil {
		return nil, err
	}
	var out []domain.PositionPermission
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, foundation_id, position_id, action, scope, effect, created_at, updated_at, deleted_at
			FROM position_permission
			WHERE foundation_id = $1 AND deleted_at IS NULL
			ORDER BY position_id, action, scope`, foundationID)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByName[domain.PositionPermission])
		return err
	})
	return out, err
}

// ReplaceForPosition atomically replaces the active permission rules for one
// position by soft-deleting prior active rows and inserting the new set.
func (r *PositionPermissionRepository) ReplaceForPosition(ctx context.Context, foundationID, positionID string, perms []domain.PositionPermission) error {
	if err := ensureTenantMatch(ctx, foundationID); err != nil {
		return err
	}
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var existingID string
		err := tx.QueryRow(ctx, `
			SELECT id FROM position
			WHERE id = $1 AND foundation_id = $2 AND deleted_at IS NULL`,
			positionID, foundationID).Scan(&existingID)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `
			UPDATE position_permission
			SET deleted_at = now(), updated_at = now()
			WHERE foundation_id = $1 AND position_id = $2 AND deleted_at IS NULL`,
			foundationID, positionID); err != nil {
			return err
		}

		for _, perm := range perms {
			_, err := tx.Exec(ctx, `
				INSERT INTO position_permission (id, foundation_id, position_id, action, scope, effect, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, now())`,
				perm.ID, foundationID, positionID, perm.Action, perm.Scope, perm.Effect)
			if isUniqueViolation(err) {
				return domain.ErrConflict
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *PositionPermissionRepository) ListActiveAssignments(ctx context.Context, userID string) ([]domain.Assignment, error) {
	var out []domain.Assignment
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, foundation_id, user_id, institution_id, position_id, valid_from, valid_until, created_at, updated_at, deleted_at
			FROM assignment
			WHERE user_id = $1
			  AND deleted_at IS NULL
			  AND valid_from <= $2::date
			  AND (valid_until IS NULL OR valid_until >= $2::date)
			ORDER BY valid_from DESC, id ASC`, userID, time.Now())
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByName[domain.Assignment])
		return err
	})
	return out, err
}
