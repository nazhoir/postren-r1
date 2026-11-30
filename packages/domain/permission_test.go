package domain

import (
	"testing"
	"time"
)

var now = time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)

func defaultRoles() []Role {
	return []Role{
		{Name: "Foundation Admin", Allows: map[Permission]Scope{"student.read": ScopeFoundation, "student.write": ScopeFoundation}},
		{Name: "Institution Head", Allows: map[Permission]Scope{"student.read": ScopeInstitution}, Inherits: []string{"Teacher"}},
		{Name: "Treasurer", Allows: map[Permission]Scope{"invoice.read": ScopeInstitution}},
		{Name: "Teacher", Allows: map[Permission]Scope{"student.read": ScopeClassroom, "grade.write": ScopeClassroom}},
		{Name: "Guardian", Allows: map[Permission]Scope{"student.read": ScopeSelf}, Denies: map[Permission]Scope{"grade.write": ScopeSelf}},
	}
}

func TestDenyOverridesAllow(t *testing.T) {
	e := NewPermissionEvaluator(defaultRoles()...)
	assignments := []RoleAssignment{
		{Role: "Teacher"},
		{Role: "Guardian"},
	}
	allowed, _ := e.Evaluate(assignments, "grade.write", now)
	if allowed {
		t.Fatal("deny did not override allow")
	}
}

func TestNarrowestAllowWins(t *testing.T) {
	e := NewPermissionEvaluator(defaultRoles()...)
	assignments := []RoleAssignment{{Role: "Foundation Admin"}, {Role: "Teacher"}}
	allowed, scope := e.Evaluate(assignments, "student.read", now)
	if !allowed || scope != ScopeClassroom {
		t.Fatalf("allowed=%v scope=%v, want true/%v", allowed, scope, ScopeClassroom)
	}
}

func TestMultiPositionIsOrderIndependent(t *testing.T) {
	e := NewPermissionEvaluator(defaultRoles()...)
	roles := []string{"Foundation Admin", "Guardian", "Institution Head", "Teacher"}
	wantAllowed, wantScope := e.Evaluate(assignmentsFor(roles), "student.read", now)
	for range roles {
		reversed := append([]string(nil), roles...)
		for j, k := 0, len(reversed)-1; j < k; j, k = j+1, k-1 {
			reversed[j], reversed[k] = reversed[k], reversed[j]
		}
		allowed, scope := e.Evaluate(assignmentsFor(reversed), "student.read", now)
		if allowed != wantAllowed || scope != wantScope {
			t.Fatalf("order %v gave %v/%v, want %v/%v", reversed, allowed, scope, wantAllowed, wantScope)
		}
	}
}

func assignmentsFor(names []string) []RoleAssignment {
	out := make([]RoleAssignment, 0, len(names))
	for _, name := range names {
		out = append(out, RoleAssignment{Role: name})
	}
	return out
}

func TestInheritedGrant(t *testing.T) {
	e := NewPermissionEvaluator(defaultRoles()...)
	allowed, scope := e.Evaluate([]RoleAssignment{{Role: "Institution Head"}}, "grade.write", now)
	if !allowed || scope != ScopeClassroom {
		t.Fatalf("inherited grant: allowed=%v scope=%v", allowed, scope)
	}
}

func TestInactiveRoleAssignmentIgnored(t *testing.T) {
	e := NewPermissionEvaluator(defaultRoles()...)
	assignments := []RoleAssignment{
		{Role: "Foundation Admin", ValidUntil: now.Add(-time.Hour)},
		{Role: "Teacher", ValidFrom: now.Add(time.Hour)},
	}
	allowed, _ := e.Evaluate(assignments, "student.read", now)
	if allowed {
		t.Fatal("inactive position granted access")
	}
}

func TestUnknownGrantDenies(t *testing.T) {
	e := NewPermissionEvaluator(defaultRoles()...)
	allowed, scope := e.Evaluate([]RoleAssignment{{Role: "Foundation Admin"}}, "invoice.write", now)
	if allowed || scope != 0 {
		t.Fatalf("unknown permission granted: %v/%v", allowed, scope)
	}
}

func TestScopesCanonicalHierarchyAndParse(t *testing.T) {
	scopes := ValidScopes()
	wantOrder := []string{"self", "store", "dormitory", "subject", "classroom", "major", "institution", "foundation"}
	if len(scopes) != len(wantOrder) {
		t.Fatalf("ValidScopes len = %d, want %d", len(scopes), len(wantOrder))
	}
	for i, sc := range scopes {
		if sc.String() != wantOrder[i] {
			t.Fatalf("scope[%d].String() = %q, want %q", i, sc.String(), wantOrder[i])
		}
		parsed, err := ParseScope(wantOrder[i])
		if err != nil || parsed != sc {
			t.Fatalf("ParseScope(%q) = %v, %v; want %v", wantOrder[i], parsed, err, sc)
		}
		if i > 0 && !(scopes[i-1] < sc) {
			t.Fatalf("expected %s < %s", scopes[i-1].String(), sc.String())
		}
	}
	if Scope(99).String() != "" {
		t.Fatalf("unknown scope String() = %q, want empty", Scope(99).String())
	}
	if _, err := ParseScope("unknown"); err == nil {
		t.Fatal("expected error for unknown scope")
	}
}

