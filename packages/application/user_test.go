package application_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"postren/packages/application"
	"postren/packages/domain"
)

type fakeProtector struct {
	err error
}

func (p *fakeProtector) Protect(plaintext string) ([]byte, []byte, error) {
	if p.err != nil {
		return nil, nil, p.err
	}
	return []byte("enc:" + plaintext), []byte("idx:" + plaintext), nil
}

type fakeTenantProtector struct {
	version int
	err     error
}

func (p *fakeTenantProtector) Protect(plaintext string) ([]byte, []byte, error) {
	return []byte("enc:" + plaintext), []byte("idx:" + plaintext), p.err
}

func (p *fakeTenantProtector) ProtectForTenant(foundationID, field, plaintext string) ([]byte, []byte, error) {
	if p.err != nil {
		return nil, nil, p.err
	}
	return []byte("tenc:" + foundationID + ":" + field + ":" + plaintext), []byte("tidx:" + foundationID + ":" + field + ":" + plaintext), nil
}

func (p *fakeTenantProtector) KeyVersion() int { return p.version }

type fakeUserRepo struct {
	users       []*domain.User
	assignments []*domain.Assignment
	createErr   error
	countErr    error
	findNIKErr  error
	findNIYErr  error
	listErr     error
	assignErr   error
}

func (r *fakeUserRepo) Create(_ context.Context, user *domain.User) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.users = append(r.users, user)
	return nil
}

func (r *fakeUserRepo) CountByFoundation(_ context.Context) (int, error) {
	if r.countErr != nil {
		return 0, r.countErr
	}
	return len(r.users), nil
}

