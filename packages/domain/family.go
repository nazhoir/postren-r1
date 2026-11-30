package domain

import "time"

// GuardianLink mirrors the guardian_student table (migration 000010). It is a
// many-to-many relation between two users of the same foundation.
type GuardianLink struct {
	ID               string     `db:"id"`
	FoundationID     string     `db:"foundation_id"`
	GuardianUserID   string     `db:"guardian_user_id"`
	StudentUserID    string     `db:"student_user_id"`
	Relationship     string     `db:"relationship"`
	Primary          bool       `db:"is_primary"`
	EmergencyContact bool       `db:"is_emergency_contact"`
	CostBearer       bool       `db:"is_cost_bearer"`
	CreatedAt        time.Time  `db:"created_at"`
	UpdatedAt        time.Time  `db:"updated_at"`
	DeletedAt        *time.Time `db:"deleted_at"`
}

// EnrollmentRecord mirrors one append-only row of classroom_enrollment
// (migration 000010). A transfer or graduation closes a row with LeftAt; it
// never overwrites an earlier enrollment.
type EnrollmentRecord struct {
	ID             string     `db:"id"`
	FoundationID   string     `db:"foundation_id"`
	ClassroomID    string     `db:"classroom_id"`
	StudentUserID  string     `db:"student_user_id"`
	AcademicYearID *string    `db:"academic_year_id"`
	MajorID        *string    `db:"major_id"`
	Status         string     `db:"status"`
	EnrolledAt     time.Time  `db:"enrolled_at"`
	LeftAt         *time.Time `db:"left_at"`
	CreatedAt      time.Time  `db:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at"`
	DeletedAt      *time.Time `db:"deleted_at"`
}
