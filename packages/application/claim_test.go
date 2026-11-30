package application

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"

	"postren/packages/domain"
)

type claimCode struct {
	niy       string
	expiresAt time.Time
}

type claimVerifications struct {
	byCode map[string]claimCode
}

func (m *claimVerifications) Find(_ context.Context, foundationID, code string, now time.Time) (string, error) {
	entry, ok := m.byCode[code]
	if !ok || !entry.expiresAt.After(now) {
		return "", domain.ErrNotFound
	}
	return entry.niy, nil
}

func (m *claimVerifications) Consume(_ context.Context, foundationID, code string, now time.Time) (string, error) {
	entry, ok := m.byCode[code]
	if !ok || !entry.expiresAt.After(now) {
		return "", domain.ErrNotFound
	}
	delete(m.byCode, code)
	return entry.niy, nil
}

type claimUsers struct {
	byNIY map[string]*domain.User
}

func (m *claimUsers) FindByNIY(_ context.Context, niy string) (*domain.User, error) {
	user, ok := m.byNIY[niy]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return user, nil
}

type claimHasher struct{}

func (claimHasher) BlindIndexBytesForTenant(foundationID, field, plaintext string) []byte {
	sum := sha256.Sum256([]byte(foundationID + ":" + field + ":" + normalizeNIK(plaintext)))
	return sum[:]
}

type claimCaptcha struct {
	err   error
	calls int
}

func (c *claimCaptcha) Verify(context.Context, string, string) error {
	c.calls++
	return c.err
}

func TestClaimServiceTableDriven(t *testing.T) {
	now := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	birthDate := time.Date(2012, 3, 4, 0, 0, 0, 0, time.UTC)
	const niy = "20260001"
	const nik = "3207 0000 0000 001"
	index := claimHasher{}.BlindIndexBytesForTenant("foundation-1", "nik", nik)

	cases := []struct {
		name         string
		code         string
		nik          string
		birthDate    string
		captchaToken string
		withCaptcha  bool
		expiresAt    time.Time
		claimTwice   bool
		wantErr      error
		wantClaimed  bool
		wantAudit    int
		wantCaptcha  int
	}{
		{name: "success", code: "code-1", nik: nik, birthDate: "2012-03-04", captchaToken: "ok", withCaptcha: true, expiresAt: now.Add(time.Hour), wantClaimed: true, wantAudit: 1, wantCaptcha: 1},
		{name: "reused code", code: "code-1", nik: nik, birthDate: "2012-03-04", captchaToken: "ok", withCaptcha: true, expiresAt: now.Add(time.Hour), claimTwice: true, wantErr: ErrClaimInvalid, wantClaimed: true, wantAudit: 2, wantCaptcha: 2},
		{name: "wrong NIK", code: "code-1", nik: "3207000000000099", birthDate: "2012-03-04", expiresAt: now.Add(time.Hour), wantErr: ErrClaimInvalid, wantAudit: 1},
		{name: "missing captcha", code: "code-1", nik: nik, birthDate: "2012-03-04", withCaptcha: true, expiresAt: now.Add(time.Hour), wantErr: ErrClaimInvalid, wantAudit: 1},
		{name: "expired code", code: "code-1", nik: nik, birthDate: "2012-03-04", expiresAt: now.Add(-time.Minute), wantErr: ErrClaimInvalid, wantAudit: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			accounts := &memoryAccounts{byNIY: map[string]*domain.LoginAccount{
				niy: {Account: domain.Account{ID: "acc-1", UserID: "user-1", Status: "unclaimed"}, NIY: niy},
			}}
			verifications := &claimVerifications{byCode: map[string]claimCode{
				tc.code: {niy: niy, expiresAt: tc.expiresAt},
			}}
			users := &claimUsers{byNIY: map[string]*domain.User{
				niy: {ID: "user-1", FoundationID: "foundation-1", NIY: niy, NIKBlindIndex: index, BirthDate: birthDate},
			}}
			auditStore := &appendOnlyStore{}
			var captcha *claimCaptcha
			if tc.withCaptcha {
				captcha = &claimCaptcha{}
			}
			svc := NewClaimService(accounts, verifications, users, claimHasher{}, captcha,
				NewAuditService(auditStore, func() time.Time { return now }), func() time.Time { return now })
			ctx := domain.WithTenant(context.Background(), "foundation-1")

			err := svc.Claim(ctx, tc.code, tc.nik, tc.birthDate, tc.captchaToken)
			if tc.claimTwice {
				if err != nil {
					t.Fatalf("first claim: %v", err)
				}
				err = svc.Claim(ctx, tc.code, tc.nik, tc.birthDate, tc.captchaToken)
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("claim error = %v, want %v", err, tc.wantErr)
			}
			account := accounts.byNIY[niy]
			if got := account.ClaimedAt != nil; got != tc.wantClaimed {
				t.Fatalf("claimed = %v, want %v", got, tc.wantClaimed)
			}
			if tc.wantClaimed {
				if account.Status != domain.AccountStatusClaimed || !account.MustChangePassword || account.PasswordHash == "" {
					t.Fatalf("account state = %+v", account.Account)
				}
				if _, ok := verifications.byCode[tc.code]; ok {
					t.Fatal("activation code was not consumed")
				}
			}
			if len(auditStore.entries) != tc.wantAudit {
				t.Fatalf("audit entries = %d, want %d", len(auditStore.entries), tc.wantAudit)
			}
			if captcha != nil && captcha.calls != tc.wantCaptcha {
				t.Fatalf("captcha calls = %d, want %d", captcha.calls, tc.wantCaptcha)
			}
			for _, entry := range auditStore.entries {
				if string(entry.After) == "" || strings.Contains(string(entry.After), nik) {
					t.Fatalf("audit entry leaks NIK or has no after state: %s", entry.After)
				}
				if strings.Contains(entry.Reason, nik) || strings.Contains(entry.Reason, tc.code) {
					t.Fatalf("audit reason leaks claim input: %s", entry.Reason)
				}
			}
		})
	}
}
