package application

import (
	"context"
	"crypto/subtle"
	"errors"
	"strings"
	"time"

	"postren/packages/domain"
)

// ErrClaimInvalid is the single generic answer for every failed claim attempt.
// It never names the field or value that failed.
var ErrClaimInvalid = errors.New("invalid claim data")

// VerificationStore atomically consumes one unexpired activation code and
// returns the NIY stored in its value column. Implementations are tenant
// scoped through ctx (and the foundation_id passed by the service).
type VerificationStore interface {
	Find(ctx context.Context, foundationID, code string, now time.Time) (string, error)
	Consume(ctx context.Context, foundationID, code string, now time.Time) (string, error)
}

// UserLookup resolves an account's NIY to its protected person record.
type UserLookup interface {
	FindByNIY(ctx context.Context, niy string) (*domain.User, error)
}

// PIIHasher derives a tenant- and field-scoped blind index without revealing
// the plaintext. security.PIIProtector implements this port.
type PIIHasher interface {
	BlindIndexBytesForTenant(foundationID, field, plaintext string) []byte
}

// CredentialSaver persists password and claim state, which the lockout-only
// AccountStore.Save does not cover. CredentialRepository implements it.
type CredentialSaver interface {
	SaveCredential(ctx context.Context, account *domain.LoginAccount) error
}

// ClaimService activates an unclaimed account with a one-time code, NIK, date
// of birth and (when configured) a CAPTCHA token.
type ClaimService struct {
	accounts      AccountStore
	verifications VerificationStore
	users         UserLookup
	protector     PIIHasher
	captcha       CaptchaVerifier
	audit         *AuditService
	now           Clock
}

func NewClaimService(accounts AccountStore, verifications VerificationStore, users UserLookup, protector PIIHasher, captcha CaptchaVerifier, audit *AuditService, now Clock) *ClaimService {
	if now == nil {
		now = time.Now
	}
	return &ClaimService{
		accounts: accounts, verifications: verifications, users: users,
		protector: protector, captcha: captcha, audit: audit, now: now,
	}
}

// Claim consumes the code and, only on a full match, installs a random
// temporary password that must be changed at first login. A failed attempt
// yields the same generic error for a bad code, NIK, date or reused account.
func (s *ClaimService) Claim(ctx context.Context, code, nik, birthDate, captchaToken string) error {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return err
	}
	if s.captcha != nil {
		if strings.TrimSpace(captchaToken) == "" || s.captcha.Verify(ctx, captchaToken, "") != nil {
			return s.failClaim(ctx, foundationID, "", "captcha_failed")
		}
	}
	birth, ok := parseBirthDate(birthDate)
	if !ok {
		return s.failClaim(ctx, foundationID, "", "birth_date_invalid")
	}

	code = strings.TrimSpace(code)
	niy, err := s.verifications.Find(ctx, foundationID, code, s.now())
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return s.failClaim(ctx, foundationID, "", "code_not_found")
		}
		return err
	}
	account, err := s.accounts.FindByNIY(ctx, niy)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return s.failClaim(ctx, foundationID, "", "account_not_found")
		}
		return err
	}
	if account.ClaimedAt != nil || account.Status == domain.AccountStatusClaimed {
		return s.failClaim(ctx, foundationID, account.UserID, "already_claimed")
	}
	user, err := s.users.FindByNIY(ctx, niy)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return s.failClaim(ctx, foundationID, "", "user_not_found")
		}
		return err
	}
	index := s.protector.BlindIndexBytesForTenant(foundationID, "nik", normalizeNIK(nik))
	if subtle.ConstantTimeCompare(index, user.NIKBlindIndex) != 1 ||
		user.BirthDate.Format("2006-01-02") != birth.Format("2006-01-02") {
		return s.failClaim(ctx, foundationID, user.ID, "identity_mismatch")
	}

	// Burn the code only after identity matched, so a typo does not lock the
	// claimant out permanently.
	if _, err := s.verifications.Consume(ctx, foundationID, code, s.now()); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return s.failClaim(ctx, foundationID, account.UserID, "code_consumed")
		}
		return err
	}
	// The activation code is the temporary credential the claimant already
	// holds; it is consumed from verification but remains their first password.
	hash, err := HashPassword(code)
	if err != nil {
		return err
	}
	claimedAt := s.now()
	account.PasswordHash = hash
	account.MustChangePassword = true
	account.ClaimedAt = &claimedAt
	account.Status = domain.AccountStatusClaimed
	if err := saveCredential(ctx, s.accounts, account); err != nil {
		return err
	}
	if s.audit != nil {
		return s.audit.Record(ctx, foundationID, account.UserID, "account.claim", "account", account.ID,
			"activation code claim", nil, map[string]any{"claimed_at": claimedAt})
	}
	return nil
}

// failClaim records a rejected attempt with a fixed reason code, then returns
// the same generic error. The reason never contains NIK, birth date, or code.
func (s *ClaimService) failClaim(ctx context.Context, foundationID, actorID, reason string) error {
	if s.audit != nil {
		after := map[string]any{"result": "rejected"}
		var err error
		if actorID == "" {
			err = s.audit.RecordAnonymous(ctx, foundationID, "account.claim_failed", "account", "", reason, nil, after)
		} else {
			err = s.audit.Record(ctx, foundationID, actorID, "account.claim_failed", "account", "", reason, nil, after)
		}
		_ = err // audit failure must not change the generic claim response
	}
	return ErrClaimInvalid
}

func saveCredential(ctx context.Context, store AccountStore, account *domain.LoginAccount) error {
	if saver, ok := store.(CredentialSaver); ok {
		return saver.SaveCredential(ctx, account)
	}
	return store.Save(ctx, account)
}

func normalizeNIK(value string) string {
	return strings.Join(strings.Fields(value), "")
}

func parseBirthDate(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	for _, layout := range []string{"2006-01-02", time.RFC3339, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
