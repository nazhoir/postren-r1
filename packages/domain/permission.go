package domain

import (
	"errors"
	"sort"
	"strings"
	"time"
)

// Scope ranks access from narrowest to widest (Q5: foundation > institution >
// major > classroom > subject > dormitory > store > self).
type Scope int

const (
	ScopeSelf Scope = iota + 1
	ScopeStore
	ScopeDormitory
	ScopeSubject
	ScopeClassroom
	ScopeMajor
	ScopeInstitution
	ScopeFoundation
)

const (
	EffectAllow = "allow"
	EffectDeny  = "deny"
)

// Permission is an action name, for example "student:read" or "*".
type Permission string

// PermissionWildcard grants or denies every action at the rule's scope.
const PermissionWildcard Permission = "*"

// String returns the canonical snake_case scope name used in SQL and audit logs.
func (s Scope) String() string {
	switch s {
	case ScopeSelf:
		return "self"
	case ScopeStore:
		return "store"
	case ScopeDormitory:
		return "dormitory"
	case ScopeSubject:
		return "subject"
	case ScopeClassroom:
		return "classroom"
	case ScopeMajor:
		return "major"
	case ScopeInstitution:
		return "institution"
	case ScopeFoundation:
		return "foundation"
	default:
		return ""
	}
}

// ParseScope parses a canonical Q5 scope string.
func ParseScope(raw string) (Scope, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "self":
		return ScopeSelf, nil
	case "store":
		return ScopeStore, nil
	case "dormitory":
		return ScopeDormitory, nil
	case "subject":
		return ScopeSubject, nil
	case "classroom":
		return ScopeClassroom, nil
	case "major":
		return ScopeMajor, nil
	case "institution":
		return ScopeInstitution, nil
	case "foundation":
		return ScopeFoundation, nil
	default:
		return 0, errors.New("invalid permission scope")
	}
}

// ValidScopes returns all 8 canonical Q5 scopes ordered from narrowest to widest.
func ValidScopes() []Scope {
	return []Scope{
		ScopeSelf,
		ScopeStore,
		ScopeDormitory,
		ScopeSubject,
		ScopeClassroom,
		ScopeMajor,
		ScopeInstitution,
		ScopeFoundation,
	}
}

// PositionPermission mirrors one row in the position_permission table.
type PositionPermission struct {
	ID           string     `db:"id"`
	FoundationID string     `db:"foundation_id"`
	PositionID   string     `db:"position_id"`
	Action       string     `db:"action"`
	Scope        string     `db:"scope"`
	Effect       string     `db:"effect"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"`
	DeletedAt    *time.Time `db:"deleted_at"`
}

// Validate enforces non-empty identifiers, canonical Q5 scope, and allow/deny effect.
func (p PositionPermission) Validate() error {
	if strings.TrimSpace(p.FoundationID) == "" || strings.TrimSpace(p.PositionID) == "" {
		return errors.New("position permission foundation and position are required")
	}
	if strings.TrimSpace(p.Action) == "" {
		return errors.New("position permission action is required")
	}
	if _, err := ParseScope(p.Scope); err != nil {
		return err
	}
	if p.Effect != EffectAllow && p.Effect != EffectDeny {
		return errors.New("position permission effect must be allow or deny")
	}
	return nil
}

// Role is a position with inherited grants. Denies override allows.
type Role struct {
	Name     string
	Allows   map[Permission]Scope
	Denies   map[Permission]Scope
	Inherits []string
}

