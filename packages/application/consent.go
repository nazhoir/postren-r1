package application

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"postren/packages/domain"
)

var (
	ErrConsentMissing  = errors.New("consent not recorded")
	ErrConsentDeclined = errors.New("consent declined")
)

// ConsentRepository stores append-only consent decisions and subject data.
type ConsentRepository interface {
	Append(ctx context.Context, consent *domain.Consent) error
	Latest(ctx context.Context, userID, purpose string) (*domain.Consent, error)
	ListByUser(ctx context.Context, userID string) ([]domain.Consent, error)
	UserView(ctx context.Context, userID string) (*domain.UserView, error)
	Anonymize(ctx context.Context, userID string) error
}

// ConsentService gates processing of child data and implements subject rights.
type ConsentService struct {
	repo  ConsentRepository
	audit *AuditService
	now   Clock
}

func NewConsentService(repo ConsentRepository, audit *AuditService, now Clock) *ConsentService {
	if now == nil {
		now = time.Now
	}
	return &ConsentService{repo: repo, audit: audit, now: now}
}

// Record writes a granted or declined decision with the R1 five-year expiry.
func (s *ConsentService) Record(ctx context.Context, actorID, userID, purpose string, granted bool, reason string) error {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return err
	}
	if actorID == "" {
		return errors.New("consent: acting user is required")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	status := domain.ConsentDeclined
	if granted {
		status = domain.ConsentGranted
	}
	consent := &domain.Consent{
		ID: id.String(), FoundationID: foundationID, UserID: userID,
		ActorID: actorID, Purpose: purpose, Status: status, Reason: reason,
		RecordedAt: s.now(), ExpiresAt: s.now().Add(5 * 365 * 24 * time.Hour),
	}
	if err := s.repo.Append(ctx, consent); err != nil {
		return err
	}
	return s.audit.Record(ctx, foundationID, actorID, "consent.record", "consent", consent.ID, reason, nil, status)
}

// ListForUser returns the append-only audit trail for one subject.
func (s *ConsentService) ListForUser(ctx context.Context, userID string) ([]domain.Consent, error) {
	if _, err := domain.TenantFromContext(ctx); err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, errors.New("consent: user is required")
	}
	return s.repo.ListByUser(ctx, userID)
}

// Require refuses to process data when consent is absent or was declined.
func (s *ConsentService) Require(ctx context.Context, userID, purpose string) error {
	consent, err := s.repo.Latest(ctx, userID, purpose)
	if errors.Is(err, domain.ErrNotFound) {
		return ErrConsentMissing
	}
	if err != nil {
		return err
	}
	if consent.Status != domain.ConsentGranted || !consent.RevokedAt.IsZero() {
		return ErrConsentDeclined
	}
	if !consent.ExpiresAt.IsZero() && s.now().After(consent.ExpiresAt) {
		return ErrConsentDeclined
	}
	return nil
}

// Withdraw appends a declined decision, so processing stops immediately.
func (s *ConsentService) Withdraw(ctx context.Context, actorID, userID, purpose, reason string) error {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return err
	}
	if actorID == "" {
		return errors.New("consent: acting user is required")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	now := s.now()
	consent := &domain.Consent{
		ID: id.String(), FoundationID: foundationID, UserID: userID,
		ActorID: actorID, Purpose: purpose, Status: domain.ConsentDeclined, Reason: reason,
		RecordedAt: now, RevokedAt: now, ExpiresAt: now.Add(5 * 365 * 24 * time.Hour),
	}
	if err := s.repo.Append(ctx, consent); err != nil {
		return err
	}
	return s.audit.Record(ctx, foundationID, actorID, "consent.withdraw", "consent", consent.ID, reason, nil, domain.ConsentDeclined)
}

// Export implements data portability without exposing encrypted identifiers.
func (s *ConsentService) Export(ctx context.Context, userID string) (*domain.SubjectExport, error) {
	view, err := s.repo.UserView(ctx, userID)
	if err != nil {
		return nil, err
	}
	consents, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &domain.SubjectExport{UserID: userID, NIY: view.NIY, Name: view.Name, Consents: consents}, nil
}

// Anonymize removes PII and records the deletion in the audit log (Q4/Q3).
func (s *ConsentService) Anonymize(ctx context.Context, actorID, userID, reason string) error {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return err
	}
	if actorID == "" {
		return errors.New("consent: acting user is required")
	}
	if err := s.repo.Anonymize(ctx, userID); err != nil {
		return err
	}
	return s.audit.Record(ctx, foundationID, actorID, "subject.anonymize", "user", userID, reason, nil, "anonymized")
}
