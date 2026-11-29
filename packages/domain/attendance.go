package domain

import "time"

// Attendance mirrors the attendance table. One record per user per day.
type Attendance struct {
	ID             string    `db:"id" json:"id"`
	FoundationID   string    `db:"foundation_id" json:"-"`
	UserID         string    `db:"user_id" json:"user_id"`
	AttendanceDate time.Time `db:"attendance_date" json:"date"`
	Status         string    `db:"status" json:"status"`
	RecordedBy     string    `db:"recorded_by" json:"recorded_by"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
}