// BuildRolesFromPositions converts active positions and their position_permission
// rules into evaluator roles keyed by position ID.
func BuildRolesFromPositions(positions []Position, perms []PositionPermission) []Role {
	byID := make(map[string]*Role, len(positions))
	for _, pos := range positions {
		if pos.DeletedAt != nil || pos.ID == "" {
			continue
		}
		role := &Role{
			Name:   pos.ID,
			Allows: map[Permission]Scope{},
			Denies: map[Permission]Scope{},
		}
		if pos.ParentID != "" {
			role.Inherits = []string{pos.ParentID}
		}
		byID[pos.ID] = role
	}

	for _, perm := range perms {
		if perm.DeletedAt != nil {
			continue
		}
		role, ok := byID[perm.PositionID]
		if !ok {
			continue
		}
		scope, err := ParseScope(perm.Scope)
		if err != nil {
			continue
		}
		action := Permission(strings.TrimSpace(perm.Action))
		if action == "" {
			continue
		}
		switch perm.Effect {
		case EffectAllow:
			if existing, exists := role.Allows[action]; !exists || scope > existing {
				role.Allows[action] = scope
			}
		case EffectDeny:
			if existing, exists := role.Denies[action]; !exists || scope > existing {
				role.Denies[action] = scope
			}
		}
	}

	out := make([]Role, 0, len(byID))
	for _, role := range byID {
		out = append(out, *role)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// RoleAssignment places a user in a position for a period. ScopeID narrows the
// grant to one target resource (e.g. institution, classroom, subject).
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

func assignmentActive(a RoleAssignment, now time.Time) bool {
	if !a.ValidFrom.IsZero() && now.Before(a.ValidFrom) {
		return false
	}
	if !a.ValidUntil.IsZero() && now.After(a.ValidUntil) {
		return false
	}
	return true
}

func matchRuleScopes(rules map[Permission]Scope, permission Permission) []Scope {
	var matched []Scope
	if scope, ok := rules[permission]; ok {
		matched = append(matched, scope)
	}
	if permission != PermissionWildcard {
		if scope, ok := rules[PermissionWildcard]; ok {
			matched = append(matched, scope)
		}
	}
	return matched
}

// Evaluate returns the effective decision and its scope. An unknown role,
// inactive assignment, or missing grant denies access.
func (e *PermissionEvaluator) Evaluate(assignments []RoleAssignment, permission Permission, now time.Time) (bool, Scope) {
	if e == nil {
		return false, 0
	}
	var denies []Scope
	var allows []Scope
	for _, a := range assignments {
		if !assignmentActive(a, now) {
			continue
		}
		for _, roleName := range e.lineage(a.Role) {
			role, ok := e.roles[roleName]
			if !ok {
				continue
			}
			denies = append(denies, matchRuleScopes(role.Denies, permission)...)
			allows = append(allows, matchRuleScopes(role.Allows, permission)...)
		}
	}
	if len(denies) > 0 {
		sort.Slice(denies, func(i, j int) bool { return denies[i] < denies[j] })
		return false, denies[0]
	}
	if len(allows) == 0 {
		return false, 0
	}
	// Sort by rank so multi-position results do not depend on input order.
	sort.Slice(allows, func(i, j int) bool { return allows[i] < allows[j] })
	return true, allows[0]
}

// EvaluateForTarget evaluates permission against a specific targetScope and
// targetScopeID. Scoped denies override allows covering the same target without
// cancelling distinct-target allows (AC-01-03-01), and the narrowest matching
// allow wins deterministically (AC-01-03-01b).
func (e *PermissionEvaluator) EvaluateForTarget(assignments []RoleAssignment, permission Permission, targetScope Scope, targetScopeID string, now time.Time) (bool, Scope) {
	if e == nil {
		return false, 0
	}
	if targetScope <= 0 {
		return e.Evaluate(assignments, permission, now)
	}
	var denies []Scope
	var allows []Scope
	for _, a := range assignments {
		if !assignmentActive(a, now) {
			continue
		}
		for _, roleName := range e.lineage(a.Role) {
			role, ok := e.roles[roleName]
			if !ok {
				continue
			}
			for _, denyScope := range matchRuleScopes(role.Denies, permission) {
				if scopeApplies(denyScope, targetScope, a.ScopeID, targetScopeID) {
					denies = append(denies, denyScope)
				}
			}
			for _, allowScope := range matchRuleScopes(role.Allows, permission) {
				if scopeApplies(allowScope, targetScope, a.ScopeID, targetScopeID) {
					allows = append(allows, allowScope)
				}
			}
		}
	}
	if len(denies) > 0 {
		sort.Slice(denies, func(i, j int) bool { return denies[i] < denies[j] })
		return false, denies[0]
	}
	if len(allows) == 0 {
		return false, 0
	}
	sort.Slice(allows, func(i, j int) bool { return allows[i] < allows[j] })
	return true, allows[0]
}

func scopeApplies(grantScope, targetScope Scope, assignScopeID, targetScopeID string) bool {
	if grantScope < targetScope {
		return false
	}
	if grantScope == ScopeFoundation || targetScopeID == "" || assignScopeID == "" {
		return true
	}
	return assignScopeID == targetScopeID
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
