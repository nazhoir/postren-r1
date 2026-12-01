package pages

import (
	"strings"

	"postren/apps/web/components/blocks/login"
	sidebarblock "postren/apps/web/components/blocks/sidebar"
)

// ClaimData carries the values a public claim page cannot know itself.
type ClaimData struct {
	SiteKey      string
	ErrorMessage string
	ConsentNote  string
	Errors       login.FieldErrors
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

// StudentRow is one student record. NIK and KK stay raw only until this package
// masks them at render time.
type StudentRow struct {
	ID            string
	Name          string
	NIK           string
	KK            string
	InstitutionID string
}

// GuardianRelation is one guardian link for a student.
type GuardianRelation struct {
	StudentID string
	Name      string
	Relation  string
}

// InstitutionOption is one filter option and display label.
type InstitutionOption struct {
	ID             string
	Name           string
	EducationLevel string
}

// StudentsData carries the list and its current load state.
type StudentsData struct {
	Students     []StudentRow
	Guardians    []GuardianRelation
	Institutions []InstitutionOption
	Teams        []sidebarblock.Team
	Saved        bool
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

func guardiansFor(studentID string, guardians []GuardianRelation) string {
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

func institutionName(id string, institutions []InstitutionOption) string {
	for _, institution := range institutions {
		if institution.ID == id {
			return institution.Name
		}
	}
	return "Belum tercatat"
}

type InstitutionView struct {
	ID             string
	Name           string
	Type           string
	EducationLevel string
}

type PositionView struct {
	ID   string
	Name string
}

type AcademicYearView struct {
	ID            string
	InstitutionID string
	Name          string
	Active        bool
}

type InstitutionsData struct {
	Institutions  []InstitutionView
	Positions     []PositionView
	AcademicYears []AcademicYearView
	Teams         []sidebarblock.Team
	FieldErrors   login.FieldErrors
	Saved         bool
	Loading       bool
	ErrorMessage  string
}

type AssignmentView struct {
	ID              string
	UserID          string
	UserName        string
	InstitutionID   string
	InstitutionName string
	PositionID      string
	PositionName    string
	ValidFrom       string
}

type StaffData struct {
	Positions    []PositionView
	Assignments  []AssignmentView
	Teams        []sidebarblock.Team
	FieldErrors  login.FieldErrors
	Saved        bool
	Loading      bool
	ErrorMessage string
}

type ConsentPurposeView struct {
	Purpose  string
	Label    string
	Granted  bool
	Optional bool
}

type ConsentEntryView struct {
	Purpose    string
	Status     string
	RecordedAt string
}

type PrivacyData struct {
	NoticeAcknowledged bool
	Purposes           []ConsentPurposeView
	Audit              []ConsentEntryView
	Teams              []sidebarblock.Team
	Saved              bool
	Loading            bool
	ErrorMessage       string
}

// attendanceStatusLabel maps the canonical stored status to its Indonesian
// label; unknown values stay visible instead of being silently blank.
func attendanceStatusLabel(status string) string {
	switch status {
	case "present":
		return "Hadir"
	case "sick":
		return "Sakit"
	case "excused", "permit":
		return "Izin"
	case "absent":
		return "Alpa"
	case "late":
		return "Terlambat"
	default:
		return status
	}
}

type AttendanceStudent struct {
	ID            string
	Name          string
	InstitutionID string
	Status        string
}

type AttendanceData struct {
	Students      []AttendanceStudent
	Institutions  []InstitutionOption
	Teams         []sidebarblock.Team
	Date          string
	InstitutionID string
	FieldErrors   login.FieldErrors
	Saved         bool
	Duplicate     bool
	Loading       bool
	ErrorMessage  string
}