func TestPositionPermissionValidate(t *testing.T) {
	cases := []struct {
		name    string
		perm    PositionPermission
		wantErr bool
	}{
		{
			name: "valid allow",
			perm: PositionPermission{FoundationID: "f1", PositionID: "p1", Action: "attendance:record", Scope: "classroom", Effect: EffectAllow},
		},
		{
			name: "valid deny",
			perm: PositionPermission{FoundationID: "f1", PositionID: "p1", Action: "payment:record", Scope: "dormitory", Effect: EffectDeny},
		},
		{
			name:    "missing foundation",
			perm:    PositionPermission{PositionID: "p1", Action: "a", Scope: "self", Effect: EffectAllow},
			wantErr: true,
		},
		{
			name:    "missing position",
			perm:    PositionPermission{FoundationID: "f1", Action: "a", Scope: "self", Effect: EffectAllow},
			wantErr: true,
		},
		{
			name:    "missing action",
			perm:    PositionPermission{FoundationID: "f1", PositionID: "p1", Action: " ", Scope: "self", Effect: EffectAllow},
			wantErr: true,
		},
		{
			name:    "invalid scope",
			perm:    PositionPermission{FoundationID: "f1", PositionID: "p1", Action: "a", Scope: "region", Effect: EffectAllow},
			wantErr: true,
		},
		{
			name:    "invalid effect",
			perm:    PositionPermission{FoundationID: "f1", PositionID: "p1", Action: "a", Scope: "self", Effect: "grant"},
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.perm.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() err = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}

func TestBuildRolesFromPositionsAndWildcard(t *testing.T) {
	deleted := now
	positions := []Position{
		{ID: "pos-admin", Name: "Foundation Admin"},
		{ID: "pos-teacher", Name: "Teacher"},
		{ID: "pos-head", Name: "Institution Head", ParentID: "pos-teacher"},
		{ID: "pos-deleted", Name: "Old", DeletedAt: &deleted},
	}
	perms := []PositionPermission{
		{FoundationID: "f1", PositionID: "pos-admin", Action: "*", Scope: "foundation", Effect: EffectAllow},
		{FoundationID: "f1", PositionID: "pos-admin", Action: "payment:refund", Scope: "institution", Effect: EffectDeny},
		{FoundationID: "f1", PositionID: "pos-teacher", Action: "attendance:record", Scope: "classroom", Effect: EffectAllow},
		{FoundationID: "f1", PositionID: "pos-head", Action: "academic:manage", Scope: "institution", Effect: EffectAllow},
		{FoundationID: "f1", PositionID: "pos-teacher", Action: "stale:perm", Scope: "self", Effect: EffectAllow, DeletedAt: &deleted},
		{FoundationID: "f1", PositionID: "pos-missing", Action: "x", Scope: "self", Effect: EffectAllow},
	}
	roles := BuildRolesFromPositions(positions, perms)
	if len(roles) != 3 {
		t.Fatalf("len(roles) = %d, want 3", len(roles))
	}
	eval := NewPermissionEvaluator(roles...)

	// Wildcard allows unmentioned actions at foundation scope.
	if ok, sc := eval.Evaluate([]RoleAssignment{{Role: "pos-admin"}}, "student:read", now); !ok || sc != ScopeFoundation {
		t.Fatalf("wildcard allow got %v/%v, want true/foundation", ok, sc)
	}
	// Explicit deny overrides wildcard allow.
	if ok, _ := eval.Evaluate([]RoleAssignment{{Role: "pos-admin"}}, "payment:refund", now); ok {
		t.Fatal("explicit deny did not override wildcard allow")
	}
	// Head inherits Teacher's classroom grant.
	if ok, sc := eval.Evaluate([]RoleAssignment{{Role: "pos-head"}}, "attendance:record", now); !ok || sc != ScopeClassroom {
		t.Fatalf("inherited grant got %v/%v, want true/classroom", ok, sc)
	}
	// Deleted permission is ignored.
	if ok, _ := eval.Evaluate([]RoleAssignment{{Role: "pos-teacher"}}, "stale:perm", now); ok {
		t.Fatal("deleted permission should not grant access")
	}
}

func TestEvaluateForTargetScopedDenyOverridesAndNarrowestAllow(t *testing.T) {
	roles := []Role{
		{Name: "TeacherMapel", Allows: map[Permission]Scope{"grade:write": ScopeSubject}},
		{Name: "WaliKelas", Denies: map[Permission]Scope{"grade:write": ScopeClassroom}},
		{Name: "MajorCoordinator", Allows: map[Permission]Scope{"grade:write": ScopeMajor}},
		{Name: "FoundationAdmin", Allows: map[Permission]Scope{PermissionWildcard: ScopeFoundation}},
		{Name: "DormSupervisor", Allows: map[Permission]Scope{"dorm:manage": ScopeDormitory}},
		{Name: "StoreKeeper", Allows: map[Permission]Scope{"store:sell": ScopeStore}},
	}
	eval := NewPermissionEvaluator(roles...)

	// AC-01-03-01: homeroom deny on rombel-7a does not cancel TeacherMapel allow on mapel-mtk.
	assignments := []RoleAssignment{
		{Role: "WaliKelas", ScopeID: "rombel-7a"},
		{Role: "TeacherMapel", ScopeID: "mapel-mtk"},
	}
	if ok, sc := eval.EvaluateForTarget(assignments, "grade:write", ScopeSubject, "mapel-mtk", now); !ok || sc != ScopeSubject {
		t.Fatalf("subject target got %v/%v, want true/subject", ok, sc)
	}
	if ok, _ := eval.EvaluateForTarget(assignments, "grade:write", ScopeClassroom, "rombel-7a", now); ok {
		t.Fatal("expected deny on rombel-7a classroom target")
	}

	// AC-01-03-01b: narrowest matching allow wins regardless of assignment order.
	multi := []RoleAssignment{
		{Role: "FoundationAdmin", ScopeID: "inst-1"},
		{Role: "MajorCoordinator", ScopeID: "major-1"},
	}
	if ok, sc := eval.EvaluateForTarget(multi, "grade:write", ScopeMajor, "major-1", now); !ok || sc != ScopeMajor {
		t.Fatalf("multi got %v/%v, want true/major", ok, sc)
	}
	reversed := []RoleAssignment{multi[1], multi[0]}
	if ok, sc := eval.EvaluateForTarget(reversed, "grade:write", ScopeMajor, "major-1", now); !ok || sc != ScopeMajor {
		t.Fatalf("reversed multi got %v/%v, want true/major", ok, sc)
	}

	// Foundation wildcard spans institution targets even when assignment ScopeID differs.
	if ok, sc := eval.EvaluateForTarget([]RoleAssignment{{Role: "FoundationAdmin", ScopeID: "inst-1"}}, "grade:write", ScopeInstitution, "inst-2", now); !ok || sc != ScopeFoundation {
		t.Fatalf("foundation wildcard cross-inst got %v/%v, want true/foundation", ok, sc)
	}

	// Dormitory & Store scopes cannot satisfy broader scopes.
	if ok, _ := eval.EvaluateForTarget([]RoleAssignment{{Role: "DormSupervisor"}}, "dorm:manage", ScopeClassroom, "", now); ok {
		t.Fatal("dormitory grant should not satisfy classroom target")
	}
	if ok, sc := eval.EvaluateForTarget([]RoleAssignment{{Role: "StoreKeeper"}}, "store:sell", ScopeStore, "", now); !ok || sc != ScopeStore {
		t.Fatalf("store grant got %v/%v, want true/store", ok, sc)
	}

	// Target scope 0 falls back to Evaluate.
	if ok, sc := eval.EvaluateForTarget([]RoleAssignment{{Role: "StoreKeeper"}}, "store:sell", 0, "", now); !ok || sc != ScopeStore {
		t.Fatalf("zero targetScope fallback got %v/%v, want true/store", ok, sc)
	}
}

func TestPermissionEvaluatorCycleProtectionAndNilReceiver(t *testing.T) {
	var nilEval *PermissionEvaluator
	if ok, sc := nilEval.Evaluate(nil, "a", now); ok || sc != 0 {
		t.Fatalf("nil Evaluate = %v/%v", ok, sc)
	}
	if ok, sc := nilEval.EvaluateForTarget(nil, "a", ScopeSelf, "", now); ok || sc != 0 {
		t.Fatalf("nil EvaluateForTarget = %v/%v", ok, sc)
	}

	cyclic := NewPermissionEvaluator(
		Role{Name: "A", Inherits: []string{"B"}},
		Role{Name: "B", Inherits: []string{"A"}, Allows: map[Permission]Scope{"x": ScopeSelf}},
	)
	if ok, sc := cyclic.Evaluate([]RoleAssignment{{Role: "A"}}, "x", now); !ok || sc != ScopeSelf {
		t.Fatalf("cyclic lineage got %v/%v, want true/self", ok, sc)
	}
}
