// Package postgres holds the pgx pool and transaction conventions for R1.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

const (
	DefaultMaxConns          int32 = 25
	DefaultMinConns          int32 = 5
	DefaultMaxConnLifetime         = 30 * time.Minute
	DefaultMaxConnIdleTime         = 5 * time.Minute
	DefaultHealthCheckPeriod       = time.Minute
)

// PoolConfig configures pgxpool connection sizing and lifecycle timeouts.
type PoolConfig struct {
	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
}

// PoolStats exposes connection pool counters for /readyz readiness probes.
type PoolStats struct {
	Open  int32 `json:"open"`
	Idle  int32 `json:"idle"`
	InUse int32 `json:"in_use"`
}

// Stats snapshots connection pool utilization. A nil pool returns all zeroes.
func Stats(pool *pgxpool.Pool) PoolStats {
	if pool == nil {
		return PoolStats{}
	}
	s := pool.Stat()
	return PoolStats{
		Open:  s.TotalConns(),
		Idle:  s.IdleConns(),
		InUse: s.AcquiredConns(),
	}
}

func applyPoolDefaults(cfg *pgxpool.Config, opts PoolConfig) {
	maxConns := opts.MaxConns
	if maxConns <= 0 {
		maxConns = DefaultMaxConns
	}
	minConns := opts.MinConns
	if minConns < 0 {
		minConns = DefaultMinConns
	}
	if minConns == 0 && opts.MaxConns <= 0 {
		minConns = DefaultMinConns
	}
	if minConns > maxConns {
		minConns = maxConns
	}
	maxLifetime := opts.MaxConnLifetime
	if maxLifetime <= 0 {
		maxLifetime = DefaultMaxConnLifetime
	}
	maxIdle := opts.MaxConnIdleTime
	if maxIdle <= 0 {
		maxIdle = DefaultMaxConnIdleTime
	}
	healthCheck := opts.HealthCheckPeriod
	if healthCheck <= 0 {
		healthCheck = DefaultHealthCheckPeriod
	}

	cfg.MaxConns = maxConns
	cfg.MinConns = minConns
	cfg.MaxConnLifetime = maxLifetime
	cfg.MaxConnIdleTime = maxIdle
	cfg.HealthCheckPeriod = healthCheck
}

// NewPool parses url, opens a tuned pool with default settings and verifies
// connectivity with ctx.
func NewPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
	return NewPoolWithConfig(ctx, url, PoolConfig{})
}

// NewPoolWithConfig parses url, applies PoolConfig defaults/overrides, opens
// the pool, and verifies connectivity with ctx.
func NewPoolWithConfig(ctx context.Context, url string, opts PoolConfig) (*pgxpool.Pool, error) {
	if url == "" {
		return nil, errors.New("empty database URL")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}
	applyPoolDefaults(cfg, opts)
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

// Normalize maps driver errors onto domain sentinels. Callers translate at the
// repository boundary so domain code never imports pgx.
func Normalize(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

func hasColumn(ctx context.Context, tx pgx.Tx, table, column string) bool {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.columns
			WHERE table_schema = current_schema()
			  AND table_name = $1
			  AND column_name = $2
		)`, table, column).Scan(&exists)
	return err == nil && exists
}

type txBeginner interface {
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

// Manager runs work inside a database transaction.
type Manager struct {
	beginner txBeginner
}

func NewManager(pool *pgxpool.Pool) *Manager {
	if pool == nil {
		return &Manager{}
	}
	return &Manager{beginner: pool}
}

// WithinTx commits fn's work, or rolls it back on any error or panic. Queries
// inside fn must use placeholders; this package contains no SQL to concatenate input into.
func (m *Manager) WithinTx(ctx context.Context, fn func(context.Context, pgx.Tx) error) error {
	if m == nil || m.beginner == nil {
		return errors.New("transaction manager has no pool")
	}
	if fn == nil {
		return errors.New("transaction callback is nil")
	}
	tx, err := m.beginner.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	committed := false
	rolledBack := false
	defer func() {
		if committed || rolledBack {
			return
		}
		// Uncancelled bounded context ensures panics release pool connections and locks.
		rbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(rbCtx)
	}()

	if err := fn(ctx, tx); err != nil {
		rolledBack = true
		rbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if rbErr := tx.Rollback(rbCtx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			return errors.Join(err, fmt.Errorf("rollback: %w", rbErr))
		}
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	committed = true
	return nil
}
