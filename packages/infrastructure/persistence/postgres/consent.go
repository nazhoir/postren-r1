package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

// ConsentRepository stores consent decisions and subject data with RLS.
type ConsentRepository struct {
	manager *Manager
}

func NewConsentRepository(pool *pgxpool.Pool) *ConsentRepository {
	return &ConsentRepository{manager: NewManager(pool)}
}

const consentColumns = `id, foundation_id, user_id, purpose, status, actor_id, reason, recorded_at, revoked_at, expires_at`

func scanConsent(row pgx.Row) (*domain.Consent, error) {
	var consent domain.Consent
	var status string
	var actor, reason sql.NullString
	var revoked sql.NullTime
	err := row.Scan(&consent.ID, &consent.FoundationID, &consent.UserID, &consent.Purpose,
		&status, &actor, &reason, &consent.RecordedAt, &revoked, &consent.ExpiresAt)
	if err != nil {
		return nil, err
	}
	consent.Status = domain.ConsentStatus(status)
	consent.ActorID = actor.String
	consent.Reason = reason.String
	if revoked.Valid {
		consent.RevokedAt = revoked.Time
	}
	return &consent, nil
}

func (r *ConsentRepository) Append(ctx context.Context, consent *domain.Consent) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO consent (id, foundation_id, user_id, purpose, status, actor_id, reason, recorded_at, revoked_at, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			consent.ID, consent.FoundationID, consent.UserID, consent.Purpose, string(consent.Status),
			nullIfEmpty(consent.ActorID), nullIfEmpty(consent.Reason),
			consent.RecordedAt, nullIfZero(consent.RevokedAt), consent.ExpiresAt)
		return err
	})
}

func (r *ConsentRepository) Latest(ctx context.Context, userID, purpose string) (*domain.Consent, error) {
	var consent *domain.Consent
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var scanErr error
		consent, scanErr = scanConsent(tx.QueryRow(ctx,
			`SELECT `+consentColumns+` FROM consent WHERE user_id = $1 AND purpose = $2 ORDER BY recorded_at DESC LIMIT 1`,
			userID, purpose))
		return scanErr
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return consent, err
}

func (r *ConsentRepository) ListByUser(ctx context.Context, userID string) ([]domain.Consent, error) {
	var out []domain.Consent
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT `+consentColumns+` FROM consent WHERE user_id = $1 ORDER BY recorded_at DESC`, userID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			consent, err := scanConsent(rows)
			if err != nil {
				return err
			}
			out = append(out, *consent)
		}
		return rows.Err()
	})
	return out, err
}

func (r *ConsentRepository) UserView(ctx context.Context, userID string) (*domain.UserView, error) {
	var view domain.UserView
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx,
			`SELECT id, niy, name, birth_place, birth_date FROM "user" WHERE id = $1 AND deleted_at IS NULL`, userID).
			Scan(&view.ID, &view.NIY, &view.Name, &view.BirthPlace, &view.BirthDate)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &view, err
}

// Anonymize removes subject PII across "user", revokes all sessions, accounts,
// and API tokens, and anonymizes PPDB guardian contact fields in one transaction.
func (r *ConsentRepository) Anonymize(ctx context.Context, userID string) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE "user"
			SET name = 'Anonymized',
			    birth_place = NULL,
			    birth_date = NULL,
			    nik_ciphertext = NULL,
			    nik_blind_index = NULL,
			    kk_ciphertext = NULL,
			    kk_blind_index = NULL,
			    email = 'anonymized-' || id || '@redacted.invalid',
			    username = NULL,
			    recovery_email = NULL,
			    image = NULL,
			    niy = 'ANON-' || id,
			    deleted_at = now(),
			    updated_at = now()
			WHERE id = $1`, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM session WHERE user_id = $1`, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE account
			SET password = NULL,
			    access_token = NULL,
			    refresh_token = NULL,
			    id_token = NULL,
			    status = 'anonymized',
			    deleted_at = now(),
			    updated_at = now()
			WHERE user_id = $1`, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE api_token
			SET revoked_at = now()
			WHERE user_id = $1 AND revoked_at IS NULL`, userID); err != nil {
			return err
		}
		ppdbUpdate := `
			UPDATE ppdb_application
			SET guardian_name = 'Anonymized',
			    guardian_email = 'anonymized@redacted.invalid'
			WHERE user_id = $1`
		if hasColumn(ctx, tx, "ppdb_application", "updated_at") {
			ppdbUpdate = `
				UPDATE ppdb_application
				SET guardian_name = 'Anonymized',
				    guardian_email = 'anonymized@redacted.invalid',
				    updated_at = now()
				WHERE user_id = $1`
		}
		if _, err := tx.Exec(ctx, ppdbUpdate, userID); err != nil {
			return err
		}
		return nil
	})
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullIfZero(value interface{ IsZero() bool }) any {
	if value.IsZero() {
		return nil
	}
	return value
}
