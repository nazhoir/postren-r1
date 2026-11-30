package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"postren/packages/application"
	"postren/packages/domain"
)

type fakeCaptcha struct {
	err error
}

func (c *fakeCaptcha) Verify(_ context.Context, _, _ string) error { return c.err }

type fakePPDBStore struct {
	apps      map[string]*domain.PPDBApplication
	appendErr error
	findErr   error
	decideErr error
}

func (s *fakePPDBStore) Append(_ context.Context, app *domain.PPDBApplication) error {
	if s.appendErr != nil {
		return s.appendErr
	}
	if s.apps == nil {
		s.apps = map[string]*domain.PPDBApplication{}
	}
	s.apps[app.ID] = app
	return nil
}

func (s *fakePPDBStore) FindByID(_ context.Context, id string) (*domain.PPDBApplication, error) {
	if s.findErr != nil {
		return nil, s.findErr
	}
	app, ok := s.apps[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return app, nil
}

func (s *fakePPDBStore) Decide(_ context.Context, id, _, status, _ string, _ time.Time) error {
	if s.decideErr != nil {
		return s.decideErr
	}
	app, ok := s.apps[id]
	if !ok {
		return domain.ErrNotFound
	}
	app.Status = status
	return nil
}

type fakeConsentRepo struct {
	records   []*domain.Consent
	userView  *domain.UserView
	appendErr error
	latestErr error
	listErr   error
	viewErr   error
	anonErr   error
	anonUsers []string
}

func (r *fakeConsentRepo) Append(_ context.Context, c *domain.Consent) error {
	if r.appendErr != nil {
		return r.appendErr
	}
	r.records = append(r.records, c)
	return nil
}

func (r *fakeConsentRepo) Latest(_ context.Context, userID, purpose string) (*domain.Consent, error) {
	if r.latestErr != nil {
		return nil, r.latestErr
	}
	for i := len(r.records) - 1; i >= 0; i-- {
		if r.records[i].UserID == userID && r.records[i].Purpose == purpose {
			return r.records[i], nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *fakeConsentRepo) ListByUser(_ context.Context, userID string) ([]domain.Consent, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	var out []domain.Consent
	for _, c := range r.records {
		if c.UserID == userID {
			out = append(out, *c)
		}
	}
	return out, nil
}

func (r *fakeConsentRepo) UserView(_ context.Context, _ string) (*domain.UserView, error) {
	if r.viewErr != nil {
		return nil, r.viewErr
	}
	if r.userView == nil {
		return nil, domain.ErrNotFound
	}
	return r.userView, nil
}

func (r *fakeConsentRepo) Anonymize(_ context.Context, userID string) error {
	if r.anonErr != nil {
		return r.anonErr
	}
	r.anonUsers = append(r.anonUsers, userID)
	return nil
}

func TestPPDBService_CreateVerifyAndDecide(t *testing.T) {
	t.Parallel()

	ctx := domain.WithTenant(context.Background(), "fnd-1")
	dob := time.Date(2012, 3, 14, 0, 0, 0, 0, time.UTC)
	fixedNow := func() time.Time { return time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC) }

	newSvc := func(store *fakePPDBStore, captcha application.CaptchaVerifier, auditStore *fakeAuditStore) *application.PPDBService {
		audit := application.NewAuditService(auditStore, fixedNow)
		users := application.NewUserService(&fakeUserRepo{}, &fakeProtector{}, fixedNow)
		consents := application.NewConsentService(&fakeConsentRepo{}, audit, fixedNow)
		return application.NewPPDBService(store, users, consents, captcha, audit, nil)
	}

	t.Run("creates application, verifies link token and decides", func(t *testing.T) {
		t.Parallel()

		store := &fakePPDBStore{}
		auditStore := &fakeAuditStore{}
		svc := newSvc(store, &fakeCaptcha{}, auditStore)

		app, err := svc.Create(ctx, "Aisyah", "Jakarta", dob, "3171010101120001", "3171010101120002", "Bapak Ali", "ali@example.com", "inst-1", "maj-1", "tok", "127.0.0.1", true)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if app.Status != "submitted" || len(app.LinkToken) < 32 || app.LinkTokenHash != application.HashLinkToken(app.LinkToken) {
			t.Fatalf("unexpected application: %+v", app)
		}

		// GetStatus returns stored application.
		got, err := svc.GetStatus(ctx, app.ID)
		if err != nil || got.ID != app.ID {
			t.Fatalf("GetStatus() = %+v, err = %v", got, err)
		}

		// GetStatusVerified succeeds with valid token and birth date.
		verified, err := svc.GetStatusVerified(ctx, app.ID, app.LinkToken, dob)
		if err != nil || verified.ID != app.ID {
			t.Fatalf("GetStatusVerified() = %+v, err = %v", verified, err)
		}

		// Rejects short token, zero birth date, wrong token, wrong birth date, missing hash.
		if _, err := svc.GetStatusVerified(ctx, app.ID, "short", dob); !errors.Is(err, application.ErrInvalidLinkToken) {
			t.Fatalf("short token error = %v, want ErrInvalidLinkToken", err)
		}
		if _, err := svc.GetStatusVerified(ctx, app.ID, app.LinkToken, time.Time{}); !errors.Is(err, application.ErrInvalidLinkToken) {
			t.Fatalf("zero dob error = %v, want ErrInvalidLinkToken", err)
		}
		if _, err := svc.GetStatusVerified(ctx, app.ID, "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz", dob); !errors.Is(err, application.ErrInvalidLinkToken) {
			t.Fatalf("wrong token error = %v, want ErrInvalidLinkToken", err)
		}
		if _, err := svc.GetStatusVerified(ctx, app.ID, app.LinkToken, dob.AddDate(1, 0, 0)); !errors.Is(err, application.ErrInvalidLinkToken) {
			t.Fatalf("wrong dob error = %v, want ErrInvalidLinkToken", err)
		}

		// Decide accepted updates status and audits.
		decided, err := svc.Decide(ctx, "staff-1", app.ID, "accepted", "lolos seleksi")
		if err != nil {
			t.Fatalf("Decide() error = %v", err)
		}
		if decided.Status != "accepted" {
			t.Fatalf("decided.Status = %q, want accepted", decided.Status)
		}
	})

	t.Run("validation and error paths", func(t *testing.T) {
		t.Parallel()

		store := &fakePPDBStore{}
		svc := newSvc(store, &fakeCaptcha{}, &fakeAuditStore{})

		if _, err := svc.Create(context.Background(), "A", "B", dob, "1", "", "G", "g@e.com", "i", "", "t", "1.1.1.1", true); !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("expected ErrTenantMissing, got %v", err)
		}
		if _, err := svc.Create(ctx, "A", "B", dob, "1", "", "G", "g@e.com", "i", "", "t", "1.1.1.1", false); !errors.Is(err, application.ErrConsentDeclined) {
			t.Fatalf("expected ErrConsentDeclined, got %v", err)
		}
		noCaptcha := newSvc(store, nil, &fakeAuditStore{})
		if _, err := noCaptcha.Create(ctx, "A", "B", dob, "1", "", "G", "g@e.com", "i", "", "t", "1.1.1.1", true); err == nil {
			t.Fatal("expected error when captcha verifier is nil")
		}
		badCaptcha := newSvc(store, &fakeCaptcha{err: errors.New("bot")}, &fakeAuditStore{})
		if _, err := badCaptcha.Create(ctx, "A", "B", dob, "1", "", "G", "g@e.com", "i", "", "t", "1.1.1.1", true); err == nil {
			t.Fatal("expected captcha verification error")
		}
		if _, err := svc.Create(ctx, "", "B", dob, "1", "", "G", "g@e.com", "i", "", "t", "1.1.1.1", true); err == nil {
			t.Fatal("expected missing required fields error")
		}

		if _, err := svc.GetStatusVerified(ctx, "missing", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", dob); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("missing app error = %v, want ErrNotFound", err)
		}
		store.apps = map[string]*domain.PPDBApplication{"no-hash": {ID: "no-hash"}}
		if _, err := svc.GetStatusVerified(ctx, "no-hash", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", dob); !errors.Is(err, application.ErrInvalidLinkToken) {
			t.Fatalf("empty hash error = %v, want ErrInvalidLinkToken", err)
		}

		if _, err := svc.Decide(context.Background(), "staff-1", "id", "accepted", "r"); !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("Decide without tenant error = %v, want ErrTenantMissing", err)
		}
		if _, err := svc.Decide(ctx, "staff-1", "id", "maybe", "r"); err == nil {
			t.Fatal("expected invalid decision error")
		}
		if _, err := svc.Decide(ctx, "", "id", "rejected", "r"); err == nil {
			t.Fatal("expected missing actor error")
		}
		if _, err := svc.Decide(ctx, "staff-1", "missing", "verified", "r"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("Decide on missing app error = %v, want ErrNotFound", err)
		}
	})
}
