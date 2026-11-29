package pages

import (
	"strings"

	sidebarblock "postren/apps/web/components/blocks/sidebar"
)

// ClaimData carries the values a public claim page cannot know itself.
type ClaimData struct {
	SiteKey      string
	ErrorMessage string
	ConsentNote  string
}

// DashboardInstitution is one institution supplied by the caller.
type DashboardInstitution struct {
	Name           string
	EducationLevel string
	Active         bool
}

// DashboardData holds values computed by the caller. Zero means no matching
// records, not a placeholder.
type DashboardData struct {
	ActiveInstitutions int
	TotalStudents      int
	Institutions       []DashboardInstitution
	Teams              []sidebarblock.Team
	Loading            bool
	ErrorMessage       string
}

// SiswaStudent is one student row. NIK and KK stay raw only until this package
// masks them at render time.
type SiswaStudent struct {
	ID            string
	Name          string
	NIK           string
	KK            string
	InstitutionID string
}

// SiswaGuardian is one guardian relation for a student.
type SiswaGuardian struct {
	StudentID string
	Name      string
	Relation  string
}

// SiswaInstitution is one filter option and display label.
type SiswaInstitution struct {
	ID             string
	Name           string
	EducationLevel string
}

// SiswaData carries the list and its current load state.
type SiswaData struct {
	Students     []SiswaStudent
	Guardians    []SiswaGuardian
	Institutions []SiswaInstitution
	Teams        []sidebarblock.Team
	Loading      bool
	ErrorMessage string
}

// maskIdentifier keeps only the last four digits so a row never exposes raw
// NIK or KK, including in data attributes.
func maskIdentifier(value string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, value)
	if len(digits) <= 4 {
		return "••••"
	}
	return "•••• •••• •••• " + digits[len(digits)-4:]
}

func guardiansFor(studentID string, guardians []SiswaGuardian) string {
	var parts []string
	for _, guardian := range guardians {
		if guardian.StudentID != studentID {
			continue
		}
		relation := guardian.Relation
		if relation == "" {
			relation = "Wali"
		}
		parts = append(parts, relation+": "+guardian.Name)
	}
	if len(parts) == 0 {
		return "Belum tercatat"
	}
	return strings.Join(parts, "; ")
}

func institutionName(id string, institutions []SiswaInstitution) string {
	for _, institution := range institutions {
		if institution.ID == id {
			return institution.Name
		}
	}
	return "Belum tercatat"
}
