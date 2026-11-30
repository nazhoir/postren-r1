// Package application holds use cases and the ports they depend on.
package application

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"

	"postren/packages/domain"
)

var (
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrAccountLocked          = errors.New("account locked")
	ErrPasswordChangeRequired = errors.New("password change required")
	ErrPasswordTooShort       = errors.New("password must be at least 12 characters")
	ErrMFARequired            = errors.New("second factor required")
)

const (
	maxFailures   = 5
	lockoutWindow = 15 * time.Minute
	argonMemory   = 64 * 1024
	argonTime     = 1
	argonThreads  = 4
	argonKeyLen   = 32
)

// AccountStore persists credentials. Implementations must scope lookups to the
// tenant in ctx; no repository takes a foundation id from a request body.
type AccountStore interface {
	FindByNIY(ctx context.Context, niy string) (*domain.LoginAccount, error)
	FindByUserID(ctx context.Context, userID string) (*domain.LoginAccount, error)
	Save(ctx context.Context, account *domain.LoginAccount) error
}

// SessionStore creates server-side web sessions.
type SessionStore interface {
	Create(ctx context.Context, accountID string) (string, error)
	Get(ctx context.Context, token string) (userID string, err error)
}

// Notifier is the port for OTP delivery. R1 uses the SMTP adapter (PL-039).
type Notifier interface {
	SendOTP(ctx context.Context, niy, email, code string) error
}

// Clock lets tests drive lockout windows without sleeping.
type Clock func() time.Time

// MFAEnforcer verifies a second factor for accounts with enrolled TOTP.
type MFAEnforcer interface {
	Verify(ctx context.Context, foundationID, userID, code string) error
}

// ChallengeIssuer creates a temporary login challenge after credentials pass.
type ChallengeIssuer interface {
	Issue(ctx context.Context, foundationID, userID, niy, email, method string) (string, error)
}

// LoginOutcome separates a full session from a pending MFA challenge.
type LoginOutcome struct {
	SessionToken       string
	ChallengeToken     string
	Method             string
	UserID             string
	NIY                string
	MustChangePassword bool
}

// AuthService enforces password, lockout and MFA rules for web login.
type AuthService struct {
	accounts   AccountStore
	sessions   SessionStore
	notifier   Notifier
	now        Clock
	mfa        MFAEnforcer
	challenges ChallengeIssuer
}

func NewAuthService(accounts AccountStore, sessions SessionStore, notifier Notifier, now Clock) *AuthService {
	if notifier == nil {
		panic("auth: notifier is required; use the SMTP adapter")
	}
	if now == nil {
		now = time.Now
	}
	return &AuthService{accounts: accounts, sessions: sessions, notifier: notifier, now: now}
}

func (s *AuthService) WithMFA(mfa MFAEnforcer) *AuthService {
	s.mfa = mfa
	return s
}

func (s *AuthService) WithChallenges(challenges ChallengeIssuer) *AuthService {
	s.challenges = challenges
	return s
}

// Login is the token-endpoint path. It never supplies a second factor, so an
// account requiring MFA is rejected instead of receiving a full session.
func (s *AuthService) Login(ctx context.Context, niy, password string) (string, error) {
	outcome, err := s.LoginWithChallenge(ctx, niy, password)
	if err != nil {
		return "", err
	}
	if outcome.ChallengeToken != "" {
		return "", ErrMFARequired
	}
	if outcome.MustChangePassword {
		return outcome.SessionToken, ErrPasswordChangeRequired
	}
	return outcome.SessionToken, nil
}

// LoginWithChallenge verifies credentials first, then either issues a full
// session or returns a challenge token. No full session exists in the latter
// case and the challenge grants access only to the MFA endpoints.
func (s *AuthService) LoginWithChallenge(ctx context.Context, niy, password string) (*LoginOutcome, error) {
	account, err := s.verifyCredentials(ctx, niy, password)
	if err != nil {
		return nil, err
	}
	outcome := &LoginOutcome{UserID: account.UserID, NIY: account.NIY, MustChangePassword: account.MustChangePassword}

	method := ""
	switch {
	case account.TwoFAEnabled:
		method = "totp"
	case account.Role == domain.RolePlatformAdmin:
		method = "email_otp"
	}
	if method != "" {
		if s.challenges == nil {
			return nil, ErrMFARequired
		}
		if method == "email_otp" && !account.EmailVerified {
			return nil, ErrChallengeEmailUnverified
		}
		token, err := s.challenges.Issue(ctx, account.FoundationID, account.UserID, account.NIY, account.Email, method)
		if err != nil {
			return nil, err
		}
		outcome.ChallengeToken = token
		outcome.Method = method
		return outcome, nil
	}

	token, err := s.issueSession(ctx, account)
	if err != nil && !errors.Is(err, ErrPasswordChangeRequired) {
		return nil, err
	}
	outcome.SessionToken = token
	return outcome, nil
}

