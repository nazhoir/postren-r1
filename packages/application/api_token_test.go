package application

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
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

type fastPathRevokerStore struct {
	*memoryTokens
	findAfterRevokeErr error
}

func (f *fastPathRevokerStore) Revoke(_ context.Context, id string) error {
	if tok, ok := f.byID[id]; ok {
		tok.RevokedAt = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	}
	return nil
}

func (f *fastPathRevokerStore) FindByID(ctx context.Context, id string) (*domain.APIToken, error) {
	if f.findAfterRevokeErr != nil {
		return nil, f.findAfterRevokeErr
	}
	return f.memoryTokens.FindByID(ctx, id)
}

func TestTokenService_Issue_Audit(t *testing.T) {
	auditErr := errors.New("audit store unavailable")

	tests := []struct {
		name      string
		ctx       context.Context
		userID    string
		auditErr  error
		wantActor string
		wantErr   error
	}{
		{
			name:      "uses actor from context",
			ctx:       domain.WithActor(context.Background(), "admin-1"),
			userID:    "user-1",
			wantActor: "admin-1",
		},
		{
			name:      "falls back to userID when actor absent",
			ctx:       context.Background(),
			userID:    "user-1",
			wantActor: "user-1",
		},
		{
			name:      "falls back to anonymous when actor and userID absent",
			ctx:       context.Background(),
			userID:    "",
			wantActor: "",
		},
		{
			name:     "propagates audit store failure",
			ctx:      domain.WithActor(context.Background(), "admin-1"),
			userID:   "user-1",
			auditErr: auditErr,
			wantErr:  auditErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			svc, _, _ := newTokenFixture()
			auditStore := &recordingAuditStore{err: tt.auditErr}
			svc.WithAudit(NewAuditService(auditStore, nil))

			raw, token, err := svc.Issue(tt.ctx, tt.userID, "foundation-1", time.Hour)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if raw != "" || token != nil {
					t.Fatalf("got raw=%q token=%+v on error, want empty", raw, token)
				}
				return
			}
			if len(auditStore.entries) != 1 {
				t.Fatalf("audit entries = %d, want 1", len(auditStore.entries))
			}
			entry := auditStore.entries[0]
			if entry.FoundationID != "foundation-1" || entry.ActorID != tt.wantActor ||
				entry.Action != "api_token.issue" || entry.Entity != "api_token" ||
				entry.EntityID != token.ID || entry.Reason != "token issued" ||
				entry.Before != nil {
				t.Fatalf("unexpected audit entry: %+v", entry)
			}
			afterStr := string(entry.After)
			if strings.Contains(afterStr, raw) {
				t.Fatalf("audit After leaked raw token: %s", afterStr)
			}
			if strings.Contains(afterStr, token.Hash) {
				t.Fatalf("audit After leaked token hash: %s", afterStr)
			}
			var after map[string]any
			if err := json.Unmarshal(entry.After, &after); err != nil {
				t.Fatalf("unmarshal after: %v", err)
			}
			if after["user_id"] != tt.userID || after["expires_at"] == nil {
				t.Fatalf("after = %+v, want user_id and expires_at", after)
			}
		})
	}
}

func TestTokenService_RevokeWithReceipt_Audit(t *testing.T) {
	auditErr := errors.New("audit store unavailable")

	tests := []struct {
		name         string
		ctx          context.Context
		useFastPath  bool
		findAfterErr error
		auditErr     error
		wantActor    string
		wantEntries  int
		wantErr      error
	}{
		{
			name:        "records revoke with actor from context",
			ctx:         domain.WithActor(context.Background(), "admin-1"),
			wantActor:   "admin-1",
			wantEntries: 1,
		},
		{
			name:        "falls back to token userID when actor absent",
			ctx:         context.Background(),
			wantActor:   "user-1",
			wantEntries: 1,
		},
		{
			name:         "fast-path revoker falls back to tenant from context",
			ctx:          domain.WithTenant(context.Background(), "foundation-1"),
			useFastPath:  true,
			findAfterErr: domain.ErrNotFound,
			wantActor:    "",
			wantEntries:  1,
		},
		{
			name:         "fast-path revoker skips audit when foundation unknown",
			ctx:          context.Background(),
			useFastPath:  true,
			findAfterErr: domain.ErrNotFound,
			wantEntries:  0,
		},
		{
			name:     "propagates audit store failure",
			ctx:      domain.WithActor(context.Background(), "admin-1"),
			auditErr: auditErr,
			wantErr:  auditErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
			mem := newMemoryTokens()
			var store TokenStore = mem
			if tt.useFastPath {
				store = &fastPathRevokerStore{memoryTokens: mem, findAfterRevokeErr: tt.findAfterErr}
			}
			svc := NewTokenService(store, func() time.Time { return now })
			raw, token, err := svc.Issue(context.Background(), "user-1", "foundation-1", time.Hour)
			if err != nil {
				t.Fatalf("issue: %v", err)
			}

			auditStore := &recordingAuditStore{err: tt.auditErr}
			svc.WithAudit(NewAuditService(auditStore, func() time.Time { return now }))

			revoked, err := svc.RevokeWithReceipt(tt.ctx, token.ID)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if revoked != nil {
					t.Fatalf("revoked = %+v, want nil on error", revoked)
				}
				return
			}
			if len(auditStore.entries) != tt.wantEntries {
				t.Fatalf("audit entries = %d, want %d", len(auditStore.entries), tt.wantEntries)
			}
			if tt.wantEntries == 0 {
				return
			}
			entry := auditStore.entries[0]
			if entry.FoundationID != "foundation-1" || entry.ActorID != tt.wantActor ||
				entry.Action != "api_token.revoke" || entry.Entity != "api_token" ||
				entry.EntityID != token.ID || entry.Reason != "token revoked" ||
				entry.Before != nil {
				t.Fatalf("unexpected audit entry: %+v", entry)
			}
			afterStr := string(entry.After)
			if strings.Contains(afterStr, raw) {
				t.Fatalf("audit After leaked raw token: %s", afterStr)
			}
			if strings.Contains(afterStr, token.Hash) {
				t.Fatalf("audit After leaked token hash: %s", afterStr)
			}
			var after map[string]any
			if err := json.Unmarshal(entry.After, &after); err != nil {
				t.Fatalf("unmarshal after: %v", err)
			}
			if after["revoked_at"] == nil {
				t.Fatalf("after = %+v, want revoked_at", after)
			}
		})
	}
}
