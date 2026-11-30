package application

import (
	"context"
	"errors"
	"testing"
	"time"
)

type memoryChallenges struct {
	challenge *AuthChallenge
	otpHash   string
	otpExpiry time.Time
	resendAt  time.Time
	consumed  bool
	attempts  int
}

func (m *memoryChallenges) Create(_ context.Context, c *AuthChallenge) error {
	copy := *c
	m.challenge = &copy
	return nil
}

func (m *memoryChallenges) Find(_ context.Context, foundationID, hash string) (*AuthChallenge, error) {
	if m.challenge == nil || m.challenge.ChallengeHash != hash {
		return nil, ErrChallengeInvalid
	}
	copy := *m.challenge
	copy.Attempts = m.attempts
	copy.ResendAt = m.resendAt
	if m.consumed {
		now := time.Now()
		copy.ConsumedAt = &now
	}
	return &copy, nil
}

func (m *memoryChallenges) InvalidateUser(context.Context, string, string, time.Time) error {
	return nil
}

func (m *memoryChallenges) SetOTP(_ context.Context, _ string, code string, expiresAt, resendAt time.Time) error {
	m.otpHash = hashChallenge(code)
	m.otpExpiry = expiresAt
	m.resendAt = resendAt
	return nil
}

func (m *memoryChallenges) ConsumeOTP(_ context.Context, _ string, code string, now time.Time) (bool, error) {
	if m.consumed || !now.Before(m.otpExpiry) || m.attempts >= 5 {
		return false, nil
	}
	if hashChallenge(code) != m.otpHash {
		m.attempts++
		return false, nil
	}
	m.consumed = true
	return true, nil
}

func (m *memoryChallenges) Attempt(context.Context, string, time.Time) error {
	m.attempts++
	return nil
}

func (m *memoryChallenges) Consume(context.Context, string, time.Time) error {
	m.consumed = true
	return nil
}

type challengeNotifier struct {
	sent []string
}

func (n *challengeNotifier) SendOTP(_ context.Context, _, _, code string) error {
	n.sent = append(n.sent, code)
	return nil
}

func TestEmailOTPChallengeLifecycle(t *testing.T) {
	store := &memoryChallenges{}
	notifier := &challengeNotifier{}
	now := time.Now()
	svc := NewAuthChallengeService(store, nil, notifier, func() time.Time { return now })
	ctx := context.Background()

	token, err := svc.Issue(ctx, "foundation-1", "user-1", "123456", "admin@pilot.example", "email_otp")
	if err != nil || token == "" || len(notifier.sent) != 1 {
		t.Fatalf("issue: token=%q err=%v sent=%d", token, err, len(notifier.sent))
	}
	code := notifier.sent[0]

	if userID, err := svc.Verify(ctx, "foundation-1", token, "000000"); !errors.Is(err, ErrMFAInvalidCode) || userID != "" {
		t.Fatalf("wrong code: user=%q err=%v", userID, err)
	}
	if err := svc.Resend(ctx, "foundation-1", token, "123456", "admin@pilot.example"); !errors.Is(err, ErrChallengeCooldown) {
		t.Fatalf("resend without cooldown = %v", err)
	}

	later := now.Add(otpResendCooldown + time.Second)
	svc.now = func() time.Time { return later }
	newCode := "111111"
	if err := store.SetOTP(ctx, store.challenge.ID, newCode, later.Add(otpTTL), later.Add(otpResendCooldown)); err != nil {
		t.Fatal(err)
	}
	if userID, err := svc.Verify(ctx, "foundation-1", token, code); !errors.Is(err, ErrMFAInvalidCode) || userID != "" {
		t.Fatalf("old code after resend: user=%q err=%v", userID, err)
	}
	userID, err := svc.Verify(ctx, "foundation-1", token, newCode)
	if err != nil || userID != "user-1" {
		t.Fatalf("valid code: user=%q err=%v", userID, err)
	}
	if _, err := svc.Verify(ctx, "foundation-1", token, newCode); !errors.Is(err, ErrChallengeConsumed) {
		t.Fatalf("replayed code = %v, want ErrChallengeConsumed", err)
	}
}

func TestChallengeExpiryAndAttemptLimit(t *testing.T) {
	now := time.Now()
	store := &memoryChallenges{}
	store.challenge = &AuthChallenge{
		ID: "c1", FoundationID: "foundation-1", UserID: "user-1",
		ChallengeHash: hashChallenge("token"), Method: "email_otp", ExpiresAt: now.Add(-time.Minute),
	}
	svc := NewAuthChallengeService(store, nil, &challengeNotifier{}, func() time.Time { return now })
	if _, err := svc.Verify(context.Background(), "foundation-1", "token", "123456"); !errors.Is(err, ErrChallengeExpired) {
		t.Fatalf("expired challenge = %v", err)
	}

	store.challenge.ExpiresAt = now.Add(time.Minute)
	store.otpHash = hashChallenge("123456")
	store.otpExpiry = now.Add(time.Minute)
	store.attempts = 5
	if _, err := svc.Verify(context.Background(), "foundation-1", "token", "123456"); !errors.Is(err, ErrChallengeAttempts) {
		t.Fatalf("attempt limit = %v", err)
	}
	if got := svc.Method(context.Background(), "foundation-1", "token"); got != "email_otp" {
		t.Fatalf("Method(found) = %q, want email_otp", got)
	}
	if got := svc.Method(context.Background(), "foundation-1", "unknown"); got != "email_otp" {
		t.Fatalf("Method(missing) = %q, want email_otp fallback", got)
	}
	if HashChallenge("token") != hashChallenge("token") {
		t.Fatal("HashChallenge mismatch")
	}
}
