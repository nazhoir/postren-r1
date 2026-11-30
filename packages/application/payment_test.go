package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"postren/packages/application"
	"postren/packages/domain"
)

type fakePaymentStore struct {
	rows      map[string]*domain.PaymentLedger
	appended  []*domain.PaymentLedger
	appendErr error
	findErr   error
	listErr   error
}

func (s *fakePaymentStore) Append(_ context.Context, p *domain.PaymentLedger) error {
	if s.appendErr != nil {
		return s.appendErr
	}
	if s.rows == nil {
		s.rows = map[string]*domain.PaymentLedger{}
	}
	s.rows[p.ID] = p
	s.appended = append(s.appended, p)
	return nil
}

func (s *fakePaymentStore) FindByID(_ context.Context, id string) (*domain.PaymentLedger, error) {
	if s.findErr != nil {
		return nil, s.findErr
	}
	p, ok := s.rows[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return p, nil
}

func (s *fakePaymentStore) ListByUser(_ context.Context, userID string) ([]domain.PaymentLedger, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	var out []domain.PaymentLedger
	for _, p := range s.appended {
		if p.UserID == userID {
			out = append(out, *p)
		}
	}
	return out, nil
}

func TestPaymentService_RecordAndRecordForInvoice(t *testing.T) {
	t.Parallel()

	ctx := domain.WithTenant(context.Background(), "fnd-1")
	now := func() time.Time { return time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC) }

	tests := []struct {
		name      string
		ctx       context.Context
		actorID   string
		userID    string
		invoiceID string
		amount    float64
		currency  string
		method    string
		appendErr error
		auditErr  error
		wantCur   string
		wantErr   bool
	}{
		{
			name:     "records manual transfer with default IDR currency",
			ctx:      ctx,
			actorID:  "staff-1",
			userID:   "student-1",
			amount:   250000,
			currency: "",
			method:   "transfer_manual",
			wantCur:  "IDR",
		},
		{
			name:      "records invoice cash payment with explicit currency",
			ctx:       ctx,
			actorID:   "staff-1",
			userID:    "student-1",
			invoiceID: "inv-1",
			amount:    100,
			currency:  "USD",
			method:    "cash",
			wantCur:   "USD",
		},
		{
			name:    "rejects missing tenant",
			ctx:     context.Background(),
			actorID: "staff-1",
			userID:  "student-1",
			amount:  100000,
			method:  "cash",
			wantErr: true,
		},
		{
			name:    "rejects non-positive amount",
			ctx:     ctx,
			actorID: "staff-1",
			userID:  "student-1",
			amount:  0,
			method:  "cash",
			wantErr: true,
		},
		{
			name:     "rejects invalid currency length",
			ctx:      ctx,
			actorID:  "staff-1",
			userID:   "student-1",
			amount:   50000,
			currency: "RUPIAH",
			method:   "cash",
			wantErr:  true,
		},
		{
			name:    "rejects unsupported payment method",
			ctx:     ctx,
			actorID: "staff-1",
			userID:  "student-1",
			amount:  50000,
			method:  "credit_card",
			wantErr: true,
		},
		{
			name:      "propagates store error",
			ctx:       ctx,
			actorID:   "staff-1",
			userID:    "student-1",
			amount:    50000,
			method:    "cash",
			appendErr: errors.New("insert failed"),
			wantErr:   true,
		},
		{
			name:     "propagates audit error",
			ctx:      ctx,
			actorID:  "staff-1",
			userID:   "student-1",
			amount:   50000,
			method:   "cash",
			auditErr: errors.New("audit failed"),
			wantErr:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			store := &fakePaymentStore{appendErr: tc.appendErr}
			auditStore := &fakeAuditStore{err: tc.auditErr}
			svc := application.NewPaymentService(store, application.NewAuditService(auditStore, now))

			var (
				got *domain.PaymentLedger
				err error
			)
			if tc.invoiceID != "" {
				got, err = svc.RecordForInvoice(tc.ctx, tc.actorID, tc.userID, tc.invoiceID, tc.amount, tc.currency, tc.method, "proof-1", "spp")
			} else {
				got, err = svc.Record(tc.ctx, tc.actorID, tc.userID, tc.amount, tc.currency, tc.method, "proof-1", "spp")
			}
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if got.Currency != tc.wantCur || got.Status != "recorded" || got.InvoiceID != tc.invoiceID {
				t.Fatalf("unexpected payment: %+v", got)
			}
			if len(auditStore.entries) != 1 || auditStore.entries[0].Action != "payment.record" {
				t.Fatalf("unexpected audit entries: %+v", auditStore.entries)
			}
		})
	}
}

func TestPaymentService_RefundAndListByUser(t *testing.T) {
	t.Parallel()

	ctx := domain.WithTenant(context.Background(), "fnd-1")
	now := func() time.Time { return time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC) }

	t.Run("full refund defaults to original amount and appends compensating row", func(t *testing.T) {
		t.Parallel()

		store := &fakePaymentStore{}
		auditStore := &fakeAuditStore{}
		svc := application.NewPaymentService(store, application.NewAuditService(auditStore, now))

		orig, err := svc.RecordForInvoice(ctx, "staff-1", "student-1", "inv-9", 300000, "IDR", "cash", "rcpt-1", "spp")
		if err != nil {
			t.Fatalf("RecordForInvoice() error = %v", err)
		}
		refund, err := svc.Refund(ctx, "staff-2", orig.ID, "duplicate payment")
		if err != nil {
			t.Fatalf("Refund() error = %v", err)
		}
		if refund.Amount != 300000 || refund.Status != "refunded" || refund.ProofRef != orig.ID || refund.InvoiceID != "inv-9" {
			t.Fatalf("unexpected refund: %+v", refund)
		}
		rows, err := svc.ListByUser(ctx, "student-1")
		if err != nil {
			t.Fatalf("ListByUser() error = %v", err)
		}
		if len(rows) != 2 {
			t.Fatalf("ListByUser() len = %d, want 2", len(rows))
		}
	})

	t.Run("partial refund succeeds and excessive refund is rejected", func(t *testing.T) {
		t.Parallel()

		store := &fakePaymentStore{}
		svc := application.NewPaymentService(store, application.NewAuditService(&fakeAuditStore{}, now))
		orig, err := svc.Record(ctx, "staff-1", "student-1", 200000, "IDR", "transfer_manual", "ref-1", "spp")
		if err != nil {
			t.Fatalf("Record() error = %v", err)
		}

		partial, err := svc.RefundAmount(ctx, "staff-2", orig.ID, 50000, "overpaid")
		if err != nil {
			t.Fatalf("RefundAmount(partial) error = %v", err)
		}
		if partial.Amount != 50000 {
			t.Fatalf("partial.Amount = %v, want 50000", partial.Amount)
		}

		if _, err := svc.RefundAmount(ctx, "staff-2", orig.ID, 250000, "too much"); err == nil {
			t.Fatal("expected error when refund exceeds original amount")
		}
	})

	t.Run("refund returns not found for unknown payment id", func(t *testing.T) {
		t.Parallel()

		svc := application.NewPaymentService(&fakePaymentStore{}, application.NewAuditService(&fakeAuditStore{}, now))
		if _, err := svc.Refund(ctx, "staff-1", "missing-id", "reason"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Refund() error = %v, want ErrNotFound", err)
		}
	})
}
