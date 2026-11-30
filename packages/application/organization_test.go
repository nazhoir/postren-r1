package application

import (
	"context"
	"errors"
	"testing"

	"postren/packages/domain"
)

type organizationRepoStub struct {
	foundations  map[string]*domain.Foundation
	institutions []domain.Institution
	positions    []domain.Position
	err          error
	calls        int
}

func (s *organizationRepoStub) CreateFoundation(_ context.Context, f *domain.Foundation) error {
	if s.err != nil {
		return s.err
	}
	if s.foundations == nil {
		s.foundations = map[string]*domain.Foundation{}
	}
	s.foundations[f.Subdomain] = f
	return nil
}

func (s *organizationRepoStub) FindFoundationBySubdomain(_ context.Context, subdomain string) (*domain.Foundation, error) {
	if s.err != nil {
		return nil, s.err
	}
	if f, ok := s.foundations[subdomain]; ok {
		return f, nil
	}
	return nil, domain.ErrNotFound
}

func (s *organizationRepoStub) CreateInstitution(_ context.Context, inst *domain.Institution) error {
	if s.err != nil {
		return s.err
	}
	s.institutions = append(s.institutions, *inst)
	return nil
}

func (s *organizationRepoStub) ListInstitutions(context.Context) ([]domain.Institution, error) {
	return s.institutions, s.err
}

func (s *organizationRepoStub) CreatePosition(_ context.Context, p *domain.Position) error {
	if s.err != nil {
		return s.err
	}
	s.positions = append(s.positions, *p)
	return nil
}

func (s *organizationRepoStub) ListPositions(context.Context) ([]domain.Position, error) {
	s.calls++
	return s.positions, s.err
}

type writeOnlyFoundationRepo struct{}

func (writeOnlyFoundationRepo) CreateFoundation(context.Context, *domain.Foundation) error {
	return nil
}
func (writeOnlyFoundationRepo) FindFoundationBySubdomain(context.Context, string) (*domain.Foundation, error) {
	return nil, domain.ErrNotFound
}
func (writeOnlyFoundationRepo) CreateInstitution(context.Context, *domain.Institution) error {
	return nil
}
func (writeOnlyFoundationRepo) ListInstitutions(context.Context) ([]domain.Institution, error) {
	return nil, nil
}
func (writeOnlyFoundationRepo) CreatePosition(context.Context, *domain.Position) error { return nil }

func TestOrganizationService_CRUDAndResolve(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("creates and resolves foundation, institution, and position", func(t *testing.T) {
		t.Parallel()

		repo := &organizationRepoStub{}
		svc := NewOrganizationService(repo)

		f, err := svc.CreateFoundation(ctx, "Yayasan Al-Falah", "alfalah")
		if err != nil || f.ID == "" {
			t.Fatalf("CreateFoundation() = %+v, err = %v", f, err)
		}
		resolved, err := svc.ResolveFoundation(ctx, "alfalah")
		if err != nil || resolved.ID != f.ID {
			t.Fatalf("ResolveFoundation() = %+v, err = %v", resolved, err)
		}
		if _, err := svc.ResolveFoundation(ctx, "unknown"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("ResolveFoundation(unknown) error = %v, want ErrNotFound", err)
		}

		inst, err := svc.CreateInstitution(ctx, f.ID, "MA Al-Falah", "madrasah", "MA")
		if err != nil || inst.ID == "" {
			t.Fatalf("CreateInstitution() = %+v, err = %v", inst, err)
		}
		insts, err := svc.ListInstitutions(ctx)
		if err != nil || len(insts) != 1 || insts[0].ID != inst.ID {
			t.Fatalf("ListInstitutions() = %+v, err = %v", insts, err)
		}

		pos, err := svc.CreateFoundationPosition(ctx, f.ID, "Kepala Madrasah")
		if err != nil || pos.ID == "" {
			t.Fatalf("CreateFoundationPosition() = %+v, err = %v", pos, err)
		}
	})

	t.Run("validation and repository errors", func(t *testing.T) {
		t.Parallel()

		svc := NewOrganizationService(&organizationRepoStub{})
		if _, err := svc.CreateFoundation(ctx, "", "alfalah"); err == nil {
			t.Fatal("expected validation error for empty foundation name")
		}
		if _, err := svc.CreateInstitution(ctx, "", "MA", "madrasah", "MA"); err == nil {
			t.Fatal("expected validation error for empty institution foundation")
		}
		if _, err := svc.CreateFoundationPosition(ctx, "f-1", ""); err == nil {
			t.Fatal("expected validation error for empty position name")
		}

		errSvc := NewOrganizationService(&organizationRepoStub{err: errors.New("db down")})
		if _, err := errSvc.CreateFoundation(ctx, "Yayasan", "alfalah"); err == nil {
			t.Fatal("expected CreateFoundation repo error")
		}
		if _, err := errSvc.CreateInstitution(ctx, "f-1", "MA", "madrasah", "MA"); err == nil {
			t.Fatal("expected CreateInstitution repo error")
		}
		if _, err := errSvc.CreateFoundationPosition(ctx, "f-1", "Kepala"); err == nil {
			t.Fatal("expected CreateFoundationPosition repo error")
		}
		if _, err := errSvc.ResolveFoundation(ctx, "alfalah"); err == nil {
			t.Fatal("expected ResolveFoundation repo error")
		}

		noListSvc := NewOrganizationService(writeOnlyFoundationRepo{})
		if _, err := noListSvc.ListPositions(ctx); err == nil {
			t.Fatal("expected unsupported position listing error")
		}
	})
}

func TestOrganizationService_ListPositions(t *testing.T) {
	repoErr := errors.New("database unavailable")
	tests := []struct {
		name      string
		positions []domain.Position
		err       error
		wantIDs   []string
		wantErr   error
	}{
		{
			name:      "returns stored positions",
			positions: []domain.Position{{ID: "p1", Name: "Kepala"}, {ID: "p2", Name: "Guru"}},
			wantIDs:   []string{"p1", "p2"},
		},
		{
			name:    "empty foundation has no positions",
			wantIDs: []string{},
		},
		{
			name:    "propagates repository failure",
			err:     repoErr,
			wantErr: repoErr,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &organizationRepoStub{positions: tt.positions, err: tt.err}
			svc := NewOrganizationService(repo)
			got, err := svc.ListPositions(context.Background())
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if repo.calls != 1 {
				t.Fatalf("repository calls = %d, want 1", repo.calls)
			}
			if len(got) != len(tt.wantIDs) {
				t.Fatalf("positions = %+v, want %d rows", got, len(tt.wantIDs))
			}
			for i, id := range tt.wantIDs {
				if got[i].ID != id {
					t.Fatalf("position %d = %q, want %q", i, got[i].ID, id)
				}
			}
		})
	}
}
