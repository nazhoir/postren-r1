package postgres

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

// HashSessionToken computes the lowercase 64-char SHA-256 hex digest of a raw
// opaque session token. Only the hash is stored in session.token (ADR-005).
func HashSessionToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// AccountRepository implements application.AccountStore over the account and
// user tables. Reads are scoped by RLS through SetTenant.
type AccountRepository struct {
	manager *Manager
}

func NewAccountRepository(pool *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{manager: NewManager(pool)}
}

func (r *AccountRepository) FindByNIY(ctx context.Context, niy string) (*domain.LoginAccount, error) {
	var login domain.LoginAccount
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var firstFailure, locked, claimed sql.NullTime
		var role sql.NullString
		err := tx.QueryRow(ctx, `
			SELECT a.id, a.account_id, a.provider_id, a.user_id, a.foundation_id,
			       a.password, a.must_change_password, a.two_fa_enabled, a.failed_attempts,
			       a.first_failure_at, a.locked_until, a.claimed_at, a.status,
			       u.niy, u.email, u.email_verified, u.role
			FROM account a JOIN "user" u ON u.id = a.user_id
			WHERE u.niy = $1 AND a.deleted_at IS NULL AND u.deleted_at IS NULL
			  AND a.provider_id = 'credential'`, niy).
			Scan(&login.ID, &login.AccountID, &login.ProviderID, &login.UserID, &login.FoundationID,
				&login.PasswordHash, &login.MustChangePassword, &login.TwoFAEnabled, &login.FailedAttempts,
				&firstFailure, &locked, &claimed, &login.Status, &login.NIY, &login.Email, &login.EmailVerified, &role)
		if err != nil {
			return err
		}
		if firstFailure.Valid {
			login.FirstFailureAt = &firstFailure.Time
		}
		if locked.Valid {
			login.LockedUntil = &locked.Time
		}
		if claimed.Valid {
			login.ClaimedAt = &claimed.Time
		}
		if role.Valid {
			login.Role = role.String
		}
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &login, err
}

func (r *AccountRepository) FindByUserID(ctx context.Context, userID string) (*domain.LoginAccount, error) {
	var login domain.LoginAccount
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var firstFailure, locked, claimed sql.NullTime
		var role sql.NullString
		err := tx.QueryRow(ctx, `
			SELECT a.id, a.account_id, a.provider_id, a.user_id, a.foundation_id,
			       a.password, a.must_change_password, a.two_fa_enabled, a.failed_attempts,
			       a.first_failure_at, a.locked_until, a.claimed_at, a.status,
			       u.niy, u.email, u.email_verified, u.role
			FROM account a JOIN "user" u ON u.id = a.user_id
			WHERE u.id = $1 AND a.deleted_at IS NULL AND u.deleted_at IS NULL
			  AND a.provider_id = 'credential'`, userID).
			Scan(&login.ID, &login.AccountID, &login.ProviderID, &login.UserID, &login.FoundationID,
				&login.PasswordHash, &login.MustChangePassword, &login.TwoFAEnabled, &login.FailedAttempts,
				&firstFailure, &locked, &claimed, &login.Status, &login.NIY, &login.Email, &login.EmailVerified, &role)
		if err != nil {
			return err
		}
		if firstFailure.Valid {
			login.FirstFailureAt = &firstFailure.Time
		}
		if locked.Valid {
			login.LockedUntil = &locked.Time
		}
		if claimed.Valid {
			login.ClaimedAt = &claimed.Time
		}
		if role.Valid {
			login.Role = role.String
		}
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &login, err
}

func (r *AccountRepository) Save(ctx context.Context, login *domain.LoginAccount) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE account SET failed_attempts = $1, first_failure_at = $2,
			                   locked_until = $3, updated_at = now()
			WHERE id = $4`,
			login.FailedAttempts, login.FirstFailureAt, login.LockedUntil, login.ID)
		return err
	})
}

// TokenRepository implements application.TokenStore and application.TokenRevoker.
type TokenRepository struct {
	manager *Manager
}

func NewTokenRepository(pool *pgxpool.Pool) *TokenRepository {
	return &TokenRepository{manager: NewManager(pool)}
}

func (r *TokenRepository) Save(ctx context.Context, token *domain.APIToken) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO api_token (id, foundation_id, user_id, hash, created_at, expires_at, revoked_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (id) DO UPDATE SET revoked_at = EXCLUDED.revoked_at`,
			token.ID, token.FoundationID, nullIfEmpty(token.UserID), token.Hash,
			token.CreatedAt, token.ExpiresAt, nullIfZeroTime(token.RevokedAt))
		return err
	})
}

