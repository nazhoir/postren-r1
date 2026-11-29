package application

import (
	"context"

	"postren/packages/domain"
)

// KPIStore computes aggregate values inside the ctx tenant.
type KPIStore interface {
	Compute(ctx context.Context) (*domain.KPI, error)
}

type KPIService struct {
	store KPIStore
}

func NewKPIService(store KPIStore) *KPIService {
	return &KPIService{store: store}
}

func (s *KPIService) Get(ctx context.Context) (*domain.KPI, error) {
	if _, err := domain.TenantFromContext(ctx); err != nil {
		return nil, err
	}
	return s.store.Compute(ctx)
}
