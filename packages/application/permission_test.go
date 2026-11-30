package application

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"postren/packages/domain"
)

type stubPermRepo struct {
	byPosition   map[string][]domain.PositionPermission
	listErr      error
	replaceErr   error
	replaceCalls int
	lastReplaced []domain.PositionPermission
}

func newStubPermRepo() *stubPermRepo {
	return &stubPermRepo{byPosition: map[string][]domain.PositionPermission{}}
}

func (s *stubPermRepo) ListByPosition(_ context.Context, foundationID, positionID string) ([]domain.PositionPermission, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	var out []domain.PositionPermission
	for _, p := range s.byPosition[positionID] {
		if p.FoundationID == foundationID && p.DeletedAt == nil {
			out = append(out, p)
		}
	}
	return out, nil
}

func (s *stubPermRepo) ListByFoundation(_ context.Context, foundationID string) ([]domain.PositionPermission, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	var out []domain.PositionPermission
	for _, perms := range s.byPosition {
		for _, p := range perms {
			if p.FoundationID == foundationID && p.DeletedAt == nil {
				out = append(out, p)
			}
		}
	}
	return out, nil
}

func (s *stubPermRepo) ReplaceForPosition(_ context.Context, foundationID, positionID string, perms []domain.PositionPermission) error {
	s.replaceCalls++
	if s.replaceErr != nil {
		return s.replaceErr
	}
	copied := make([]domain.PositionPermission, len(perms))
	copy(copied, perms)
	s.lastReplaced = copied
	s.byPosition[positionID] = copied
	return nil
}

type stubPositionLister struct {
	positions []domain.Position
	err       error
}

func (s *stubPositionLister) ListPositions(context.Context) ([]domain.Position, error) {
	return s.positions, s.err
}

type stubAssignmentReader struct {
	assignments []domain.Assignment
	err         error
}

func (s *stubAssignmentReader) ListActiveAssignments(context.Context, string) ([]domain.Assignment, error) {
	return s.assignments, s.err
}

type permissionAuditStore struct {
	entries []*domain.AuditEntry
	err     error
}

func (s *permissionAuditStore) Append(_ context.Context, entry *domain.AuditEntry) error {
	if s.err != nil {
		return s.err
	}
	s.entries = append(s.entries, entry)
	return nil
}

func TestPermissionService_ListValidationAndPropagation(t *testing.T) {
	t.Parallel()
	ctx := domain.WithTenant(context.Background(), "f1")
	repo := newStubPermRepo()
	repo.byPosition["pos-1"] = []domain.PositionPermission{
		{ID: "pp1", FoundationID: "f1", PositionID: "pos-1", Action: "student:read", Scope: "institution", Effect: domain.EffectAllow},
	}
	svc := NewPermissionService(repo, &stubPositionLister{}, &stubAssignmentReader{}, nil)

	var nilSvc *PermissionService
	if _, err := nilSvc.ListByPosition(ctx, "f1", "pos-1"); err == nil {
		t.Fatal("expected error on nil service ListByPosition")
	}
	if _, err := nilSvc.ListByFoundation(ctx, "f1"); err == nil {
		t.Fatal("expected error on nil service ListByFoundation")
	}
	if _, err := svc.ListByPosition(context.Background(), "f1", "pos-1"); !errors.Is(err, domain.ErrTenantMissing) {
		t.Fatalf("missing tenant err = %v, want ErrTenantMissing", err)
	}
	if _, err := svc.ListByPosition(domain.WithTenant(context.Background(), "f2"), "f1", "pos-1"); !errors.Is(err, domain.ErrTenantMissing) {
		t.Fatalf("mismatched tenant err = %v, want ErrTenantMissing", err)
	}
	if _, err := svc.ListByPosition(ctx, "", "pos-1"); err == nil {
		t.Fatal("expected error for empty foundation")
	}
	if _, err := svc.ListByPosition(ctx, "f1", ""); err == nil {
		t.Fatal("expected error for empty position")
	}

	gotPos, err := svc.ListByPosition(ctx, "f1", "pos-1")
	if err != nil || len(gotPos) != 1 || gotPos[0].Action != "student:read" {
		t.Fatalf("ListByPosition = %+v err = %v", gotPos, err)
	}
	gotFound, err := svc.ListByFoundation(ctx, "f1")
	if err != nil || len(gotFound) != 1 {
		t.Fatalf("ListByFoundation = %+v err = %v", gotFound, err)
	}
	if _, err := svc.ListByFoundation(domain.WithTenant(context.Background(), "f2"), "f1"); !errors.Is(err, domain.ErrTenantMissing) {
		t.Fatalf("ListByFoundation mismatched tenant err = %v", err)
	}
}

