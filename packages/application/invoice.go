package application

import (
	"context"

	"postren/packages/domain"
)

// InvoiceStore lists invoices scoped by the tenant in ctx.
type InvoiceStore interface {
	List(ctx context.Context) ([]domain.Invoice, error)
}

type InvoiceService struct {
	store InvoiceStore
}

func NewInvoiceService(store InvoiceStore) *InvoiceService {
	return &InvoiceService{store: store}
}

func (s *InvoiceService) List(ctx context.Context) ([]domain.Invoice, error) {
	if _, err := domain.TenantFromContext(ctx); err != nil {
		return nil, err
	}
	return s.store.List(ctx)
}
