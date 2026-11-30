package postgres_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"postren/packages/application"
	"postren/packages/domain"
	pgrepo "postren/packages/infrastructure/persistence/postgres"
)

func TestNewPoolWithConfigIntegration(t *testing.T) {
	if testPool == nil || testAppDSN == "" {
		t.Fatal("integration test pool not initialized")
	}

	t.Run("custom config and live stats", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		opts := pgrepo.PoolConfig{
			MaxConns:          4,
			MinConns:          2,
			MaxConnLifetime:   5 * time.Minute,
			MaxConnIdleTime:   time.Minute,
			HealthCheckPeriod: 10 * time.Second,
		}
		pool, err := pgrepo.NewPoolWithConfig(ctx, testAppDSN, opts)
		if err != nil {
			t.Fatalf("NewPoolWithConfig: %v", err)
		}
		defer pool.Close()

		cfg := pool.Config()
		if cfg.MaxConns != 4 || cfg.MinConns != 2 ||
			cfg.MaxConnLifetime != 5*time.Minute ||
			cfg.MaxConnIdleTime != time.Minute ||
			cfg.HealthCheckPeriod != 10*time.Second {
			t.Fatalf("unexpected pool config: max=%d min=%d life=%v idle=%v health=%v",
				cfg.MaxConns, cfg.MinConns, cfg.MaxConnLifetime, cfg.MaxConnIdleTime, cfg.HealthCheckPeriod)
		}

		// Wait briefly for pgxpool background MinConns warmup before checking Open.
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if pgrepo.Stats(pool).Open >= 2 {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if stats := pgrepo.Stats(pool); stats.Open < 2 {
			t.Fatalf("Stats.Open = %d, want >= 2", stats.Open)
		}

		conn, err := pool.Acquire(ctx)
		if err != nil {
			t.Fatalf("Acquire: %v", err)
		}
		if stats := pgrepo.Stats(pool); stats.InUse != 1 {
			conn.Release()
			t.Fatalf("Stats.InUse while acquired = %d, want 1", stats.InUse)
		}
		conn.Release()
		if stats := pgrepo.Stats(pool); stats.InUse != 0 {
			t.Fatalf("Stats.InUse after release = %d, want 0", stats.InUse)
		}
	})

	t.Run("NewPool applies defaults", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		pool, err := pgrepo.NewPool(ctx, testAppDSN)
		if err != nil {
			t.Fatalf("NewPool: %v", err)
		}
		defer pool.Close()

		cfg := pool.Config()
		if cfg.MaxConns != pgrepo.DefaultMaxConns || cfg.MinConns != pgrepo.DefaultMinConns {
			t.Fatalf("got max=%d min=%d, want max=%d min=%d",
				cfg.MaxConns, cfg.MinConns, pgrepo.DefaultMaxConns, pgrepo.DefaultMinConns)
		}
		if err := pool.Ping(ctx); err != nil {
			t.Fatalf("Ping: %v", err)
		}
	})

	t.Run("Ping failure on cancelled or expired ctx and bad URL", func(t *testing.T) {
		cancelledCtx, cancel := context.WithCancel(context.Background())
		cancel()
		if pool, err := pgrepo.NewPoolWithConfig(cancelledCtx, testAppDSN, pgrepo.PoolConfig{MaxConns: 1}); err == nil {
			pool.Close()
			t.Fatal("expected error for cancelled context")
		} else if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled ctx err = %v, want context.Canceled", err)
		}

		expiredCtx, cancelExpired := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancelExpired()
		if pool, err := pgrepo.NewPoolWithConfig(expiredCtx, testAppDSN, pgrepo.PoolConfig{MaxConns: 1}); err == nil {
			pool.Close()
			t.Fatal("expected error for expired context")
		} else if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expired ctx err = %v, want context.DeadlineExceeded", err)
		}

		badCtx, cancelBad := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelBad()
		if pool, err := pgrepo.NewPoolWithConfig(badCtx, "postgres://postren_app:wrong@127.0.0.1:1/postren?sslmode=disable", pgrepo.PoolConfig{MaxConns: 1}); err == nil {
			pool.Close()
			t.Fatal("expected error for unreachable URL")
		}
	})
}

