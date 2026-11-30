package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"postren/packages/domain"
)

type memoryAccounts struct {
	byNIY map[string]*domain.LoginAccount
	save  int
}

func (m *memoryAccounts) FindByNIY(_ context.Context, niy string) (*domain.LoginAccount, error) {
	acc, ok := m.byNIY[niy]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copy := *acc
	return &copy, nil
}

func (m *memoryAccounts) FindByUserID(_ context.Context, userID string) (*domain.LoginAccount, error) {
	for _, acc := range m.byNIY {
		if acc.UserID == userID {
			copy := *acc
			return &copy, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *memoryAccounts) Save(_ context.Context, acc *domain.LoginAccount) error {
	copy := *acc
	m.byNIY[acc.NIY] = &copy
	m.save++
	return nil
}

type memorySessions struct{ issued int }

func (m *memorySessions) Create(context.Context, string) (string, error) {
	m.issued++
	return "session-token", nil
}

func (m *memorySessions) Get(context.Context, string) (string, error) {
	return "user-1", nil
}

type recordingNotifier struct{ codes []string }

func (r *recordingNotifier) SendOTP(_ context.Context, _, _, code string) error {
	r.codes = append(r.codes, code)
	return nil
}

func newFixture(password string) (*AuthService, *memoryAccounts, *memorySessions, *recordingNotifier, *time.Time) {
	hash, _ := HashPassword(password)
	now := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	clock := &now
	accounts := &memoryAccounts{byNIY: map[string]*domain.LoginAccount{
		"123456": {
			Account: domain.Account{ID: "acc-1", UserID: "user-1", PasswordHash: hash},
			NIY:     "123456", Email: "user@pilot.postren.example",
		},
	}}
	sessions := &memorySessions{}
	notifier := &recordingNotifier{}
	svc := NewAuthService(accounts, sessions, notifier, func() time.Time { return *clock })
	return svc, accounts, sessions, notifier, clock
}

type fakeMFA struct {
	calls    int
	wantCode string
}

func (f *fakeMFA) Verify(_ context.Context, _, _, code string) error {
	f.calls++
	if code != f.wantCode {
		return errors.New("invalid code")
	}
	return nil
}

type fakeChallengeIssuer struct {
	method string
	token  string
	calls  int
}

func (f *fakeChallengeIssuer) Issue(_ context.Context, _, _, _, _, method string) (string, error) {
	f.calls++
	f.method = method
	return f.token, nil
}

func TestLoginChallengeDependsOnRoleAndMFAState(t *testing.T) {
	hash, _ := HashPassword("secret")
	accounts := &memoryAccounts{byNIY: map[string]*domain.LoginAccount{
		"admin-totp": {
			Account: domain.Account{ID: "acc-admin", UserID: "user-admin", FoundationID: "foundation-1", PasswordHash: hash, TwoFAEnabled: true},
			NIY:     "admin-totp", Role: domain.RolePlatformAdmin, Email: "admin@pilot.example", EmailVerified: true,
		},
		"admin-email": {
			Account: domain.Account{ID: "acc-new", UserID: "user-new", FoundationID: "foundation-1", PasswordHash: hash},
			NIY:     "admin-email", Role: domain.RolePlatformAdmin, Email: "new@pilot.example", EmailVerified: true,
		},
		"staff-mfa": {
			Account: domain.Account{ID: "acc-staff-mfa", UserID: "user-staff-mfa", FoundationID: "foundation-1", PasswordHash: hash, TwoFAEnabled: true},
			NIY:     "staff-mfa", Role: domain.RoleStaff, Email: "staff@pilot.example", EmailVerified: true,
		},
		"staff": {
			Account: domain.Account{ID: "acc-staff", UserID: "user-staff", FoundationID: "foundation-1", PasswordHash: hash},
			NIY:     "staff", Role: domain.RoleStaff,
		},
	}}
	sessions := &memorySessions{}
	issuer := &fakeChallengeIssuer{token: "challenge-token"}
	svc := NewAuthService(accounts, sessions, &recordingNotifier{}, time.Now).WithChallenges(issuer)
	ctx := context.Background()

	cases := []struct{ niy, method string }{
		{"admin-totp", "totp"},
		{"admin-email", "email_otp"},
		{"staff-mfa", "totp"},
	}
	for _, tc := range cases {
		out, err := svc.LoginWithChallenge(ctx, tc.niy, "secret")
		if err != nil {
			t.Fatalf("%s: %v", tc.niy, err)
		}
		if out.ChallengeToken == "" || out.SessionToken != "" || out.Method != tc.method {
			t.Fatalf("%s outcome = %+v", tc.niy, out)
		}
		if _, err := svc.Login(ctx, tc.niy, "secret"); !errors.Is(err, ErrMFARequired) {
			t.Fatalf("%s token endpoint bypassed MFA: %v", tc.niy, err)
		}
	}
	if issuer.calls != 6 {
		t.Fatalf("challenge issuer calls = %d, want 6", issuer.calls)
	}

	out, err := svc.LoginWithChallenge(ctx, "staff", "secret")
	if err != nil || out.ChallengeToken != "" || out.SessionToken == "" {
		t.Fatalf("staff without MFA: out=%+v err=%v", out, err)
	}
	if sessions.issued != 1 {
		t.Fatalf("sessions issued before MFA = %d", sessions.issued)
	}
}

func TestAdminWithoutVerifiedEmailIsBlocked(t *testing.T) {
	hash, _ := HashPassword("secret")
	accounts := &memoryAccounts{byNIY: map[string]*domain.LoginAccount{
		"admin": {
			Account: domain.Account{ID: "acc", UserID: "user", FoundationID: "foundation-1", PasswordHash: hash},
			NIY:     "admin", Role: domain.RolePlatformAdmin, Email: "unverified@pilot.example",
		},
	}}
	svc := NewAuthService(accounts, &memorySessions{}, &recordingNotifier{}, time.Now).
		WithChallenges(&fakeChallengeIssuer{token: "x"})
	if _, err := svc.LoginWithChallenge(context.Background(), "admin", "secret"); !errors.Is(err, ErrChallengeEmailUnverified) {
		t.Fatalf("unverified admin = %v, want ErrChallengeEmailUnverified", err)
	}
}

func TestHashPasswordRoundTrip(t *testing.T) {
	hash, err := HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(hash, "secret") {
		t.Fatal("correct password rejected")
	}
	if VerifyPassword(hash, "wrong") {
		t.Fatal("wrong password accepted")
	}
	if VerifyPassword("not-a-hash", "secret") {
		t.Fatal("malformed hash accepted")
	}
}

func TestLoginSuccessResetsFailures(t *testing.T) {
	svc, accounts, sessions, _, _ := newFixture("secret")
	acc := accounts.byNIY["123456"]
	acc.FailedAttempts = 4
	firstFailure := time.Now().UTC()
	acc.FirstFailureAt = &firstFailure

	token, err := svc.Login(context.Background(), "123456", "secret")
	if err != nil || token != "session-token" {
		t.Fatalf("token=%q err=%v", token, err)
	}
	if sessions.issued != 1 || accounts.byNIY["123456"].FailedAttempts != 0 {
		t.Fatalf("sessions=%d failures=%d", sessions.issued, accounts.byNIY["123456"].FailedAttempts)
	}
}

func TestLoginUnknownNIYIsGeneric(t *testing.T) {
	svc, _, sessions, _, _ := newFixture("secret")
	_, err := svc.Login(context.Background(), "999999", "secret")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("got %v", err)
	}
	if sessions.issued != 0 {
		t.Fatal("session issued for unknown account")
	}
}

func TestFiveFailuresLockAccount(t *testing.T) {
	svc, accounts, _, notifier, _ := newFixture("secret")
	for i := 0; i < 5; i++ {
		if _, err := svc.Login(context.Background(), "123456", "bad"); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("failure %d: got %v", i+1, err)
		}
	}
	lockedUntil := accounts.byNIY["123456"].LockedUntil
	if lockedUntil == nil || !lockedUntil.After(time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("account not locked")
	}
	if len(notifier.codes) != 1 {
		t.Fatalf("OTP sent %d times, want 1", len(notifier.codes))
	}
	if _, err := svc.Login(context.Background(), "123456", "secret"); !errors.Is(err, ErrAccountLocked) {
		t.Fatalf("locked login: got %v", err)
	}
}

