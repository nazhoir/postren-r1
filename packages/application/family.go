package application

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"postren/packages/domain"
)

var (
	ErrFamilyInvalid       = errors.New("invalid family relation")
	ErrSelfLink            = errors.New("guardian and student must differ")
	ErrInvalidRelationship = errors.New("invalid relationship")
)

// FamilyStore holds tenant-scoped guardian links and append-only enrollment
// history. Implementations never update an existing enrollment row.
type FamilyStore interface {
	Link(ctx context.Context, link *domain.GuardianLink) error
	ListByGuardian(ctx context.Context, guardianUserID string) ([]domain.GuardianLink, error)
	ListEnrollmentHistory(ctx context.Context, studentUserID string) ([]domain.EnrollmentRecord, error)
}

// FamilyService manages many-to-many guardian–student relations and exposes
// enrollment history without mutating it.
type FamilyService struct {
	repo  FamilyStore
	audit *AuditService
	now   Clock
}

func NewFamilyService(repo FamilyStore, audit *AuditService, now Clock) *FamilyService {
	if now == nil {
		now = time.Now
	}
	return &FamilyService{repo: repo, audit: audit, now: now}
}

// LinkGuardian validates the relationship and rejects self-links and duplicate
// links. The store maps the partial unique index violation to ErrConflict.
func (s *FamilyService) LinkGuardian(ctx context.Context, guardianUserID, studentUserID, relationship string, primary, emergencyContact, costBearer bool) error {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return err
	}
	if guardianUserID == "" || studentUserID == "" {
		return ErrFamilyInvalid
	}
	if guardianUserID == studentUserID {
		return ErrSelfLink
	}
	switch relationship {
	case "father", "mother", "guardian", "other":
	default:
		return ErrInvalidRelationship
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	link := &domain.GuardianLink{
		ID: id.String(), FoundationID: foundationID,
		GuardianUserID: guardianUserID, StudentUserID: studentUserID,
		Relationship: relationship, Primary: primary,
		EmergencyContact: emergencyContact, CostBearer: costBearer,
		CreatedAt: s.now(), UpdatedAt: s.now(),
	}
	if err := s.repo.Link(ctx, link); err != nil {
		return err
	}
	if s.audit != nil {
		return s.audit.Record(ctx, foundationID, guardianUserID, "family.link", "guardian_student", link.ID,
			relationship, nil, link)
	}
	return nil
}

func (s *FamilyService) ListChildren(ctx context.Context, guardianUserID string) ([]domain.GuardianLink, error) {
	if guardianUserID == "" {
		return nil, ErrFamilyInvalid
	}
	return s.repo.ListByGuardian(ctx, guardianUserID)
}

// ListEnrollmentHistory returns every historical classroom placement; each
// row is immutable once written.
func (s *FamilyService) ListEnrollmentHistory(ctx context.Context, studentUserID string) ([]domain.EnrollmentRecord, error) {
	if studentUserID == "" {
		return nil, ErrFamilyInvalid
	}
	return s.repo.ListEnrollmentHistory(ctx, studentUserID)
}
