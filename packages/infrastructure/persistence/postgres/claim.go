package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

// VerificationRepository implements application.VerificationStore over the
// verification table. A code is consumed by one atomic DELETE ... RETURNING
// statement, so two concurrent claims cannot both redeem the same row.
type VerificationRepository struct {
	manager *Manager
}

func NewVerificationRepository(pool *pgxpool.Pool) *VerificationRepository {
	return &VerificationRepository{manager: NewManager(pool)}
}

func (r *VerificationRepository) Find(ctx context.Context, foundationID, code string, now time.Time) (string, error) {
	var value string
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT value FROM verification
			WHERE identifier = $1 AND foundation_id = $2 AND expires_at > $3
			ORDER BY created_at, id
			LIMIT 1`, code, foundationID, now).Scan(&value)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return value, err
}

func (r *VerificationRepository) Consume(ctx context.Context, foundationID, code string, now time.Time) (string, error) {
	var value string
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			WITH picked AS (
				SELECT id FROM verification
				WHERE identifier = $1 AND foundation_id = $2 AND expires_at > $3
				ORDER BY created_at, id
				LIMIT 1
				FOR UPDATE SKIP LOCKED
			)
			DELETE FROM verification v USING picked
			WHERE v.id = picked.id
			RETURNING v.value`, code, foundationID, now).Scan(&value)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return value, err
}

// ClaimUserRepository implements application.UserLookup. Unlike the general
// user repository, it projects the NIK blind index needed to verify a claim.
type ClaimUserRepository struct {
	manager *Manager
}

func NewClaimUserRepository(pool *pgxpool.Pool) *ClaimUserRepository {
	return &ClaimUserRepository{manager: NewManager(pool)}
}

func (r *ClaimUserRepository) FindByNIY(ctx context.Context, niy string) (*domain.User, error) {
	var user domain.User
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `
			SELECT id, foundation_id, niy, name, birth_place, birth_date, nik_blind_index
			FROM "user" WHERE niy = $1 AND deleted_at IS NULL`, niy).
			Scan(&user.ID, &user.FoundationID, &user.NIY, &user.Name, &user.BirthPlace, &user.BirthDate, &user.NIKBlindIndex)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &user, err
}

// CredentialRepository implements application.AccountStore plus
// application.CredentialSaver. AccountRepository.Save only maintains lockout
// state; claim and password changes go through SaveCredential instead.
type CredentialRepository struct {
	*AccountRepository
}

func NewCredentialRepository(pool *pgxpool.Pool) *CredentialRepository {
	return &CredentialRepository{AccountRepository: NewAccountRepository(pool)}
}

func (r *CredentialRepository) SaveCredential(ctx context.Context, account *domain.LoginAccount) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE account SET password = $1, must_change_password = $2,
			                   claimed_at = $3, status = $4, updated_at = now()
			WHERE id = $5`,
			account.PasswordHash, account.MustChangePassword, account.ClaimedAt,
			account.Status, account.ID)
		return err
	})
}
