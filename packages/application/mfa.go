package application

import (
	"context"
	"errors"
	"time"
)

var (
	ErrMFAInvalidCode = errors.New("mfa: invalid or expired code")
	ErrMFANotEnrolled = errors.New("mfa: account has no enrolled secret")
)

// MFASecretStore persists the encrypted TOTP secret and the enabled flag.
// Implementations must scope writes to the tenant in ctx.
type MFASecretStore interface {
	Save(ctx context.Context, foundationID, accountID, encryptedSecret string) error
	Load(ctx context.Context, foundationID, accountID string) (string, error)
}

// TOTPVerifier generates and validates RFC 6238 codes. The infrastructure
// adapter owns the algorithm and its clock tolerance.
type TOTPVerifier interface {
	Generate(issuer, accountName string) (secret, uri string, err error)
	Validate(secret, code string, now time.Time) bool
}

// MFAService enrolls and verifies second factors for privileged accounts.
// It never sees a plaintext secret after enrollment: the store encrypts it.
type MFAService struct {
	store    MFASecretStore
	verifier TOTPVerifier
	now      func() time.Time
}

func NewMFAService(store MFASecretStore, verifier TOTPVerifier, now func() time.Time) *MFAService {
	if now == nil {
		now = time.Now
	}
	return &MFAService{store: store, verifier: verifier, now: now}
}

// Enroll returns a one-time secret and otpauth URI for the authenticator app.
func (s *MFAService) Enroll(ctx context.Context, foundationID, accountID, issuer, accountName string) (string, string, error) {
	if foundationID == "" || accountID == "" {
		return "", "", errors.New("mfa: foundation and account are required")
	}
	secret, uri, err := s.verifier.Generate(issuer, accountName)
	if err != nil {
		return "", "", err
	}
	if err := s.store.Save(ctx, foundationID, accountID, secret); err != nil {
		return "", "", err
	}
	return secret, uri, nil
}

// Verify accepts a current TOTP code. Skew is owned by the verifier.
func (s *MFAService) Verify(ctx context.Context, foundationID, accountID, code string) error {
	secret, err := s.store.Load(ctx, foundationID, accountID)
	if err != nil {
		return err
	}
	if secret == "" {
		return ErrMFANotEnrolled
	}
	if !s.verifier.Validate(secret, code, s.now()) {
		return ErrMFAInvalidCode
	}
	return nil
}
