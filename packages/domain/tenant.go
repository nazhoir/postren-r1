package domain

import (
	"context"
	"errors"
)

// ErrTenantMissing means no foundation context was resolved for the request.
var ErrTenantMissing = errors.New("tenant missing")

type tenantKey struct{}

// WithTenant binds a resolved foundation identifier to ctx.
func WithTenant(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, tenantKey{}, id)
}

// TenantFromContext returns the foundation identifier bound by WithTenant.
func TenantFromContext(ctx context.Context) (string, error) {
	id, ok := ctx.Value(tenantKey{}).(string)
	if !ok || id == "" {
		return "", ErrTenantMissing
	}
	return id, nil
}