func TestLockoutExpires(t *testing.T) {
	svc, _, _, _, now := newFixture("secret")
	for i := 0; i < 5; i++ {
		_, _ = svc.Login(context.Background(), "123456", "bad")
	}
	*now = now.Add(16 * time.Minute)
	if _, err := svc.Login(context.Background(), "123456", "secret"); err != nil {
		t.Fatalf("login after lockout expiry: %v", err)
	}
}

func TestFailuresOutsideWindowReset(t *testing.T) {
	svc, accounts, _, notifier, now := newFixture("secret")
	for i := 0; i < 4; i++ {
		_, _ = svc.Login(context.Background(), "123456", "bad")
	}
	*now = now.Add(16 * time.Minute)
	_, _ = svc.Login(context.Background(), "123456", "bad")
	if accounts.byNIY["123456"].FailedAttempts != 1 {
		t.Fatalf("failures = %d, want 1", accounts.byNIY["123456"].FailedAttempts)
	}
	if len(notifier.codes) != 0 {
		t.Fatalf("OTP sent before lockout: %d", len(notifier.codes))
	}
}

func TestLoginRequiresPasswordChange(t *testing.T) {
	svc, accounts, sessions, _, _ := newFixture("secret")
	account := accounts.byNIY["123456"]
	account.MustChangePassword = true

	token, err := svc.Login(context.Background(), "123456", "secret")
	if !errors.Is(err, ErrPasswordChangeRequired) || token == "" {
		t.Fatalf("token=%q err=%v", token, err)
	}
	if sessions.issued != 1 {
		t.Fatalf("forced-change session issued %d times, want 1", sessions.issued)
	}
}

func TestChangePassword(t *testing.T) {
	const newPassword = "a-very-long-new-password"
	cases := []struct {
		name          string
		password      string
		wantErr       error
		wantMandatory bool
	}{
		{name: "success", password: newPassword, wantMandatory: false},
		{name: "too short", password: "short", wantErr: ErrPasswordTooShort, wantMandatory: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, accounts, _, _, _ := newFixture("secret")
			account := accounts.byNIY["123456"]
			account.MustChangePassword = true

			err := svc.ChangePassword(context.Background(), "123456", "secret", tc.password)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("change password: %v, want %v", err, tc.wantErr)
			}
			saved := accounts.byNIY["123456"]
			if saved.MustChangePassword != tc.wantMandatory {
				t.Fatalf("must_change_password = %v, want %v", saved.MustChangePassword, tc.wantMandatory)
			}
			if tc.wantErr == nil {
				if !VerifyPassword(saved.PasswordHash, tc.password) {
					t.Fatal("new password was not saved")
				}
				if _, err := svc.Login(context.Background(), "123456", tc.password); err != nil {
					t.Fatalf("login with new password: %v", err)
				}
			}
		})
	}
}
