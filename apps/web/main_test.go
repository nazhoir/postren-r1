package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"postren/packages/adapter/api"
	"postren/packages/adapter/ratelimit"
	"postren/packages/application"
	"postren/packages/config"
	"postren/packages/domain"
	"postren/packages/infrastructure/persistence/postgres"

	"github.com/gofiber/fiber/v3"
)

func testConfig() config.Config {
	return config.Config{AppEnv: "test", ShutdownTimeout: 2 * time.Second}
}

type roleFakeUserRepo struct {
	role string
}

func (r *roleFakeUserRepo) Create(context.Context, *domain.User) error     { return nil }
func (r *roleFakeUserRepo) CountByFoundation(context.Context) (int, error) { return 0, nil }
func (r *roleFakeUserRepo) FindByNIKIndex(context.Context, []byte) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (r *roleFakeUserRepo) FindByNIY(context.Context, string) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (r *roleFakeUserRepo) List(context.Context) ([]domain.UserView, error)            { return nil, nil }
func (r *roleFakeUserRepo) CreateAssignment(context.Context, *domain.Assignment) error { return nil }
func (r *roleFakeUserRepo) FindActiveAssignment(context.Context, string) (*domain.Assignment, error) {
	return nil, domain.ErrNotFound
}
func (r *roleFakeUserRepo) FindRoleByID(context.Context, string) (string, error) { return r.role, nil }

func roleDeps(role string) *api.Deps {
	return &api.Deps{Users: application.NewUserService(&roleFakeUserRepo{role: role}, nil, time.Now)}
}

