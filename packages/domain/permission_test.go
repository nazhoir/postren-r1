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
