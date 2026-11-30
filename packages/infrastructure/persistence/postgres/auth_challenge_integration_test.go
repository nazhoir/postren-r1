package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"postren/packages/application"
	"postren/packages/domain"
	pgrepo "postren/packages/infrastructure/persistence/postgres"
)

type challengeNotifier struct{ codes []string }

func (n *challengeNotifier) SendOTP(_ context.Context, _, _, code string) error {
	n.codes = append(n.codes, code)
	return nil
}

func TestAuthChallengeRepositoryIssueVerifyAndReplay(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Challenge", "yayasan-challenge")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), testProtector(t), time.Now)
	admin, err := people.Create(tenantCtx, "Admin Challenge", "Bandung", time.Date(1990, 1, 2, 0, 0, 0, 0, time.UTC), "3210000000000301", "")
	if err != nil {
		t.Fatal(err)
	}

	repo := pgrepo.NewAuthChallengeRepository(testPool, testProtector(t))
	notifier := &challengeNotifier{}
	svc := application.NewAuthChallengeService(repo, nil, notifier, time.Now)
	token, err := svc.Issue(tenantCtx, foundation.ID, admin.ID, admin.NIY, "admin@pilot.example", "email_otp")
	if err != nil || token == "" || len(notifier.codes) != 1 {
		t.Fatalf("issue: token=%q err=%v codes=%d", token, err, len(notifier.codes))
	}

	var storedHash string
	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT set_config('app.foundation_id', $1, true)", foundation.ID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT otp_hash FROM auth_challenge WHERE user_id = $1`, admin.ID).Scan(&storedHash); err != nil {
		t.Fatal(err)
	}
	if storedHash == notifier.codes[0] {
		t.Fatal("OTP stored in plaintext")
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Verify(tenantCtx, foundation.ID, token, "000000"); !errors.Is(err, application.ErrMFAInvalidCode) {
		t.Fatalf("wrong OTP = %v", err)
	}
	userID, err := svc.Verify(tenantCtx, foundation.ID, token, notifier.codes[0])
	if err != nil || userID != admin.ID {
		t.Fatalf("valid OTP: user=%q err=%v", userID, err)
	}
	if _, err := svc.Verify(tenantCtx, foundation.ID, token, notifier.codes[0]); !errors.Is(err, application.ErrChallengeConsumed) {
		t.Fatalf("replayed OTP = %v", err)
	}

	totpToken, err := svc.Issue(tenantCtx, foundation.ID, admin.ID, admin.NIY, "admin@pilot.example", "totp")
	if err != nil {
		t.Fatal(err)
	}
	details, err := svc.Details(tenantCtx, foundation.ID, totpToken)
	if err != nil || details.Method != "totp" {
		t.Fatalf("totp challenge details = %+v err=%v", details, err)
	}
}
