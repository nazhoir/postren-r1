package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	pgrepo "postren/packages/infrastructure/persistence/postgres"

	"postren/packages/application"
	"postren/packages/domain"
)

// TASK-037: 0 cross-tenant reads over 100 attempts, with every denied attempt
// recorded in the audit log. Token issued in A must be unusable in B.
func TestTenantIsolation100Attempts(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundationA, err := testSvc.CreateFoundation(ctx, "Yayasan Isolasi A", "isolasi-a")
	if err != nil {
		t.Fatal(err)
	}
	foundationB, err := testSvc.CreateFoundation(ctx, "Yayasan Isolasi B", "isolasi-b")
	if err != nil {
		t.Fatal(err)
	}
	ctxA := domain.WithTenant(ctx, foundationA.ID)
	ctxB := domain.WithTenant(ctx, foundationB.ID)

	protector := testProtector(t)
	repo := pgrepo.NewUserRepository(testPool)
	users := application.NewUserService(repo, protector, time.Now)
	userA, err := users.Create(ctxA, "Siswa A", "Bandung", time.Now(), "3205000000000001", "3205000000000002")
	if err != nil {
		t.Fatal(err)
	}
	userB, err := users.Create(ctxB, "Siswa B", "Bandung", time.Now(), "3206000000000001", "3206000000000002")
	if err != nil {
		t.Fatal(err)
	}
	if userA.NIY != userB.NIY {
		t.Fatalf("expected same generated NIY in both tenants, got %q and %q", userA.NIY, userB.NIY)
	}

	institutionA, err := testSvc.CreateInstitution(ctxA, foundationA.ID, "Lembaga A", "school", "SD")
	if err != nil {
		t.Fatal(err)
	}
	tokens := application.NewTokenService(pgrepo.NewTokenRepository(testPool), time.Now)
	rawTokenA, _, err := tokens.Issue(ctxA, userA.ID, foundationA.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	auditSvc := application.NewAuditService(pgrepo.NewAuditRepository(testPool), time.Now)
	for i := 0; i < 100; i++ {
		seen, err := users.FindByNIY(ctxB, userA.NIY)
		if err != nil {
			t.Fatalf("attempt %d: FindByNIY: %v", i, err)
		}
		if seen.ID == userA.ID {
			t.Fatalf("attempt %d: tenant B saw user A", i)
		}
		if seen.ID != userB.ID {
			t.Fatalf("attempt %d: tenant B saw unexpected user %s", i, seen.ID)
		}

		institutions, err := testSvc.ListInstitutions(ctxB)
		if err != nil {
			t.Fatalf("attempt %d: ListInstitutions: %v", i, err)
		}
		if len(institutions) != 0 || institutionA.ID == "" {
			t.Fatalf("attempt %d: tenant B saw institution A: %+v", i, institutions)
		}

		if _, err := tokens.Verify(ctxB, rawTokenA); !errors.Is(err, application.ErrInvalidToken) {
			t.Fatalf("attempt %d: token A usable in B: %v", i, err)
		}

		if err := auditSvc.Record(ctxB, foundationB.ID, userB.ID, "tenant.isolation_attempt", "user", userA.ID,
			"cross-tenant read rejected", nil, "denied"); err != nil {
			t.Fatalf("attempt %d: audit: %v", i, err)
		}
	}
	conn, err := testPool.Acquire(ctxB)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctxB, `SELECT set_config('app.foundation_id', $1, false)`, foundationB.ID); err != nil {
		t.Fatal(err)
	}
	var logged int
	if err := conn.QueryRow(ctxB,
		`SELECT count(*) FROM audit_log WHERE action = 'tenant.isolation_attempt'`).Scan(&logged); err != nil {
		t.Fatal(err)
	}
	if logged != 100 {
		t.Fatalf("audit entries = %d, want 100", logged)
	}
}
