package domain

import "time"

// ConsentStatus is the recorded decision for one processing purpose.
type ConsentStatus string

const (
	ConsentGranted  ConsentStatus = "granted"
	ConsentDeclined ConsentStatus = "declined"
)

// Consent is append-only: a withdrawal is a new row, not an update.
type Consent struct {
	ID           string        `db:"id"`
	FoundationID string        `db:"foundation_id"`
	UserID       string        `db:"user_id"`
	Purpose      string        `db:"purpose"`
	Status       ConsentStatus `db:"status"`
	ActorID      string        `db:"actor_id"`
	Reason       string        `db:"reason"`
	RecordedAt   time.Time     `db:"recorded_at"`
	RevokedAt    time.Time     `db:"revoked_at"`
	ExpiresAt    time.Time     `db:"expires_at"`
	CreatedAt    time.Time     `db:"created_at"`
}

// SubjectExport is the portable view of a user's own data. It deliberately
// excludes NIK/KK ciphertext and blind indexes.
type SubjectExport struct {
	UserID   string    `json:"user_id"`
	NIY      string    `json:"niy"`
	Name     string    `json:"name"`
	Consents []Consent `json:"consents"`
}
