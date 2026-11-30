package application

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"

	"postren/packages/domain"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrTokenExpired = errors.New("token expired")
	ErrTokenRevoked = errors.New("token revoked")
)

// TokenStore persists token hashes. It must derive the tenant from ctx, never
// from a request body (ADR-005, AC-01-03-03).
type TokenStore interface {
	Save(ctx context.Context, token *domain.APIToken) error
	FindByHash(ctx context.Context, hash string) (*domain.APIToken, error)
	FindByID(ctx context.Context, id string) (*domain.APIToken, error)
}

// TokenRevoker is an optional fast-path for atomic revocation in SQL stores.
type TokenRevoker interface {
	Revoke(ctx context.Context, id string) error
}

// TokenService issues, verifies, rotates and revokes opaque API tokens.
type TokenService struct {
	store TokenStore
	now   Clock
	audit *AuditService
}

func NewTokenService(store TokenStore, now Clock) *TokenService {
	if now == nil {
		now = time.Now
	}
	return &TokenService{store: store, now: now}
}

// WithAudit attaches an AuditService so token issuance and revocation are
// recorded in the append-only audit log without exposing raw tokens or hashes.
func (s *TokenService) WithAudit(audit *AuditService) *TokenService {
	s.audit = audit
	return s
}

func (s *TokenService) recordAudit(ctx context.Context, foundationID, fallbackActor, action, entity, entityID, reason string, before, after any) error {
	if s.audit == nil {
		return nil
	}
	actor := domain.ActorFromContext(ctx)
	if actor == "" {
		actor = fallbackActor
	}
	if actor != "" {
		return s.audit.Record(ctx, foundationID, actor, action, entity, entityID, reason, before, after)
	}
	return s.audit.RecordAnonymous(ctx, foundationID, action, entity, entityID, reason, before, after)
}

// Issue returns the raw token once and stores only its hash.
func (s *TokenService) Issue(ctx context.Context, userID, foundationID string, ttl time.Duration) (string, *domain.APIToken, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return "", nil, err
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	now := s.now()
	token := &domain.APIToken{
		ID:           id.String(),
		FoundationID: foundationID,
		UserID:       userID,
		Hash:         HashToken(raw),
		CreatedAt:    now,
		ExpiresAt:    now.Add(ttl),
	}
	if err := s.store.Save(ctx, token); err != nil {
		return "", nil, err
	}
	if err := s.recordAudit(ctx, foundationID, userID, "api_token.issue", "api_token", token.ID, "token issued", nil, map[string]any{
		"user_id":    token.UserID,
		"expires_at": token.ExpiresAt,
	}); err != nil {
		return "", nil, err
	}
	return raw, token, nil
}

// Verify resolves a raw token without ever accepting a foundation id from input.
func (s *TokenService) Verify(ctx context.Context, raw string) (*domain.APIToken, error) {
	token, err := s.store.FindByHash(ctx, HashToken(raw))
	if errors.Is(err, domain.ErrNotFound) {
		return nil, ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}
	if token.IsRevoked() {
		return nil, ErrTokenRevoked
	}
	if token.IsExpired(s.now()) {
		return nil, ErrTokenExpired
	}
	return token, nil
}

// Rotate revokes the old token and issues a replacement for the same foundation.
func (s *TokenService) Rotate(ctx context.Context, id string, ttl time.Duration) (string, *domain.APIToken, error) {
	stored, err := s.store.FindByID(ctx, id)
	if err != nil {
		return "", nil, err
	}
	stored.RevokedAt = s.now()
	if err := s.store.Save(ctx, stored); err != nil {
		return "", nil, err
	}
	return s.Issue(ctx, stored.UserID, stored.FoundationID, ttl)
}

// Revoke marks a token as revoked without deleting its audit trail.
func (s *TokenService) Revoke(ctx context.Context, id string) error {
	_, err := s.RevokeWithReceipt(ctx, id)
	return err
}

// RevokeWithReceipt marks a token as revoked and returns the updated token record.
func (s *TokenService) RevokeWithReceipt(ctx context.Context, id string) (*domain.APIToken, error) {
	var token *domain.APIToken
	if revoker, ok := s.store.(TokenRevoker); ok {
		if err := revoker.Revoke(ctx, id); err != nil {
			return nil, err
		}
		found, err := s.store.FindByID(ctx, id)
		if err != nil {
			token = &domain.APIToken{ID: id, RevokedAt: s.now()}
		} else {
			token = found
			if token.RevokedAt.IsZero() {
				token.RevokedAt = s.now()
			}
		}
	} else {
		found, err := s.store.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		token = found
		if token.RevokedAt.IsZero() {
			token.RevokedAt = s.now()
			if err := s.store.Save(ctx, token); err != nil {
				return nil, err
			}
		}
	}
	if s.audit != nil {
		foundationID := token.FoundationID
		if foundationID == "" {
			if tid, err := domain.TenantFromContext(ctx); err == nil {
				foundationID = tid
			}
		}
		if foundationID != "" {
			if err := s.recordAudit(ctx, foundationID, token.UserID, "api_token.revoke", "api_token", token.ID, "token revoked", nil, map[string]any{
				"revoked_at": token.RevokedAt,
			}); err != nil {
				return nil, err
			}
		}
	}
	return token, nil
}

// HashToken hashes the raw value exactly as stored by the service.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
