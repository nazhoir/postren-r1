package postgres

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

type fakeTx struct {
	pgx.Tx
	committed  bool
	rolledBack bool
	execSQL    string
	execArgs   []any
}

func (f *fakeTx) Commit(context.Context) error {
	f.committed = true
	return nil
}

func (f *fakeTx) Rollback(context.Context) error {
	f.rolledBack = true
	return nil
}

func (f *fakeTx) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	f.execSQL = sql
	f.execArgs = args
	return pgconn.CommandTag{}, nil
}

type fakeBeginner struct {
	tx  *fakeTx
	err error
}

func (f fakeBeginner) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return f.tx, f.err
}

func TestNormalize(t *testing.T) {
	want := errors.New("other")
	cases := []struct {
		name string
		in   error
		want error
	}{
		{"no rows", pgx.ErrNoRows, domain.ErrNotFound},
		{"wrapped no rows", fmt.Errorf("query: %w", pgx.ErrNoRows), domain.ErrNotFound},
		{"other error", want, want},
		{"nil", nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Normalize(tc.in); !errors.Is(got, tc.want) {
				t.Fatalf("Normalize(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestWithinTxCommits(t *testing.T) {
	tx := &fakeTx{}
	m := &Manager{beginner: fakeBeginner{tx: tx}}
	called := false
	err := m.WithinTx(context.Background(), func(context.Context, pgx.Tx) error {
		called = true
		return nil
	})
	if err != nil || !called || !tx.committed || tx.rolledBack {
		t.Fatalf("commit case: err=%v called=%v committed=%v rolledBack=%v", err, called, tx.committed, tx.rolledBack)
	}
}

func TestWithinTxRollsBackOnError(t *testing.T) {
	tx := &fakeTx{}
	m := &Manager{beginner: fakeBeginner{tx: tx}}
	want := errors.New("write failed")
	err := m.WithinTx(context.Background(), func(context.Context, pgx.Tx) error { return want })
	if !errors.Is(err, want) || tx.committed || !tx.rolledBack {
		t.Fatalf("rollback case: err=%v committed=%v rolledBack=%v", err, tx.committed, tx.rolledBack)
	}
}

func TestWithinTxBeginError(t *testing.T) {
	want := errors.New("begin failed")
	m := &Manager{beginner: fakeBeginner{err: want}}
	err := m.WithinTx(context.Background(), func(context.Context, pgx.Tx) error {
		t.Fatal("fn must not run when BeginTx fails")
		return nil
	})
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

func TestNewPoolRejectsBadURL(t *testing.T) {
	for _, url := range []string{"", "://not-a-url"} {
		if pool, err := NewPool(context.Background(), url); err == nil {
			pool.Close()
			t.Fatalf("NewPool(%q) unexpectedly succeeded", url)
		}
	}
}

func TestApplyPoolDefaultsAndNilStats(t *testing.T) {
	cfg, err := pgxpool.ParseConfig("postgres://user:pass@localhost:5432/postren")
	if err != nil {
		t.Fatal(err)
	}
	applyPoolDefaults(cfg, PoolConfig{})
	if cfg.MaxConns != DefaultMaxConns || cfg.MinConns != DefaultMinConns ||
		cfg.MaxConnLifetime != 30*time.Minute || cfg.MaxConnIdleTime != 5*time.Minute ||
		cfg.HealthCheckPeriod != time.Minute {
		t.Fatalf("unexpected defaults: max=%d min=%d life=%v idle=%v health=%v",
			cfg.MaxConns, cfg.MinConns, cfg.MaxConnLifetime, cfg.MaxConnIdleTime, cfg.HealthCheckPeriod)
	}
	if s := Stats(nil); s.Open != 0 || s.Idle != 0 || s.InUse != 0 {
		t.Fatalf("Stats(nil) = %+v, want all zeroes", s)
	}
}
