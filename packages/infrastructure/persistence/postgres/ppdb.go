package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

type PPDBRepository struct {
	manager *Manager
}

func NewPPDBRepository(pool *pgxpool.Pool) *PPDBRepository {
	return &PPDBRepository{manager: NewManager(pool)}
}

func (r *PPDBRepository) Append(ctx context.Context, app *domain.PPDBApplication) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		if hasColumn(ctx, tx, "ppdb_application", "link_token_hash") {
			_, err := tx.Exec(ctx, `
				INSERT INTO ppdb_application (id, foundation_id, user_id, institution_id, major_id,
				                              guardian_name, guardian_email, status, link_token_hash, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
				app.ID, app.FoundationID, app.UserID, app.InstitutionID, nullIfEmpty(app.MajorID),
				app.GuardianName, app.GuardianEmail, app.Status, nullIfEmpty(app.LinkTokenHash), app.CreatedAt)
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO ppdb_application (id, foundation_id, user_id, institution_id, major_id,
			                              guardian_name, guardian_email, status, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			app.ID, app.FoundationID, app.UserID, app.InstitutionID, nullIfEmpty(app.MajorID),
			app.GuardianName, app.GuardianEmail, app.Status, app.CreatedAt)
		return err
	})
}

func (r *PPDBRepository) FindByID(ctx context.Context, id string) (*domain.PPDBApplication, error) {
	var app domain.PPDBApplication
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var majorID, decisionBy, reason, linkHash sql.NullString
		var decided, birthDate sql.NullTime
		var err error
		if hasColumn(ctx, tx, "ppdb_application", "link_token_hash") {
			err = tx.QueryRow(ctx, `
				SELECT p.id, p.foundation_id, p.user_id, p.institution_id, p.major_id,
				       p.guardian_name, p.guardian_email, p.status, p.decision_by,
				       p.decision_reason, p.decided_at, p.link_token_hash, p.created_at,
				       u.birth_date
				FROM ppdb_application p
				LEFT JOIN "user" u ON u.id = p.user_id
				WHERE p.id = $1`, id).
				Scan(&app.ID, &app.FoundationID, &app.UserID, &app.InstitutionID, &majorID,
					&app.GuardianName, &app.GuardianEmail, &app.Status, &decisionBy, &reason,
					&decided, &linkHash, &app.CreatedAt, &birthDate)
		} else {
			err = tx.QueryRow(ctx, `
				SELECT p.id, p.foundation_id, p.user_id, p.institution_id, p.major_id,
				       p.guardian_name, p.guardian_email, p.status, p.decision_by,
				       p.decision_reason, p.decided_at, p.created_at, u.birth_date
				FROM ppdb_application p
				LEFT JOIN "user" u ON u.id = p.user_id
				WHERE p.id = $1`, id).
				Scan(&app.ID, &app.FoundationID, &app.UserID, &app.InstitutionID, &majorID,
					&app.GuardianName, &app.GuardianEmail, &app.Status, &decisionBy, &reason,
					&decided, &app.CreatedAt, &birthDate)
		}
		if err != nil {
			return err
		}
		app.MajorID, app.DecisionBy, app.DecisionReason = majorID.String, decisionBy.String, reason.String
		app.LinkTokenHash = linkHash.String
		if decided.Valid {
			app.DecidedAt = decided.Time
		}
		if birthDate.Valid {
			app.BirthDate = birthDate.Time
		}
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &app, err
}

func (r *PPDBRepository) Decide(ctx context.Context, id, actorID, status, reason string, at time.Time) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE ppdb_application SET status = $1, decision_by = $2, decision_reason = $3, decided_at = $4
			WHERE id = $5`, status, actorID, nullIfEmpty(reason), at, id)
		return err
	})
}
