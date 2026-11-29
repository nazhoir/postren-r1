package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

type InvoiceRepository struct {
	manager *Manager
}

func NewInvoiceRepository(pool *pgxpool.Pool) *InvoiceRepository {
	return &InvoiceRepository{manager: NewManager(pool)}
}

func (r *InvoiceRepository) List(ctx context.Context) ([]domain.Invoice, error) {
	var result []domain.Invoice
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, foundation_id, user_id, number, amount, currency, status, due_date, created_at
			FROM invoice ORDER BY due_date DESC`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var invoice domain.Invoice
			if err := rows.Scan(&invoice.ID, &invoice.FoundationID, &invoice.UserID, &invoice.Number,
				&invoice.Amount, &invoice.Currency, &invoice.Status, &invoice.DueDate, &invoice.CreatedAt); err != nil {
				return err
			}
			result = append(result, invoice)
		}
		return rows.Err()
	})
	return result, err
}
