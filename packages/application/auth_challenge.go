package application

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrChallengeInvalid         = errors.New("mfa: challenge is invalid")
	ErrChallengeExpired         = errors.New("mfa: challenge has expired")
	ErrChallengeConsumed        = errors.New("mfa: challenge already used")
	ErrChallengeAttempts        = errors.New("mfa: too many attempts")
	ErrChallengeCooldown        = errors.New("mfa: resend is in cooldown")
	ErrChallengeEmailUnverified = errors.New("mfa: administrator email is not verified")
)

const (
	challengeTTL      = 5 * time.Minute
	otpTTL            = 5 * time.Minute
	otpResendCooldown = 60 * time.Second
	maxOTPAttempts    = 5
)

// AuthChallenge is a temporary login state. It is never a session and grants
// no access to application routes.
type AuthChallenge struct {
	ID            string
	FoundationID  string
	UserID        string
	NIY           string
	Email         string
	ChallengeHash string
	Method        string
	ExpiresAt     time.Time
	ResendAt      time.Time
	Attempts      int
	ConsumedAt    *time.Time
}

// AuthChallengeStore persists challenges. OTP hashing happens inside the
// repository so plaintext codes never leave the issuing service.
type AuthChallengeStore interface {
	Create(ctx context.Context, c *AuthChallenge) error
	Find(ctx context.Context, foundationID, challengeHash string) (*AuthChallenge, error)
	InvalidateUser(ctx context.Context, foundationID, userID string, now time.Time) error
	SetOTP(ctx context.Context, id, code string, expiresAt, resendAt time.Time) error
	ConsumeOTP(ctx context.Context, id, code string, now time.Time) (bool, error)
	Attempt(ctx context.Context, id string, now time.Time) error
	Consume(ctx context.Context, id string, now time.Time) error
}

// AuthChallengeService issues and resolves the state between password
// verification and full session issuance.
type AuthChallengeService struct {
	store    AuthChallengeStore
	mfa      *MFAService
	notifier Notifier
	now      Clock
}

func NewAuthChallengeService(store AuthChallengeStore, mfa *MFAService, notifier Notifier, now Clock) *AuthChallengeService {
	if now == nil {
		now = time.Now
	}
	return &AuthChallengeService{store: store, mfa: mfa, notifier: notifier, now: now}
}

// HashChallenge hashes a challenge token for storage and lookup.
func HashChallenge(raw string) string {
	return hashChallenge(raw)
}

func hashChallenge(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func randomChallengeToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// Issue creates a challenge. Only the email_otp method sends a code; TOTP is
// verified against the secret already enrolled on the account.
func (s *AuthChallengeService) Issue(ctx context.Context, foundationID, userID, niy, email, method string) (string, error) {
	raw, err := randomChallengeToken()
	if err != nil {
		return "", err
	}
	now := s.now()
	if method != "totp" && method != "email_otp" {
		return "", ErrChallengeInvalid
	}
	if err := s.store.InvalidateUser(ctx, foundationID, userID, now); err != nil {
		return "", err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	challenge := &AuthChallenge{
		ID: id.String(), FoundationID: foundationID, UserID: userID, NIY: niy, Email: email,
		ChallengeHash: hashChallenge(raw), Method: method, ExpiresAt: now.Add(challengeTTL),
	}
	if method == "email_otp" {
		if email == "" {
			return "", ErrChallengeEmailUnverified
		}
		challenge.ExpiresAt = now.Add(otpTTL)
	}
	if err := s.store.Create(ctx, challenge); err != nil {
		return "", err
	}
	if method == "email_otp" {
		code := randomCode()
		if err := s.store.SetOTP(ctx, challenge.ID, code, challenge.ExpiresAt, now.Add(otpResendCooldown)); err != nil {
			return "", err
		}
		if err := s.notifier.SendOTP(ctx, niy, email, code); err != nil {
			return "", err
		}
	}
	return raw, nil
}

// Details resolves a challenge token for web rendering and resend.
func (s *AuthChallengeService) Details(ctx context.Context, foundationID, token string) (*AuthChallenge, error) {
	return s.store.Find(ctx, foundationID, HashChallenge(token))
}

// Method returns the configured verification method for a token.
func (s *AuthChallengeService) Method(ctx context.Context, foundationID, token string) string {
	c, err := s.Details(ctx, foundationID, token)
	if err != nil {
		return "email_otp"
	}
	return c.Method
}

// Verify resolves a challenge and returns the authenticated user ID. A full
// session is issued by the caller only after this succeeds.
func (s *AuthChallengeService) Verify(ctx context.Context, foundationID, token, code string) (string, error) {
	c, err := s.store.Find(ctx, foundationID, hashChallenge(token))
	if err != nil {
		return "", ErrChallengeInvalid
	}
	now := s.now()
	if c.ConsumedAt != nil {
		return "", ErrChallengeConsumed
	}
	if !now.Before(c.ExpiresAt) {
		return "", ErrChallengeExpired
	}
	if c.Attempts >= maxOTPAttempts {
		return "", ErrChallengeAttempts
	}
	switch c.Method {
	case "totp":
		if s.mfa == nil {
			return "", ErrChallengeInvalid
		}
		if err := s.mfa.Verify(ctx, foundationID, c.UserID, code); err != nil {
			if attemptErr := s.store.Attempt(ctx, c.ID, now); attemptErr != nil {
				return "", attemptErr
			}
			return "", ErrMFAInvalidCode
		}
		if err := s.store.Consume(ctx, c.ID, now); err != nil {
			return "", err
		}
	case "email_otp":
		ok, err := s.store.ConsumeOTP(ctx, c.ID, code, now)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", ErrMFAInvalidCode
		}
	default:
		return "", ErrChallengeInvalid
	}
	return c.UserID, nil
}

// Resend rotates the OTP on an existing challenge and restarts the cooldown.
func (s *AuthChallengeService) Resend(ctx context.Context, foundationID, token, niy, email string) error {
	c, err := s.store.Find(ctx, foundationID, hashChallenge(token))
	if err != nil {
		return ErrChallengeInvalid
	}
	now := s.now()
	if c.ConsumedAt != nil {
		return ErrChallengeConsumed
	}
	if !now.Before(c.ExpiresAt) {
		return ErrChallengeExpired
	}
	if c.Method != "email_otp" || c.ResendAt.After(now) {
		return ErrChallengeCooldown
	}
	code := randomCode()
	if err := s.store.SetOTP(ctx, c.ID, code, now.Add(otpTTL), now.Add(otpResendCooldown)); err != nil {
		return err
	}
	return s.notifier.SendOTP(ctx, niy, email, code)
}