func TestPermissionService_UpsertPermissionsAndAudit(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	fixedNow := func() time.Time { return now }

	t.Run("normalizes assigns IDs and records actor audit", func(t *testing.T) {
		t.Parallel()
		repo := newStubPermRepo()
		repo.byPosition["pos-1"] = []domain.PositionPermission{
			{ID: "old-1", FoundationID: "f1", PositionID: "pos-1", Action: "student:read", Scope: "self", Effect: "allow"},
		}
		auditStore := &permissionAuditStore{}
		svc := NewPermissionService(repo, &stubPositionLister{}, &stubAssignmentReader{}, fixedNow).
			WithAudit(NewAuditService(auditStore, fixedNow))

		ctx := domain.WithActor(domain.WithTenant(context.Background(), "f1"), "actor-1")
		err := svc.UpsertPermissions(ctx, "f1", "pos-1", []domain.PositionPermission{
			{Action: " attendance:record ", Scope: "Classroom", Effect: "ALLOW"},
		})
		if err != nil {
			t.Fatalf("UpsertPermissions err = %v", err)
		}
		if repo.replaceCalls != 1 || len(repo.lastReplaced) != 1 {
			t.Fatalf("replaceCalls=%d replaced=%+v", repo.replaceCalls, repo.lastReplaced)
		}
		if repo.lastReplaced[0].ID == "" || repo.lastReplaced[0].Scope != "classroom" || repo.lastReplaced[0].Effect != "allow" {
			t.Fatalf("normalized rule unexpected: %+v", repo.lastReplaced[0])
		}
		if len(auditStore.entries) != 1 {
			t.Fatalf("audit entries = %d, want 1", len(auditStore.entries))
		}
		entry := auditStore.entries[0]
		if entry.ActorID != "actor-1" || entry.Action != "position_permission.upsert" || entry.EntityID != "pos-1" {
			t.Fatalf("unexpected audit entry: %+v", entry)
		}
		var before, after []permissionAuditSummary
		if err := json.Unmarshal(entry.Before, &before); err != nil || len(before) != 1 || before[0].Action != "student:read" {
			t.Fatalf("unexpected audit before: %s err=%v", string(entry.Before), err)
		}
		if err := json.Unmarshal(entry.After, &after); err != nil || len(after) != 1 || after[0].Action != "attendance:record" {
			t.Fatalf("unexpected audit after: %s err=%v", string(entry.After), err)
		}
	})

	t.Run("anonymous fallback when actor absent", func(t *testing.T) {
		t.Parallel()
		repo := newStubPermRepo()
		auditStore := &permissionAuditStore{}
		svc := NewPermissionService(repo, &stubPositionLister{}, &stubAssignmentReader{}, fixedNow).
			WithAudit(NewAuditService(auditStore, fixedNow))

		ctx := domain.WithTenant(context.Background(), "f1")
		if err := svc.UpsertPermissions(ctx, "f1", "pos-1", nil); err != nil {
			t.Fatalf("UpsertPermissions empty set err = %v", err)
		}
		if len(auditStore.entries) != 1 || auditStore.entries[0].ActorID != "" {
			t.Fatalf("expected anonymous audit entry, got %+v", auditStore.entries)
		}
	})

	t.Run("validation and error propagation", func(t *testing.T) {
		t.Parallel()
		ctx := domain.WithTenant(context.Background(), "f1")
		repo := newStubPermRepo()
		svc := NewPermissionService(repo, &stubPositionLister{}, &stubAssignmentReader{}, fixedNow)

		var nilSvc *PermissionService
		if err := nilSvc.UpsertPermissions(ctx, "f1", "pos-1", nil); err == nil {
			t.Fatal("expected nil service error")
		}
		if err := svc.UpsertPermissions(ctx, "f1", "", nil); err == nil {
			t.Fatal("expected empty position error")
		}
		if err := svc.UpsertPermissions(context.Background(), "f1", "pos-1", nil); !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("missing tenant err = %v", err)
		}
		if err := svc.UpsertPermissions(ctx, "f1", "pos-1", []domain.PositionPermission{
			{Action: "x", Scope: "bad-scope", Effect: "allow"},
		}); err == nil {
			t.Fatal("expected invalid scope error")
		}
		if err := svc.UpsertPermissions(ctx, "f1", "pos-1", []domain.PositionPermission{
			{Action: "x", Scope: "self", Effect: "allow"},
			{Action: "x", Scope: "self", Effect: "deny"},
		}); !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("duplicate rule err = %v, want ErrConflict", err)
		}

		repoErr := errors.New("db write failed")
		repo.replaceErr = repoErr
		if err := svc.UpsertPermissions(ctx, "f1", "pos-1", []domain.PositionPermission{
			{Action: "x", Scope: "self", Effect: "allow"},
		}); !errors.Is(err, repoErr) {
			t.Fatalf("replaceErr propagation = %v", err)
		}
		repo.replaceErr = nil
		repo.listErr = errors.New("list failed")
		if err := svc.UpsertPermissions(ctx, "f1", "pos-1", nil); err == nil {
			t.Fatal("expected listErr propagation")
		}

		repo.listErr = nil
		auditErr := errors.New("audit down")
		svc.WithAudit(NewAuditService(&permissionAuditStore{err: auditErr}, fixedNow))
		if err := svc.UpsertPermissions(ctx, "f1", "pos-1", nil); !errors.Is(err, auditErr) {
			t.Fatalf("auditErr propagation = %v", err)
		}
	})
}