// CompleteLogin issues the full session after a challenge was verified.
func (s *AuthService) CompleteLogin(ctx context.Context, userID string) (string, error) {
	account, err := s.accounts.FindByUserID(ctx, userID)
	if err != nil {
		return "", err
	}
	return s.issueSession(ctx, account)
}

func (s *AuthService) issueSession(ctx context.Context, account *domain.LoginAccount) (string, error) {
	if account.MustChangePassword {
		// Password already matched; the temporary session protects only the
		// forced-change page.
		token, err := s.sessions.Create(ctx, account.UserID)
		if err != nil {
			return "", err
		}
		return token, ErrPasswordChangeRequired
	}
	account.ClearLockout()
	if err := s.accounts.Save(ctx, account); err != nil {
		return "", err
	}
	return s.sessions.Create(ctx, account.UserID)
}

func (s *AuthService) verifyCredentials(ctx context.Context, niy, password string) (*domain.LoginAccount, error) {
	account, err := s.accounts.FindByNIY(ctx, niy)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	now := s.now()
	if account.IsLocked(now) {
		return nil, ErrAccountLocked
	}
	if !VerifyPassword(account.PasswordHash, password) {
		if err := s.recordFailure(ctx, account, now); err != nil {
			return nil, err
		}
		return nil, ErrInvalidCredentials
	}
	return account, nil
}

// ChangePassword replaces the temporary password and lifts the forced-change
// flag. A CredentialSaver persists those fields; a plain AccountStore only
// persists lockout state.
func (s *AuthService) ChangePassword(ctx context.Context, niy, currentPassword, newPassword string) error {
	if len(newPassword) < 12 {
		return ErrPasswordTooShort
	}
	account, err := s.accounts.FindByNIY(ctx, niy)
	if errors.Is(err, domain.ErrNotFound) {
		return ErrInvalidCredentials
	}
	if err != nil {
		return err
	}
	now := s.now()
	if account.IsLocked(now) {
		return ErrAccountLocked
	}
	if !VerifyPassword(account.PasswordHash, currentPassword) {
		if saveErr := s.recordFailure(ctx, account, now); saveErr != nil {
			return saveErr
		}
		return ErrInvalidCredentials
	}
	account.ClearLockout()
	hash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	account.PasswordHash = hash
	account.MustChangePassword = false
	return saveCredential(ctx, s.accounts, account)
}

func (s *AuthService) recordFailure(ctx context.Context, account *domain.LoginAccount, now time.Time) error {
	if account.FirstFailureAt == nil || now.Sub(*account.FirstFailureAt) >= lockoutWindow {
		account.FailedAttempts = 0
		account.FirstFailureAt = &now
	}
	account.FailedAttempts++
	if account.FailedAttempts >= maxFailures {
		locked := now.Add(lockoutWindow)
		account.LockedUntil = &locked
		// OTP is a side effect; a missing vendor must not lock a user out harder.
		_ = s.notifier.SendOTP(ctx, account.NIY, account.Email, randomCode())
	}
	return s.accounts.Save(ctx, account)
}

// HashPassword encodes an Argon2id key with its parameters and a random salt.
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("argon2id$%d$%d$%d$%s$%s", argonTime, argonMemory, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

// VerifyPassword reports whether password matches the encoded hash.
func VerifyPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "argon2id" {
		return false
	}
	timeCost, err1 := strconv.Atoi(parts[1])
	memory, err2 := strconv.Atoi(parts[2])
	threads, err3 := strconv.Atoi(parts[3])
	salt, err4 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err5 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil || err5 != nil || timeCost < 1 || memory < 8 || threads < 1 {
		return false
	}
	if len(want) > math.MaxUint32 {
		return false
	}
	//nolint:gosec // len(want) is bounded by MaxUint32 above.
	got := argon2.IDKey([]byte(password), salt, uint32(timeCost), uint32(memory), uint8(threads), uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

func randomCode() string {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return "000000"
	}
	//nolint:gosec // three random bytes are only used to derive a 6-digit OTP.
	n := (int(buf[0])<<16 | int(buf[1])<<8 | int(buf[2])) % 1000000
	return fmt.Sprintf("%06d", n)
}
