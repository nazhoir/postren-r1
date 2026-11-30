package domain

import "time"

// Account mirrors the "account" table in migrations/000001_init.up.sql.
// PasswordHash holds an Argon2id hash in the physical "password" column.
type Account struct {
	ID                    string     `db:"id"`
	AccountID             string     `db:"account_id"`
	ProviderID            string     `db:"provider_id"`
	UserID                string     `db:"user_id"`
	FoundationID          string     `db:"foundation_id"`
	AccessToken           *string    `db:"access_token"`
	RefreshToken          *string    `db:"refresh_token"`
	IDToken               *string    `db:"id_token"`
	AccessTokenExpiresAt  *time.Time `db:"access_token_expires_at"`
	RefreshTokenExpiresAt *time.Time `db:"refresh_token_expires_at"`
	Scope                 *string    `db:"scope"`
	PasswordHash          string     `db:"password"`
	MustChangePassword    bool       `db:"must_change_password"`
	FailedAttempts        int        `db:"failed_attempts"`
	FirstFailureAt        *time.Time `db:"first_failure_at"`
	LockedUntil           *time.Time `db:"locked_until"`
	TwoFAEnabled          bool       `db:"two_fa_enabled"`
	ClaimedAt             *time.Time `db:"claimed_at"`
	Status                string     `db:"status"`
	CreatedAt             time.Time  `db:"created_at"`
	UpdatedAt             time.Time  `db:"updated_at"`
	DeletedAt             *time.Time `db:"deleted_at"`
}

// LoginAccount is an explicit projection joining account with user.niy and
// user.email. It is not a table.
type LoginAccount struct {
	Account
	NIY           string
	Email         string
	Role          string
	EmailVerified bool
}

func (a *LoginAccount) IsLocked(now time.Time) bool {
	return a.LockedUntil != nil && now.Before(*a.LockedUntil)
}

func (a *LoginAccount) ClearLockout() {
	a.FailedAttempts = 0
	a.FirstFailureAt = nil
	a.LockedUntil = nil
}
