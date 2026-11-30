package application

import (
	"context"
	"errors"
	"testing"

	"postren/packages/domain"
)

type academicRepoStub struct {
	err           error
	institutionID string
	yearID        string
	calls         int
	majors        []domain.Major
	enrollment    *domain.StudentMajorEnrollment
	majorCount    int
}

func (s *academicRepoStub) CreateAcademicYear(context.Context, *domain.AcademicYear) error {
	return nil
}

func (s *academicRepoStub) ListAcademicYears(context.Context, string) ([]domain.AcademicYear, error) {
	return nil, nil
}

func (s *academicRepoStub) SetActiveAcademicYear(_ context.Context, institutionID, yearID string) error {
	s.calls++
	s.institutionID, s.yearID = institutionID, yearID
	return s.err
}

func (s *academicRepoStub) CreateClassroom(context.Context, *domain.Classroom) error { return nil }

func (s *academicRepoStub) CreateSubject(context.Context, *domain.Subject) error { return nil }

func (s *academicRepoStub) CreateMajor(context.Context, *domain.Major) error { return nil }

func (s *academicRepoStub) ListMajors(context.Context, string) ([]domain.Major, error) {
	return s.majors, s.err
}

func (s *academicRepoStub) EnrollStudentInMajor(_ context.Context, enrollment *domain.StudentMajorEnrollment) error {
	copy := *enrollment
	s.enrollment = &copy
	return s.err
}

func (s *academicRepoStub) CountMajorEnrollment(context.Context, string) (int, error) {
	return s.majorCount, s.err
}

func (s *academicRepoStub) FindStudentMajor(context.Context, string, string) (*domain.StudentMajorEnrollment, error) {
	if s.enrollment != nil {
		return s.enrollment, nil
	}
	return nil, domain.ErrNotFound
}

func TestAcademicService_EnrollStudentInMajor(t *testing.T) {
	ctx := domain.WithTenant(context.Background(), "foundation-1")
	active := domain.Major{ID: "m1", FoundationID: "foundation-1", InstitutionID: "i1", Name: "IPA", Quota: 2, Active: true}

	t.Run("success", func(t *testing.T) {
		repo := &academicRepoStub{majors: []domain.Major{active}}
		svc := NewAcademicService(repo)
		enrollment, err := svc.EnrollStudentInMajor(ctx, "i1", "student-1", "m1")
		if err != nil || enrollment == nil || enrollment.MajorID != "m1" {
			t.Fatalf("enrollment = %+v err = %v", enrollment, err)
		}
	})
	t.Run("one major per institution", func(t *testing.T) {
		repo := &academicRepoStub{
			majors: []domain.Major{active},
			enrollment: &domain.StudentMajorEnrollment{
				ID: "old", FoundationID: "foundation-1", InstitutionID: "i1", StudentUserID: "student-1", MajorID: "m1",
			},
		}
		svc := NewAcademicService(repo)
		if _, err := svc.EnrollStudentInMajor(ctx, "i1", "student-1", "m1"); !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("duplicate enrollment = %v, want ErrConflict", err)
		}
	})
	t.Run("quota full", func(t *testing.T) {
		repo := &academicRepoStub{majors: []domain.Major{active}, majorCount: 2}
		svc := NewAcademicService(repo)
		if _, err := svc.EnrollStudentInMajor(ctx, "i1", "student-1", "m1"); err == nil {
			t.Fatal("quota full accepted")
		}
	})
	t.Run("unknown major", func(t *testing.T) {
		svc := NewAcademicService(&academicRepoStub{majors: []domain.Major{active}})
		if _, err := svc.EnrollStudentInMajor(ctx, "i1", "student-1", "missing"); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("unknown major = %v, want ErrNotFound", err)
		}
	})
}

func TestAcademicService_SetActiveAcademicYear(t *testing.T) {
	repoErr := errors.New("unique violation")
	tests := []struct {
		name          string
		ctx           context.Context
		institutionID string
		yearID        string
		repoErr       error
		wantErr       error
		wantAnyErr    bool
		wantCalls     int
	}{
		{
			name:          "activates year in tenant context",
			ctx:           domain.WithTenant(context.Background(), "foundation-1"),
			institutionID: "institution-1",
			yearID:        "year-1",
			wantCalls:     1,
		},
		{
			name:          "missing tenant never reaches repository",
			ctx:           context.Background(),
			institutionID: "institution-1",
			yearID:        "year-1",
			wantErr:       domain.ErrTenantMissing,
		},
		{
			name:       "missing institution never reaches repository",
			ctx:        domain.WithTenant(context.Background(), "foundation-1"),
			yearID:     "year-1",
			wantAnyErr: true,
		},
		{
			name:          "missing year never reaches repository",
			ctx:           domain.WithTenant(context.Background(), "foundation-1"),
			institutionID: "institution-1",
			wantAnyErr:    true,
		},
		{
			name:          "propagates conflict",
			ctx:           domain.WithTenant(context.Background(), "foundation-1"),
			institutionID: "institution-1",
			yearID:        "year-1",
			repoErr:       repoErr,
			wantErr:       repoErr,
			wantCalls:     1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := &academicRepoStub{err: tt.repoErr}
			svc := NewAcademicService(repo)
			err := svc.SetActiveAcademicYear(tt.ctx, tt.institutionID, tt.yearID)
			switch {
			case tt.wantAnyErr:
				if err == nil {
					t.Fatal("empty identifier accepted")
				}
			case !errors.Is(err, tt.wantErr):
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			case tt.wantCalls == 1 && err == nil && (repo.institutionID != tt.institutionID || repo.yearID != tt.yearID):
				t.Fatalf("repository got %q/%q, want %q/%q", repo.institutionID, repo.yearID, tt.institutionID, tt.yearID)
			}
			if repo.calls != tt.wantCalls {
				t.Fatalf("repository calls = %d, want %d", repo.calls, tt.wantCalls)
			}
		})
	}
}
