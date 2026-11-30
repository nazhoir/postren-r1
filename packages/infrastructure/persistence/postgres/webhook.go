package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

type WebhookRepository struct {
	manager *Manager
}

func NewWebhookRepository(pool *pgxpool.Pool) *WebhookRepository {
	return &WebhookRepository{manager: NewManager(pool)}
}

const webhookColumns = `id, foundation_id, url, events, actor_id, key_version, rotated_at, status, created_at`

func scanWebhook(row pgx.Row) (*domain.WebhookSubscription, error) {
	var subscription domain.WebhookSubscription
	var rotated sql.NullTime
	err := row.Scan(&subscription.ID, &subscription.FoundationID, &subscription.URL, &subscription.Events,
		&subscription.ActorID, &subscription.KeyVersion, &rotated, &subscription.Status, &subscription.CreatedAt)
	if err != nil {
		return nil, err
	}
	if rotated.Valid {
		subscription.RotatedAt = rotated.Time
	}
	return &subscription, nil
}

func (r *WebhookRepository) Register(ctx context.Context, subscription *domain.WebhookSubscription) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO webhook_subscription (id, foundation_id, url, events, actor_id, key_version, status, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			subscription.ID, subscription.FoundationID, subscription.URL,
			subscription.Events, subscription.ActorID, subscription.KeyVersion,
			subscription.Status, subscription.CreatedAt)
		return err
	})
}

func (r *WebhookRepository) FindByID(ctx context.Context, id string) (*domain.WebhookSubscription, error) {
	var subscription *domain.WebhookSubscription
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var scanErr error
		subscription, scanErr = scanWebhook(tx.QueryRow(ctx, `SELECT `+webhookColumns+` FROM webhook_subscription WHERE id = $1`, id))
		return scanErr
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return subscription, err
}

func (r *WebhookRepository) List(ctx context.Context) ([]domain.WebhookSubscription, error) {
	var out []domain.WebhookSubscription
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT `+webhookColumns+` FROM webhook_subscription ORDER BY created_at DESC`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			sub, err := scanWebhook(rows)
			if err != nil {
				return err
			}
			out = append(out, *sub)
		}
		return rows.Err()
	})
	return out, err
}

func (r *WebhookRepository) Delete(ctx context.Context, id string) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE webhook_subscription SET status = 'revoked' WHERE id = $1`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
}

func (r *WebhookRepository) Rotate(ctx context.Context, id string, version int, at time.Time) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE webhook_subscription SET key_version = $1, rotated_at = $2 WHERE id = $3`, version, at, id)
		return err
	})
}

const webhookNonceKeyPrefix = "webhook-nonce:"

// ClaimNonce records a used webhook nonce in the existing idempotency_key table.
// The namespaced key and method keep it separate from API idempotency keys;
// RowsAffected() == 0 means another request already claimed it.
func (r *WebhookRepository) ClaimNonce(ctx context.Context, subscriptionID, nonce string, expiresAt time.Time) (bool, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return false, err
	}
	var claimed bool
	err = r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO idempotency_key (id, foundation_id, key, method, path, request_hash, status_code, response_body, created_at, expires_at)
			VALUES ($1, $2, $3, 'WEBHOOK', $4, '', 0, '{}'::jsonb, now(), $5)
			ON CONFLICT (foundation_id, key, method, path) DO NOTHING`,
			idV7(), foundationID, webhookNonceKeyPrefix+nonce, subscriptionID, expiresAt)
		if err != nil {
			return err
		}
		claimed = tag.RowsAffected() > 0
		return nil
	})
	return claimed, err
}
