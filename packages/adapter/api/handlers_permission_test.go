package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"postren/packages/application"
	"postren/packages/domain"
	"postren/packages/infrastructure/security"
	"postren/packages/observability"
)

type rbacPermRepo struct {
	perms []domain.PositionPermission
}

func (r *rbacPermRepo) ListByPosition(_ context.Context, foundationID, positionID string) ([]domain.PositionPermission, error) {
	var out []domain.PositionPermission
	for _, p := range r.perms {
		if p.FoundationID == foundationID && p.PositionID == positionID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *rbacPermRepo) ListByFoundation(_ context.Context, foundationID string) ([]domain.PositionPermission, error) {
	var out []domain.PositionPermission
	for _, p := range r.perms {
		if p.FoundationID == foundationID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *rbacPermRepo) ReplaceForPosition(context.Context, string, string, []domain.PositionPermission) error {
	return nil
}

type rbacPositionLister struct {
	positions []domain.Position
}

func (l *rbacPositionLister) ListPositions(context.Context) ([]domain.Position, error) {
	return l.positions, nil
}

type rbacAssignmentReader struct {
	byUser map[string][]domain.Assignment
}

func (a *rbacAssignmentReader) ListActiveAssignments(_ context.Context, userID string) ([]domain.Assignment, error) {
	return a.byUser[userID], nil
}

type rbacAttendanceStore struct{}

func (rbacAttendanceStore) Append(context.Context, *domain.Attendance) error { return nil }
func (rbacAttendanceStore) List(context.Context, string, time.Time, time.Time) ([]domain.Attendance, error) {
	return nil, nil
}

type rbacInvoiceStore struct{}

func (rbacInvoiceStore) List(context.Context) ([]domain.Invoice, error) { return nil, nil }

type rbacKPIStore struct{}

func (rbacKPIStore) Compute(context.Context) (*domain.KPI, error) {
	return &domain.KPI{Attendance: 0.95, GradeTrend: 85}, nil
}

func rbacTestApp(perms []domain.PositionPermission, assignments map[string][]domain.Assignment) (*fiber.App, string) {
	hash, _ := application.HashPassword("secretpassword")
	accounts := &tokenAccounts{byNIY: map[string]*domain.LoginAccount{
		"123456": {
			Account: domain.Account{ID: "acc-1", UserID: "user-1", PasswordHash: hash},
			NIY:     "123456", Email: "user@pilot.postren.example",
		},
	}}
	sessions := &tokenSessions{byToken: map[string]string{"sess-1": "user-1"}}
	tokenStore := newTokenStoreFake()
	auditSvc := application.NewAuditService(fakeAuditStore{}, time.Now)
	userSvc := application.NewUserService(&fakeUserRepo{}, fakeProtector{}, time.Now)
	consentSvc := application.NewConsentService(fakeConsentRepo{}, auditSvc, time.Now)
	signer, _ := security.NewTenantWebhookSigner("test-master-secret-0123456789")

	positions := []domain.Position{
		{ID: "pos-teacher", FoundationID: "foundation-1", Name: "Teacher"},
		{ID: "pos-admin", FoundationID: "foundation-1", Name: "Admin"},
	}
	permSvc := application.NewPermissionService(
		&rbacPermRepo{perms: perms},
		&rbacPositionLister{positions: positions},
		&rbacAssignmentReader{byUser: assignments},
		time.Now,
	)

	deps := &Deps{
		Organizations: application.NewOrganizationService(tokenFoundationRepo{}),
		Users:         userSvc,
		Auth:          application.NewAuthService(accounts, sessions, tokenNotifier{}, time.Now),
		Tokens:        application.NewTokenService(tokenStore, time.Now),
		Sessions:      sessions,
		Invoices:      application.NewInvoiceService(rbacInvoiceStore{}),
		Attendance:    application.NewAttendanceService(rbacAttendanceStore{}, auditSvc, time.Now),
		KPI:           application.NewKPIService(rbacKPIStore{}),
		Webhooks:      application.NewWebhookService(&fakeWebhookStore{byID: map[string]*domain.WebhookSubscription{}}, auditSvc, signer, "", time.Now),
		PPDB:          application.NewPPDBService(&fakePPDBStore{byID: map[string]*domain.PPDBApplication{}}, userSvc, consentSvc, fakeCaptcha{}, auditSvc, time.Now),
		Permissions:   permSvc,
	}
	app := fiber.New()
	app.Use(observability.Middleware())
	Register(app, deps)

	_, tok := doAPI(app, http.MethodPost, "/api/v1/auth/token", `{"grant_type":"password","niy":"123456","password":"secretpassword"}`, nil)
	return app, tok["token"].(string)
}

func TestAPIEndpointsRequireAuthAndPermissions(t *testing.T) {
	t.Parallel()
	assignments := map[string][]domain.Assignment{
		"user-1": {{ID: "a1", FoundationID: "foundation-1", UserID: "user-1", InstitutionID: "inst-1", PositionID: "pos-teacher"}},
	}
	perms := []domain.PositionPermission{
		{ID: "p1", FoundationID: "foundation-1", PositionID: "pos-teacher", Action: "attendance:record", Scope: "classroom", Effect: domain.EffectAllow},
		{ID: "p2", FoundationID: "foundation-1", PositionID: "pos-teacher", Action: "attendance:read", Scope: "classroom", Effect: domain.EffectAllow},
		{ID: "p3", FoundationID: "foundation-1", PositionID: "pos-teacher", Action: "student:read", Scope: "foundation", Effect: domain.EffectDeny},
	}
	app, rawToken := rbacTestApp(perms, assignments)
	auth := map[string]string{fiber.HeaderAuthorization: "Bearer " + rawToken}

	// Unauthenticated GET endpoints return 401 per openapi.yaml BearerAuth contract.
	for _, path := range []string{"/api/v1/students", "/api/v1/invoices", "/api/v1/attendance", "/api/v1/reports/kpi"} {
		status, _ := doAPI(app, http.MethodGet, path, "", nil)
		if status != http.StatusUnauthorized {
			t.Fatalf("unauthenticated GET %s status = %d, want 401", path, status)
		}
	}

	// Teacher allowed to read/record attendance.
	if status, _ := doAPI(app, http.MethodGet, "/api/v1/attendance", "", auth); status != http.StatusOK {
		t.Fatalf("teacher GET /api/v1/attendance status = %d, want 200", status)
	}
	if status, _ := doAPI(app, http.MethodPost, "/api/v1/attendance", `{"student_id":"stu-1","date":"2026-11-29","status":"present"}`, auth); status != http.StatusCreated {
		t.Fatalf("teacher POST /api/v1/attendance status = %d, want 201", status)
	}

	// Unique keys per run: a fixed key can collide with another request in the
	// same process and make the idempotency middleware shadow the RBAC result.
	runID := fmt.Sprintf("%d", time.Now().UnixNano())

	// Teacher denied on students (explicit deny), invoices, KPI, webhooks, PPDB decision, payments.
	deniedCases := []struct {
		method  string
		path    string
		body    string
		headers map[string]string
	}{
		{http.MethodGet, "/api/v1/students", "", auth},
		{http.MethodGet, "/api/v1/invoices", "", auth},
		{http.MethodGet, "/api/v1/reports/kpi", "", auth},
		{http.MethodGet, "/api/v1/webhooks", "", auth},
		{http.MethodPost, "/api/v1/webhooks", `{"url":"https://hooks.example.com/x","events":["payment.recorded"]}`, auth},
		{http.MethodPost, "/api/v1/ppdb/applications/app-1/decision", `{"decision":"accepted"}`, auth},
		{http.MethodPost, "/api/v1/payments", `{"invoice_id":"inv-1","amount":1000,"method":"cash"}`, map[string]string{
			fiber.HeaderAuthorization: "Bearer " + rawToken,
			"Idempotency-Key":         "idem-key-" + runID + "-pay",
		}},
		{http.MethodPost, "/api/v1/payments/pay-1/refund", `{"reason":"duplicate"}`, map[string]string{
			fiber.HeaderAuthorization: "Bearer " + rawToken,
			"Idempotency-Key":         "idem-key-" + runID + "-refund",
		}},
	}
	for _, tc := range deniedCases {
		status, body := doAPI(app, tc.method, tc.path, tc.body, tc.headers)
		if status != http.StatusForbidden || body["code"] != "FORBIDDEN" {
			t.Fatalf("%s %s status=%d body=%v, want 403 FORBIDDEN", tc.method, tc.path, status, body)
		}
	}

	// Wildcard admin allowed on GET /api/v1/students, /invoices, /reports/kpi.
	adminAssignments := map[string][]domain.Assignment{
		"user-1": {{ID: "a2", FoundationID: "foundation-1", UserID: "user-1", InstitutionID: "inst-1", PositionID: "pos-admin"}},
	}
	adminPerms := []domain.PositionPermission{
		{ID: "p4", FoundationID: "foundation-1", PositionID: "pos-admin", Action: "*", Scope: "foundation", Effect: domain.EffectAllow},
	}
	adminApp, adminTok := rbacTestApp(adminPerms, adminAssignments)
	adminAuth := map[string]string{fiber.HeaderAuthorization: "Bearer " + adminTok}
	for _, path := range []string{"/api/v1/students", "/api/v1/invoices", "/api/v1/reports/kpi"} {
		if status, _ := doAPI(adminApp, http.MethodGet, path, "", adminAuth); status != http.StatusOK {
			t.Fatalf("admin GET %s status = %d, want 200", path, status)
		}
	}
}
