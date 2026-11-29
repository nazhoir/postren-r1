package domain

import "time"

// Invoice mirrors the invoice table. Status is one of unpaid/paid/overdue.
type Invoice struct {
	ID           string    `db:"id" json:"id"`
	FoundationID string    `db:"foundation_id" json:"-"`
	UserID       string    `db:"user_id" json:"user_id"`
	Number       string    `db:"number" json:"number"`
	Amount       float64   `db:"amount" json:"amount"`
	Currency     string    `db:"currency" json:"currency"`
	Status       string    `db:"status" json:"status"`
	DueDate      time.Time `db:"due_date" json:"due_date"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}
