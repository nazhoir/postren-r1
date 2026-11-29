package domain

import "time"

// PPDBApplication mirrors the ppdb_application table.
type PPDBApplication struct {
	ID             string    `db:"id" json:"id"`
	FoundationID   string    `db:"foundation_id" json:"-"`
	UserID         string    `db:"user_id" json:"user_id"`
	InstitutionID  string    `db:"institution_id" json:"institution_id"`
	MajorID        string    `db:"major_id" json:"major_id,omitempty"`
	GuardianName   string    `db:"guardian_name" json:"guardian_name"`
	GuardianEmail  string    `db:"guardian_email" json:"guardian_email"`
	Status         string    `db:"status" json:"status"`
	DecisionBy     string    `db:"decision_by" json:"decision_by,omitempty"`
	DecisionReason string    `db:"decision_reason" json:"decision_reason,omitempty"`
	DecidedAt      time.Time `db:"decided_at" json:"decided_at,omitempty"`
	LinkTokenHash  string    `db:"link_token_hash" json:"-"`
	LinkToken      string    `db:"-" json:"link_token,omitempty"`
	BirthDate      time.Time `db:"-" json:"-"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
}
