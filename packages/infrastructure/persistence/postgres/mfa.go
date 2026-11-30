package postgres

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/infrastructure/security"
)

// MFARepository stores TOTP secrets encrypted with the existing PII key;
// the plaintext secret is returned only at enrollment.
type MFARepository struct {
	manager   *Manager
	protector *security.PIIProtector
}

func NewMFARepository(pool *pgxpool.Pool, protector *security.PIIProtector) *MFARepository {
	return &MFARepository{manager: NewManager(pool), protector: protector}
}

func (r *MFARepository) Save(ctx context.Context, foundationID, userID, secret string) error {
	if r.protector == nil {
		return errors.New("mfa repository: PII protector is required")
	}
	ciphertext, _, err := r.protector.Protect(secret)
	if err != nil {
		return err
	}
	encoded := base64.StdEncoding.EncodeToString(ciphertext)
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE account SET mfa_secret = $1, updated_at = now()
			WHERE user_id = $2 AND foundation_id = $3 AND deleted_at IS NULL`, encoded, userID, foundationID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return nil
	})
}

func (r *MFARepository) Enable(ctx context.Context, foundationID, userID string) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE account SET two_fa_enabled = true, updated_at = now()
			WHERE user_id = $1 AND foundation_id = $2 AND deleted_at IS NULL`, userID, foundationID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return nil
	})
}

func (r *MFARepository) Load(ctx context.Context, foundationID, userID string) (string, error) {
	var encoded sql.NullString
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT mfa_secret FROM account
			WHERE user_id = $1 AND foundation_id = $2 AND deleted_at IS NULL`, userID, foundationID).Scan(&encoded)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	if err != nil {
		return "", err
	}
	if !encoded.Valid || encoded.String == "" {
		return "", nil
	}
	ciphertext, err := base64.StdEncoding.DecodeString(encoded.String)
	if err != nil {
		return "", err
	}
	return r.protector.Decrypt(ciphertext)
}
