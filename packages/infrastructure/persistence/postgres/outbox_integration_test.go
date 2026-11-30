package postgres_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"postren/packages/domain"
	pgrepo "postren/packages/infrastructure/persistence/postgres"
)

func insertOutboxRow(t *testing.T, ctx context.Context, id, foundationID, payload string, createdAgo, expiresIn time.Duration) {
	t.Helper()
	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if err := pgrepo.SetTenant(ctx, tx); err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO outbox_event (id, foundation_id, event_type, payload, status, attempts, created_at, expires_at)
		VALUES ($1, $2, 'user.created', $3::jsonb, 'pending', 0, $4, $5)`,
		id, foundationID, payload, time.Now().Add(createdAgo), time.Now().Add(expiresIn))
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}

type outboxRow struct {
	status      string
	attempts    int
	lastError   sql.NullString
	nextAttempt sql.NullTime
	processed   sql.NullTime
}

func readOutboxRow(t *testing.T, ctx context.Context, id string) outboxRow {
	t.Helper()
	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if err := pgrepo.SetTenant(ctx, tx); err != nil {
		t.Fatal(err)
	}
	var row outboxRow
	err = tx.QueryRow(ctx, `
		SELECT status, attempts, last_error, next_attempt_at, processed_at
		FROM outbox_event WHERE id = $1`, id).
		Scan(&row.status, &row.attempts, &row.lastError, &row.nextAttempt, &row.processed)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return row
}

func TestOutboxClaimDueAndTriggerCompatibility(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Outbox", "yayasan-outbox")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	insertOutboxRow(t, tenantCtx, "outbox-old", foundation.ID, `{"user":"old"}`, -2*time.Minute, 24*time.Hour)
	insertOutboxRow(t, tenantCtx, "outbox-new", foundation.ID, `{"user":"new"}`, -time.Minute, 24*time.Hour)

	repo := pgrepo.NewOutboxRepository(testPool)
	now := time.Now()
	claimed, err := repo.ClaimDue(tenantCtx, 10, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(claimed) != 2 || claimed[0].ID != "outbox-old" || claimed[1].ID != "outbox-new" {
		t.Fatalf("claimed = %+v", claimed)
	}
	if claimed[0].FoundationID != foundation.ID || claimed[0].EventType != "user.created" ||
		!strings.Contains(string(claimed[0].Payload), `"old"`) || claimed[0].Attempts != 1 {
		t.Fatalf("claimed row = %+v", claimed[0])
	}

	again, err := repo.ClaimDue(tenantCtx, 10, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 {
		t.Fatalf("second claim returned %d rows, want none", len(again))
	}
	row := readOutboxRow(t, tenantCtx, "outbox-old")
	if row.status != "processing" || row.attempts != 1 || !row.nextAttempt.Valid || !row.nextAttempt.Time.After(now) {
		t.Fatalf("claimed row state = %+v", row)
	}

	// The 000010 trigger permits delivery-state updates but rejects immutable ones.
	next := now.Add(5 * time.Minute)
	if err := repo.ScheduleRetry(tenantCtx, "outbox-old", "boom", next); err != nil {
		t.Fatal(err)
	}
	row = readOutboxRow(t, tenantCtx, "outbox-old")
	delta := row.nextAttempt.Time.Sub(next)
	if row.status != "pending" || !row.lastError.Valid || row.lastError.String != "boom" ||
		!row.nextAttempt.Valid || delta > time.Millisecond || delta < -time.Millisecond {
		t.Fatalf("retry row state = %+v, want next ~%v", row, next)
	}
	if err := repo.DeadLetter(tenantCtx, "outbox-new", "boom"); err != nil {
		t.Fatal(err)
	}
	if row = readOutboxRow(t, tenantCtx, "outbox-new"); row.status != "dead_letter" || !row.lastError.Valid || row.lastError.String != "boom" {
		t.Fatalf("dead-letter row state = %+v", row)
	}
	if err := repo.MarkDelivered(tenantCtx, "outbox-old", now); err != nil {
		t.Fatal(err)
	}
	if row = readOutboxRow(t, tenantCtx, "outbox-old"); row.status != "delivered" || !row.processed.Valid {
		t.Fatalf("delivered row state = %+v", row)
	}

	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if err := pgrepo.SetTenant(tenantCtx, tx); err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(tenantCtx, `DELETE FROM outbox_event WHERE id = $1`, "outbox-old")
	if err == nil || !strings.Contains(err.Error(), "cannot be deleted before expires_at") {
		t.Fatalf("delete before expires_at: got %v", err)
	}
}
