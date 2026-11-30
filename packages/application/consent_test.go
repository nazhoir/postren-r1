package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"postren/packages/domain"
)

type consentRepoStub struct {
	consents []domain.Consent
	err      error
	calls    int
	userID   string
}

func (s *consentRepoStub) Append(context.Context, *domain.Consent) error { return nil }

func (s *consentRepoStub) Latest(context.Context, string, string) (*domain.Consent, error) {
	return nil, domain.ErrNotFound
}

func (s *consentRepoStub) ListByUser(_ context.Context, userID string) ([]domain.Consent, error) {
	s.calls++
	s.userID = userID
	return s.consents, s.err
}

func (s *consentRepoStub) UserView(context.Context, string) (*domain.UserView, error) {
	return nil, domain.ErrNotFound
}

func (s *consentRepoStub) Anonymize(context.Context, string) error { return nil }

func TestConsentService_ListForUser(t *testing.T) {
	repoErr := errors.New("database unavailable")
	tests := []struct {
		name       string
		ctx        context.Context
		userID     string
		consents   []domain.Consent
		repoErr    error
		wantErr    error
		wantAnyErr bool
		wantCalls  int
		wantCount  int
	}{
		{
			name:      "returns audit trail in tenant context",
			ctx:       domain.WithTenant(context.Background(), "foundation-1"),
			userID:    "user-1",
			consents:  []domain.Consent{{ID: "c1", Purpose: "privacy_notice", Status: domain.ConsentGranted, RecordedAt: time.Now()}},
			wantCalls: 1,
			wantCount: 1,
		},
		{
			name:    "missing tenant never reaches repository",
			ctx:     context.Background(),
			userID:  "user-1",
			wantErr: domain.ErrTenantMissing,
		},
		{
			name:       "missing user never reaches repository",
			ctx:        domain.WithTenant(context.Background(), "foundation-1"),
			wantAnyErr: true,
		},
		{
			name:      "propagates repository failure",
			ctx:       domain.WithTenant(context.Background(), "foundation-1"),
			userID:    "user-1",
			repoErr:   repoErr,
			wantErr:   repoErr,
			wantCalls: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &consentRepoStub{consents: tt.consents, err: tt.repoErr}
			svc := NewConsentService(repo, nil, time.Now)
			got, err := svc.ListForUser(tt.ctx, tt.userID)
			switch {
			case tt.wantAnyErr:
				if err == nil {
					t.Fatal("empty user accepted")
				}
			case !errors.Is(err, tt.wantErr):
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			case len(got) != tt.wantCount:
				t.Fatalf("consents = %+v, want %d rows", got, tt.wantCount)
			case tt.wantCalls == 1 && repo.userID != tt.userID:
				t.Fatalf("repository got user %q, want %q", repo.userID, tt.userID)
			}
			if repo.calls != tt.wantCalls {
				t.Fatalf("repository calls = %d, want %d", repo.calls, tt.wantCalls)
			}
		})
	}
}
