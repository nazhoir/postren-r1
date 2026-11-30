package domain_test

import (
	"context"
	"errors"
	"testing"

	"postren/packages/domain"
)

func TestWithTenantAndTenantFromContext(t *testing.T) {
	t.Parallel()

	t.Run("returns bound tenant id", func(t *testing.T) {
		t.Parallel()

		ctx := domain.WithTenant(context.Background(), "fnd-123")
		got, err := domain.TenantFromContext(ctx)
		if err != nil {
			t.Fatalf("TenantFromContext() unexpected error = %v", err)
		}
		if got != "fnd-123" {
			t.Fatalf("TenantFromContext() = %q, want %q", got, "fnd-123")
		}
	})

	t.Run("missing tenant returns ErrTenantMissing", func(t *testing.T) {
		t.Parallel()

		got, err := domain.TenantFromContext(context.Background())
		if !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("TenantFromContext() error = %v, want %v", err, domain.ErrTenantMissing)
		}
		if got != "" {
			t.Fatalf("TenantFromContext() = %q, want empty string", got)
		}
	})

	t.Run("empty tenant string returns ErrTenantMissing", func(t *testing.T) {
		t.Parallel()

		ctx := domain.WithTenant(context.Background(), "")
		got, err := domain.TenantFromContext(ctx)
		if !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("TenantFromContext() error = %v, want %v", err, domain.ErrTenantMissing)
		}
		if got != "" {
			t.Fatalf("TenantFromContext() = %q, want empty string", got)
		}
	})
}