func (r *fakeUserRepo) FindByNIKIndex(_ context.Context, blindIndex []byte) (*domain.User, error) {
	if r.findNIKErr != nil {
		return nil, r.findNIKErr
	}
	for _, u := range r.users {
		if bytes.Equal(u.NIKBlindIndex, blindIndex) {
			return u, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *fakeUserRepo) FindByNIY(_ context.Context, niy string) (*domain.User, error) {
	if r.findNIYErr != nil {
		return nil, r.findNIYErr
	}
	for _, u := range r.users {
		if u.NIY == niy {
			return u, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (r *fakeUserRepo) List(_ context.Context) ([]domain.UserView, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	out := make([]domain.UserView, 0, len(r.users))
	for _, u := range r.users {
		out = append(out, domain.UserView{ID: u.ID, NIY: u.NIY, Name: u.Name})
	}
	return out, nil
}

func (r *fakeUserRepo) CreateAssignment(_ context.Context, a *domain.Assignment) error {
	if r.assignErr != nil {
		return r.assignErr
	}
	r.assignments = append(r.assignments, a)
	return nil
}

func (r *fakeUserRepo) FindActiveAssignment(_ context.Context, userID string) (*domain.Assignment, error) {
	for _, a := range r.assignments {
		if a.UserID == userID && a.ValidUntil == nil {
			return a, nil
		}
	}
	return nil, domain.ErrNotFound
}

type fakeUserRepoWithRole struct {
	fakeUserRepo
	roles map[string]string
}

func (r *fakeUserRepoWithRole) FindRoleByID(_ context.Context, userID string) (string, error) {
	role, ok := r.roles[userID]
	if !ok {
		return "", domain.ErrNotFound
	}
	return role, nil
}

func TestUserService_CurrentRole(t *testing.T) {
	t.Parallel()

	t.Run("unsupported repository returns error", func(t *testing.T) {
		t.Parallel()

		svc := application.NewUserService(&fakeUserRepo{}, &fakeProtector{}, nil)
		if _, err := svc.CurrentRole(context.Background(), "u-1"); err == nil {
			t.Fatal("expected error when repo does not implement roleReader")
		}
	})

	t.Run("supported repository returns role", func(t *testing.T) {
		t.Parallel()

		repo := &fakeUserRepoWithRole{roles: map[string]string{"u-1": domain.RoleTeacher}}
		svc := application.NewUserService(repo, &fakeProtector{}, nil)
		got, err := svc.CurrentRole(context.Background(), "u-1")
		if err != nil {
			t.Fatalf("CurrentRole() error = %v", err)
		}
		if got != domain.RoleTeacher {
			t.Fatalf("CurrentRole() = %q, want %q", got, domain.RoleTeacher)
		}
	})
}

func TestUserService_CreateListFindAndAssign(t *testing.T) {
	t.Parallel()

	ctx := domain.WithTenant(context.Background(), "fnd-1")
	dob := time.Date(2010, 5, 12, 0, 0, 0, 0, time.UTC)
	fixedNow := func() time.Time { return time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC) }

	t.Run("creates user with tenant protector, prevents duplicate NIK, lists and finds by NIY", func(t *testing.T) {
		t.Parallel()

		repo := &fakeUserRepo{}
		svc := application.NewUserService(repo, &fakeTenantProtector{version: 2}, fixedNow)

		view, err := svc.Create(ctx, "Ahmad", "Bandung", dob, "3201 0101 0101 0001", "3201010101010002")
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if view.NIY != "20260001" || view.Name != "Ahmad" {
			t.Fatalf("unexpected user view: %+v", view)
		}
		if repo.users[0].PIIKeyVersion != 2 || len(repo.users[0].KKCiphertext) == 0 {
			t.Fatalf("expected key version 2 and protected KK, got %+v", repo.users[0])
		}

		// Duplicate NIK (normalized) must fail with ErrDuplicateNIK.
		if _, err := svc.Create(ctx, "Ahmad 2", "Bandung", dob, "3201010101010001", ""); !errors.Is(err, application.ErrDuplicateNIK) {
			t.Fatalf("duplicate Create() error = %v, want ErrDuplicateNIK", err)
		}

		listed, err := svc.List(ctx)
		if err != nil || len(listed) != 1 {
			t.Fatalf("List() = %+v, err = %v", listed, err)
		}

		found, err := svc.FindByNIY(ctx, "20260001")
		if err != nil || found.ID != view.ID {
			t.Fatalf("FindByNIY() = %+v, err = %v", found, err)
		}
		if _, err := svc.FindByNIY(ctx, "99999999"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("FindByNIY(missing) error = %v, want ErrNotFound", err)
		}

		if err := svc.Assign(ctx, view.ID, "inst-1", "pos-1", dob, nil); err != nil {
			t.Fatalf("Assign() error = %v", err)
		}
		active, err := svc.ActiveAssignment(ctx, view.ID)
		if err != nil || active.PositionID != "pos-1" {
			t.Fatalf("ActiveAssignment() = %+v, err = %v", active, err)
		}
	})

	t.Run("fallback protector sets key version 1", func(t *testing.T) {
		t.Parallel()

		repo := &fakeUserRepo{}
		svc := application.NewUserService(repo, &fakeProtector{}, fixedNow)
		if _, err := svc.Create(ctx, "Budi", "Solo", dob, "3301010101010001", ""); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if repo.users[0].PIIKeyVersion != 1 {
			t.Fatalf("PIIKeyVersion = %d, want 1", repo.users[0].PIIKeyVersion)
		}
	})

	t.Run("validation and error paths", func(t *testing.T) {
		t.Parallel()

		svc := application.NewUserService(&fakeUserRepo{}, &fakeProtector{}, fixedNow)
		if _, err := svc.Create(context.Background(), "A", "B", dob, "123", ""); !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("expected ErrTenantMissing, got %v", err)
		}
		if _, err := svc.Create(ctx, "", "B", dob, "123", ""); err == nil {
			t.Fatal("expected error for empty name")
		}
		if err := svc.Assign(context.Background(), "u-1", "i-1", "p-1", dob, nil); !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("Assign without tenant error = %v, want ErrTenantMissing", err)
		}

		errProtector := application.NewUserService(&fakeUserRepo{}, &fakeProtector{err: errors.New("kms down")}, fixedNow)
		if _, err := errProtector.Create(ctx, "A", "B", dob, "123", ""); err == nil {
			t.Fatal("expected protector error")
		}

		errRepo := application.NewUserService(&fakeUserRepo{findNIKErr: errors.New("db down")}, &fakeProtector{}, fixedNow)
		if _, err := errRepo.Create(ctx, "A", "B", dob, "123", ""); err == nil {
			t.Fatal("expected FindByNIKIndex error")
		}

		countErrRepo := application.NewUserService(&fakeUserRepo{countErr: errors.New("count fail")}, &fakeProtector{}, fixedNow)
		if _, err := countErrRepo.Create(ctx, "A", "B", dob, "123", ""); err == nil {
			t.Fatal("expected CountByFoundation error")
		}

		createErrRepo := application.NewUserService(&fakeUserRepo{createErr: errors.New("insert fail")}, &fakeProtector{}, fixedNow)
		if _, err := createErrRepo.Create(ctx, "A", "B", dob, "123", ""); err == nil {
			t.Fatal("expected Create error")
		}

		niyErrRepo := application.NewUserService(&fakeUserRepo{findNIYErr: errors.New("niy fail")}, &fakeProtector{}, fixedNow)
		if _, err := niyErrRepo.FindByNIY(ctx, "20260001"); err == nil {
			t.Fatal("expected FindByNIY error")
		}
	})
}
