package sidebar

import (
	"testing"

	"postren/packages/domain"
)

func testNav() []NavMainItem {
	return []NavMainItem{
		{Title: "Dashboard", Roles: []string{domain.RoleStaff, domain.RoleTeacher}},
		{Title: "Beranda"},
		{Title: "Masuk"},
	}
}

func TestNavForRoleFiltersByRole(t *testing.T) {
	staff := NavForRole(testNav(), domain.RoleStaff)
	if len(staff) != 3 {
		t.Fatalf("staff sees %d items, want 3", len(staff))
	}
	guardian := NavForRole(testNav(), domain.RoleGuardian)
	if len(guardian) != 2 {
		t.Fatalf("guardian sees %d items, want 2", len(guardian))
	}
	for _, item := range guardian {
		if item.Title == "Dashboard" {
			t.Fatal("guardian sees dashboard")
		}
	}
}

func TestNavForRoleDoesNotMutateSource(t *testing.T) {
	source := testNav()
	_ = NavForRole(source, domain.RoleGuardian)
	if len(source[0].Roles) != 2 {
		t.Fatalf("source roles mutated: %v", source[0].Roles)
	}
}
