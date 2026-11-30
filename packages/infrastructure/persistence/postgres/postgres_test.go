package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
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
	rbCtxErr   error
	rbErr      error
	execSQL    string
	execArgs   []any
}

func (f *fakeTx) Commit(context.Context) error {
	f.committed = true
	return nil
}

func (f *fakeTx) Rollback(ctx context.Context) error {
	f.rolledBack = true
	f.rbCtxErr = ctx.Err()
	return f.rbErr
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

func TestWithinTxRollsBackOnPanic(t *testing.T) {
	tx := &fakeTx{}
	m := &Manager{beginner: fakeBeginner{tx: tx}}

	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		_ = m.WithinTx(context.Background(), func(context.Context, pgx.Tx) error {
			panic("boom")
		})
	}()

	if recovered != "boom" {
		t.Fatalf("recovered = %v, want %q", recovered, "boom")
	}
	if tx.committed || !tx.rolledBack {
		t.Fatalf("panic rollback state: committed=%v rolledBack=%v", tx.committed, tx.rolledBack)
	}
}

func TestWithinTxRollbackUsesActiveContextWhenCallerCancelled(t *testing.T) {
	tx := &fakeTx{}
	m := &Manager{beginner: fakeBeginner{tx: tx}}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := m.WithinTx(ctx, func(txCtx context.Context, _ pgx.Tx) error {
		return txCtx.Err()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if strings.Contains(err.Error(), "rollback:") {
		t.Fatalf("unexpected rollback error wrapper: %v", err)
	}
	if !tx.rolledBack || tx.rbCtxErr != nil {
		t.Fatalf("rolledBack=%v rbCtxErr=%v, want true and nil", tx.rolledBack, tx.rbCtxErr)
	}
}

func TestWithinTxRollbackErrorHandling(t *testing.T) {
	t.Run("ignores ErrTxClosed", func(t *testing.T) {
		tx := &fakeTx{rbErr: pgx.ErrTxClosed}
		m := &Manager{beginner: fakeBeginner{tx: tx}}
		want := errors.New("query failed")

		err := m.WithinTx(context.Background(), func(context.Context, pgx.Tx) error { return want })
		if !errors.Is(err, want) || errors.Is(err, pgx.ErrTxClosed) {
			t.Fatalf("err = %v, want only %v", err, want)
		}
	})

	t.Run("joins unexpected rollback error", func(t *testing.T) {
		rbWant := errors.New("network reset")
		tx := &fakeTx{rbErr: rbWant}
		m := &Manager{beginner: fakeBeginner{tx: tx}}
		want := errors.New("query failed")

		err := m.WithinTx(context.Background(), func(context.Context, pgx.Tx) error { return want })
		if !errors.Is(err, want) || !errors.Is(err, rbWant) {
			t.Fatalf("err = %v, want both %v and %v", err, want, rbWant)
		}
	})
}

func TestWithinTxNilGuards(t *testing.T) {
	cases := []struct {
		name string
		mgr  *Manager
		fn   func(context.Context, pgx.Tx) error
	}{
		{
			name: "nil manager",
			mgr:  nil,
			fn:   func(context.Context, pgx.Tx) error { return nil },
		},
		{
			name: "nil pool manager",
			mgr:  NewManager(nil),
			fn:   func(context.Context, pgx.Tx) error { return nil },
		},
		{
			name: "nil callback",
			mgr:  &Manager{beginner: fakeBeginner{tx: &fakeTx{}}},
			fn:   nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.mgr.WithinTx(context.Background(), tc.fn); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestApplyPoolDefaultsEdgeCases(t *testing.T) {
	cases := []struct {
		name    string
		opts    PoolConfig
		wantMax int32
		wantMin int32
	}{
		{
			name:    "negative MaxConns defaults MinConns too",
			opts:    PoolConfig{MaxConns: -1, MinConns: 0},
			wantMax: DefaultMaxConns,
			wantMin: DefaultMinConns,
		},
		{
			name:    "positive MaxConns keeps explicit zero MinConns",
			opts:    PoolConfig{MaxConns: 2, MinConns: 0},
			wantMax: 2,
			wantMin: 0,
		},
		{
			name:    "MinConns clamped to MaxConns",
			opts:    PoolConfig{MaxConns: 2, MinConns: 5},
			wantMax: 2,
			wantMin: 2,
		},
		{
			name:    "negative MinConns defaulted then clamped to MaxConns",
			opts:    PoolConfig{MaxConns: 2, MinConns: -1},
			wantMax: 2,
			wantMin: 2,
		},
		{
			name:    "single connection pool allows zero MinConns",
			opts:    PoolConfig{MaxConns: 1, MinConns: 0},
			wantMax: 1,
			wantMin: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := pgxpool.ParseConfig("postgres://user:pass@localhost:5432/postren")
			if err != nil {
				t.Fatal(err)
			}
			applyPoolDefaults(cfg, tc.opts)
			if cfg.MaxConns != tc.wantMax || cfg.MinConns != tc.wantMin {
				t.Fatalf("got max=%d min=%d, want max=%d min=%d",
					cfg.MaxConns, cfg.MinConns, tc.wantMax, tc.wantMin)
			}
		})
	}
}
