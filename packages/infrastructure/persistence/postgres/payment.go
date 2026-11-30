package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

// PaymentRepository stores the append-only manual payment ledger.
type PaymentRepository struct {
	manager *Manager
}

func NewPaymentRepository(pool *pgxpool.Pool) *PaymentRepository {
	return &PaymentRepository{manager: NewManager(pool)}
}

func (r *PaymentRepository) Append(ctx context.Context, payment *domain.PaymentLedger) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var err error
		if hasColumn(ctx, tx, "payment_ledger", "invoice_id") {
			_, err = tx.Exec(ctx, `
				INSERT INTO payment_ledger (id, foundation_id, user_id, invoice_id, amount, currency,
				                            method, status, proof_ref, actor_id, reason, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
				payment.ID, payment.FoundationID, payment.UserID, nullIfEmpty(payment.InvoiceID),
				payment.Amount, payment.Currency, payment.Method, payment.Status,
				nullIfEmpty(payment.ProofRef), payment.ActorID, nullIfEmpty(payment.Reason), payment.CreatedAt)
		} else {
			_, err = tx.Exec(ctx, `
				INSERT INTO payment_ledger (id, foundation_id, user_id, amount, currency,
				                            method, status, proof_ref, actor_id, reason, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
				payment.ID, payment.FoundationID, payment.UserID, payment.Amount, payment.Currency,
				payment.Method, payment.Status, nullIfEmpty(payment.ProofRef), payment.ActorID,
				nullIfEmpty(payment.Reason), payment.CreatedAt)
		}
		if err != nil {
			return err
		}
		// Transactional producer: the event and its ledger row commit together.
		if payment.Status != "recorded" {
			return nil
		}
		payload, err := json.Marshal(map[string]any{
			"event": "payment.recorded", "payment_id": payment.ID, "user_id": payment.UserID,
			"invoice_id": payment.InvoiceID, "amount": payment.Amount,
			"currency": payment.Currency, "method": payment.Method,
		})
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO outbox_event (id, foundation_id, event_type, payload, status, expires_at)
			VALUES ($1, $2, 'payment.recorded', $3::jsonb, 'pending', now() + interval '90 days')`,
			idV7(), payment.FoundationID, string(payload))
		return err
	})
}

func (r *PaymentRepository) FindByID(ctx context.Context, id string) (*domain.PaymentLedger, error) {
	var payment domain.PaymentLedger
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var proof, reason sql.NullString
		err := tx.QueryRow(ctx, `
			SELECT id, foundation_id, user_id, amount, currency, method, status,
			       proof_ref, actor_id, reason, created_at
			FROM payment_ledger WHERE id = $1`, id).
			Scan(&payment.ID, &payment.FoundationID, &payment.UserID, &payment.Amount,
				&payment.Currency, &payment.Method, &payment.Status, &proof,
				&payment.ActorID, &reason, &payment.CreatedAt)
		if err != nil {
			return err
		}
		payment.ProofRef, payment.Reason = proof.String, reason.String
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &payment, err
}

func (r *PaymentRepository) ListByUser(ctx context.Context, userID string) ([]domain.PaymentLedger, error) {
	var result []domain.PaymentLedger
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, foundation_id, user_id, amount, currency, method, status,
			       proof_ref, actor_id, reason, created_at
			FROM payment_ledger WHERE user_id = $1 ORDER BY created_at DESC`, userID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var payment domain.PaymentLedger
			var proof, reason sql.NullString
			if err := rows.Scan(&payment.ID, &payment.FoundationID, &payment.UserID,
				&payment.Amount, &payment.Currency, &payment.Method, &payment.Status,
				&proof, &payment.ActorID, &reason, &payment.CreatedAt); err != nil {
				return err
			}
			payment.ProofRef = proof.String
			payment.Reason = reason.String
			result = append(result, payment)
		}
		return rows.Err()
	})
	return result, err
}
