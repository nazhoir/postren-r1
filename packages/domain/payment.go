package domain

import "time"

// PaymentLedger mirrors the payment_ledger table. Manual transfers and cash
// receipts are append-only: a correction is a new row, never an update (Q4).
type PaymentLedger struct {
	ID           string    `db:"id" json:"id"`
	FoundationID string    `db:"foundation_id" json:"-"`
	UserID       string    `db:"user_id" json:"user_id"`
	InvoiceID    string    `db:"invoice_id" json:"invoice_id,omitempty"`
	Amount       float64   `db:"amount" json:"amount"`
	Currency     string    `db:"currency" json:"currency"`
	Method       string    `db:"method" json:"method"`
	Status       string    `db:"status" json:"status"`
	ProofRef     string    `db:"proof_ref" json:"proof_ref,omitempty"`
	ActorID      string    `db:"actor_id" json:"actor_id"`
	Reason       string    `db:"reason" json:"reason,omitempty"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}
