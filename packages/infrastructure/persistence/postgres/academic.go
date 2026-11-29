package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

// AcademicRepository stores academic structure with parameterized SQL and RLS.
type AcademicRepository struct {
	manager *Manager
}

func NewAcademicRepository(pool *pgxpool.Pool) *AcademicRepository {
	return &AcademicRepository{manager: NewManager(pool)}
}

func (r *AcademicRepository) CreateAcademicYear(ctx context.Context, year *domain.AcademicYear) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO academic_year (id, foundation_id, institution_id, name, active, updated_at)
			VALUES ($1, $2, $3, $4, $5, now())`,
			year.ID, year.FoundationID, year.InstitutionID, year.Name, year.Active)
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return err
	})
}

func (r *AcademicRepository) ListAcademicYears(ctx context.Context, institutionID string) ([]domain.AcademicYear, error) {
	var out []domain.AcademicYear
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, foundation_id, institution_id, name, active
			FROM academic_year WHERE institution_id = $1 AND deleted_at IS NULL ORDER BY name`, institutionID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var year domain.AcademicYear
			if err := rows.Scan(&year.ID, &year.FoundationID, &year.InstitutionID, &year.Name, &year.Active); err != nil {
				return err
			}
			out = append(out, year)
		}
		return rows.Err()
	})
	return out, err
}

// SetActiveAcademicYear deactivates every other active year of the institution
// before activating the target, so the partial unique index never sees two
// active rows at once.
func (r *AcademicRepository) SetActiveAcademicYear(ctx context.Context, institutionID, yearID string) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var found bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM academic_year
				WHERE id = $1 AND institution_id = $2 AND deleted_at IS NULL)`, yearID, institutionID).Scan(&found); err != nil {
			return err
		}
		if !found {
			return domain.ErrNotFound
		}
		if _, err := tx.Exec(ctx, `
			UPDATE academic_year SET active = false, updated_at = now()
			WHERE institution_id = $1 AND active AND deleted_at IS NULL AND id <> $2`, institutionID, yearID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE academic_year SET active = true, updated_at = now()
			WHERE id = $1 AND institution_id = $2 AND deleted_at IS NULL`, yearID, institutionID)
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return err
	})
}

func (r *AcademicRepository) CreateClassroom(ctx context.Context, classroom *domain.Classroom) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO classroom (id, foundation_id, institution_id, academic_year_id, name, capacity, homeroom_teacher_id, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, now())`,
			classroom.ID, classroom.FoundationID, classroom.InstitutionID,
			classroom.AcademicYearID, classroom.Name, classroom.Capacity,
			nullIfEmpty(classroom.HomeroomTeacherID))
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return err
	})
}

func (r *AcademicRepository) CreateSubject(ctx context.Context, subject *domain.Subject) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO subject (id, foundation_id, institution_id, name, passing_score, weight, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, now())`,
			subject.ID, subject.FoundationID, subject.InstitutionID,
			subject.Name, subject.PassingScore, subject.Weight)
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return err
	})
}

func (r *AcademicRepository) CreateMajor(ctx context.Context, major *domain.Major) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO major (id, foundation_id, institution_id, name, quota, active, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, now())`,
			major.ID, major.FoundationID, major.InstitutionID, major.Name, major.Quota, major.Active)
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return err
	})
}

func (r *AcademicRepository) ListMajors(ctx context.Context, institutionID string) ([]domain.Major, error) {
	var out []domain.Major
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, foundation_id, institution_id, name, quota, active
			FROM major WHERE institution_id = $1 AND deleted_at IS NULL ORDER BY name`, institutionID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var major domain.Major
			if err := rows.Scan(&major.ID, &major.FoundationID, &major.InstitutionID, &major.Name, &major.Quota, &major.Active); err != nil {
				return err
			}
			out = append(out, major)
		}
		return rows.Err()
	})
	return out, err
}
