package application_test

import (
	"context"
	"errors"
	"testing"

	"postren/packages/application"
	"postren/packages/domain"
)

type fakeInvoiceStore struct {
	invoices []domain.Invoice
	err      error
}

func (s *fakeInvoiceStore) List(_ context.Context) ([]domain.Invoice, error) {
	return s.invoices, s.err
}

func TestInvoiceService_List(t *testing.T) {
	t.Parallel()

	storeErr := errors.New("query failed")

	tests := []struct {
		name     string
		ctx      context.Context
		invoices []domain.Invoice
		storeErr error
		wantLen  int
		wantErr  error
	}{
		{
			name:     "returns tenant invoices",
			ctx:      domain.WithTenant(context.Background(), "fnd-1"),
			invoices: []domain.Invoice{{ID: "inv-1"}, {ID: "inv-2"}},
			wantLen:  2,
		},
		{
			name:    "rejects missing tenant",
			ctx:     context.Background(),
			wantErr: domain.ErrTenantMissing,
		},
		{
			name:     "propagates store error",
			ctx:      domain.WithTenant(context.Background(), "fnd-1"),
			storeErr: storeErr,
			wantErr:  storeErr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			svc := application.NewInvoiceService(&fakeInvoiceStore{invoices: tc.invoices, err: tc.storeErr})
			got, err := svc.List(tc.ctx)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("List() error = %v, want %v", err, tc.wantErr)
			}
			if len(got) != tc.wantLen {
				t.Fatalf("List() len = %d, want %d", len(got), tc.wantLen)
			}
		})
	}
}
