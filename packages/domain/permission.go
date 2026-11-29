package domain

import (
	"sort"
	"time"
)

// Scope ranks access from narrowest to widest. A narrower grant wins when two
// roles allow the same permission.
type Scope int

const (
	ScopeSelf Scope = iota + 1
	ScopeClassroom
	ScopeInstitution
	ScopeFoundation
)

// Permission is an action name, for example "student.read".
type Permission string

// Role is a position with inherited grants. Denies always override allows.
type Role struct {
	Name     string
	Allows   map[Permission]Scope
	Denies   map[Permission]Scope
	Inherits []string
}

// RoleAssignment places a user in a position for a period. ScopeID narrows the
// grant to one institution/classroom and is only used for reporting.
type RoleAssignment struct {
	Role       string
	ScopeID    string
	ValidFrom  time.Time
	ValidUntil time.Time
}

// PermissionEvaluator resolves deterministic effective access across positions.
type PermissionEvaluator struct {
	roles map[string]Role
}

func NewPermissionEvaluator(roles ...Role) *PermissionEvaluator {
	byName := make(map[string]Role, len(roles))
	for _, role := range roles {
		byName[role.Name] = role
	}
	return &PermissionEvaluator{roles: byName}
}

// Evaluate returns the effective decision and its scope. An unknown role,
// inactive assignment, or missing grant denies access.
func (e *PermissionEvaluator) Evaluate(assignments []RoleAssignment, permission Permission, now time.Time) (bool, Scope) {
	type result struct {
		allow bool
		scope Scope
	}
	var results []result
	for _, a := range assignments {
		if !a.ValidFrom.IsZero() && now.Before(a.ValidFrom) {
			continue
		}
		if !a.ValidUntil.IsZero() && now.After(a.ValidUntil) {
			continue
		}
		for _, roleName := range e.lineage(a.Role) {
			role, ok := e.roles[roleName]
			if !ok {
				continue
			}
			if scope, denied := role.Denies[permission]; denied {
				return false, scope
			}
			if scope, allowed := role.Allows[permission]; allowed {
				results = append(results, result{allow: true, scope: scope})
			}
		}
	}
	if len(results) == 0 {
		return false, 0
	}
	// Sort by rank so multi-position results do not depend on input order.
	sort.Slice(results, func(i, j int) bool { return results[i].scope < results[j].scope })
	return true, results[0].scope
}

// lineage walks the inheritance chain from the role up to its parents.
func (e *PermissionEvaluator) lineage(name string) []string {
	var out []string
	seen := map[string]bool{}
	var visit func(string)
	visit = func(current string) {
		if seen[current] {
			return
		}
		seen[current] = true
		out = append(out, current)
		for _, parent := range e.roles[current].Inherits {
			visit(parent)
		}
	}
	visit(name)
	return out
}
