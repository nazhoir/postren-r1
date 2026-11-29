package postgres

import (
	"context"
	"errors"
	"testing"

	"postren/packages/domain"
)

func TestSetTenantUsesPlaceholder(t *testing.T) {
	tx := &fakeTx{}
	ctx := domain.WithTenant(context.Background(), "foundation-123")
	if err := SetTenant(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if tx.execSQL != "SELECT set_config('app.foundation_id', $1, true)" {
		t.Fatalf("unexpected SQL: %q", tx.execSQL)
	}
	if len(tx.execArgs) != 1 || tx.execArgs[0] != "foundation-123" {
		t.Fatalf("unexpected args: %v", tx.execArgs)
	}
}

func TestSetTenantRequiresContext(t *testing.T) {
	if err := SetTenant(context.Background(), &fakeTx{}); !errors.Is(err, domain.ErrTenantMissing) {
		t.Fatalf("got %v, want ErrTenantMissing", err)
	}
}
