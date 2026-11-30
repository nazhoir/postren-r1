package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"postren/packages/domain"
)

type consentRepoStub struct {
	consents  []domain.Consent
	userView  *domain.UserView
	err       error
	latestErr error
	viewErr   error
	anonErr   error
	calls     int
	userID    string
}

func (s *consentRepoStub) Append(_ context.Context, c *domain.Consent) error {
	if s.err != nil {
		return s.err
	}
	s.consents = append(s.consents, *c)
	return nil
}

func (s *consentRepoStub) Latest(_ context.Context, userID, purpose string) (*domain.Consent, error) {
	if s.latestErr != nil {
		return nil, s.latestErr
	}
	for i := len(s.consents) - 1; i >= 0; i-- {
		if s.consents[i].UserID == userID && s.consents[i].Purpose == purpose {
			c := s.consents[i]
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (s *consentRepoStub) ListByUser(_ context.Context, userID string) ([]domain.Consent, error) {
	s.calls++
	s.userID = userID
	return s.consents, s.err
}

func (s *consentRepoStub) UserView(context.Context, string) (*domain.UserView, error) {
	if s.viewErr != nil {
		return nil, s.viewErr
	}
	if s.userView == nil {
		return nil, domain.ErrNotFound
	}
	return s.userView, nil
}

func (s *consentRepoStub) Anonymize(context.Context, string) error { return s.anonErr }

type consentAuditStub struct {
	entries []*domain.AuditEntry
	err     error
}

func (a *consentAuditStub) Append(_ context.Context, entry *domain.AuditEntry) error {
	if a.err != nil {
		return a.err
	}
	a.entries = append(a.entries, entry)
	return nil
}

func TestConsentService_Lifecycle(t *testing.T) {
	t.Parallel()

	ctx := domain.WithTenant(context.Background(), "fnd-1")
	now := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)

	t.Run("record, require, withdraw, export and anonymize", func(t *testing.T) {
		t.Parallel()

		repo := &consentRepoStub{userView: &domain.UserView{ID: "u-1", NIY: "20260001", Name: "Ahmad"}}
		auditStore := &consentAuditStub{}
		svc := NewConsentService(repo, NewAuditService(auditStore, func() time.Time { return now }), nil)

		if err := svc.Require(ctx, "u-1", "admission"); !errors.Is(err, ErrConsentMissing) {
			t.Fatalf("Require(missing) = %v, want ErrConsentMissing", err)
		}
		if err := svc.Record(ctx, "g-1", "u-1", "admission", true, "signed"); err != nil {
			t.Fatalf("Record(granted) = %v", err)
		}
		if err := svc.Require(ctx, "u-1", "admission"); err != nil {
			t.Fatalf("Require(granted) = %v", err)
		}
		if err := svc.Withdraw(ctx, "g-1", "u-1", "admission", "revoked"); err != nil {
			t.Fatalf("Withdraw() = %v", err)
		}
		if err := svc.Require(ctx, "u-1", "admission"); !errors.Is(err, ErrConsentDeclined) {
			t.Fatalf("Require(withdrawn) = %v, want ErrConsentDeclined", err)
		}

		exp, err := svc.Export(ctx, "u-1")
		if err != nil || exp.NIY != "20260001" || len(exp.Consents) != 2 {
			t.Fatalf("Export() = %+v, err = %v", exp, err)
		}
		if err := svc.Anonymize(ctx, "admin-1", "u-1", "uu pdp request"); err != nil {
			t.Fatalf("Anonymize() = %v", err)
		}
		if len(auditStore.entries) != 3 {
			t.Fatalf("audit entries = %d, want 3", len(auditStore.entries))
		}
	})

	t.Run("expired consent is declined and error paths propagate", func(t *testing.T) {
		t.Parallel()

		repo := &consentRepoStub{
			consents: []domain.Consent{{
				UserID:    "u-1",
				Purpose:   "admission",
				Status:    domain.ConsentGranted,
				ExpiresAt: now.Add(-time.Hour),
			}},
		}
		svc := NewConsentService(repo, NewAuditService(&consentAuditStub{}, func() time.Time { return now }), func() time.Time { return now })

		if err := svc.Require(ctx, "u-1", "admission"); !errors.Is(err, ErrConsentDeclined) {
			t.Fatalf("Require(expired) = %v, want ErrConsentDeclined", err)
		}
		if err := svc.Record(context.Background(), "g-1", "u-1", "p", false, "r"); !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("Record(no tenant) = %v", err)
		}
		if err := svc.Record(ctx, "", "u-1", "p", false, "r"); err == nil {
			t.Fatal("expected error for empty actor in Record")
		}
		if err := svc.Withdraw(context.Background(), "g-1", "u-1", "p", "r"); !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("Withdraw(no tenant) = %v", err)
		}
		if err := svc.Withdraw(ctx, "", "u-1", "p", "r"); err == nil {
			t.Fatal("expected error for empty actor in Withdraw")
		}
		if err := svc.Anonymize(context.Background(), "a-1", "u-1", "r"); !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("Anonymize(no tenant) = %v", err)
		}
		if err := svc.Anonymize(ctx, "", "u-1", "r"); err == nil {
			t.Fatal("expected error for empty actor in Anonymize")
		}

		errRepo := &consentRepoStub{
			err:       errors.New("append fail"),
			latestErr: errors.New("latest fail"),
			viewErr:   errors.New("view fail"),
			anonErr:   errors.New("anon fail"),
		}
		errSvc := NewConsentService(errRepo, NewAuditService(&consentAuditStub{}, func() time.Time { return now }), func() time.Time { return now })
		if err := errSvc.Record(ctx, "g-1", "u-1", "p", false, "r"); err == nil {
			t.Fatal("expected Record append error")
		}
		if err := errSvc.Require(ctx, "u-1", "p"); err == nil {
			t.Fatal("expected Require latest error")
		}
		if err := errSvc.Withdraw(ctx, "g-1", "u-1", "p", "r"); err == nil {
			t.Fatal("expected Withdraw append error")
		}
		if _, err := errSvc.Export(ctx, "u-1"); err == nil {
			t.Fatal("expected Export view error")
		}
		errRepo.viewErr = nil
		errRepo.userView = &domain.UserView{ID: "u-1"}
		if _, err := errSvc.Export(ctx, "u-1"); err == nil {
			t.Fatal("expected Export list error")
		}
		if err := errSvc.Anonymize(ctx, "a-1", "u-1", "r"); err == nil {
			t.Fatal("expected Anonymize error")
		}
	})
}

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