func TestWebRoleAllowedFailClosed(t *testing.T) {
	tctx := domain.WithTenant(context.Background(), "foundation-1")
	cases := []struct {
		name    string
		deps    *api.Deps
		userID  string
		allowed []string
		want    bool
	}{
		{"staff allowed for admin writes", roleDeps(domain.RoleStaff), "user-1", []string{domain.RolePlatformAdmin, domain.RoleStaff}, true},
		{"teacher denied for admin writes", roleDeps(domain.RoleTeacher), "user-1", []string{domain.RolePlatformAdmin, domain.RoleStaff}, false},
		{"guardian denied for attendance", roleDeps(domain.RoleGuardian), "user-1", []string{domain.RoleStaff, domain.RoleTeacher}, false},
		{"teacher allowed for attendance", roleDeps(domain.RoleTeacher), "user-1", []string{domain.RoleStaff, domain.RoleTeacher}, true},
		{"missing deps denied", nil, "user-1", []string{domain.RoleStaff}, false},
		{"missing user denied", roleDeps(domain.RoleStaff), "", []string{domain.RoleStaff}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := webRoleAllowed(tctx, tc.deps, tc.userID, tc.allowed...); got != tc.want {
				t.Fatalf("allowed = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFlashCannotBeForgedByQuery(t *testing.T) {
	app := fiber.New()
	app.Get("/saved", func(c fiber.Ctx) error {
		if consumeFlash(c, "/saved", false) == "saved" {
			return c.SendString("saved")
		}
		return c.SendString("plain")
	})
	app.Get("/issue", func(c fiber.Ctx) error {
		return flashRedirect(c, "/saved", "saved", "", false)
	})

	forged, err := app.Test(httptest.NewRequest(http.MethodGet, "/saved?saved=1", nil))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(forged.Body)
	forged.Body.Close()
	if string(body) != "plain" {
		t.Fatalf("forged query produced %q", string(body))
	}

	issued, err := app.Test(httptest.NewRequest(http.MethodGet, "/issue", nil))
	if err != nil {
		t.Fatal(err)
	}
	cookies := issued.Cookies()
	issued.Body.Close()
	if len(cookies) == 0 || cookies[0].Value == "" {
		t.Fatalf("flash cookie missing: %v", cookies)
	}

	req := httptest.NewRequest(http.MethodGet, "/saved", nil)
	req.AddCookie(cookies[0])
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "saved" {
		t.Fatalf("valid flash produced %q", string(body))
	}
}

type fakeReadiness struct {
	err   error
	stats postgres.PoolStats
}

func (f fakeReadiness) Ping(context.Context) error    { return f.err }
func (f fakeReadiness) PoolStats() postgres.PoolStats { return f.stats }

type fakeOrgRepo struct{}

func (fakeOrgRepo) CreateFoundation(context.Context, *domain.Foundation) error { return nil }
func (fakeOrgRepo) FindFoundationBySubdomain(_ context.Context, subdomain string) (*domain.Foundation, error) {
	if subdomain != "pilot" {
		return nil, domain.ErrNotFound
	}
	return &domain.Foundation{ID: "foundation-1", Subdomain: subdomain}, nil
}
func (fakeOrgRepo) CreateInstitution(context.Context, *domain.Institution) error { return nil }
func (fakeOrgRepo) ListInstitutions(context.Context) ([]domain.Institution, error) {
	return nil, nil
}
func (fakeOrgRepo) CreatePosition(context.Context, *domain.Position) error { return nil }

type fakeSessionStore struct {
	sessions map[string]string
}

func (s *fakeSessionStore) Create(_ context.Context, userID string) (string, error) {
	s.sessions["sess-"+userID] = userID
	return "sess-" + userID, nil
}
func (s *fakeSessionStore) Get(_ context.Context, token string) (string, error) {
	uid, ok := s.sessions[token]
	if !ok {
		return "", domain.ErrNotFound
	}
	return uid, nil
}

type fakeTokenStore struct {
	saved []*domain.APIToken
}

func (s *fakeTokenStore) Save(_ context.Context, token *domain.APIToken) error {
	s.saved = append(s.saved, token)
	return nil
}
func (s *fakeTokenStore) FindByHash(context.Context, string) (*domain.APIToken, error) {
	return nil, domain.ErrNotFound
}
func (s *fakeTokenStore) FindByID(context.Context, string) (*domain.APIToken, error) {
	return nil, domain.ErrNotFound
}

func TestHomeRenders(t *testing.T) {
	app := newApp(testConfig())
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `<html lang="id">`) {
		t.Fatalf("home HTML missing expected marker: %s", string(body))
	}
}

func TestHomeRedirectsInProduction(t *testing.T) {
	prodCfg := config.Config{AppEnv: "production", ShutdownTimeout: 2 * time.Second}
	deps := &api.Deps{
		Organizations: application.NewOrganizationService(fakeOrgRepo{}),
		Sessions:      &fakeSessionStore{sessions: map[string]string{"active-session": "user-1"}},
	}
	app := newApp(prodCfg, deps)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "/login" {
		t.Fatalf("unauthenticated prod /: status=%d location=%q, want 302 /login", resp.StatusCode, resp.Header.Get("Location"))
	}

	authReq := httptest.NewRequest(http.MethodGet, "/", nil)
	authReq.Host = "pilot.example.com"
	authReq.AddCookie(&http.Cookie{Name: "session_id", Value: "active-session"})
	resp2, err := app.Test(authReq)
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusFound || resp2.Header.Get("Location") != "/dashboard" {
		t.Fatalf("authenticated prod /: status=%d location=%q, want 302 /dashboard", resp2.StatusCode, resp2.Header.Get("Location"))
	}
}

func TestHealthzIsPublic(t *testing.T) {
	app := newApp(testConfig())
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" || body["request_id"] == "" {
		t.Fatalf("unexpected healthz body: %v", body)
	}
}

func TestReadyzReportsPoolHealth(t *testing.T) {
	// Unconfigured DB -> 503
	app := newApp(testConfig())
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("unconfigured readyz status = %d, want 503", resp.StatusCode)
	}

	// Healthy DB -> 200 with db_pool + request_id
	readyApp := newApp(testConfig(), &api.Deps{
		Readiness: fakeReadiness{stats: postgres.PoolStats{Open: 5, Idle: 4, InUse: 1}},
	})
	resp2, err := readyApp.Test(httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("healthy readyz status = %d, want 200", resp2.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(resp2.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ready" || body["request_id"] == "" {
		t.Fatalf("unexpected readyz body: %v", body)
	}
	pool, _ := body["db_pool"].(map[string]any)
	if pool["open"] != float64(5) || pool["idle"] != float64(4) || pool["in_use"] != float64(1) {
		t.Fatalf("unexpected db_pool: %v", pool)
	}

	// Failing DB ping -> 503
	downApp := newApp(testConfig(), &api.Deps{
		Readiness: fakeReadiness{err: errors.New("connection refused")},
	})
	resp3, err := downApp.Test(httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if err != nil {
		t.Fatal(err)
	}
	resp3.Body.Close()
	if resp3.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("failing readyz status = %d, want 503", resp3.StatusCode)
	}
}

func TestLoginRateLimited(t *testing.T) {
	app := newApp(testConfig())
	for i := 0; i < ratelimit.LoginMax; i++ {
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("niy=123456&password=short"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests {
			t.Fatalf("request %d unexpectedly rate limited", i+1)
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("niy=123456&password=short"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", resp.StatusCode)
	}
}

func TestAppAPITokensRequiresCSRFAndSession(t *testing.T) {
	sessions := &fakeSessionStore{sessions: map[string]string{"valid-sess": "user-1"}}
	tokens := &fakeTokenStore{}
	deps := &api.Deps{
		Organizations: application.NewOrganizationService(fakeOrgRepo{}),
		Sessions:      sessions,
		Tokens:        application.NewTokenService(tokens, time.Now),
	}
	app := newApp(testConfig(), deps)

	// Missing CSRF -> 403
	req := httptest.NewRequest(http.MethodPost, "/app/api-tokens", nil)
	req.Host = "pilot.postren.example"
	req.AddCookie(&http.Cookie{Name: "session_id", Value: "valid-sess"})
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("missing CSRF status = %d, want 403", resp.StatusCode)
	}

	// Valid CSRF, missing session -> 401
	req2 := httptest.NewRequest(http.MethodPost, "/app/api-tokens", nil)
	req2.Host = "pilot.postren.example"
	req2.AddCookie(&http.Cookie{Name: "csrf_token", Value: "csrf-abc"})
	req2.Header.Set("X-CSRF-Token", "csrf-abc")
	resp2, err := app.Test(req2)
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing session status = %d, want 401", resp2.StatusCode)
	}

	// Valid CSRF + valid session -> 201 with opaque token
	req3 := httptest.NewRequest(http.MethodPost, "/app/api-tokens", nil)
	req3.Host = "pilot.postren.example"
	req3.AddCookie(&http.Cookie{Name: "csrf_token", Value: "csrf-abc"})
	req3.AddCookie(&http.Cookie{Name: "session_id", Value: "valid-sess"})
	req3.Header.Set("X-CSRF-Token", "csrf-abc")
	resp3, err := app.Test(req3)
	if err != nil {
		t.Fatal(err)
	}
	defer resp3.Body.Close()
	if resp3.StatusCode != http.StatusCreated {
		t.Fatalf("valid web token issue status = %d, want 201", resp3.StatusCode)
	}
	var out map[string]any
	if err := json.NewDecoder(resp3.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out["id"] == "" || out["token"] == "" || out["request_id"] == "" {
		t.Fatalf("unexpected token response: %v", out)
	}
	if len(tokens.saved) != 1 || tokens.saved[0].UserID != "user-1" {
		t.Fatalf("unexpected saved tokens: %+v", tokens.saved)
	}
}

func TestShutdownReleasesPort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := ln.Addr().String()

	app := newApp(testConfig())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = app.Listener(ln)
	}()

	// Give the server a moment to start accepting.
	time.Sleep(20 * time.Millisecond)

	if err := app.ShutdownWithContext(t.Context()); err != nil {
		t.Fatalf("ShutdownWithContext: %v", err)
	}

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("server goroutine did not exit after shutdown")
	}

	probe, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatalf("port %s not released after shutdown: %v", address, err)
	}
	probe.Close()
}

type capturingAuditStore struct {
	entries []*domain.AuditEntry
}

func (s *capturingAuditStore) Append(_ context.Context, entry *domain.AuditEntry) error {
	copy := *entry
	s.entries = append(s.entries, &copy)
	return nil
}

func TestWebInstitutionAndPositionAuditNotDuplicated(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		formBody   string
		wantAction string
		wantEntity string
	}{
		{
			name:       "POST /institutions records single institution.create audit via service",
			path:       "/institutions",
			formBody:   "name=MA+Al-Hidayah&type=madrasah&education_level=MA",
			wantAction: "institution.create",
			wantEntity: "institution",
		},
		{
			name:       "POST /institutions/positions records single position.create audit via service",
			path:       "/institutions/positions",
			formBody:   "name=Bendahara",
			wantAction: "position.create",
			wantEntity: "position",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auditStore := &capturingAuditStore{}
			auditSvc := application.NewAuditService(auditStore, time.Now)
			deps := &api.Deps{
				Organizations: application.NewOrganizationService(fakeOrgRepo{}).WithAudit(auditSvc),
				Users:         application.NewUserService(&roleFakeUserRepo{role: domain.RoleStaff}, nil, time.Now),
				Sessions:      &fakeSessionStore{sessions: map[string]string{"staff-sess": "user-staff"}},
				Audit:         auditSvc,
			}
			app := newApp(testConfig(), deps)

			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.formBody))
			req.Host = "pilot.postren.example"
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.AddCookie(&http.Cookie{Name: "session_id", Value: "staff-sess"})
			req.AddCookie(&http.Cookie{Name: "csrf_token", Value: "csrf-xyz"})
			req.Header.Set("X-CSRF-Token", "csrf-xyz")

			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()

			if resp.StatusCode != http.StatusSeeOther {
				t.Fatalf("status = %d, want 303", resp.StatusCode)
			}
			if len(auditStore.entries) != 1 {
				t.Fatalf("audit entries = %d, want 1 (no duplication)", len(auditStore.entries))
			}
			got := auditStore.entries[0]
			if got.FoundationID != "foundation-1" {
				t.Errorf("foundation_id = %q, want %q", got.FoundationID, "foundation-1")
			}
			if got.ActorID != "user-staff" {
				t.Errorf("actor_id = %q, want %q", got.ActorID, "user-staff")
			}
			if got.Action != tt.wantAction {
				t.Errorf("action = %q, want %q", got.Action, tt.wantAction)
			}
			if got.Entity != tt.wantEntity {
				t.Errorf("entity = %q, want %q", got.Entity, tt.wantEntity)
			}
		})
	}
}

