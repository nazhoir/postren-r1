package postgres_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"postren/packages/domain"
	pgrepkg "postren/packages/infrastructure/persistence/postgres"
	pgrepo "postren/packages/infrastructure/persistence/postgres"
)

func TestIdempotencyPersistsAcrossRepositoryInstances(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Idempotensi", "idempotensi")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)

	first := pgrepo.NewIdempotencyRepository(testPool, time.Hour)
	entry := pgrepEntry("idem-key-12345678")
	if err := first.Put(tenantCtx, entry); err != nil {
		t.Fatal(err)
	}

	// A new repository instance simulates a process restart; the row must persist.
	second := pgrepo.NewIdempotencyRepository(testPool, time.Hour)
	got, err := second.Get(tenantCtx, entry.Key, entry.Method, entry.Path)
	if err != nil {
		t.Fatal(err)
	}
	gotBody := strings.ReplaceAll(string(got.ResponseBody), " ", "")
	if got.RequestHash != entry.RequestHash || got.StatusCode != entry.StatusCode || gotBody != `{"ok":true}` {
		t.Fatalf("replayed entry = %+v, want %+v", got, entry)
	}

	// Reusing the key with a different payload must not overwrite the first result.
	different := entry
	different.RequestHash = "hash-different"
	different.StatusCode = 422
	different.ResponseBody = []byte(`{"ok":false}`)
	if err := second.Put(tenantCtx, different); err != nil {
		t.Fatal(err)
	}
	again, err := first.Get(tenantCtx, entry.Key, entry.Method, entry.Path)
	if err != nil || again.RequestHash != entry.RequestHash || again.StatusCode != entry.StatusCode {
		t.Fatalf("conflicting key overwrote first result: %+v err=%v", again, err)
	}

	// Expired rows are purged by the scheduler seam.
	if err := first.Put(tenantCtx, expiredEntry("idem-expired-1234")); err != nil {
		t.Fatal(err)
	}
	var storedExpiry time.Time
	probeTx, probeErr := testPool.Begin(ctx)
	if probeErr != nil {
		t.Fatal(probeErr)
	}
	defer probeTx.Rollback(ctx)
	if _, probeErr = probeTx.Exec(ctx, "SELECT set_config('app.foundation_id', $1, true)", foundation.ID); probeErr != nil {
		t.Fatal(probeErr)
	}
	probeErr = probeTx.QueryRow(ctx, `SELECT expires_at FROM idempotency_key WHERE key = $1`, "idem-expired-1234").Scan(&storedExpiry)
	if probeErr != nil {
		t.Fatalf("expired row probe: %v", probeErr)
	}
	n, err := first.DeleteExpired(tenantCtx)
	if err != nil || n == 0 {
		t.Fatalf("DeleteExpired n=%d err=%v stored_expiry=%v now=%v", n, err, storedExpiry, time.Now())
	}
	if _, err := second.Get(tenantCtx, "idem-expired-1234", "POST", "/api/v1/payments"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expired key still readable: %v", err)
	}
}

func pgrepEntry(key string) pgrepkg.IdempotencyEntry {
	return pgrepkg.IdempotencyEntry{
		Key: key, Method: "POST", Path: "/api/v1/payments",
		RequestHash: "hash-first", StatusCode: 201, ResponseBody: []byte(`{"ok":true}`),
	}
}

func expiredEntry(key string) pgrepkg.IdempotencyEntry {
	e := pgrepEntry(key)
	e.ExpiresAt = time.Now().Add(-time.Minute)
	return e
}
