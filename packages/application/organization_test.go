package application

import (
	"context"
	"errors"
	"testing"

	"postren/packages/domain"
)

type organizationRepoStub struct {
	positions []domain.Position
	err       error
	calls     int
}

func (s *organizationRepoStub) CreateFoundation(context.Context, *domain.Foundation) error {
	return nil
}

func (s *organizationRepoStub) FindFoundationBySubdomain(context.Context, string) (*domain.Foundation, error) {
	return nil, domain.ErrNotFound
}

func (s *organizationRepoStub) CreateInstitution(context.Context, *domain.Institution) error {
	return nil
}

func (s *organizationRepoStub) ListInstitutions(context.Context) ([]domain.Institution, error) {
	return nil, nil
}

func (s *organizationRepoStub) CreatePosition(context.Context, *domain.Position) error { return nil }

func (s *organizationRepoStub) ListPositions(context.Context) ([]domain.Position, error) {
	s.calls++
	return s.positions, s.err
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

type orgRepoWithID struct {
	organizationRepoStub
	byID map[string]*domain.Foundation
}

func (s *orgRepoWithID) FindFoundationByID(_ context.Context, id string) (*domain.Foundation, error) {
	f, ok := s.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return f, nil
}

func TestOrganizationService_ResolveFoundationByID(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	var nilSvc *OrganizationService
	if _, err := nilSvc.ResolveFoundationByID(ctx, "f1"); err == nil {
		t.Fatal("expected nil service error")
	}

	withoutReader := NewOrganizationService(&organizationRepoStub{})
	if _, err := withoutReader.ResolveFoundationByID(ctx, "f1"); err == nil {
		t.Fatal("expected unsupported error when FoundationIDReader missing")
	}

	svc := NewOrganizationService(&orgRepoWithID{
		byID: map[string]*domain.Foundation{
			"f1": {ID: "f1", Name: "Pilot", Subdomain: "pilot"},
		},
	})
	if _, err := svc.ResolveFoundationByID(ctx, ""); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("empty id err = %v, want ErrNotFound", err)
	}
	if _, err := svc.ResolveFoundationByID(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing id err = %v, want ErrNotFound", err)
	}
	got, err := svc.ResolveFoundationByID(ctx, "f1")
	if err != nil || got.Subdomain != "pilot" {
		t.Fatalf("ResolveFoundationByID = %+v err=%v", got, err)
	}
}
