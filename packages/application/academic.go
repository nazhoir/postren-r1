package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"postren/packages/domain"
)

// AcademicRepository stores academic structure, scoped to ctx tenant.
type AcademicRepository interface {
	CreateAcademicYear(ctx context.Context, year *domain.AcademicYear) error
	ListAcademicYears(ctx context.Context, institutionID string) ([]domain.AcademicYear, error)
	SetActiveAcademicYear(ctx context.Context, institutionID, yearID string) error
	CreateClassroom(ctx context.Context, classroom *domain.Classroom) error
	CreateSubject(ctx context.Context, subject *domain.Subject) error
	CreateMajor(ctx context.Context, major *domain.Major) error
	ListMajors(ctx context.Context, institutionID string) ([]domain.Major, error)
	EnrollStudentInMajor(ctx context.Context, enrollment *domain.StudentMajorEnrollment) error
	CountMajorEnrollment(ctx context.Context, majorID string) (int, error)
	FindStudentMajor(ctx context.Context, institutionID, studentUserID string) (*domain.StudentMajorEnrollment, error)
}

// AcademicService enforces the R1 academic rules.
type AcademicService struct {
	repo AcademicRepository
}

func NewAcademicService(repo AcademicRepository) *AcademicService {
	return &AcademicService{repo: repo}
}

func (s *AcademicService) newID() (string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", fmt.Errorf("academic id: %w", err)
	}
	return id.String(), nil
}

func (s *AcademicService) CreateAcademicYear(ctx context.Context, institutionID, name string, active bool) (*domain.AcademicYear, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if institutionID == "" || name == "" {
		return nil, errors.New("academic year institution and name are required")
	}
	id, err := s.newID()
	if err != nil {
		return nil, err
	}
	year := &domain.AcademicYear{ID: id, FoundationID: foundationID, InstitutionID: institutionID, Name: name, Active: active}
	if err := s.repo.CreateAcademicYear(ctx, year); err != nil {
		return nil, err
	}
	return year, nil
}

func (s *AcademicService) ListAcademicYears(ctx context.Context, institutionID string) ([]domain.AcademicYear, error) {
	return s.repo.ListAcademicYears(ctx, institutionID)
}

func (s *AcademicService) SetActiveAcademicYear(ctx context.Context, institutionID, yearID string) error {
	if _, err := domain.TenantFromContext(ctx); err != nil {
		return err
	}
	if institutionID == "" || yearID == "" {
		return errors.New("academic year activation needs institution and year")
	}
	return s.repo.SetActiveAcademicYear(ctx, institutionID, yearID)
}

func (s *AcademicService) CreateClassroom(ctx context.Context, institutionID, academicYearID, name string, capacity int, homeroomTeacherID string) (*domain.Classroom, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if institutionID == "" || academicYearID == "" || name == "" || capacity <= 0 {
		return nil, errors.New("classroom needs institution, year, name and positive capacity")
	}
	id, err := s.newID()
	if err != nil {
		return nil, err
	}
	classroom := &domain.Classroom{
		ID: id, FoundationID: foundationID, InstitutionID: institutionID,
		AcademicYearID: academicYearID, Name: name, Capacity: capacity,
		HomeroomTeacherID: homeroomTeacherID,
	}
	if err := s.repo.CreateClassroom(ctx, classroom); err != nil {
		return nil, err
	}
	return classroom, nil
}

func (s *AcademicService) CreateSubject(ctx context.Context, institutionID, name string, passingScore int, weight float64) (*domain.Subject, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if institutionID == "" || name == "" || passingScore < 0 || passingScore > 100 || weight <= 0 {
		return nil, errors.New("subject needs institution, name, KKM 0-100 and positive weight")
	}
	id, err := s.newID()
	if err != nil {
		return nil, err
	}
	subject := &domain.Subject{
		ID: id, FoundationID: foundationID, InstitutionID: institutionID,
		Name: name, PassingScore: passingScore, Weight: weight,
	}
	if err := s.repo.CreateSubject(ctx, subject); err != nil {
		return nil, err
	}
	return subject, nil
}

func (s *AcademicService) CreateMajor(ctx context.Context, institutionID, name string, quota int) (*domain.Major, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if institutionID == "" || name == "" || quota < 0 {
		return nil, errors.New("major needs institution, name and non-negative quota")
	}
	id, err := s.newID()
	if err != nil {
		return nil, err
	}
	major := &domain.Major{
		ID: id, FoundationID: foundationID, InstitutionID: institutionID,
		Name: name, Quota: quota, Active: true,
	}
	if err := s.repo.CreateMajor(ctx, major); err != nil {
		return nil, err
	}
	return major, nil
}

func (s *AcademicService) ListMajors(ctx context.Context, institutionID string) ([]domain.Major, error) {
	return s.repo.ListMajors(ctx, institutionID)
}

// EnrollStudentInMajor enforces R1's "one active major per student per
// institution" rule and the optional major quota. A conflict never overwrites
// an existing enrollment.
func (s *AcademicService) EnrollStudentInMajor(ctx context.Context, institutionID, studentUserID, majorID string) (*domain.StudentMajorEnrollment, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if institutionID == "" || studentUserID == "" || majorID == "" {
		return nil, errors.New("major enrollment needs institution, student and major")
	}
	majors, err := s.repo.ListMajors(ctx, institutionID)
	if err != nil {
		return nil, err
	}
	var selected *domain.Major
	for i := range majors {
		if majors[i].ID == majorID {
			selected = &majors[i]
			break
		}
	}
	if selected == nil {
		return nil, domain.ErrNotFound
	}
	if !selected.Active {
		return nil, errors.New("major is not active")
	}
	if _, err := s.repo.FindStudentMajor(ctx, institutionID, studentUserID); err == nil {
		return nil, domain.ErrConflict
	} else if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	count, err := s.repo.CountMajorEnrollment(ctx, majorID)
	if err != nil {
		return nil, err
	}
	if selected.Quota > 0 && count >= selected.Quota {
		return nil, errors.New("major quota is full")
	}
	id, err := s.newID()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	enrollment := &domain.StudentMajorEnrollment{
		ID: id, FoundationID: foundationID, InstitutionID: institutionID,
		StudentUserID: studentUserID, MajorID: majorID,
		EnrolledAt: now, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.repo.EnrollStudentInMajor(ctx, enrollment); err != nil {
		return nil, err
	}
	return enrollment, nil
}
