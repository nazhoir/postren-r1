package domain

import "time"

// User mirrors the "user" table in migrations/000001_init.up.sql. NIK/KK are
// stored only as AES-256-GCM ciphertext plus an HMAC blind index (Q7); raw
// values never appear in this struct or in API responses.
type User struct {
	ID            string     `db:"id"`
	FoundationID  string     `db:"foundation_id"`
	NIY           string     `db:"niy"`
	Name          string     `db:"name"`
	Email         string     `db:"email"`
	EmailVerified bool       `db:"email_verified"`
	Image         *string    `db:"image"`
	Role          *string    `db:"role"`
	Banned        bool       `db:"banned"`
	BanReason     *string    `db:"ban_reason"`
	BanExpires    *time.Time `db:"ban_expires"`
	Username      *string    `db:"username"`
	RecoveryEmail *string    `db:"recovery_email"`
	BirthPlace    string     `db:"birth_place"`
	BirthDate     time.Time  `db:"birth_date"`
	NIKCiphertext []byte     `db:"nik_ciphertext"`
	NIKBlindIndex []byte     `db:"nik_blind_index"`
	KKCiphertext  []byte     `db:"kk_ciphertext"`
	KKBlindIndex  []byte     `db:"kk_blind_index"`
	PIIKeyVersion int        `db:"pii_key_version"`
	CreatedAt     time.Time  `db:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at"`
	DeletedAt     *time.Time `db:"deleted_at"`
}

// UserView is an explicit projection of "user" for responses. It intentionally
// omits encrypted identifiers and account fields.
type UserView struct {
	ID         string    `db:"id" json:"id"`
	NIY        string    `db:"niy" json:"niy"`
	Name       string    `db:"name" json:"name"`
	BirthPlace string    `db:"birth_place" json:"birth_place,omitempty"`
	BirthDate  time.Time `db:"birth_date" json:"birth_date,omitempty"`
}

// Assignment mirrors the "assignment" table (a user → position record). It is
// not the same concept as RoleAssignment used by PermissionEvaluator.
type Assignment struct {
	ID            string     `db:"id"`
	FoundationID  string     `db:"foundation_id"`
	UserID        string     `db:"user_id"`
	InstitutionID string     `db:"institution_id"`
	PositionID    string     `db:"position_id"`
	ValidFrom     time.Time  `db:"valid_from"`
	ValidUntil    *time.Time `db:"valid_until"`
	CreatedAt     time.Time  `db:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at"`
	DeletedAt     *time.Time `db:"deleted_at"`
}