// Revoke marks an active API token as revoked within the active foundation.
func (r *TokenRepository) Revoke(ctx context.Context, id string) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE api_token SET revoked_at = now()
			WHERE id = $1 AND revoked_at IS NULL`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			var exists bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM api_token WHERE id = $1)`, id).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				return domain.ErrNotFound
			}
		}
		return nil
	})
}

func (r *TokenRepository) FindByHash(ctx context.Context, hash string) (*domain.APIToken, error) {
	return r.find(ctx, `hash`, hash)
}

func (r *TokenRepository) FindByID(ctx context.Context, id string) (*domain.APIToken, error) {
	return r.find(ctx, `id`, id)
}

func (r *TokenRepository) find(ctx context.Context, column, value string) (*domain.APIToken, error) {
	var token domain.APIToken
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		query := `SELECT id, foundation_id, COALESCE(user_id, ''), hash, created_at, expires_at, revoked_at FROM api_token WHERE ` + column + ` = $1`
		var revoked sql.NullTime
		err := tx.QueryRow(ctx, query, value).
			Scan(&token.ID, &token.FoundationID, &token.UserID, &token.Hash, &token.CreatedAt, &token.ExpiresAt, &revoked)
		if err != nil {
			return err
		}
		if revoked.Valid {
			token.RevokedAt = revoked.Time
		}
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &token, err
}

// SessionRepository implements application.SessionStore.
// Raw session tokens are returned to the caller for HttpOnly cookies while
// PostgreSQL persists only their SHA-256 hex digest.
type SessionRepository struct {
	manager *Manager
}

func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{manager: NewManager(pool)}
}

func (r *SessionRepository) Create(ctx context.Context, userID string) (string, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return "", err
	}
	rawToken, err := randomToken()
	if err != nil {
		return "", err
	}
	tokenHash := HashSessionToken(rawToken)
	err = r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO session (id, expires_at, token, created_at, updated_at, user_id, foundation_id)
			VALUES ($1, $2, $3, now(), now(), $4, $5)`,
			idV7(), time.Now().Add(12*time.Hour), tokenHash, userID, foundationID)
		return err
	})
	return rawToken, err
}

// CreateImpersonated issues a session for a target user on behalf of an actor.
// Both actor and reason are mandatory and are written to the append-only audit
// log in the same transaction (TM-09).
func (r *SessionRepository) CreateImpersonated(ctx context.Context, userID, actorID, reason string) (string, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return "", err
	}
	if actorID == "" || reason == "" {
		return "", errors.New("impersonation requires an actor and a reason")
	}
	rawToken, err := randomToken()
	if err != nil {
		return "", err
	}
	tokenHash := HashSessionToken(rawToken)
	sessionID := idV7()
	err = r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO session (id, expires_at, token, created_at, updated_at, user_id, foundation_id, impersonated_by)
			VALUES ($1, $2, $3, now(), now(), $4, $5, $6)`,
			sessionID, time.Now().Add(12*time.Hour), tokenHash, userID, foundationID, actorID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO audit_log (id, foundation_id, actor_id, action, entity, entity_id, reason, created_at)
			VALUES ($1, $2, $3, 'session.impersonate', 'session', $4, $5, now())`,
			idV7(), foundationID, actorID, sessionID, reason)
		return err
	})
	return rawToken, err
}

func (r *SessionRepository) Get(ctx context.Context, rawToken string) (string, error) {
	var userID string
	tokenHash := HashSessionToken(rawToken)
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		return tx.QueryRow(ctx,
			`SELECT user_id FROM session WHERE token = $1 AND expires_at > now()`, tokenHash).Scan(&userID)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return userID, err
}

func nullIfZeroTime(value time.Time) any {
	if value.IsZero() {
		return nil
	}
	return value
}
