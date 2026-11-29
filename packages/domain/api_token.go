package domain

import "time"

// APIToken mirrors the api_token table. Only its SHA-256 hash is persisted;
// the raw value is shown to the client once at creation.
type APIToken struct {
	ID           string    `db:"id"`
	FoundationID string    `db:"foundation_id"`
	UserID       string    `db:"user_id"`
	Hash         string    `db:"hash"`
	CreatedAt    time.Time `db:"created_at"`
	ExpiresAt    time.Time `db:"expires_at"`
	RevokedAt    time.Time `db:"revoked_at"`
}

func (t *APIToken) IsExpired(now time.Time) bool {
	return !t.ExpiresAt.IsZero() && !now.Before(t.ExpiresAt)
}

func (t *APIToken) IsRevoked() bool { return !t.RevokedAt.IsZero() }
