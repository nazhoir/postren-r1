package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"postren/packages/domain"
)

type stubUserRepoBase struct {
	role        string
	roleErr     error
	assignment  *domain.Assignment
	assignErr   error
	assignments []domain.Assignment
	listErr     error
}

func (s *stubUserRepoBase) Create(context.Context, *domain.User) error     { return nil }
func (s *stubUserRepoBase) CountByFoundation(context.Context) (int, error) { return 0, nil }
func (s *stubUserRepoBase) FindByNIKIndex(context.Context, []byte) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (s *stubUserRepoBase) FindByNIY(context.Context, string) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (s *stubUserRepoBase) List(context.Context) ([]domain.UserView, error)            { return nil, nil }
func (s *stubUserRepoBase) CreateAssignment(context.Context, *domain.Assignment) error { return nil }
func (s *stubUserRepoBase) FindActiveAssignment(context.Context, string) (*domain.Assignment, error) {
	return s.assignment, s.assignErr
}
func (s *stubUserRepoBase) FindRoleByID(context.Context, string) (string, error) {
	return s.role, s.roleErr
}

type stubUserRepoWithList struct {
	stubUserRepoBase
}

func (s *stubUserRepoWithList) ListActiveAssignments(context.Context, string) ([]domain.Assignment, error) {
	return s.assignments, s.listErr
}

type stubUserRepoWithChecker struct {
	stubUserRepoBase
	member    bool
	memberErr error
}

func (s *stubUserRepoWithChecker) HasActiveMembership(context.Context, string) (bool, error) {
	return s.member, s.memberErr
}

func TestUserService_HasActiveMembership(t *testing.T) {
	t.Parallel()
	ctx := domain.WithTenant(context.Background(), "f1")

	var nilSvc *UserService
	if _, err := nilSvc.HasActiveMembership(ctx, "u1"); err == nil {
		t.Fatal("expected nil service error")
	}

	dbErr := errors.New("db failure")
	cases := []struct {
		name    string
		repo    UserRepository
		userID  string
		want    bool
		wantErr bool
	}{
		{
			name:   "empty user denied",
			repo:   &stubUserRepoBase{role: domain.RoleStaff},
			userID: "",
			want:   false,
		},
		{
			name:   "checker delegates true",
			repo:   &stubUserRepoWithChecker{member: true},
			userID: "u1",
			want:   true,
		},
		{
			name:   "checker delegates false",
			repo:   &stubUserRepoWithChecker{member: false},
			userID: "u1",
			want:   false,
		},
		{
			name:    "checker propagates error",
			repo:    &stubUserRepoWithChecker{memberErr: dbErr},
			userID:  "u1",
			wantErr: true,
		},
		{
			name:   "deleted or missing user denied",
			repo:   &stubUserRepoBase{roleErr: domain.ErrNotFound},
			userID: "u1",
			want:   false,
		},
		{
			name:   "non canonical role denied",
			repo:   &stubUserRepoBase{role: "ghost"},
			userID: "u1",
			want:   false,
		},
		{
			name:   "staff with active assignment allowed",
			repo:   &stubUserRepoBase{role: domain.RoleStaff, assignment: &domain.Assignment{ID: "a1"}},
			userID: "u1",
			want:   true,
		},
		{
			name:   "staff without active assignment denied",
			repo:   &stubUserRepoBase{role: domain.RoleStaff, assignErr: domain.ErrNotFound},
			userID: "u1",
			want:   false,
		},
		{
			name:   "student without assignment allowed",
			repo:   &stubUserRepoBase{role: domain.RoleStudent, assignErr: domain.ErrNotFound},
			userID: "u1",
			want:   true,
		},
		{
			name:   "platform admin without assignment allowed",
			repo:   &stubUserRepoBase{role: domain.RolePlatformAdmin, assignErr: domain.ErrNotFound},
			userID: "u1",
			want:   true,
		},
		{
			name:   "assignment lister active assignment allowed",
			repo:   &stubUserRepoWithList{stubUserRepoBase: stubUserRepoBase{role: domain.RoleTeacher, assignments: []domain.Assignment{{ID: "a1"}}}},
			userID: "u1",
			want:   true,
		},
		{
			name:    "assignment lister error fails closed",
			repo:    &stubUserRepoWithList{stubUserRepoBase: stubUserRepoBase{role: domain.RoleTeacher, listErr: dbErr}},
			userID:  "u1",
			wantErr: true,
		},
		{
			name:    "role lookup error fails closed",
			repo:    &stubUserRepoBase{roleErr: dbErr},
			userID:  "u1",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc := NewUserService(tc.repo, nil, time.Now)
			got, err := svc.HasActiveMembership(ctx, tc.userID)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("HasActiveMembership = %v, want %v", got, tc.want)
			}
		})
	}
}
