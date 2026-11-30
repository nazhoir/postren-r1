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
	return s.err
}

func (s *academicRepoStub) ListAcademicYears(context.Context, string) ([]domain.AcademicYear, error) {
	return []domain.AcademicYear{{ID: "y1", Name: "2026/2027", Active: true}}, s.err
}

func (s *academicRepoStub) SetActiveAcademicYear(_ context.Context, institutionID, yearID string) error {
	s.calls++
	s.institutionID, s.yearID = institutionID, yearID
	return s.err
}

func (s *academicRepoStub) CreateClassroom(context.Context, *domain.Classroom) error { return s.err }

func (s *academicRepoStub) CreateSubject(context.Context, *domain.Subject) error { return s.err }

func (s *academicRepoStub) CreateMajor(context.Context, *domain.Major) error { return s.err }

func TestAcademicService_CreateAndList(t *testing.T) {
	t.Parallel()

	ctx := domain.WithTenant(context.Background(), "foundation-1")
	repoErr := errors.New("db error")

	t.Run("creates academic year, classroom, subject, and major", func(t *testing.T) {
		t.Parallel()

		repo := &academicRepoStub{majors: []domain.Major{{ID: "m1", Name: "IPA"}}}
		svc := NewAcademicService(repo)

		yr, err := svc.CreateAcademicYear(ctx, "inst-1", "2026/2027", true)
		if err != nil || yr.ID == "" {
			t.Fatalf("CreateAcademicYear() = %+v, err = %v", yr, err)
		}
		yrs, err := svc.ListAcademicYears(ctx, "inst-1")
		if err != nil || len(yrs) != 1 {
			t.Fatalf("ListAcademicYears() = %+v, err = %v", yrs, err)
		}
		cls, err := svc.CreateClassroom(ctx, "inst-1", yr.ID, "X-A", 30, "teacher-1")
		if err != nil || cls.Capacity != 30 {
			t.Fatalf("CreateClassroom() = %+v, err = %v", cls, err)
		}
		sub, err := svc.CreateSubject(ctx, "inst-1", "Matematika", 75, 1.5)
		if err != nil || sub.PassingScore != 75 {
			t.Fatalf("CreateSubject() = %+v, err = %v", sub, err)
		}
		maj, err := svc.CreateMajor(ctx, "inst-1", "IPA", 40)
		if err != nil || !maj.Active {
			t.Fatalf("CreateMajor() = %+v, err = %v", maj, err)
		}
		majs, err := svc.ListMajors(ctx, "inst-1")
		if err != nil || len(majs) != 1 {
			t.Fatalf("ListMajors() = %+v, err = %v", majs, err)
		}
	})

	t.Run("validation and error paths", func(t *testing.T) {
		t.Parallel()

		svc := NewAcademicService(&academicRepoStub{})
		if _, err := svc.CreateAcademicYear(context.Background(), "i1", "2026", true); !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("expected ErrTenantMissing, got %v", err)
		}
		if _, err := svc.CreateAcademicYear(ctx, "", "2026", true); err == nil {
			t.Fatal("expected empty institution error")
		}
		if _, err := svc.CreateClassroom(context.Background(), "i1", "y1", "X", 20, "t1"); !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("expected ErrTenantMissing, got %v", err)
		}
		if _, err := svc.CreateClassroom(ctx, "i1", "y1", "X", 0, "t1"); err == nil {
			t.Fatal("expected non-positive capacity error")
		}
		if _, err := svc.CreateSubject(context.Background(), "i1", "Math", 75, 1); !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("expected ErrTenantMissing, got %v", err)
		}
		if _, err := svc.CreateSubject(ctx, "i1", "Math", 101, 1); err == nil {
			t.Fatal("expected invalid passingScore error")
		}
		if _, err := svc.CreateMajor(context.Background(), "i1", "IPA", 10); !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("expected ErrTenantMissing, got %v", err)
		}
		if _, err := svc.CreateMajor(ctx, "i1", "IPA", -1); err == nil {
			t.Fatal("expected negative quota error")
		}

		errSvc := NewAcademicService(&academicRepoStub{err: repoErr})
		if _, err := errSvc.CreateAcademicYear(ctx, "i1", "2026", true); !errors.Is(err, repoErr) {
			t.Fatalf("expected repoErr, got %v", err)
		}
		if _, err := errSvc.CreateClassroom(ctx, "i1", "y1", "X", 20, "t1"); !errors.Is(err, repoErr) {
			t.Fatalf("expected repoErr, got %v", err)
		}
		if _, err := errSvc.CreateSubject(ctx, "i1", "Math", 75, 1); !errors.Is(err, repoErr) {
			t.Fatalf("expected repoErr, got %v", err)
		}
		if _, err := errSvc.CreateMajor(ctx, "i1", "IPA", 10); !errors.Is(err, repoErr) {
			t.Fatalf("expected repoErr, got %v", err)
		}
	})
}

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
