package application

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"postren/packages/domain"
)

// ErrInvalidLinkToken indicates a missing or non-matching X-Link-Token or birth_date.
var ErrInvalidLinkToken = errors.New("invalid link token or verification data")

// CaptchaVerifier is the port for Turnstile server-side verification.
type CaptchaVerifier interface {
	Verify(ctx context.Context, token, ip string) error
}

// PPDBStore stores applications scoped by ctx tenant.
type PPDBStore interface {
	Append(ctx context.Context, application *domain.PPDBApplication) error
	FindByID(ctx context.Context, id string) (*domain.PPDBApplication, error)
	Decide(ctx context.Context, id, actorID, status, reason string, at time.Time) error
}

type PPDBService struct {
	store    PPDBStore
	users    *UserService
	consents *ConsentService
	captcha  CaptchaVerifier
	audit    *AuditService
	now      Clock
}

func NewPPDBService(store PPDBStore, users *UserService, consents *ConsentService, captcha CaptchaVerifier, audit *AuditService, now Clock) *PPDBService {
	if now == nil {
		now = time.Now
	}
	return &PPDBService{store: store, users: users, consents: consents, captcha: captcha, audit: audit, now: now}
}

// HashLinkToken computes the SHA-256 hex digest of a PPDB X-Link-Token.
func HashLinkToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func generateLinkToken() (string, error) {
	buf := make([]byte, 32) // 256-bit entropy (>= 128-bit requirement)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// Create refuses to process child data before guardian consent and a valid
// CAPTCHA token are present.
func (s *PPDBService) Create(ctx context.Context, name, placeOfBirth string, dateOfBirth time.Time, nik, kk, guardianName, guardianEmail, institutionID, majorID, captchaToken, remoteIP string, consent bool) (*domain.PPDBApplication, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if !consent {
		return nil, ErrConsentDeclined
	}
	if s.captcha == nil {
		return nil, errors.New("ppdb: CAPTCHA is not configured")
	}
	if err := s.captcha.Verify(ctx, captchaToken, remoteIP); err != nil {
		return nil, fmt.Errorf("ppdb captcha: %w", err)
	}
	if name == "" || nik == "" || guardianName == "" || guardianEmail == "" || institutionID == "" {
		return nil, errors.New("ppdb: applicant, guardian and institution are required")
	}

	child, err := s.users.Create(ctx, name, placeOfBirth, dateOfBirth, nik, kk)
	if err != nil {
		return nil, err
	}
	if err := s.consents.Record(ctx, child.ID, child.ID, "admission", true, "guardian consent: "+guardianName); err != nil {
		return nil, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	linkToken, err := generateLinkToken()
	if err != nil {
		return nil, err
	}
	application := &domain.PPDBApplication{
		ID: id.String(), FoundationID: foundationID, UserID: child.ID,
		InstitutionID: institutionID, MajorID: majorID,
		GuardianName: guardianName, GuardianEmail: guardianEmail,
		Status: "submitted", LinkTokenHash: HashLinkToken(linkToken),
		LinkToken: linkToken, BirthDate: dateOfBirth, CreatedAt: s.now(),
	}
	if err := s.store.Append(ctx, application); err != nil {
		return nil, err
	}
	if err := s.audit.Record(ctx, foundationID, child.ID, "ppdb.submit", "ppdb_application", application.ID,
		"guardian consent recorded", nil, application); err != nil {
		return nil, err
	}
	return application, nil
}

func (s *PPDBService) GetStatus(ctx context.Context, id string) (*domain.PPDBApplication, error) {
	return s.store.FindByID(ctx, id)
}

// GetStatusVerified enforces X-Link-Token (>=128-bit) and birth_date verification
// before returning a public PPDB application's status.
func (s *PPDBService) GetStatusVerified(ctx context.Context, id, linkToken string, birthDate time.Time) (*domain.PPDBApplication, error) {
	if len(linkToken) < 32 || birthDate.IsZero() {
		return nil, ErrInvalidLinkToken
	}
	app, err := s.store.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if app.LinkTokenHash == "" {
		return nil, ErrInvalidLinkToken
	}
	gotHash := HashLinkToken(linkToken)
	if subtle.ConstantTimeCompare([]byte(gotHash), []byte(app.LinkTokenHash)) != 1 {
		return nil, ErrInvalidLinkToken
	}
	if !app.BirthDate.IsZero() && app.BirthDate.Format("2006-01-02") != birthDate.Format("2006-01-02") {
		return nil, ErrInvalidLinkToken
	}
	return app, nil
}

func (s *PPDBService) Decide(ctx context.Context, actorID, id, decision, reason string) (*domain.PPDBApplication, error) {
	if _, err := domain.TenantFromContext(ctx); err != nil {
		return nil, err
	}
	switch decision {
	case "accepted", "verified", "rejected":
	default:
		return nil, errors.New("ppdb decision must be accepted, verified, or rejected")
	}
	if actorID == "" {
		return nil, errors.New("ppdb decision needs an actor")
	}
	now := s.now()
	if err := s.store.Decide(ctx, id, actorID, decision, reason, now); err != nil {
		return nil, err
	}
	foundationID, _ := domain.TenantFromContext(ctx)
	if err := s.audit.Record(ctx, foundationID, actorID, "ppdb.decide", "ppdb_application", id, reason, nil, decision); err != nil {
		return nil, err
	}
	return s.store.FindByID(ctx, id)
}