type fakePermRepo struct {
	perms []domain.PositionPermission
}

func (r *fakePermRepo) ListByPosition(_ context.Context, foundationID, positionID string) ([]domain.PositionPermission, error) {
	var out []domain.PositionPermission
	for _, p := range r.perms {
		if p.FoundationID == foundationID && p.PositionID == positionID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *fakePermRepo) ListByFoundation(_ context.Context, foundationID string) ([]domain.PositionPermission, error) {
	var out []domain.PositionPermission
	for _, p := range r.perms {
		if p.FoundationID == foundationID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *fakePermRepo) ReplaceForPosition(context.Context, string, string, []domain.PositionPermission) error {
	return nil
}

type fakePosLister struct {
	positions []domain.Position
}

func (l *fakePosLister) ListPositions(context.Context) ([]domain.Position, error) {
	return l.positions, nil
}

type fakeAssignReader struct {
	byUser map[string][]domain.Assignment
}

func (a *fakeAssignReader) ListActiveAssignments(_ context.Context, userID string) ([]domain.Assignment, error) {
	return a.byUser[userID], nil
}

func TestWebPermissionAllowedEnforcesGranularRBAC(t *testing.T) {
	tctx := domain.WithTenant(context.Background(), "foundation-1")
	permSvc := application.NewPermissionService(
		&fakePermRepo{
			perms: []domain.PositionPermission{
				{ID: "pp1", FoundationID: "foundation-1", PositionID: "pos-teacher", Action: "attendance:record", Scope: "classroom", Effect: domain.EffectAllow},
				{ID: "pp2", FoundationID: "foundation-1", PositionID: "pos-blocker", Action: "attendance:record", Scope: "classroom", Effect: domain.EffectDeny},
				{ID: "pp3", FoundationID: "foundation-1", PositionID: "pos-head", Action: "academic:manage", Scope: "institution", Effect: domain.EffectAllow},
			},
		},
		&fakePosLister{
			positions: []domain.Position{
				{ID: "pos-teacher", FoundationID: "foundation-1", Name: "Teacher"},
				{ID: "pos-blocker", FoundationID: "foundation-1", Name: "Blocker"},
				{ID: "pos-head", FoundationID: "foundation-1", Name: "Head"},
			},
		},
		&fakeAssignReader{
			byUser: map[string][]domain.Assignment{
				"u-teacher": {{ID: "a1", FoundationID: "foundation-1", UserID: "u-teacher", InstitutionID: "inst-1", PositionID: "pos-teacher"}},
				"u-denied": {
					{ID: "a2", FoundationID: "foundation-1", UserID: "u-denied", InstitutionID: "inst-1", PositionID: "pos-teacher"},
					{ID: "a3", FoundationID: "foundation-1", UserID: "u-denied", InstitutionID: "inst-1", PositionID: "pos-blocker"},
				},
				"u-head": {{ID: "a4", FoundationID: "foundation-1", UserID: "u-head", InstitutionID: "inst-1", PositionID: "pos-head"}},
			},
		},
		time.Now,
	)

	teacherDeps := &api.Deps{
		Users:       application.NewUserService(&roleFakeUserRepo{role: domain.RoleTeacher}, nil, time.Now),
		Permissions: permSvc,
	}
	if !webPermissionAllowed(tctx, teacherDeps, "u-teacher", "attendance:record", domain.ScopeClassroom, "", domain.RoleStaff, domain.RoleTeacher) {
		t.Fatal("teacher with attendance:record should be allowed")
	}
	if webPermissionAllowed(tctx, teacherDeps, "u-denied", "attendance:record", domain.ScopeClassroom, "", domain.RoleStaff, domain.RoleTeacher) {
		t.Fatal("explicit deny should override base teacher role")
	}

	staffDeps := &api.Deps{
		Users:       application.NewUserService(&roleFakeUserRepo{role: domain.RoleStaff}, nil, time.Now),
		Permissions: permSvc,
	}
	if webPermissionAllowed(tctx, staffDeps, "u-head", "institution:manage", domain.ScopeFoundation, "", domain.RolePlatformAdmin, domain.RoleStaff) {
		t.Fatal("staff without institution:manage permission should be denied")
	}
	if !webPermissionAllowed(tctx, staffDeps, "u-head", "academic:manage", domain.ScopeInstitution, "inst-1", domain.RolePlatformAdmin, domain.RoleStaff) {
		t.Fatal("staff with academic:manage permission should be allowed")
	}
}

func TestWebRoutesEnforceGranularPermissions(t *testing.T) {
	sessions := &fakeSessionStore{sessions: map[string]string{"sess-head": "u-head"}}
	permSvc := application.NewPermissionService(
		&fakePermRepo{
			perms: []domain.PositionPermission{
				{ID: "pp1", FoundationID: "foundation-1", PositionID: "pos-head", Action: "academic:manage", Scope: "institution", Effect: domain.EffectAllow},
			},
		},
		&fakePosLister{positions: []domain.Position{{ID: "pos-head", FoundationID: "foundation-1", Name: "Head"}}},
		&fakeAssignReader{byUser: map[string][]domain.Assignment{
			"u-head": {{ID: "a1", FoundationID: "foundation-1", UserID: "u-head", InstitutionID: "inst-1", PositionID: "pos-head"}},
		}},
		time.Now,
	)
	deps := &api.Deps{
		Organizations: application.NewOrganizationService(fakeOrgRepo{}),
		Sessions:      sessions,
		Users:         application.NewUserService(&roleFakeUserRepo{role: domain.RoleStaff}, nil, time.Now),
		Permissions:   permSvc,
	}
	app := newApp(testConfig(), deps)

	postForm := func(path, body string) int {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Host = "pilot.postren.example"
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-CSRF-Token", "csrf-1")
		req.AddCookie(&http.Cookie{Name: "csrf_token", Value: "csrf-1"})
		req.AddCookie(&http.Cookie{Name: "session_id", Value: "sess-head"})
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}

	// Head has academic:manage only, so institution/position/staff/attendance writes return 403.
	if got := postForm("/institutions", "name=SD+Baru&type=school&education_level=SD"); got != http.StatusForbidden {
		t.Fatalf("POST /institutions status = %d, want 403", got)
	}
	if got := postForm("/institutions/positions", "name=Bendahara"); got != http.StatusForbidden {
		t.Fatalf("POST /institutions/positions status = %d, want 403", got)
	}
	if got := postForm("/staff", "name=Bendahara"); got != http.StatusForbidden {
		t.Fatalf("POST /staff status = %d, want 403", got)
	}
	if got := postForm("/attendance", "student_id=s1&date=2026-11-29&status=present"); got != http.StatusForbidden {
		t.Fatalf("POST /attendance status = %d, want 403", got)
	}
}

type multiTenantOrgRepo struct {
	bySubdomain map[string]*domain.Foundation
	byID        map[string]*domain.Foundation
	createdInst []*domain.Institution
}

func (r *multiTenantOrgRepo) CreateFoundation(context.Context, *domain.Foundation) error { return nil }
func (r *multiTenantOrgRepo) FindFoundationBySubdomain(_ context.Context, subdomain string) (*domain.Foundation, error) {
	f, ok := r.bySubdomain[subdomain]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return f, nil
}
func (r *multiTenantOrgRepo) FindFoundationByID(_ context.Context, id string) (*domain.Foundation, error) {
	f, ok := r.byID[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return f, nil
}
func (r *multiTenantOrgRepo) CreateInstitution(_ context.Context, inst *domain.Institution) error {
	r.createdInst = append(r.createdInst, inst)
	return nil
}
func (r *multiTenantOrgRepo) ListInstitutions(context.Context) ([]domain.Institution, error) {
	return nil, nil
}
func (r *multiTenantOrgRepo) CreatePosition(context.Context, *domain.Position) error { return nil }

type multiTenantUserRepo struct {
	rolesByTenant      map[string]string
	membershipByTenant map[string]bool
	assignments        map[string][]domain.Assignment
}

func (r *multiTenantUserRepo) Create(context.Context, *domain.User) error     { return nil }
func (r *multiTenantUserRepo) CountByFoundation(context.Context) (int, error) { return 0, nil }
func (r *multiTenantUserRepo) FindByNIKIndex(context.Context, []byte) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (r *multiTenantUserRepo) FindByNIY(context.Context, string) (*domain.User, error) {
	return nil, domain.ErrNotFound
}
func (r *multiTenantUserRepo) List(context.Context) ([]domain.UserView, error)            { return nil, nil }
func (r *multiTenantUserRepo) CreateAssignment(context.Context, *domain.Assignment) error { return nil }
func (r *multiTenantUserRepo) FindActiveAssignment(context.Context, string) (*domain.Assignment, error) {
	return nil, domain.ErrNotFound
}
func (r *multiTenantUserRepo) FindRoleByID(ctx context.Context, _ string) (string, error) {
	tid, err := domain.TenantFromContext(ctx)
	if err != nil {
		return "", err
	}
	role, ok := r.rolesByTenant[tid]
	if !ok {
		return "", domain.ErrNotFound
	}
	return role, nil
}
func (r *multiTenantUserRepo) HasActiveMembership(ctx context.Context, userID string) (bool, error) {
	tid, err := domain.TenantFromContext(ctx)
	if err != nil {
		return false, err
	}
	return r.membershipByTenant[tid+":"+userID], nil
}
func (r *multiTenantUserRepo) ListActiveAssignments(ctx context.Context, userID string) ([]domain.Assignment, error) {
	tid, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	return r.assignments[tid+":"+userID], nil
}

type tenantSwitchAuditStore struct {
	entries []*domain.AuditEntry
}

func (s *tenantSwitchAuditStore) Append(_ context.Context, e *domain.AuditEntry) error {
	s.entries = append(s.entries, e)
	return nil
}

type tenantSwitchAccounts struct {
	byNIY map[string]*domain.LoginAccount
}

func (s *tenantSwitchAccounts) FindByNIY(_ context.Context, niy string) (*domain.LoginAccount, error) {
	acc, ok := s.byNIY[niy]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copy := *acc
	return &copy, nil
}
func (s *tenantSwitchAccounts) FindByUserID(context.Context, string) (*domain.LoginAccount, error) {
	return nil, domain.ErrNotFound
}
func (s *tenantSwitchAccounts) Save(context.Context, *domain.LoginAccount) error { return nil }

type tenantSwitchNotifier struct{}

func (tenantSwitchNotifier) SendOTP(context.Context, string, string, string) error { return nil }

type tenantSwitchMFAStore struct{}

func (tenantSwitchMFAStore) Save(context.Context, string, string, string) error { return nil }
func (tenantSwitchMFAStore) Load(context.Context, string, string) (string, error) {
	return "", domain.ErrNotFound
}
func (tenantSwitchMFAStore) Enable(context.Context, string, string) error { return nil }

type tenantSwitchTOTP struct{}

func (tenantSwitchTOTP) Generate(string, string) (string, string, error) {
	return "SECRET", "otpauth://totp/Postren", nil
}
func (tenantSwitchTOTP) Validate(string, string, time.Time) bool { return true }

func tenantSwitchTestSetup() (*fiber.App, *multiTenantUserRepo, *tenantSwitchAuditStore, *fakeTokenStore, string, string) {
	idA := "01a22499-f801-7001-8188-939ea9b4bfca"
	idB := "01a22499-f855-7055-95ac-b7c2cdd8e3ee"
	orgRepo := &multiTenantOrgRepo{
		bySubdomain: map[string]*domain.Foundation{
			"pilot":    {ID: idA, Name: "Pilot A", Subdomain: "pilot"},
			"tenant-b": {ID: idB, Name: "Tenant B", Subdomain: "tenant-b"},
		},
		byID: map[string]*domain.Foundation{
			idA: {ID: idA, Name: "Pilot A", Subdomain: "pilot"},
			idB: {ID: idB, Name: "Tenant B", Subdomain: "tenant-b"},
		},
	}
	userRepo := &multiTenantUserRepo{
		rolesByTenant: map[string]string{
			idA: domain.RoleStaff,
			idB: domain.RoleGuardian,
		},
		membershipByTenant: map[string]bool{
			idA + ":user-1": true,
			idB + ":user-1": true,
		},
		assignments: map[string][]domain.Assignment{
			idA + ":user-1": {{ID: "a1", FoundationID: idA, UserID: "user-1", InstitutionID: "inst-a", PositionID: "pos-admin-a"}},
			idB + ":user-1": {{ID: "a2", FoundationID: idB, UserID: "user-1", InstitutionID: "inst-b", PositionID: "pos-guardian-b"}},
		},
	}
	permRepo := &fakePermRepo{
		perms: []domain.PositionPermission{
			{ID: "p1", FoundationID: idA, PositionID: "pos-admin-a", Action: "*", Scope: "foundation", Effect: domain.EffectAllow},
			{ID: "p2", FoundationID: idB, PositionID: "pos-guardian-b", Action: "institution:manage", Scope: "foundation", Effect: domain.EffectDeny},
		},
	}
	posLister := &fakePosLister{
		positions: []domain.Position{
			{ID: "pos-admin-a", FoundationID: idA, Name: "Admin A"},
			{ID: "pos-guardian-b", FoundationID: idB, Name: "Guardian B"},
		},
	}
	auditStore := &tenantSwitchAuditStore{}
	auditSvc := application.NewAuditService(auditStore, time.Now)
	tokenStore := &fakeTokenStore{}
	hash, _ := application.HashPassword("secretpassword123")
	accounts := &tenantSwitchAccounts{
		byNIY: map[string]*domain.LoginAccount{
			"20260021": {
				Account: domain.Account{ID: "acc-1", UserID: "user-1", PasswordHash: hash, Status: "active"},
				NIY:     "20260021", Email: "andi@pilot.postren.example",
			},
		},
	}
	sessions := &fakeSessionStore{sessions: map[string]string{"sess-user-1": "user-1"}}

	deps := &api.Deps{
		Organizations: application.NewOrganizationService(orgRepo),
		Users:         application.NewUserService(userRepo, nil, time.Now),
		Sessions:      sessions,
		Audit:         auditSvc,
		Tokens:        application.NewTokenService(tokenStore, time.Now),
		Roles:         userRepo,
		MFA:           application.NewMFAService(tenantSwitchMFAStore{}, tenantSwitchTOTP{}, time.Now),
		Auth:          application.NewAuthService(accounts, sessions, tenantSwitchNotifier{}, time.Now),
		Permissions:   application.NewPermissionService(permRepo, posLister, userRepo, time.Now),
	}
	return newApp(testConfig(), deps), userRepo, auditStore, tokenStore, idA, idB
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestTenantSwitchValidationAndAudit(t *testing.T) {
	app, userRepo, auditStore, _, idA, idB := tenantSwitchTestSetup()

	doSwitch := func(host, body string, cookies ...*http.Cookie) *http.Response {
		req := httptest.NewRequest(http.MethodPost, "/app/tenant-switch", strings.NewReader(body))
		req.Host = host
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-CSRF-Token", "csrf-1")
		req.AddCookie(&http.Cookie{Name: "csrf_token", Value: "csrf-1"})
		for _, ck := range cookies {
			req.AddCookie(ck)
		}
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}

	// Missing CSRF -> 403
	reqNoCSRF := httptest.NewRequest(http.MethodPost, "/app/tenant-switch", strings.NewReader("foundation_id="+idB))
	reqNoCSRF.Host = "pilot.postren.example"
	reqNoCSRF.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqNoCSRF.AddCookie(&http.Cookie{Name: "session_id", Value: "sess-user-1"})
	respNoCSRF, _ := app.Test(reqNoCSRF)
	respNoCSRF.Body.Close()
	if respNoCSRF.StatusCode != http.StatusForbidden {
		t.Fatalf("missing CSRF status = %d, want 403", respNoCSRF.StatusCode)
	}

	// Unauthenticated -> 401
	if resp := doSwitch("pilot.postren.example", "foundation_id="+idB); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", resp.StatusCode)
	}

	sess := &http.Cookie{Name: "session_id", Value: "sess-user-1"}

	// Missing foundation -> 400
	if resp := doSwitch("pilot.postren.example", "", sess); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("missing foundation status = %d, want 400", resp.StatusCode)
	}

	// Non-existent foundation -> 404
	if resp := doSwitch("pilot.postren.example", "foundation=nonexistent", sess); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown foundation status = %d, want 404", resp.StatusCode)
	}

	// Unauthorized user without membership in B -> 403, no cookie, audit tenant.switch_denied
	userRepo.membershipByTenant[idB+":user-1"] = false
	respDenied := doSwitch("pilot.postren.example", "foundation_id="+idB, sess)
	if respDenied.StatusCode != http.StatusForbidden {
		t.Fatalf("unauthorized switch status = %d, want 403", respDenied.StatusCode)
	}
	if ck := findCookie(respDenied.Cookies(), "active_foundation"); ck != nil && ck.Value != "" {
		t.Fatalf("unauthorized switch must not set active_foundation cookie, got %+v", ck)
	}
	if len(auditStore.entries) == 0 || auditStore.entries[len(auditStore.entries)-1].Action != "tenant.switch_denied" {
		t.Fatalf("expected tenant.switch_denied audit, got %+v", auditStore.entries)
	}

	// Authorized user WITH active membership in B -> 303 /dashboard, HttpOnly SameSite=Strict cookie = idB, audit tenant.switch
	userRepo.membershipByTenant[idB+":user-1"] = true
	respOK := doSwitch("pilot.postren.example", "foundation=tenant-b", sess)
	if respOK.StatusCode != http.StatusSeeOther || respOK.Header.Get("Location") != "/dashboard" {
		t.Fatalf("authorized switch status=%d loc=%q, want 303 /dashboard", respOK.StatusCode, respOK.Header.Get("Location"))
	}
	ck := findCookie(respOK.Cookies(), "active_foundation")
	if ck == nil || ck.Value != idB || !ck.HttpOnly || ck.SameSite != http.SameSiteStrictMode {
		t.Fatalf("unexpected active_foundation cookie: %+v (want value=%s)", ck, idB)
	}
	if auditStore.entries[len(auditStore.entries)-1].Action != "tenant.switch" || auditStore.entries[len(auditStore.entries)-1].FoundationID != idB {
		t.Fatalf("expected tenant.switch audit in B, got %+v", auditStore.entries[len(auditStore.entries)-1])
	}
	_ = idA
}

func TestActiveFoundationCookieResolutionSecurityAndReevaluation(t *testing.T) {
	app, userRepo, _, tokenStore, idA, idB := tenantSwitchTestSetup()
	sess := &http.Cookie{Name: "session_id", Value: "sess-user-1"}

	// 1. Valid active_foundation takes precedence over Host (even localhost without subdomain).
	reqDash := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	reqDash.Host = "localhost:8090"
	reqDash.AddCookie(sess)
	reqDash.AddCookie(&http.Cookie{Name: "active_foundation", Value: idB})
	respDash, err := app.Test(reqDash)
	if err != nil {
		t.Fatal(err)
	}
	respDash.Body.Close()
	if respDash.StatusCode != http.StatusOK {
		t.Fatalf("hostless GET /dashboard with valid active_foundation status = %d, want 200", respDash.StatusCode)
	}

	// 2. Tampered / non-UUID / unknown active_foundation cookie -> 403 AND cookie cleared (MaxAge < 0).
	for _, badVal := range []string{"not-a-uuid", "01a22499-0000-7000-8000-000000000000"} {
		req := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
		req.Host = "pilot.postren.example"
		req.AddCookie(sess)
		req.AddCookie(&http.Cookie{Name: "active_foundation", Value: badVal})
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("bad active_foundation=%q status = %d, want 403", badVal, resp.StatusCode)
		}
		cleared := findCookie(resp.Cookies(), "active_foundation")
		if cleared == nil || cleared.MaxAge >= 0 {
			t.Fatalf("expected cleared active_foundation cookie for %q, got %+v", badVal, cleared)
		}
	}

	// 3. Revoked membership in active_foundation -> 403 AND cookie cleared.
	userRepo.membershipByTenant[idB+":user-1"] = false
	reqRevoked := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	reqRevoked.Host = "pilot.postren.example"
	reqRevoked.AddCookie(sess)
	reqRevoked.AddCookie(&http.Cookie{Name: "active_foundation", Value: idB})
	respRevoked, _ := app.Test(reqRevoked)
	respRevoked.Body.Close()
	if respRevoked.StatusCode != http.StatusForbidden {
		t.Fatalf("revoked membership status = %d, want 403", respRevoked.StatusCode)
	}
	if cleared := findCookie(respRevoked.Cookies(), "active_foundation"); cleared == nil || cleared.MaxAge >= 0 {
		t.Fatalf("expected cleared cookie on revoked membership, got %+v", cleared)
	}
	userRepo.membershipByTenant[idB+":user-1"] = true

	// 4. POST /app/api-tokens respects active_foundation (403 on unauthorized, 201 targeting idB when authorized).
	userRepo.membershipByTenant[idB+":user-1"] = false
	reqTokBad := httptest.NewRequest(http.MethodPost, "/app/api-tokens", nil)
	reqTokBad.Host = "pilot.postren.example"
	reqTokBad.Header.Set("X-CSRF-Token", "csrf-1")
	reqTokBad.AddCookie(&http.Cookie{Name: "csrf_token", Value: "csrf-1"})
	reqTokBad.AddCookie(sess)
	reqTokBad.AddCookie(&http.Cookie{Name: "active_foundation", Value: idB})
	respTokBad, _ := app.Test(reqTokBad)
	respTokBad.Body.Close()
	if respTokBad.StatusCode != http.StatusForbidden {
		t.Fatalf("/app/api-tokens unauthorized active_foundation status = %d, want 403", respTokBad.StatusCode)
	}

	userRepo.membershipByTenant[idB+":user-1"] = true
	reqTokOK := httptest.NewRequest(http.MethodPost, "/app/api-tokens", nil)
	reqTokOK.Host = "pilot.postren.example"
	reqTokOK.Header.Set("X-CSRF-Token", "csrf-1")
	reqTokOK.AddCookie(&http.Cookie{Name: "csrf_token", Value: "csrf-1"})
	reqTokOK.AddCookie(sess)
	reqTokOK.AddCookie(&http.Cookie{Name: "active_foundation", Value: idB})
	respTokOK, _ := app.Test(reqTokOK)
	respTokOK.Body.Close()
	if respTokOK.StatusCode != http.StatusCreated || len(tokenStore.saved) == 0 || tokenStore.saved[len(tokenStore.saved)-1].FoundationID != idB {
		t.Fatalf("/app/api-tokens with active_foundation=%s status=%d saved=%+v", idB, respTokOK.StatusCode, tokenStore.saved)
	}

	// 5. requirePlatformAdmin routes (/app/mfa/enroll) honor active_foundation & reject unauthorized cookie.
	userRepo.rolesByTenant[idB] = domain.RolePlatformAdmin
	reqAdmin := httptest.NewRequest(http.MethodPost, "/app/mfa/enroll", nil)
	reqAdmin.Host = "pilot.postren.example"
	reqAdmin.Header.Set("X-CSRF-Token", "csrf-1")
	reqAdmin.AddCookie(&http.Cookie{Name: "csrf_token", Value: "csrf-1"})
	reqAdmin.AddCookie(sess)
	reqAdmin.AddCookie(&http.Cookie{Name: "active_foundation", Value: idB})
	respAdmin, _ := app.Test(reqAdmin)
	respAdmin.Body.Close()
	if respAdmin.StatusCode != http.StatusOK {
		t.Fatalf("requirePlatformAdmin under switched foundation status = %d, want 200", respAdmin.StatusCode)
	}
	userRepo.rolesByTenant[idB] = domain.RoleGuardian

	// 6. Permission re-evaluation across switch: allowed in Foundation A, denied (403) after switching to Foundation B.
	postInst := func(activeID string) int {
		req := httptest.NewRequest(http.MethodPost, "/institutions", strings.NewReader("name=SD+Baru&type=school&education_level=SD"))
		req.Host = "pilot.postren.example"
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("X-CSRF-Token", "csrf-1")
		req.AddCookie(&http.Cookie{Name: "csrf_token", Value: "csrf-1"})
		req.AddCookie(sess)
		if activeID != "" {
			req.AddCookie(&http.Cookie{Name: "active_foundation", Value: activeID})
		}
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if got := postInst(idA); got != http.StatusSeeOther {
		t.Fatalf("POST /institutions in Foundation A status = %d, want 303", got)
	}
	if got := postInst(idB); got != http.StatusForbidden {
		t.Fatalf("POST /institutions in Foundation B status = %d, want 403", got)
	}

	// 7. Unauthenticated login ignores active_foundation cookie and clears stale cookie on success.
	reqLogin := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("niy=20260021&password=secretpassword123"))
	reqLogin.Host = "pilot.postren.example"
	reqLogin.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	reqLogin.AddCookie(&http.Cookie{Name: "active_foundation", Value: "not-a-uuid"})
	respLogin, _ := app.Test(reqLogin)
	respLogin.Body.Close()
	if respLogin.StatusCode != http.StatusSeeOther || respLogin.Header.Get("Location") != "/dashboard" {
		t.Fatalf("POST /login status=%d loc=%q, want 303 /dashboard", respLogin.StatusCode, respLogin.Header.Get("Location"))
	}
	if cleared := findCookie(respLogin.Cookies(), "active_foundation"); cleared == nil || cleared.MaxAge >= 0 {
		t.Fatalf("expected POST /login to clear stale active_foundation cookie, got %+v", cleared)
	}
}

