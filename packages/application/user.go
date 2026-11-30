package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"postren/packages/domain"
)

// ErrDuplicateNIK means another user in the same foundation used the NIK.
var ErrDuplicateNIK = errors.New("duplicate NIK")

// SensitiveDataProtector is the port implemented by the PII adapter.
type SensitiveDataProtector interface {
	Protect(plaintext string) (ciphertext, blindIndex []byte, err error)
}

// TenantSensitiveDataProtector extends SensitiveDataProtector with tenant- and
// field-scoped blind index derivation plus key version tracking.
type TenantSensitiveDataProtector interface {
	ProtectForTenant(foundationID, field, plaintext string) (ciphertext, blindIndex []byte, err error)
	KeyVersion() int
}

// UserRepository stores people and placements. All reads are scoped to the
// tenant in ctx; no caller supplies a foundation id from a request body.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	CountByFoundation(ctx context.Context) (int, error)
	FindByNIKIndex(ctx context.Context, blindIndex []byte) (*domain.User, error)
	FindByNIY(ctx context.Context, niy string) (*domain.User, error)
	List(ctx context.Context) ([]domain.UserView, error)
	CreateAssignment(ctx context.Context, assignment *domain.Assignment) error
	FindActiveAssignment(ctx context.Context, userID string) (*domain.Assignment, error)
}

// UserService owns NIY generation, NIK/KK protection and placements.
type UserService struct {
	repo      UserRepository
	protector SensitiveDataProtector
	now       Clock
}

func NewUserService(repo UserRepository, protector SensitiveDataProtector, now Clock) *UserService {
	if now == nil {
		now = time.Now
	}
	return &UserService{repo: repo, protector: protector, now: now}
}

// roleReader is optional so existing fakes keep satisfying UserRepository.
type roleReader interface {
	FindRoleByID(ctx context.Context, userID string) (string, error)
}

// MembershipChecker is optional so existing repository doubles keep satisfying UserRepository.
type MembershipChecker interface {
	HasActiveMembership(ctx context.Context, userID string) (bool, error)
}

// CurrentRole resolves the role of a session user for web authorization.
func (s *UserService) CurrentRole(ctx context.Context, userID string) (string, error) {
	reader, ok := s.repo.(roleReader)
	if !ok {
		return "", errors.New("user repository does not support role lookup")
	}
	return reader.FindRoleByID(ctx, userID)
}

// HasActiveMembership verifies userID is an active, non-deleted, unbanned member
// of the tenant in ctx (and has at least one active assignment if assignment
// records exist for that user in the foundation).
func (s *UserService) HasActiveMembership(ctx context.Context, userID string) (bool, error) {
	if s == nil || s.repo == nil {
		return false, errors.New("user repository is not configured")
	}
	if strings.TrimSpace(userID) == "" {
		return false, nil
	}
	if checker, ok := s.repo.(MembershipChecker); ok {
		return checker.HasActiveMembership(ctx, userID)
	}
	role, err := s.CurrentRole(ctx, userID)
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !domain.IsCanonicalRole(role) {
		return false, nil
	}
	if lister, ok := s.repo.(AssignmentReader); ok {
		assignments, listErr := lister.ListActiveAssignments(ctx, userID)
		if listErr != nil {
			return false, listErr
		}
		if len(assignments) > 0 {
			return true, nil
		}
	} else {
		_, assignErr := s.repo.FindActiveAssignment(ctx, userID)
		if assignErr == nil {
			return true, nil
		}
		if !errors.Is(assignErr, domain.ErrNotFound) {
			return false, assignErr
		}
	}
	return role == domain.RoleStudent || role == domain.RoleGuardian || role == domain.RolePlatformAdmin, nil
}

func (s *UserService) protectField(foundationID, field, plaintext string) (ciphertext, blindIndex []byte, keyVersion int, err error) {
	if tp, ok := s.protector.(TenantSensitiveDataProtector); ok {
		c, b, err := tp.ProtectForTenant(foundationID, field, plaintext)
		return c, b, tp.KeyVersion(), err
	}
	c, b, err := s.protector.Protect(plaintext)
	return c, b, 1, err
}

// Create records a user and returns a view without raw identity numbers.
func (s *UserService) Create(ctx context.Context, name, birthPlace string, birthDate time.Time, nik, kk string) (*domain.UserView, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if name == "" || nik == "" {
		return nil, errors.New("user name and NIK are required")
	}
	nikCipher, nikIndex, keyVersion, err := s.protectField(foundationID, "nik", normalizeNIK(nik))
	if err != nil {
		return nil, err
	}
	var kkCipher, kkIndex []byte
	if kk != "" {
		kkCipher, kkIndex, _, err = s.protectField(foundationID, "kk", kk)
		if err != nil {
			return nil, err
		}
	}
	if _, err := s.repo.FindByNIKIndex(ctx, nikIndex); err == nil {
		return nil, ErrDuplicateNIK
	} else if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	count, err := s.repo.CountByFoundation(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	user := &domain.User{
		ID:            id.String(),
		FoundationID:  foundationID,
		NIY:           fmt.Sprintf("%d%04d", s.now().Year(), count+1),
		Name:          name,
		BirthPlace:    birthPlace,
		BirthDate:     birthDate,
		NIKCiphertext: nikCipher,
		NIKBlindIndex: nikIndex,
		KKCiphertext:  kkCipher,
		KKBlindIndex:  kkIndex,
		PIIKeyVersion: keyVersion,
	}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	return &domain.UserView{
		ID: user.ID, NIY: user.NIY, Name: user.Name,
		BirthPlace: user.BirthPlace, BirthDate: user.BirthDate,
	}, nil
}

func (s *UserService) List(ctx context.Context) ([]domain.UserView, error) {
	return s.repo.List(ctx)
}

func (s *UserService) FindByNIY(ctx context.Context, niy string) (*domain.UserView, error) {
	user, err := s.repo.FindByNIY(ctx, niy)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &domain.UserView{
		ID: user.ID, NIY: user.NIY, Name: user.Name,
		BirthPlace: user.BirthPlace, BirthDate: user.BirthDate,
	}, nil
}

// Assign records a new jabatan assignment. History is append-only: an old
// assignment is closed by setting valid_until, never overwritten.
func (s *UserService) Assign(ctx context.Context, userID, institutionID, positionID string, validFrom time.Time, validUntil *time.Time) error {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	return s.repo.CreateAssignment(ctx, &domain.Assignment{
		ID: id.String(), FoundationID: foundationID,
		UserID: userID, InstitutionID: institutionID, PositionID: positionID,
		ValidFrom: validFrom, ValidUntil: validUntil,
	})
}

func (s *UserService) ActiveAssignment(ctx context.Context, userID string) (*domain.Assignment, error) {
	return s.repo.FindActiveAssignment(ctx, userID)
}
