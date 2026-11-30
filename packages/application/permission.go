package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"postren/packages/domain"
)

// PositionPermissionRepository persists position_permission rules inside the
// tenant RLS boundary.
type PositionPermissionRepository interface {
	ListByPosition(ctx context.Context, foundationID, positionID string) ([]domain.PositionPermission, error)
	ListByFoundation(ctx context.Context, foundationID string) ([]domain.PositionPermission, error)
	ReplaceForPosition(ctx context.Context, foundationID, positionID string, perms []domain.PositionPermission) error
}

// AssignmentReader lists all active jabatan assignments for a user inside the
// current tenant context.
type AssignmentReader interface {
	ListActiveAssignments(ctx context.Context, userID string) ([]domain.Assignment, error)
}

// PermissionService manages position_permission rules and evaluates effective
// multi-position RBAC access for users.
type PermissionService struct {
	repo        PositionPermissionRepository
	positions   PositionLister
	assignments AssignmentReader
	audit       *AuditService
	now         Clock
}

func NewPermissionService(
	repo PositionPermissionRepository,
	positions PositionLister,
	assignments AssignmentReader,
	now Clock,
) *PermissionService {
	if now == nil {
		now = time.Now
	}
	return &PermissionService{
		repo:        repo,
		positions:   positions,
		assignments: assignments,
		now:         now,
	}
}

// WithAudit attaches an AuditService so permission mutations are recorded in
// the append-only audit log.
func (s *PermissionService) WithAudit(audit *AuditService) *PermissionService {
	s.audit = audit
	return s
}

func (s *PermissionService) recordAudit(ctx context.Context, foundationID, action, entity, entityID, reason string, before, after any) error {
	if s.audit == nil {
		return nil
	}
	if actor := domain.ActorFromContext(ctx); actor != "" {
		return s.audit.Record(ctx, foundationID, actor, action, entity, entityID, reason, before, after)
	}
	return s.audit.RecordAnonymous(ctx, foundationID, action, entity, entityID, reason, before, after)
}

func validateTenantMatches(ctx context.Context, foundationID string) error {
	if strings.TrimSpace(foundationID) == "" {
		return errors.New("foundation id is required")
	}
	tenantID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return err
	}
	if tenantID != foundationID {
		return domain.ErrTenantMissing
	}
	return nil
}

func (s *PermissionService) ListByPosition(ctx context.Context, foundationID, positionID string) ([]domain.PositionPermission, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("permission repository is not configured")
	}
	if err := validateTenantMatches(ctx, foundationID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(positionID) == "" {
		return nil, errors.New("position id is required")
	}
	return s.repo.ListByPosition(ctx, foundationID, positionID)
}

func (s *PermissionService) ListByFoundation(ctx context.Context, foundationID string) ([]domain.PositionPermission, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("permission repository is not configured")
	}
	if err := validateTenantMatches(ctx, foundationID); err != nil {
		return nil, err
	}
	return s.repo.ListByFoundation(ctx, foundationID)
}

type permissionAuditSummary struct {
	Action string `json:"action"`
	Scope  string `json:"scope"`
	Effect string `json:"effect"`
}

func summarizePermissions(perms []domain.PositionPermission) []permissionAuditSummary {
	out := make([]permissionAuditSummary, 0, len(perms))
	for _, p := range perms {
		out = append(out, permissionAuditSummary{
			Action: p.Action,
			Scope:  p.Scope,
			Effect: p.Effect,
		})
	}
	return out
}

// UpsertPermissions validates and replaces the active permission rules for one
// position, recording before/after summaries to the audit log.
func (s *PermissionService) UpsertPermissions(ctx context.Context, foundationID, positionID string, perms []domain.PositionPermission) error {
	if s == nil || s.repo == nil {
		return errors.New("permission repository is not configured")
	}
	if err := validateTenantMatches(ctx, foundationID); err != nil {
		return err
	}
	if strings.TrimSpace(positionID) == "" {
		return errors.New("position id is required")
	}

	normalized := make([]domain.PositionPermission, 0, len(perms))
	seen := make(map[string]bool, len(perms))
	for _, p := range perms {
		p.FoundationID = foundationID
		p.PositionID = positionID
		p.Action = strings.TrimSpace(p.Action)
		p.Scope = strings.ToLower(strings.TrimSpace(p.Scope))
		p.Effect = strings.ToLower(strings.TrimSpace(p.Effect))
		if err := p.Validate(); err != nil {
			return err
		}
		key := p.Action + "|" + p.Scope
		if seen[key] {
			return domain.ErrConflict
		}
		seen[key] = true
		if p.ID == "" {
			id, err := uuid.NewV7()
			if err != nil {
				return fmt.Errorf("permission id: %w", err)
			}
			p.ID = id.String()
		}
		normalized = append(normalized, p)
	}

	before, err := s.repo.ListByPosition(ctx, foundationID, positionID)
	if err != nil {
		return err
	}
	if err := s.repo.ReplaceForPosition(ctx, foundationID, positionID, normalized); err != nil {
		return err
	}
	return s.recordAudit(ctx, foundationID, "position_permission.upsert", "position_permission", positionID,
		"position permissions updated", summarizePermissions(before), summarizePermissions(normalized))
}

// EvaluateUserPermission resolves effective access for userID inside
// foundationID against targetScope and targetScopeID.
func (s *PermissionService) EvaluateUserPermission(
	ctx context.Context,
	foundationID, userID, action string,
	scope domain.Scope,
	targetScopeID string,
) (bool, error) {
	if s == nil || s.repo == nil || s.positions == nil || s.assignments == nil {
		return false, errors.New("permission service is not configured")
	}
	if err := validateTenantMatches(ctx, foundationID); err != nil {
		return false, err
	}
	action = strings.TrimSpace(action)
	if action == "" {
		return false, errors.New("permission action is required")
	}
	if strings.TrimSpace(userID) == "" {
		return false, nil
	}

	assignments, err := s.assignments.ListActiveAssignments(ctx, userID)
	if err != nil {
		return false, err
	}
	if len(assignments) == 0 {
		return false, nil
	}
	positions, err := s.positions.ListPositions(ctx)
	if err != nil {
		return false, err
	}
	perms, err := s.repo.ListByFoundation(ctx, foundationID)
	if err != nil {
		return false, err
	}

	roleAssignments := make([]domain.RoleAssignment, 0, len(assignments))
	for _, a := range assignments {
		if a.DeletedAt != nil {
			continue
		}
		ra := domain.RoleAssignment{
			Role:      a.PositionID,
			ScopeID:   a.InstitutionID,
			ValidFrom: a.ValidFrom,
		}
		if a.ValidUntil != nil {
			until := *a.ValidUntil
			// SQL DATE columns scan at 00:00:00 UTC; keep valid_until inclusive through end of day.
			if until.Hour() == 0 && until.Minute() == 0 && until.Second() == 0 && until.Nanosecond() == 0 {
				until = until.Add(24*time.Hour - time.Nanosecond)
			}
			ra.ValidUntil = until
		}
		roleAssignments = append(roleAssignments, ra)
	}

	roles := domain.BuildRolesFromPositions(positions, perms)
	allowed, _ := domain.NewPermissionEvaluator(roles...).EvaluateForTarget(
		roleAssignments, domain.Permission(action), scope, targetScopeID, s.now(),
	)
	return allowed, nil
}
