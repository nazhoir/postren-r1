package domain

import "time"

// AcademicYear mirrors the academic_year table. Only one may be active per
// institution (enforced by a unique partial index in the migration).
type AcademicYear struct {
	ID            string     `db:"id"`
	FoundationID  string     `db:"foundation_id"`
	InstitutionID string     `db:"institution_id"`
	Name          string     `db:"name"`
	Active        bool       `db:"active"`
	CreatedAt     time.Time  `db:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at"`
	DeletedAt     *time.Time `db:"deleted_at"`
}

// Classroom mirrors the classroom table.
type Classroom struct {
	ID                string     `db:"id"`
	FoundationID      string     `db:"foundation_id"`
	InstitutionID     string     `db:"institution_id"`
	AcademicYearID    string     `db:"academic_year_id"`
	Name              string     `db:"name"`
	Capacity          int        `db:"capacity"`
	HomeroomTeacherID string     `db:"homeroom_teacher_id"`
	CreatedAt         time.Time  `db:"created_at"`
	UpdatedAt         time.Time  `db:"updated_at"`
	DeletedAt         *time.Time `db:"deleted_at"`
}

// Subject mirrors the subject table. PassingScore is KKM and Weight is bobot.
type Subject struct {
	ID            string     `db:"id"`
	FoundationID  string     `db:"foundation_id"`
	InstitutionID string     `db:"institution_id"`
	Name          string     `db:"name"`
	PassingScore  int        `db:"passing_score"`
	Weight        float64    `db:"weight"`
	CreatedAt     time.Time  `db:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at"`
	DeletedAt     *time.Time `db:"deleted_at"`
}

// Major mirrors the major table. Quota is nullable in SQL; zero means unset.
// StudentMajorEnrollment is the R1 record enforcing one active major per
// student per institution. A closed row is soft-deleted, never overwritten.
type StudentMajorEnrollment struct {
	ID            string     `db:"id"`
	FoundationID  string     `db:"foundation_id"`
	InstitutionID string     `db:"institution_id"`
	StudentUserID string     `db:"student_user_id"`
	MajorID       string     `db:"major_id"`
	EnrolledAt    time.Time  `db:"enrolled_at"`
	CreatedAt     time.Time  `db:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at"`
	DeletedAt     *time.Time `db:"deleted_at"`
}

type Major struct {
	ID            string     `db:"id"`
	FoundationID  string     `db:"foundation_id"`
	InstitutionID string     `db:"institution_id"`
	Name          string     `db:"name"`
	Quota         int        `db:"quota"`
	Active        bool       `db:"active"`
	CreatedAt     time.Time  `db:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at"`
	DeletedAt     *time.Time `db:"deleted_at"`
}
