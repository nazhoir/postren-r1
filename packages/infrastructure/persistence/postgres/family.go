package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

// FamilyRepository implements application.FamilyStore against the 000010
// guardian_student and classroom_enrollment tables. All queries run inside a
// transaction with SetTenant so PostgreSQL RLS enforces the tenant boundary.
type FamilyRepository struct {
	manager *Manager
}

func NewFamilyRepository(pool *pgxpool.Pool) *FamilyRepository {
	return &FamilyRepository{manager: NewManager(pool)}
}

func (r *FamilyRepository) Link(ctx context.Context, link *domain.GuardianLink) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO guardian_student (id, foundation_id, guardian_user_id, student_user_id,
			                              relationship, is_primary, is_emergency_contact, is_cost_bearer,
			                              created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			link.ID, link.FoundationID, link.GuardianUserID, link.StudentUserID,
			link.Relationship, link.Primary, link.EmergencyContact, link.CostBearer,
			link.CreatedAt, link.UpdatedAt)
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return err
	})
}

func (r *FamilyRepository) ListByGuardian(ctx context.Context, guardianUserID string) ([]domain.GuardianLink, error) {
	var links []domain.GuardianLink
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, foundation_id, guardian_user_id, student_user_id,
			       relationship, is_primary, is_emergency_contact, is_cost_bearer,
			       created_at, updated_at, deleted_at
			FROM guardian_student
			WHERE guardian_user_id = $1 AND deleted_at IS NULL
			ORDER BY created_at, id`, guardianUserID)
		if err != nil {
			return err
		}
		links, err = pgx.CollectRows(rows, pgx.RowToStructByName[domain.GuardianLink])
		return err
	})
	return links, err
}

// ListEnrollmentHistory never updates a row: classroom_enrollment is
// append-only, so a new placement or a transfer adds a new record.
func (r *FamilyRepository) ListEnrollmentHistory(ctx context.Context, studentUserID string) ([]domain.EnrollmentRecord, error) {
	var records []domain.EnrollmentRecord
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, foundation_id, classroom_id, student_user_id,
			       academic_year_id, major_id, status, enrolled_at, left_at,
			       created_at, updated_at, deleted_at
			FROM classroom_enrollment
			WHERE student_user_id = $1 AND deleted_at IS NULL
			ORDER BY enrolled_at DESC, created_at DESC, id`, studentUserID)
		if err != nil {
			return err
		}
		records, err = pgx.CollectRows(rows, pgx.RowToStructByName[domain.EnrollmentRecord])
		return err
	})
	return records, err
}
