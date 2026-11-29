package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"postren/packages/domain"
)

type memoryTokens struct {
	byHash map[string]*domain.APIToken
	byID   map[string]*domain.APIToken
}

func newMemoryTokens() *memoryTokens {
	return &memoryTokens{byHash: map[string]*domain.APIToken{}, byID: map[string]*domain.APIToken{}}
}

func (m *memoryTokens) Save(_ context.Context, token *domain.APIToken) error {
	copy := *token
	m.byHash[copy.Hash] = &copy
	m.byID[copy.ID] = &copy
	return nil
}

func (m *memoryTokens) FindByHash(_ context.Context, hash string) (*domain.APIToken, error) {
	token, ok := m.byHash[hash]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copy := *token
	return &copy, nil
}

func (m *memoryTokens) FindByID(_ context.Context, id string) (*domain.APIToken, error) {
	token, ok := m.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copy := *token
	return &copy, nil
}

func newTokenFixture() (*TokenService, *memoryTokens, *time.Time) {
	now := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	clock := &now
	store := newMemoryTokens()
	return NewTokenService(store, func() time.Time { return *clock }), store, clock
}

func TestIssueVerify(t *testing.T) {
	svc, store, _ := newTokenFixture()
	raw, token, err := svc.Issue(context.Background(), "user-1", "foundation-1", time.Hour)
	if err != nil || raw == "" || token.Hash == raw {
		t.Fatalf("raw=%q token=%+v err=%v", raw, token, err)
	}
	if len(store.byHash) != 1 {
		t.Fatalf("stored %d tokens, want 1", len(store.byHash))
	}
	got, err := svc.Verify(context.Background(), raw)
	if err != nil || got.FoundationID != "foundation-1" {
		t.Fatalf("verify: got=%+v err=%v", got, err)
	}
}

func TestVerifyRejectsUnknown(t *testing.T) {
	svc, _, _ := newTokenFixture()
	if _, err := svc.Verify(context.Background(), "unknown"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("got %v", err)
	}
}

func TestVerifyRejectsExpired(t *testing.T) {
	svc, _, clock := newTokenFixture()
	raw, _, _ := svc.Issue(context.Background(), "user-1", "foundation-1", time.Hour)
	*clock = clock.Add(2 * time.Hour)
	if _, err := svc.Verify(context.Background(), raw); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("got %v", err)
	}
}

func TestRevokeAndRotate(t *testing.T) {
	svc, _, _ := newTokenFixture()
	raw, token, _ := svc.Issue(context.Background(), "user-1", "foundation-1", time.Hour)
	if err := svc.Revoke(context.Background(), token.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Verify(context.Background(), raw); !errors.Is(err, ErrTokenRevoked) {
		t.Fatalf("revoked verify: got %v", err)
	}
	nextRaw, next, err := svc.Rotate(context.Background(), token.ID, time.Hour)
	if err != nil || nextRaw == raw || next.FoundationID != "foundation-1" {
		t.Fatalf("rotate: raw=%q next=%+v err=%v", nextRaw, next, err)
	}
	if _, err := svc.Verify(context.Background(), nextRaw); err != nil {
		t.Fatalf("replacement invalid: %v", err)
	}
}
