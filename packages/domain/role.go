package domain

// Canonical base roles stored in user.role (Q5). Detailed jabatan rules live
// in PermissionEvaluator and position_permission; these constants drive coarse
// identity classification and navigation visibility.
const (
	RolePlatformAdmin = "platform_admin"
	RoleStaff         = "staff"
	RoleTeacher       = "teacher"
	RoleGuardian      = "guardian"
	RoleStudent       = "student"
)

// IsCanonicalRole reports whether role is one of the 5 canonical base roles.
func IsCanonicalRole(role string) bool {
	switch role {
	case RolePlatformAdmin, RoleStaff, RoleTeacher, RoleGuardian, RoleStudent:
		return true
	default:
		return false
	}
}
