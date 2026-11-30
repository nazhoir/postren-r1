package postgres_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"

	"postren/packages/application"
	"postren/packages/domain"
	pgrepo "postren/packages/infrastructure/persistence/postgres"
	"postren/packages/infrastructure/security"
)

func TestMFAEnrollmentEncryptsSecretAndVerifiesCode(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan MFA", "yayasan-mfa")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	protector := testProtector(t)
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), protector, time.Now)
	person, err := people.Create(tenantCtx, "Admin Platform", "Bandung", time.Date(1990, 1, 2, 0, 0, 0, 0, time.UTC), "3210000000000201", "")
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
		VALUES ('acc-mfa', 'acc-mfa', 'credential', $1, $2, 'hash', false, 'claimed', now())`, person.ID, foundation.ID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	repo := pgrepo.NewMFARepository(testPool, protector)
	svc := application.NewMFAService(repo, security.TOTP{}, time.Now)
	secret, uri, err := svc.Enroll(tenantCtx, foundation.ID, person.ID, "Postren", person.NIY)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(uri, "otpauth://totp/") {
		t.Fatalf("unexpected otpauth URI: %q", uri)
	}

	var stored sql.NullString
	var enabled bool
	readTx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer readTx.Rollback(ctx)
	if _, err := readTx.Exec(ctx, "SELECT set_config('app.foundation_id', $1, true)", foundation.ID); err != nil {
		t.Fatal(err)
	}
	if err := readTx.QueryRow(ctx, `SELECT mfa_secret, two_fa_enabled FROM account WHERE user_id = $1`, person.ID).Scan(&stored, &enabled); err != nil {
		t.Fatal(err)
	}
	if enabled || !stored.Valid || strings.Contains(stored.String, secret) {
		t.Fatal("secret was not stored encrypted, or gate activated before confirmation")
	}

	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Confirm(tenantCtx, foundation.ID, person.ID, code); err != nil {
		t.Fatalf("valid TOTP code rejected: %v", err)
	}
	if err := readTx.QueryRow(ctx, `SELECT two_fa_enabled FROM account WHERE user_id = $1`, person.ID).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if !enabled {
		t.Fatal("gate was not activated after confirmation")
	}
	if err := svc.Verify(tenantCtx, foundation.ID, person.ID, "000000"); !errors.Is(err, application.ErrMFAInvalidCode) {
		t.Fatalf("invalid TOTP code = %v", err)
	}
}

func TestImpersonatedSessionRecordsActorAndReason(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Impersonasi", "yayasan-impersonasi")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	protector := testProtector(t)
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), protector, time.Now)
	actor, err := people.Create(tenantCtx, "Super Admin", "Bandung", time.Date(1990, 1, 2, 0, 0, 0, 0, time.UTC), "3210000000000202", "")
	if err != nil {
		t.Fatal(err)
	}
	target, err := people.Create(tenantCtx, "Staf Tujuan", "Bandung", time.Date(1991, 2, 3, 0, 0, 0, 0, time.UTC), "3210000000000203", "")
	if err != nil {
		t.Fatal(err)
	}
	sessions := pgrepo.NewSessionRepository(testPool)
	if _, err := sessions.CreateImpersonated(tenantCtx, target.ID, actor.ID, ""); err == nil {
		t.Fatal("empty impersonation reason accepted")
	}

	rawToken, err := sessions.CreateImpersonated(tenantCtx, target.ID, actor.ID, "triage UAT")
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
	var sessionID, impersonatedBy, auditActor, action, reason string
	if err := tx.QueryRow(ctx, `SELECT id, impersonated_by FROM session WHERE token = $1`, pgrepo.HashSessionToken(rawToken)).
		Scan(&sessionID, &impersonatedBy); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT actor_id, action, reason FROM audit_log WHERE entity = 'session' AND entity_id = $1`, sessionID).
		Scan(&auditActor, &action, &reason); err != nil {
		t.Fatal(err)
	}
	if impersonatedBy != actor.ID || auditActor != actor.ID || action != "session.impersonate" || reason != "triage UAT" {
		t.Fatalf("impersonation record = %q %q %q %q", impersonatedBy, auditActor, action, reason)
	}
}
