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
}

func NewTokenService(store TokenStore, now Clock) *TokenService {
	if now == nil {
		now = time.Now
	}
	return &TokenService{store: store, now: now}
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
	if revoker, ok := s.store.(TokenRevoker); ok {
		if err := revoker.Revoke(ctx, id); err != nil {
			return nil, err
		}
		token, err := s.store.FindByID(ctx, id)
		if err != nil {
			return &domain.APIToken{ID: id, RevokedAt: s.now()}, nil
		}
		if token.RevokedAt.IsZero() {
			token.RevokedAt = s.now()
		}
		return token, nil
	}
	token, err := s.store.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if token.RevokedAt.IsZero() {
		token.RevokedAt = s.now()
		if err := s.store.Save(ctx, token); err != nil {
			return nil, err
		}
	}
	return token, nil
}

// HashToken hashes the raw value exactly as stored by the service.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
