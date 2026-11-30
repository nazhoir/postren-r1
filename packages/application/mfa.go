package application

import (
	"context"
	"errors"
	"time"

	"postren/packages/domain"
)

var (
	ErrMFAInvalidCode = errors.New("mfa: invalid or expired code")
	ErrMFANotEnrolled = errors.New("mfa: account has no enrolled secret")
)

// MFASecretStore persists the encrypted TOTP secret and the enabled flag,
// keyed by user so web routes can use the user ID from the session.
// Implementations must scope writes to the tenant in ctx.
type MFASecretStore interface {
	Save(ctx context.Context, foundationID, userID, encryptedSecret string) error
	Load(ctx context.Context, foundationID, userID string) (string, error)
	Enable(ctx context.Context, foundationID, userID string) error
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
	audit    *AuditService
}

func NewMFAService(store MFASecretStore, verifier TOTPVerifier, now func() time.Time) *MFAService {
	if now == nil {
		now = time.Now
	}
	return &MFAService{store: store, verifier: verifier, now: now}
}

// WithAudit attaches an AuditService so MFA enrollment and confirmation are
// recorded in the append-only audit log without exposing secrets or URIs.
func (s *MFAService) WithAudit(audit *AuditService) *MFAService {
	s.audit = audit
	return s
}

func (s *MFAService) recordAudit(ctx context.Context, foundationID, fallbackActor, action, entity, entityID, reason string, before, after any) error {
	if s.audit == nil {
		return nil
	}
	actor := domain.ActorFromContext(ctx)
	if actor == "" {
		actor = fallbackActor
	}
	if actor != "" {
		return s.audit.Record(ctx, foundationID, actor, action, entity, entityID, reason, before, after)
	}
	return s.audit.RecordAnonymous(ctx, foundationID, action, entity, entityID, reason, before, after)
}

// Enroll stores a secret without activating the gate. The gate only opens
// after Confirm verifies a real code from the authenticator app.
func (s *MFAService) Enroll(ctx context.Context, foundationID, userID, issuer, accountName string) (string, string, error) {
	if foundationID == "" || userID == "" {
		return "", "", errors.New("mfa: foundation and user are required")
	}
	secret, uri, err := s.verifier.Generate(issuer, accountName)
	if err != nil {
		return "", "", err
	}
	if err := s.store.Save(ctx, foundationID, userID, secret); err != nil {
		return "", "", err
	}
	if err := s.recordAudit(ctx, foundationID, userID, "mfa.enroll", "account", userID, "mfa enrolled", nil, "enrolled"); err != nil {
		return "", "", err
	}
	return secret, uri, nil
}

// Confirm activates MFA after a valid first code.
func (s *MFAService) Confirm(ctx context.Context, foundationID, userID, code string) error {
	if err := s.Verify(ctx, foundationID, userID, code); err != nil {
		return err
	}
	if err := s.store.Enable(ctx, foundationID, userID); err != nil {
		return err
	}
	return s.recordAudit(ctx, foundationID, userID, "mfa.confirm", "account", userID, "mfa confirmed", nil, "enabled")
}

// Verify accepts a current TOTP code. Skew is owned by the verifier.
func (s *MFAService) Verify(ctx context.Context, foundationID, userID, code string) error {
	secret, err := s.store.Load(ctx, foundationID, userID)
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
