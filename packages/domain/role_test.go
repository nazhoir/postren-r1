package domain_test

import (
	"testing"

	"postren/packages/domain"
)

func TestIsCanonicalRole(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		role string
		want bool
	}{
		{name: "platform_admin", role: domain.RolePlatformAdmin, want: true},
		{name: "staff", role: domain.RoleStaff, want: true},
		{name: "teacher", role: domain.RoleTeacher, want: true},
		{name: "guardian", role: domain.RoleGuardian, want: true},
		{name: "student", role: domain.RoleStudent, want: true},
		{name: "empty role", role: "", want: false},
		{name: "unknown role", role: "superadmin", want: false},
		{name: "uppercase mismatch", role: "STAFF", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := domain.IsCanonicalRole(tc.role); got != tc.want {
				t.Fatalf("IsCanonicalRole(%q) = %v, want %v", tc.role, got, tc.want)
			}
		})
	}
}
