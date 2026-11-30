package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

// DefaultIdempotencyTTL is the 24-hour persistence window from ADR-009.
const DefaultIdempotencyTTL = 24 * time.Hour

// IdempotencyEntry mirrors the idempotency_key table from migration 000010+.
type IdempotencyEntry struct {
	Key          string
	Method       string
	Path         string
	RequestHash  string
	StatusCode   int
	ResponseBody []byte
	CreatedAt    time.Time
	ExpiresAt    time.Time
}

// IdempotencyRepository persists API idempotency records in PostgreSQL so
// payment and refund retries survive container restarts (ADR-009).
type IdempotencyRepository struct {
	manager *Manager
	ttl     time.Duration
}

func NewIdempotencyRepository(pool *pgxpool.Pool, ttl time.Duration) *IdempotencyRepository {
	if ttl <= 0 {
		ttl = DefaultIdempotencyTTL
	}
	return &IdempotencyRepository{manager: NewManager(pool), ttl: ttl}
}

// Get returns a non-expired idempotency entry for the active foundation, key, method, and path.
func (r *IdempotencyRepository) Get(ctx context.Context, key, method, path string) (*IdempotencyEntry, error) {
	var entry IdempotencyEntry
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT key, method, path, request_hash, status_code, response_body, created_at, expires_at
			FROM idempotency_key
			WHERE key = $1 AND method = $2 AND path = $3 AND expires_at > now()`, key, method, path).
			Scan(&entry.Key, &entry.Method, &entry.Path, &entry.RequestHash,
				&entry.StatusCode, &entry.ResponseBody, &entry.CreatedAt, &entry.ExpiresAt)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

// Put stores an idempotency record for the active foundation. Conflicting keys
// leave the first recorded response untouched.
func (r *IdempotencyRepository) Put(ctx context.Context, entry IdempotencyEntry) error {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return err
	}
	expiresAt := entry.ExpiresAt
	if expiresAt.IsZero() {
		expiresAt = time.Now().Add(r.ttl)
	}
	body := entry.ResponseBody
	if len(body) == 0 {
		body = []byte(`{}`)
	}
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO idempotency_key (id, foundation_id, key, method, path, request_hash, status_code, response_body, created_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, now(), $9)
			ON CONFLICT (foundation_id, key, method, path) DO NOTHING`,
			idV7(), foundationID, entry.Key, entry.Method, entry.Path,
			entry.RequestHash, entry.StatusCode, string(body), expiresAt)
		return err
	})
}

// DeleteExpired purges expired rows from idempotency_key (invoked by scheduler).
func (r *IdempotencyRepository) DeleteExpired(ctx context.Context) (int64, error) {
	var affected int64
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM idempotency_key WHERE expires_at < now()`)
		if err != nil {
			return err
		}
		affected = tag.RowsAffected()
		return nil
	})
	return affected, err
}