func TestPermissionService_EvaluateUserPermission(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 29, 14, 0, 0, 0, time.UTC)
	fixedNow := func() time.Time { return now }
	ctx := domain.WithTenant(context.Background(), "f1")

	positions := []domain.Position{
		{ID: "pos-admin", FoundationID: "f1", Name: "Foundation Admin"},
		{ID: "pos-teacher", FoundationID: "f1", Name: "Teacher"},
		{ID: "pos-head", FoundationID: "f1", Name: "Institution Head", ParentID: "pos-teacher"},
		{ID: "pos-guardian", FoundationID: "f1", Name: "Guardian"},
	}
	repo := newStubPermRepo()
	repo.byPosition["pos-admin"] = []domain.PositionPermission{
		{ID: "1", FoundationID: "f1", PositionID: "pos-admin", Action: "*", Scope: "foundation", Effect: domain.EffectAllow},
	}
	repo.byPosition["pos-teacher"] = []domain.PositionPermission{
		{ID: "2", FoundationID: "f1", PositionID: "pos-teacher", Action: "attendance:record", Scope: "classroom", Effect: domain.EffectAllow},
	}
	repo.byPosition["pos-head"] = []domain.PositionPermission{
		{ID: "3", FoundationID: "f1", PositionID: "pos-head", Action: "academic:manage", Scope: "institution", Effect: domain.EffectAllow},
	}
	repo.byPosition["pos-guardian"] = []domain.PositionPermission{
		{ID: "4", FoundationID: "f1", PositionID: "pos-guardian", Action: "attendance:record", Scope: "classroom", Effect: domain.EffectDeny},
	}

	todayMidnight := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	yesterdayMidnight := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)

	cases := []struct {
		name        string
		userID      string
		assignments []domain.Assignment
		action      string
		scope       domain.Scope
		targetID    string
		want        bool
		wantErr     bool
	}{
		{
			name:   "empty user denied",
			userID: "",
			action: "attendance:record",
			scope:  domain.ScopeClassroom,
			want:   false,
		},
		{
			name:        "no active assignments denied",
			userID:      "u1",
			assignments: nil,
			action:      "attendance:record",
			scope:       domain.ScopeClassroom,
			want:        false,
		},
		{
			name:   "wildcard foundation admin allowed across institutions",
			userID: "u-admin",
			assignments: []domain.Assignment{
				{ID: "a1", FoundationID: "f1", UserID: "u-admin", InstitutionID: "inst-1", PositionID: "pos-admin"},
			},
			action:   "payment:record",
			scope:    domain.ScopeInstitution,
			targetID: "inst-2",
			want:     true,
		},
		{
			name:   "inherited teacher permission allowed for institution head",
			userID: "u-head",
			assignments: []domain.Assignment{
				{ID: "a2", FoundationID: "f1", UserID: "u-head", InstitutionID: "inst-1", PositionID: "pos-head"},
			},
			action:   "attendance:record",
			scope:    domain.ScopeClassroom,
			targetID: "inst-1",
			want:     true,
		},
		{
			name:   "deny overrides allow on same target",
			userID: "u-dual",
			assignments: []domain.Assignment{
				{ID: "a3", FoundationID: "f1", UserID: "u-dual", InstitutionID: "inst-1", PositionID: "pos-teacher"},
				{ID: "a4", FoundationID: "f1", UserID: "u-dual", InstitutionID: "inst-1", PositionID: "pos-guardian"},
			},
			action:   "attendance:record",
			scope:    domain.ScopeClassroom,
			targetID: "inst-1",
			want:     false,
		},
		{
			name:   "distinct target scope isolation allows inst-1 while guardian denies inst-2",
			userID: "u-split",
			assignments: []domain.Assignment{
				{ID: "a5", FoundationID: "f1", UserID: "u-split", InstitutionID: "inst-1", PositionID: "pos-teacher"},
				{ID: "a6", FoundationID: "f1", UserID: "u-split", InstitutionID: "inst-2", PositionID: "pos-guardian"},
			},
			action:   "attendance:record",
			scope:    domain.ScopeClassroom,
			targetID: "inst-1",
			want:     true,
		},
		{
			name:   "valid_until today remains active through end of day",
			userID: "u-today",
			assignments: []domain.Assignment{
				{ID: "a7", FoundationID: "f1", UserID: "u-today", InstitutionID: "inst-1", PositionID: "pos-teacher", ValidUntil: &todayMidnight},
			},
			action: "attendance:record",
			scope:  domain.ScopeClassroom,
			want:   true,
		},
		{
			name:   "valid_until yesterday is expired",
			userID: "u-expired",
			assignments: []domain.Assignment{
				{ID: "a8", FoundationID: "f1", UserID: "u-expired", InstitutionID: "inst-1", PositionID: "pos-teacher", ValidUntil: &yesterdayMidnight},
			},
			action: "attendance:record",
			scope:  domain.ScopeClassroom,
			want:   false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc := NewPermissionService(
				repo,
				&stubPositionLister{positions: positions},
				&stubAssignmentReader{assignments: tc.assignments},
				fixedNow,
			)
			got, err := svc.EvaluateUserPermission(ctx, "f1", tc.userID, tc.action, tc.scope, tc.targetID)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("EvaluateUserPermission = %v, want %v", got, tc.want)
			}
		})
	}

	// Dependency failure & nil service checks
	var nilSvc *PermissionService
	if _, err := nilSvc.EvaluateUserPermission(ctx, "f1", "u1", "a", domain.ScopeSelf, ""); err == nil {
		t.Fatal("expected error on nil service")
	}
	svc := NewPermissionService(repo, &stubPositionLister{positions: positions}, &stubAssignmentReader{assignments: []domain.Assignment{{PositionID: "pos-teacher"}}}, fixedNow)
	if _, err := svc.EvaluateUserPermission(context.Background(), "f1", "u1", "a", domain.ScopeSelf, ""); !errors.Is(err, domain.ErrTenantMissing) {
		t.Fatalf("missing tenant err = %v", err)
	}
	if _, err := svc.EvaluateUserPermission(ctx, "f1", "u1", "", domain.ScopeSelf, ""); err == nil {
		t.Fatal("expected empty action error")
	}
	failAssign := NewPermissionService(repo, &stubPositionLister{positions: positions}, &stubAssignmentReader{err: errors.New("assign fail")}, fixedNow)
	if _, err := failAssign.EvaluateUserPermission(ctx, "f1", "u1", "a", domain.ScopeSelf, ""); err == nil {
		t.Fatal("expected assignment error propagation")
	}
	failPos := NewPermissionService(repo, &stubPositionLister{err: errors.New("pos fail")}, &stubAssignmentReader{assignments: []domain.Assignment{{PositionID: "pos-teacher"}}}, fixedNow)
	if _, err := failPos.EvaluateUserPermission(ctx, "f1", "u1", "a", domain.ScopeSelf, ""); err == nil {
		t.Fatal("expected positions error propagation")
	}
}