func TestTrustedProxyUsesForwardedForOnlyFromAllowlist(t *testing.T) {
	cfg := testConfig()
	// app.Test connects from 0.0.0.0, so allowlist that peer in this unit test.
	cfg.TrustedProxyCIDR = "0.0.0.0/32"
	app := newApp(cfg)
	app.Get("/__ip", func(c fiber.Ctx) error { return c.SendString(c.IP()) })

	req := httptest.NewRequest(http.MethodGet, "/__ip", nil)
	req.Header.Set(fiber.HeaderXForwardedFor, "203.0.113.9")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if got := strings.TrimSpace(string(body)); got != "203.0.113.9" {
		t.Fatalf("c.IP() = %q, want 203.0.113.9 from trusted proxy", got)
	}

	// Without a configured CIDR, X-Forwarded-For must be ignored entirely.
	plain := newApp(testConfig())
	plain.Get("/__ip", func(c fiber.Ctx) error { return c.SendString(c.IP()) })
	req2 := httptest.NewRequest(http.MethodGet, "/__ip", nil)
	req2.Header.Set(fiber.HeaderXForwardedFor, "203.0.113.9")
	resp2, err := plain.Test(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	body2, _ := io.ReadAll(resp2.Body)
	if got := strings.TrimSpace(string(body2)); got == "203.0.113.9" {
		t.Fatalf("c.IP() = %q, X-Forwarded-For must be ignored without allowlist", got)
	}
}
