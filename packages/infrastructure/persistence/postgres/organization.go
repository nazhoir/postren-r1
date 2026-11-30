package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

// OrganizationRepository stores the foundation tree with all queries
// parameterized. Institution access is filtered by RLS through SetTenant.
type OrganizationRepository struct {
	manager *Manager
}

func NewOrganizationRepository(pool *pgxpool.Pool) *OrganizationRepository {
	return &OrganizationRepository{manager: NewManager(pool)}
}

func (r *OrganizationRepository) CreateFoundation(ctx context.Context, foundation *domain.Foundation) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`INSERT INTO foundation (id, name, subdomain, updated_at) VALUES ($1, $2, $3, now())`,
			foundation.ID, foundation.Name, foundation.Subdomain)
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return err
	})
}

func (r *OrganizationRepository) FindFoundationBySubdomain(ctx context.Context, subdomain string) (*domain.Foundation, error) {
	var foundation domain.Foundation
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`SELECT id, name, subdomain FROM foundation WHERE subdomain = $1 AND deleted_at IS NULL`,
			subdomain).Scan(&foundation.ID, &foundation.Name, &foundation.Subdomain)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &foundation, err
}

func (r *OrganizationRepository) FindFoundationByID(ctx context.Context, id string) (*domain.Foundation, error) {
	var foundation domain.Foundation
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`SELECT id, name, subdomain FROM foundation WHERE id = $1 AND deleted_at IS NULL`,
			id).Scan(&foundation.ID, &foundation.Name, &foundation.Subdomain)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &foundation, err
}

func (r *OrganizationRepository) CreateInstitution(ctx context.Context, institution *domain.Institution) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO institution (id, foundation_id, name, type, education_level, updated_at)
			 VALUES ($1, $2, $3, $4, $5, now())`,
			institution.ID, institution.FoundationID, institution.Name, institution.Type, institution.EducationLevel)
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return err
	})
}

func (r *OrganizationRepository) ListInstitutions(ctx context.Context) ([]domain.Institution, error) {
	var result []domain.Institution
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, foundation_id, name, type, education_level, created_at, updated_at, deleted_at
			FROM institution WHERE deleted_at IS NULL`)
		if err != nil {
			return err
		}
		result, err = pgx.CollectRows(rows, pgx.RowToStructByName[domain.Institution])
		return err
	})
	return result, err
}

func (r *OrganizationRepository) CreatePosition(ctx context.Context, position *domain.Position) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO position (id, foundation_id, name, updated_at) VALUES ($1, $2, $3, now())`,
			position.ID, position.FoundationID, position.Name)
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return err
	})
}

func (r *OrganizationRepository) ListPositions(ctx context.Context) ([]domain.Position, error) {
	var out []domain.Position
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT id, foundation_id, name, COALESCE(parent_id, '') AS parent_id, created_at, updated_at, deleted_at
			FROM position WHERE deleted_at IS NULL ORDER BY name`)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowToStructByName[domain.Position])
		return err
	})
	return out, err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
