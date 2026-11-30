package postgres

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/application"
	"postren/packages/infrastructure/security"
)

// AuthChallengeRepository stores temporary login challenges. OTP values are
// stored as tenant-scoped HMAC hashes, never as plaintext.
type AuthChallengeRepository struct {
	manager   *Manager
	protector *security.PIIProtector
}

func NewAuthChallengeRepository(pool *pgxpool.Pool, protector *security.PIIProtector) *AuthChallengeRepository {
	return &AuthChallengeRepository{manager: NewManager(pool), protector: protector}
}

func (r *AuthChallengeRepository) otpHash(foundationID, id, code string) string {
	return r.protector.BlindIndexForTenant(foundationID, "auth-otp:"+id, code)
}

func (r *AuthChallengeRepository) Create(ctx context.Context, c *application.AuthChallenge) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO auth_challenge (id, foundation_id, user_id, niy, email, challenge_hash, method, expires_at, attempts, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 0, now())`,
			c.ID, c.FoundationID, c.UserID, c.NIY, c.Email, c.ChallengeHash, c.Method, c.ExpiresAt)
		return err
	})
}

func (r *AuthChallengeRepository) Find(ctx context.Context, foundationID, challengeHash string) (*application.AuthChallenge, error) {
	var c application.AuthChallenge
	var consumed, resend sql.NullTime
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT id, foundation_id, user_id, niy, email, method, expires_at, resend_at, attempts, consumed_at
			FROM auth_challenge WHERE challenge_hash = $1 AND foundation_id = $2`, challengeHash, foundationID).
			Scan(&c.ID, &c.FoundationID, &c.UserID, &c.NIY, &c.Email, &c.Method, &c.ExpiresAt, &resend, &c.Attempts, &consumed)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, application.ErrChallengeInvalid
	}
	if err != nil {
		return nil, err
	}
	if consumed.Valid {
		t := consumed.Time
		c.ConsumedAt = &t
	}
	if resend.Valid {
		c.ResendAt = resend.Time
	}
	return &c, nil
}

func (r *AuthChallengeRepository) InvalidateUser(ctx context.Context, foundationID, userID string, now time.Time) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE auth_challenge SET consumed_at = $3, updated_at = now()
			WHERE foundation_id = $1 AND user_id = $2 AND consumed_at IS NULL`, foundationID, userID, now)
		return err
	})
}

func (r *AuthChallengeRepository) SetOTP(ctx context.Context, id, code string, expiresAt, resendAt time.Time) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var foundationID string
		if err := tx.QueryRow(ctx, `SELECT foundation_id FROM auth_challenge WHERE id = $1`, id).Scan(&foundationID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE auth_challenge
			SET otp_hash = $2, otp_expires_at = $3, resend_at = $4, attempts = 0, updated_at = now()
			WHERE id = $1`, id, r.otpHash(foundationID, id, code), expiresAt, resendAt)
		return err
	})
}

func (r *AuthChallengeRepository) ConsumeOTP(ctx context.Context, id, code string, now time.Time) (bool, error) {
	valid := false
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var foundationID, otpHash string
		var otpExpires time.Time
		var attempts int
		if err := tx.QueryRow(ctx, `
			SELECT foundation_id, otp_hash, otp_expires_at, attempts
			FROM auth_challenge WHERE id = $1 AND consumed_at IS NULL FOR UPDATE`, id).
			Scan(&foundationID, &otpHash, &otpExpires, &attempts); err != nil {
			return err
		}
		if attempts >= 5 || !now.Before(otpExpires) {
			_, err := tx.Exec(ctx, `UPDATE auth_challenge SET attempts = attempts + 1 WHERE id = $1`, id)
			return err
		}
		valid = subtle.ConstantTimeCompare([]byte(otpHash), []byte(r.otpHash(foundationID, id, code))) == 1
		if valid {
			_, err := tx.Exec(ctx, `UPDATE auth_challenge SET consumed_at = $2, updated_at = now() WHERE id = $1`, id, now)
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE auth_challenge SET attempts = attempts + 1, updated_at = now() WHERE id = $1`, id)
		return err
	})
	return valid, err
}

func (r *AuthChallengeRepository) Attempt(ctx context.Context, id string, now time.Time) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE auth_challenge SET attempts = attempts + 1, updated_at = now() WHERE id = $1`, id)
		return err
	})
}

func (r *AuthChallengeRepository) Consume(ctx context.Context, id string, now time.Time) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE auth_challenge SET consumed_at = $2, updated_at = now() WHERE id = $1 AND consumed_at IS NULL`, id, now)
		return err
	})
}
