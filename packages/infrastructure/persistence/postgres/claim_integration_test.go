package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	pgrepo "postren/packages/infrastructure/persistence/postgres"

	"postren/packages/application"
	"postren/packages/domain"
)

type claimNotifier struct{}

func (claimNotifier) SendOTP(context.Context, string, string, string) error { return nil }

func TestClaimConsumesCodeAndForcesPasswordChange(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Klaim", "yayasan-klaim")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	protector := testProtector(t)
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), protector, time.Now)
	const nik = "3207000000000012"
	person, err := people.Create(tenantCtx, "Pegawai Klaim", "Bandung", time.Date(1990, 1, 2, 0, 0, 0, 0, time.UTC), nik, "")
	if err != nil {
		t.Fatal(err)
	}
	initialHash, err := application.HashPassword("initial-password")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT set_config('app.foundation_id', $1, true)", foundation.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO account (id, account_id, provider_id, user_id, foundation_id, password, must_change_password, status, updated_at)
		VALUES ('acc-claim', 'acc-claim', 'credential', $1, $2, $3, false, 'unclaimed', now())`, person.ID, foundation.ID, initialHash); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO verification (id, identifier, value, expires_at, updated_at, foundation_id)
		VALUES ('ver-claim', 'code-claim', $1, now() + interval '1 hour', now(), $2)`, person.NIY, foundation.ID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	credentials := pgrepo.NewCredentialRepository(testPool)
	svc := application.NewClaimService(credentials, pgrepo.NewVerificationRepository(testPool),
		pgrepo.NewClaimUserRepository(testPool), protector, nil,
		application.NewAuditService(&memoryAudit{}, time.Now), time.Now)

	if err := svc.Claim(tenantCtx, "code-claim", " 3207 0000 0000 0012 ", "1990-01-02", ""); err != nil {
		t.Fatal(err)
	}
	if err := svc.Claim(tenantCtx, "code-claim", nik, "1990-01-02", ""); !errors.Is(err, application.ErrClaimInvalid) {
		t.Fatalf("reused code: got %v", err)
	}

	account, err := credentials.FindByNIY(tenantCtx, person.NIY)
	if err != nil {
		t.Fatal(err)
	}
	if account.Status != domain.AccountStatusClaimed || !account.MustChangePassword || account.ClaimedAt == nil {
		t.Fatalf("claimed account = %+v", account.Account)
	}
	if account.PasswordHash == initialHash {
		t.Fatal("temporary password was not installed")
	}

	auth := application.NewAuthService(credentials, pgrepo.NewSessionRepository(testPool), claimNotifier{}, time.Now)
	if err := auth.ChangePassword(tenantCtx, person.NIY, "code-claim", "new-password-0123456789"); err != nil {
		t.Fatal(err)
	}
	token, err := auth.Login(tenantCtx, person.NIY, "new-password-0123456789")
	if err != nil || token == "" {
		t.Fatalf("login after password change: token=%q err=%v", token, err)
	}
}

func TestFailedClaimIsAuditedWithoutActor(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Klaim Gagal", "yayasan-klaim-gagal")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	protector := testProtector(t)
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), protector, time.Now)
	person, err := people.Create(tenantCtx, "Pegawai Klaim Gagal", "Bandung", time.Date(1990, 1, 2, 0, 0, 0, 0, time.UTC), "3207000000000099", "")
	if err != nil {
		t.Fatal(err)
	}

	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT set_config('app.foundation_id', $1, true)", foundation.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO account (id, account_id, provider_id, user_id, foundation_id, password, must_change_password, status, updated_at)
		VALUES ('acc-claim-fail', 'acc-claim-fail', 'credential', $1, $2, 'dummy', true, 'unclaimed', now())`, person.ID, foundation.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO verification (id, identifier, value, expires_at, updated_at, foundation_id)
		VALUES ('ver-claim-fail', 'code-fail', $1, now() + interval '1 hour', now(), $2)`, person.NIY, foundation.ID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	credentials := pgrepo.NewCredentialRepository(testPool)
	audit := application.NewAuditService(pgrepo.NewAuditRepository(testPool), time.Now)
	svc := application.NewClaimService(credentials, pgrepo.NewVerificationRepository(testPool),
		pgrepo.NewClaimUserRepository(testPool), protector, nil, audit, time.Now)
	// Wrong NIK is rejected generically but must leave an append-only audit row.
	if err := svc.Claim(tenantCtx, "code-tidak-ada", "3207000000000099", "1990-01-02", ""); !errors.Is(err, application.ErrClaimInvalid) {
		t.Fatalf("failed claim = %v, want ErrClaimInvalid", err)
	}

	readTx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer readTx.Rollback(ctx)
	if _, err := readTx.Exec(ctx, "SELECT set_config('app.foundation_id', $1, true)", foundation.ID); err != nil {
		t.Fatal(err)
	}
	var reason string
	var actor sql.NullString
	if err := readTx.QueryRow(ctx, `
		SELECT reason, actor_id FROM audit_log
		WHERE action = 'account.claim_failed' AND entity = 'account'`).Scan(&reason, &actor); err != nil {
		t.Fatal(err)
	}
	if reason != "code_not_found" || actor.Valid {
		t.Fatalf("audit row = reason %q actor_valid %v", reason, actor.Valid)
	}
}