func TestWithinTxCommitErrorAndPanicRollback(t *testing.T) {
	resetDB(t)
	ctx := context.Background()

	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Tx", "yayasan-tx")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	mgr := pgrepo.NewManager(testPool)

	// Commit persists row and populates timestamptz created_at.
	err = mgr.WithinTx(tenantCtx, func(txCtx context.Context, tx pgx.Tx) error {
		if err := pgrepo.SetTenant(txCtx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(txCtx, `
			INSERT INTO institution (id, foundation_id, name, type, education_level, updated_at)
			VALUES ($1, $2, $3, 'school', 'SD', now())`,
			"inst-commit", foundation.ID, "SD Commit")
		return err
	})
	if err != nil {
		t.Fatalf("commit WithinTx: %v", err)
	}

	var storedName string
	var createdAt time.Time
	err = mgr.WithinTx(tenantCtx, func(txCtx context.Context, tx pgx.Tx) error {
		if err := pgrepo.SetTenant(txCtx, tx); err != nil {
			return err
		}
		return tx.QueryRow(txCtx, `SELECT name, created_at FROM institution WHERE id = $1`, "inst-commit").
			Scan(&storedName, &createdAt)
	})
	if err != nil || storedName != "SD Commit" || createdAt.IsZero() {
		t.Fatalf("verify committed row: name=%q createdAt=%v err=%v", storedName, createdAt, err)
	}

	// Error rollback discards inserted row.
	wantErr := errors.New("intentional write failure")
	err = mgr.WithinTx(tenantCtx, func(txCtx context.Context, tx pgx.Tx) error {
		if err := pgrepo.SetTenant(txCtx, tx); err != nil {
			return err
		}
		if _, err := tx.Exec(txCtx, `
			INSERT INTO institution (id, foundation_id, name, type, education_level, updated_at)
			VALUES ($1, $2, $3, 'school', 'SMP', now())`,
			"inst-rollback", foundation.ID, "SMP Rollback"); err != nil {
			return err
		}
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("error rollback = %v, want %v", err, wantErr)
	}

	var count int
	err = mgr.WithinTx(tenantCtx, func(txCtx context.Context, tx pgx.Tx) error {
		if err := pgrepo.SetTenant(txCtx, tx); err != nil {
			return err
		}
		return tx.QueryRow(txCtx, `SELECT count(*) FROM institution WHERE id = $1`, "inst-rollback").Scan(&count)
	})
	if err != nil || count != 0 {
		t.Fatalf("rolled back row count = %d, err = %v", count, err)
	}

	// Panic rollback releases both row locks and pooled connection.
	var recovered any
	func() {
		defer func() {
			recovered = recover()
		}()
		_ = mgr.WithinTx(tenantCtx, func(txCtx context.Context, tx pgx.Tx) error {
			if err := pgrepo.SetTenant(txCtx, tx); err != nil {
				return err
			}
			var locked string
			if err := tx.QueryRow(txCtx, `SELECT name FROM institution WHERE id = $1 FOR UPDATE`, "inst-commit").Scan(&locked); err != nil {
				return err
			}
			if _, err := tx.Exec(txCtx, `
				INSERT INTO institution (id, foundation_id, name, type, education_level, updated_at)
				VALUES ($1, $2, $3, 'school', 'SMA', now())`,
				"inst-panic", foundation.ID, "SMA Panic"); err != nil {
				return err
			}
			panic("tx panic")
		})
	}()
	if recovered != "tx panic" {
		t.Fatalf("recovered = %v, want %q", recovered, "tx panic")
	}
	if stats := pgrepo.Stats(testPool); stats.InUse != 0 {
		t.Fatalf("Stats.InUse after panic = %d, want 0", stats.InUse)
	}

	lockCtx, cancelLock := context.WithTimeout(tenantCtx, 2*time.Second)
	defer cancelLock()
	var panicCount int
	err = mgr.WithinTx(lockCtx, func(txCtx context.Context, tx pgx.Tx) error {
		if err := pgrepo.SetTenant(txCtx, tx); err != nil {
			return err
		}
		var locked string
		if err := tx.QueryRow(txCtx, `SELECT name FROM institution WHERE id = $1 FOR UPDATE`, "inst-commit").Scan(&locked); err != nil {
			return err
		}
		return tx.QueryRow(txCtx, `SELECT count(*) FROM institution WHERE id = $1`, "inst-panic").Scan(&panicCount)
	})
	if err != nil || panicCount != 0 {
		t.Fatalf("post-panic verify: panicCount=%d err=%v", panicCount, err)
	}
	if stats := pgrepo.Stats(testPool); stats.InUse != 0 {
		t.Fatalf("Stats.InUse at end = %d, want 0", stats.InUse)
	}
}

func TestSelectForUpdateSerializesConcurrentUpdates(t *testing.T) {
	resetDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Lock", "yayasan-lock")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), testProtector(t), time.Now)
	student, err := people.Create(tenantCtx, "Siswa Lock", "Bandung", time.Date(2012, 1, 2, 0, 0, 0, 0, time.UTC), "3204000000000901", "")
	if err != nil {
		t.Fatal(err)
	}

	pool, err := pgrepo.NewPoolWithConfig(ctx, testAppDSN, pgrepo.PoolConfig{MaxConns: 4, MinConns: 2})
	if err != nil {
		t.Fatalf("NewPoolWithConfig: %v", err)
	}
	defer pool.Close()
	mgr := pgrepo.NewManager(pool)

	const invoiceID = "inv-lock-1"
	err = mgr.WithinTx(tenantCtx, func(txCtx context.Context, tx pgx.Tx) error {
		if err := pgrepo.SetTenant(txCtx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(txCtx, `
			INSERT INTO invoice (id, foundation_id, user_id, number, amount, currency, status, due_date)
			VALUES ($1, $2, $3, 'INV-LOCK-001', 1000, 'IDR', 'unpaid', CURRENT_DATE)`,
			invoiceID, foundation.ID, student.ID)
		return err
	})
	if err != nil {
		t.Fatalf("seed invoice: %v", err)
	}

	lockedCh := make(chan struct{})
	var seq atomic.Int32
	var seq1, seq2 int32
	var tx2ReadAmount float64
	var err1, err2 error

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		err1 = mgr.WithinTx(tenantCtx, func(txCtx context.Context, tx pgx.Tx) error {
			if err := pgrepo.SetTenant(txCtx, tx); err != nil {
				return err
			}
			var amount float64
			if err := tx.QueryRow(txCtx, `SELECT amount::float8 FROM invoice WHERE id = $1 FOR UPDATE`, invoiceID).Scan(&amount); err != nil {
				return err
			}
			close(lockedCh)

			// Wait until tx2 is actively blocked on the row lock before committing tx1.
			waitDeadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(waitDeadline) {
				var waiting int
				if qErr := tx.QueryRow(txCtx, `
					SELECT count(*)
					FROM pg_stat_activity
					WHERE usename = current_user
					  AND pid <> pg_backend_pid()
					  AND wait_event_type = 'Lock'`).Scan(&waiting); qErr == nil && waiting > 0 {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}

			if _, err := tx.Exec(txCtx, `UPDATE invoice SET amount = $1 WHERE id = $2`, amount+100, invoiceID); err != nil {
				return err
			}
			seq1 = seq.Add(1)
			return nil
		})
	}()

	go func() {
		defer wg.Done()
		<-lockedCh
		err2 = mgr.WithinTx(tenantCtx, func(txCtx context.Context, tx pgx.Tx) error {
			if err := pgrepo.SetTenant(txCtx, tx); err != nil {
				return err
			}
			var amount float64
			if err := tx.QueryRow(txCtx, `SELECT amount::float8 FROM invoice WHERE id = $1 FOR UPDATE`, invoiceID).Scan(&amount); err != nil {
				return err
			}
			seq2 = seq.Add(1)
			tx2ReadAmount = amount
			_, err := tx.Exec(txCtx, `UPDATE invoice SET amount = $1 WHERE id = $2`, amount+50, invoiceID)
			return err
		})
	}()

	wg.Wait()
	if err1 != nil || err2 != nil {
		t.Fatalf("concurrent txs failed: err1=%v err2=%v", err1, err2)
	}
	if seq1 != 1 || seq2 != 2 {
		t.Fatalf("unexpected lock order: seq1=%d seq2=%d", seq1, seq2)
	}
	if tx2ReadAmount != 1100 {
		t.Fatalf("tx2 read amount = %.2f, want 1100.00", tx2ReadAmount)
	}

	var finalAmount float64
	err = mgr.WithinTx(tenantCtx, func(txCtx context.Context, tx pgx.Tx) error {
		if err := pgrepo.SetTenant(txCtx, tx); err != nil {
			return err
		}
		return tx.QueryRow(txCtx, `SELECT amount::float8 FROM invoice WHERE id = $1`, invoiceID).Scan(&finalAmount)
	})
	if err != nil || finalAmount != 1150 {
		t.Fatalf("final amount = %.2f err = %v, want 1150.00", finalAmount, err)
	}
	if stats := pgrepo.Stats(pool); stats.InUse != 0 {
		t.Fatalf("Stats.InUse = %d, want 0", stats.InUse)
	}
}

func TestContextTimeoutCancelsSlowQueryAndFreesConnection(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pool, err := pgrepo.NewPoolWithConfig(ctx, testAppDSN, pgrepo.PoolConfig{MaxConns: 1, MinConns: 0})
	if err != nil {
		t.Fatalf("NewPoolWithConfig: %v", err)
	}
	defer pool.Close()
	mgr := pgrepo.NewManager(pool)

	assertHealthyPool := func(t *testing.T) {
		t.Helper()
		// Wait briefly because pgxpool destroys tainted connections asynchronously in puddle.
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if pgrepo.Stats(pool).InUse == 0 {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if stats := pgrepo.Stats(pool); stats.InUse != 0 {
			t.Fatalf("Stats.InUse = %d, want 0", stats.InUse)
		}
		followCtx, cancelFollow := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelFollow()
		var one int
		if err := pool.QueryRow(followCtx, `SELECT 1`).Scan(&one); err != nil || one != 1 {
			t.Fatalf("follow-up SELECT 1: one=%d err=%v", one, err)
		}
		err := mgr.WithinTx(followCtx, func(txCtx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(txCtx, `SELECT 1`).Scan(&one)
		})
		if err != nil || one != 1 {
			t.Fatalf("follow-up WithinTx: one=%d err=%v", one, err)
		}
	}

	t.Run("DeadlineExceeded", func(t *testing.T) {
		timeoutCtx, cancelTimeout := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancelTimeout()

		start := time.Now()
		err := mgr.WithinTx(timeoutCtx, func(txCtx context.Context, tx pgx.Tx) error {
			var ignored int
			return tx.QueryRow(txCtx, `SELECT 1 FROM pg_sleep(5)`).Scan(&ignored)
		})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("err = %v, want context.DeadlineExceeded", err)
		}
		if elapsed := time.Since(start); elapsed >= 2*time.Second {
			t.Fatalf("query took %v to cancel", elapsed)
		}
		assertHealthyPool(t)
	})

	t.Run("Canceled", func(t *testing.T) {
		cancelCtx, cancelQuery := context.WithCancel(context.Background())
		defer cancelQuery()
		go func() {
			time.Sleep(50 * time.Millisecond)
			cancelQuery()
		}()

		start := time.Now()
		err := mgr.WithinTx(cancelCtx, func(txCtx context.Context, tx pgx.Tx) error {
			var ignored int
			return tx.QueryRow(txCtx, `SELECT 1 FROM pg_sleep(5)`).Scan(&ignored)
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
		if elapsed := time.Since(start); elapsed >= 2*time.Second {
			t.Fatalf("query took %v to cancel", elapsed)
		}
		assertHealthyPool(t)
	})
}

func TestSchema000010TimestamptzAndCompositeFK(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	mgr := pgrepo.NewManager(testPool)

	t.Run("timestamptz columns", func(t *testing.T) {
		checks := []struct {
			table  string
			column string
		}{
			{"foundation", "created_at"},
			{"foundation", "updated_at"},
			{"user", "created_at"},
			{"user", "ban_expires"},
			{"payment_ledger", "created_at"},
			{"outbox_event", "created_at"},
			{"outbox_event", "next_attempt_at"},
			{"invoice", "created_at"},
			{"position_permission", "created_at"},
		}
		for _, chk := range checks {
			var dataType string
			err := testPool.QueryRow(ctx, `
				SELECT data_type
				FROM information_schema.columns
				WHERE table_schema = current_schema()
				  AND table_name = $1
				  AND column_name = $2`, chk.table, chk.column).Scan(&dataType)
			if err != nil {
				t.Fatalf("query column %s.%s: %v", chk.table, chk.column, err)
			}
			if dataType != "timestamp with time zone" {
				t.Fatalf("%s.%s data_type = %q, want %q", chk.table, chk.column, dataType, "timestamp with time zone")
			}
		}
	})

	t.Run("composite tenant FK rejects cross-tenant reference", func(t *testing.T) {
		fA, err := testSvc.CreateFoundation(ctx, "Yayasan FK A", "fk-a")
		if err != nil {
			t.Fatal(err)
		}
		fB, err := testSvc.CreateFoundation(ctx, "Yayasan FK B", "fk-b")
		if err != nil {
			t.Fatal(err)
		}

		ctxA := domain.WithTenant(ctx, fA.ID)
		instA, err := testSvc.CreateInstitution(ctxA, fA.ID, "SD FK A", "school", "SD")
		if err != nil {
			t.Fatal(err)
		}

		ctxB := domain.WithTenant(ctx, fB.ID)
		err = mgr.WithinTx(ctxB, func(txCtx context.Context, tx pgx.Tx) error {
			if err := pgrepo.SetTenant(txCtx, tx); err != nil {
				return err
			}
			_, err := tx.Exec(txCtx, `
				INSERT INTO academic_year (id, foundation_id, institution_id, name, active, updated_at)
				VALUES ($1, $2, $3, '2026/2027', false, now())`,
				"ay-cross-tenant", fB.ID, instA.ID)
			return err
		})
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
			t.Fatalf("cross-tenant insert err = %v, want SQLSTATE 23503", err)
		}
	})
}
