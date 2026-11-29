package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"postren/packages/domain"
)

// PaymentStore appends manual payment records and lists them by tenant.
type PaymentStore interface {
	Append(ctx context.Context, payment *domain.PaymentLedger) error
	FindByID(ctx context.Context, id string) (*domain.PaymentLedger, error)
	ListByUser(ctx context.Context, userID string) ([]domain.PaymentLedger, error)
}

// PaymentService records manual transfer/cash payments without a gateway (PL-039).
type PaymentService struct {
	store PaymentStore
	audit *AuditService
}

func NewPaymentService(store PaymentStore, audit *AuditService) *PaymentService {
	return &PaymentService{store: store, audit: audit}
}

func (s *PaymentService) Record(ctx context.Context, actorID, userID string, amount float64, currency, method, proofRef, reason string) (*domain.PaymentLedger, error) {
	return s.record(ctx, actorID, userID, "", amount, currency, method, proofRef, reason, "recorded", "payment.record")
}

// RecordForInvoice records a manual payment tied to an invoice.
func (s *PaymentService) RecordForInvoice(ctx context.Context, actorID, userID, invoiceID string, amount float64, currency, method, proofRef, reason string) (*domain.PaymentLedger, error) {
	return s.record(ctx, actorID, userID, invoiceID, amount, currency, method, proofRef, reason, "recorded", "payment.record")
}

// Refund appends a compensating ledger row; the original is never updated.
func (s *PaymentService) Refund(ctx context.Context, actorID, paymentID, reason string) (*domain.PaymentLedger, error) {
	return s.RefundAmount(ctx, actorID, paymentID, 0, reason)
}

// RefundAmount appends a compensating ledger row for amount (defaults to the
// original payment amount when amount <= 0).
func (s *PaymentService) RefundAmount(ctx context.Context, actorID, paymentID string, amount float64, reason string) (*domain.PaymentLedger, error) {
	original, err := s.store.FindByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}
	refundAmt := amount
	if refundAmt <= 0 {
		refundAmt = original.Amount
	}
	if refundAmt > original.Amount {
		return nil, errors.New("refund amount exceeds original payment")
	}
	return s.record(ctx, actorID, original.UserID, original.InvoiceID, refundAmt, original.Currency, original.Method,
		original.ID, "refund: "+reason, "refunded", "payment.refund")
}

func (s *PaymentService) record(ctx context.Context, actorID, userID, invoiceID string, amount float64, currency, method, proofRef, reason, status, action string) (*domain.PaymentLedger, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if currency == "" {
		currency = "IDR"
	}
	validMethod := method == "transfer_manual" || method == "cash"
	if actorID == "" || userID == "" || amount <= 0 || len(currency) != 3 || !validMethod {
		return nil, errors.New("payment needs actor, user, positive amount, 3-letter currency and cash/transfer_manual method")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("payment id: %w", err)
	}
	payment := &domain.PaymentLedger{
		ID: id.String(), FoundationID: foundationID, UserID: userID, InvoiceID: invoiceID,
		Amount: amount, Currency: currency, Method: method,
		Status: status, ProofRef: proofRef, ActorID: actorID, Reason: reason,
	}
	if err := s.store.Append(ctx, payment); err != nil {
		return nil, err
	}
	if err := s.audit.Record(ctx, foundationID, actorID, action, "payment_ledger", payment.ID, reason, nil, payment); err != nil {
		return nil, err
	}
	return payment, nil
}

func (s *PaymentService) ListByUser(ctx context.Context, userID string) ([]domain.PaymentLedger, error) {
	return s.store.ListByUser(ctx, userID)
}
