package application

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"postren/packages/domain"
)

type recordingAuditStore struct {
	entries []domain.AuditEntry
	err     error
}

func (s *recordingAuditStore) Append(_ context.Context, entry *domain.AuditEntry) error {
	if s.err != nil {
		return s.err
	}
	s.entries = append(s.entries, *entry)
	return nil
}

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

func TestOrganizationService_CreateInstitution_Audit(t *testing.T) {
	auditErr := errors.New("audit store unavailable")
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		ctx       context.Context
		auditErr  error
		wantActor string
		wantErr   error
	}{
		{
			name:      "records audit with actor from context",
			ctx:       domain.WithActor(context.Background(), "admin-1"),
			wantActor: "admin-1",
		},
		{
			name:      "falls back to anonymous when actor absent",
			ctx:       context.Background(),
			wantActor: "",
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
			auditStore := &recordingAuditStore{err: tt.auditErr}
			auditSvc := NewAuditService(auditStore, func() time.Time { return now })
			svc := NewOrganizationService(&organizationRepoStub{}).WithAudit(auditSvc)

			inst, err := svc.CreateInstitution(tt.ctx, "foundation-1", "MA Al-Ikhlas", "madrasah", "MA")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if inst != nil {
					t.Fatalf("institution = %+v, want nil on error", inst)
				}
				return
			}
			if len(auditStore.entries) != 1 {
				t.Fatalf("audit entries = %d, want 1", len(auditStore.entries))
			}
			entry := auditStore.entries[0]
			if entry.FoundationID != "foundation-1" || entry.ActorID != tt.wantActor ||
				entry.Action != "institution.create" || entry.Entity != "institution" ||
				entry.EntityID != inst.ID || entry.Reason != "institution created" ||
				entry.Before != nil {
				t.Fatalf("unexpected audit entry: %+v", entry)
			}
			var after map[string]string
			if err := json.Unmarshal(entry.After, &after); err != nil {
				t.Fatalf("unmarshal after: %v", err)
			}
			if after["name"] != "MA Al-Ikhlas" || after["type"] != "madrasah" || after["education_level"] != "MA" {
				t.Fatalf("after = %+v, want name/type/education_level", after)
			}
		})
	}
}

func TestOrganizationService_CreateFoundationPosition_Audit(t *testing.T) {
	auditErr := errors.New("audit store unavailable")
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		ctx       context.Context
		auditErr  error
		wantActor string
		wantErr   error
	}{
		{
			name:      "records audit with actor from context",
			ctx:       domain.WithActor(context.Background(), "admin-1"),
			wantActor: "admin-1",
		},
		{
			name:      "falls back to anonymous when actor absent",
			ctx:       context.Background(),
			wantActor: "",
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
			auditStore := &recordingAuditStore{err: tt.auditErr}
			auditSvc := NewAuditService(auditStore, func() time.Time { return now })
			svc := NewOrganizationService(&organizationRepoStub{}).WithAudit(auditSvc)

			pos, err := svc.CreateFoundationPosition(tt.ctx, "foundation-1", "Bendahara")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if pos != nil {
					t.Fatalf("position = %+v, want nil on error", pos)
				}
				return
			}
			if len(auditStore.entries) != 1 {
				t.Fatalf("audit entries = %d, want 1", len(auditStore.entries))
			}
			entry := auditStore.entries[0]
			if entry.FoundationID != "foundation-1" || entry.ActorID != tt.wantActor ||
				entry.Action != "position.create" || entry.Entity != "position" ||
				entry.EntityID != pos.ID || entry.Reason != "position created" ||
				entry.Before != nil {
				t.Fatalf("unexpected audit entry: %+v", entry)
			}
			var after map[string]string
			if err := json.Unmarshal(entry.After, &after); err != nil {
				t.Fatalf("unmarshal after: %v", err)
			}
			if after["name"] != "Bendahara" {
				t.Fatalf("after = %+v, want name=Bendahara", after)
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
