package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"postren/packages/domain"
)

// FoundationRepository is tenant-aware: institution queries must derive the
// foundation from ctx, never from a request body.
type FoundationRepository interface {
	CreateFoundation(ctx context.Context, foundation *domain.Foundation) error
	FindFoundationBySubdomain(ctx context.Context, subdomain string) (*domain.Foundation, error)
	CreateInstitution(ctx context.Context, institution *domain.Institution) error
	ListInstitutions(ctx context.Context) ([]domain.Institution, error)
	CreatePosition(ctx context.Context, position *domain.Position) error
}

// PositionLister is the read capability used by the /staff and /institutions
// pages. It is separate from FoundationRepository so existing repository
// doubles that do not list positions keep satisfying the write port.
type PositionLister interface {
	ListPositions(ctx context.Context) ([]domain.Position, error)
}

// FoundationIDReader is optional so existing repository doubles that only
// resolve by subdomain keep satisfying FoundationRepository.
type FoundationIDReader interface {
	FindFoundationByID(ctx context.Context, id string) (*domain.Foundation, error)
}

// OrganizationService manages the pilot foundation and its institutions.
type OrganizationService struct {
	repo  FoundationRepository
	audit *AuditService
}

func NewOrganizationService(repo FoundationRepository) *OrganizationService {
	return &OrganizationService{repo: repo}
}

// WithAudit attaches an AuditService so structural mutations are recorded in
// the append-only audit log.
func (s *OrganizationService) WithAudit(audit *AuditService) *OrganizationService {
	s.audit = audit
	return s
}

func (s *OrganizationService) recordAudit(ctx context.Context, foundationID, action, entity, entityID, reason string, before, after any) error {
	if s.audit == nil {
		return nil
	}
	if actor := domain.ActorFromContext(ctx); actor != "" {
		return s.audit.Record(ctx, foundationID, actor, action, entity, entityID, reason, before, after)
	}
	return s.audit.RecordAnonymous(ctx, foundationID, action, entity, entityID, reason, before, after)
}

func (s *OrganizationService) CreateFoundation(ctx context.Context, name, subdomain string) (*domain.Foundation, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("foundation id: %w", err)
	}
	foundation := &domain.Foundation{ID: id.String(), Name: name, Subdomain: subdomain}
	if err := foundation.Validate(); err != nil {
		return nil, err
	}
	if err := s.repo.CreateFoundation(ctx, foundation); err != nil {
		return nil, err
	}
	return foundation, nil
}

func (s *OrganizationService) CreateInstitution(ctx context.Context, foundationID, name, typ, level string) (*domain.Institution, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("institution id: %w", err)
	}
	institution := &domain.Institution{
		ID: id.String(), FoundationID: foundationID,
		Name: name, Type: typ, EducationLevel: level,
	}
	if err := institution.Validate(); err != nil {
		return nil, err
	}
	if err := s.repo.CreateInstitution(ctx, institution); err != nil {
		return nil, err
	}
	if err := s.recordAudit(ctx, foundationID, "institution.create", "institution", institution.ID, "institution created", nil, map[string]any{
		"name":            institution.Name,
		"type":            institution.Type,
		"education_level": institution.EducationLevel,
	}); err != nil {
		return nil, err
	}
	return institution, nil
}

func (s *OrganizationService) CreateFoundationPosition(ctx context.Context, foundationID, name string) (*domain.Position, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("position id: %w", err)
	}
	position := &domain.Position{ID: id.String(), FoundationID: foundationID, Name: name}
	if foundationID == "" || name == "" {
		return nil, errors.New("position foundation and name are required")
	}
	if err := s.repo.CreatePosition(ctx, position); err != nil {
		return nil, err
	}
	if err := s.recordAudit(ctx, foundationID, "position.create", "position", position.ID, "position created", nil, map[string]any{
		"name": position.Name,
	}); err != nil {
		return nil, err
	}
	return position, nil
}

func (s *OrganizationService) ListInstitutions(ctx context.Context) ([]domain.Institution, error) {
	return s.repo.ListInstitutions(ctx)
}

func (s *OrganizationService) ListPositions(ctx context.Context) ([]domain.Position, error) {
	lister, ok := s.repo.(PositionLister)
	if !ok {
		return nil, errors.New("position listing is not supported by this repository")
	}
	return lister.ListPositions(ctx)
}

func (s *OrganizationService) ResolveFoundation(ctx context.Context, subdomain string) (*domain.Foundation, error) {
	foundation, err := s.repo.FindFoundationBySubdomain(ctx, subdomain)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	return foundation, err
}

func (s *OrganizationService) ResolveFoundationByID(ctx context.Context, id string) (*domain.Foundation, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("organization repository is not configured")
	}
	if id == "" {
		return nil, domain.ErrNotFound
	}
	reader, ok := s.repo.(FoundationIDReader)
	if !ok {
		return nil, errors.New("foundation lookup by id is not supported by this repository")
	}
	foundation, err := reader.FindFoundationByID(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	return foundation, err
}
