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

// UserRepository stores people and placements with parameterized SQL.
// Every tenant-scoped query runs inside a transaction with SetTenant.
type UserRepository struct {
	manager *Manager
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{manager: NewManager(pool)}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		email := user.Email
		if email == "" {
			email = user.NIY + "@" + user.FoundationID + ".users.invalid"
		}
		keyVersion := user.PIIKeyVersion
		if keyVersion < 1 {
			keyVersion = 1
		}
		var err error
		if hasColumn(ctx, tx, "user", "pii_key_version") {
			_, err = tx.Exec(ctx, `
				INSERT INTO "user" (id, foundation_id, niy, name, email, username,
				                    birth_place, birth_date, nik_ciphertext, nik_blind_index,
				                    kk_ciphertext, kk_blind_index, pii_key_version, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, now())`,
				user.ID, user.FoundationID, user.NIY, user.Name, email, user.NIY,
				user.BirthPlace, user.BirthDate,
				user.NIKCiphertext, user.NIKBlindIndex,
				user.KKCiphertext, user.KKBlindIndex, keyVersion)
		} else {
			_, err = tx.Exec(ctx, `
				INSERT INTO "user" (id, foundation_id, niy, name, email, username,
				                    birth_place, birth_date, nik_ciphertext, nik_blind_index,
				                    kk_ciphertext, kk_blind_index, updated_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, now())`,
				user.ID, user.FoundationID, user.NIY, user.Name, email, user.NIY,
				user.BirthPlace, user.BirthDate,
				user.NIKCiphertext, user.NIKBlindIndex,
				user.KKCiphertext, user.KKBlindIndex)
		}
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return err
	})
}

func (r *UserRepository) CountByFoundation(ctx context.Context) (int, error) {
	count := 0
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM "user" WHERE deleted_at IS NULL`).Scan(&count)
	})
	return count, err
}

func (r *UserRepository) FindByNIKIndex(ctx context.Context, blindIndex []byte) (*domain.User, error) {
	var user domain.User
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT id, foundation_id, niy, name, birth_place, birth_date
			FROM "user" WHERE nik_blind_index = $1 AND deleted_at IS NULL`, blindIndex).
			Scan(&user.ID, &user.FoundationID, &user.NIY, &user.Name, &user.BirthPlace, &user.BirthDate)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &user, err
}

func (r *UserRepository) FindByNIY(ctx context.Context, niy string) (*domain.User, error) {
	var user domain.User
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT id, foundation_id, niy, name, birth_place, birth_date
			FROM "user" WHERE niy = $1 AND deleted_at IS NULL`, niy).
			Scan(&user.ID, &user.FoundationID, &user.NIY, &user.Name, &user.BirthPlace, &user.BirthDate)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &user, err
}

// FindRoleByID resolves the canonical role of an active, unbanned user inside the tenant in ctx.
func (r *UserRepository) FindRoleByID(ctx context.Context, userID string) (string, error) {
	var role string
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT COALESCE(role, '') FROM "user"
			WHERE id = $1
			  AND deleted_at IS NULL
			  AND (banned IS NOT TRUE OR (ban_expires IS NOT NULL AND ban_expires <= now()))`, userID).Scan(&role)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return role, err
}

// HasActiveMembership verifies userID exists in the ctx foundation, is not
// deleted or currently banned, has a canonical role, and—when assignment rows
// exist for that user in the foundation—holds at least one currently active
// assignment.
func (r *UserRepository) HasActiveMembership(ctx context.Context, userID string) (bool, error) {
	var active bool
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var role string
		err := tx.QueryRow(ctx, `
			SELECT COALESCE(role, '') FROM "user"
			WHERE id = $1
			  AND deleted_at IS NULL
			  AND (banned IS NOT TRUE OR (ban_expires IS NOT NULL AND ban_expires <= now()))`, userID).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) {
			active = false
			return nil
		}
		if err != nil {
			return err
		}
		if !domain.IsCanonicalRole(role) {
			active = false
			return nil
		}

		var totalAssignments, activeAssignments int
		if err := tx.QueryRow(ctx, `
			SELECT
				COUNT(*),
				COUNT(*) FILTER (
					WHERE deleted_at IS NULL
					  AND valid_from <= $2::date
					  AND (valid_until IS NULL OR valid_until >= $2::date)
				)
			FROM assignment
			WHERE user_id = $1`, userID, time.Now()).Scan(&totalAssignments, &activeAssignments); err != nil {
			return err
		}
		if totalAssignments > 0 {
			active = activeAssignments > 0
			return nil
		}
		active = true
		return nil
	})
	return active, err
}

func (r *UserRepository) List(ctx context.Context) ([]domain.UserView, error) {
	var result []domain.UserView
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, niy, name, birth_place, birth_date
			FROM "user" WHERE deleted_at IS NULL ORDER BY niy`)
		if err != nil {
			return err
		}
		result, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.UserView, error) {
			var view domain.UserView
			var birthPlace sql.NullString
			var birthDate sql.NullTime
			if err := row.Scan(&view.ID, &view.NIY, &view.Name, &birthPlace, &birthDate); err != nil {
				return domain.UserView{}, err
			}
			// Both birth columns are nullable; NULL leaves the projection's zero value.
			view.BirthPlace, view.BirthDate = birthPlace.String, birthDate.Time
			return view, nil
		})
		return err
	})
	return result, err
}

func (r *UserRepository) CreateAssignment(ctx context.Context, assignment *domain.Assignment) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO assignment (id, foundation_id, user_id, institution_id, position_id, valid_from, valid_until, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, now())`,
			assignment.ID, assignment.FoundationID, assignment.UserID,
			assignment.InstitutionID, assignment.PositionID, assignment.ValidFrom, assignment.ValidUntil)
		return err
	})
}

func (r *UserRepository) FindActiveAssignment(ctx context.Context, userID string) (*domain.Assignment, error) {
	var assignment domain.Assignment
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT id, foundation_id, user_id, institution_id, position_id, valid_from, valid_until
			FROM assignment
			WHERE user_id = $1 AND deleted_at IS NULL
			  AND valid_from <= $2::date
			  AND (valid_until IS NULL OR valid_until >= $2::date)
			ORDER BY valid_from DESC LIMIT 1`, userID, time.Now()).
			Scan(&assignment.ID, &assignment.FoundationID, &assignment.UserID,
				&assignment.InstitutionID, &assignment.PositionID, &assignment.ValidFrom, &assignment.ValidUntil)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &assignment, err
}

func (r *UserRepository) ListActiveAssignments(ctx context.Context, userID string) ([]domain.Assignment, error) {
	var out []domain.Assignment
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, foundation_id, user_id, institution_id, position_id, valid_from, valid_until, created_at, updated_at, deleted_at
			FROM assignment
			WHERE user_id = $1
			  AND deleted_at IS NULL
			  AND valid_from <= $2::date
			  AND (valid_until IS NULL OR valid_until >= $2::date)
			ORDER BY valid_from DESC, id ASC`, userID, time.Now())
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByName[domain.Assignment])
		return err
	})
	return out, err
}
