package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"postren/packages/domain"
)

// SetTenant binds the resolved foundation id to tx for PostgreSQL RLS. The third
// argument to set_config is true so the setting is local to this transaction.
func SetTenant(ctx context.Context, tx pgx.Tx) error {
	id, err := domain.TenantFromContext(ctx)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "SELECT set_config('app.foundation_id', $1, true)", id)
	return err
}
