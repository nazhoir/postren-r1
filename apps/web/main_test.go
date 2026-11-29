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
)

func testConfig() config.Config {
	return config.Config{AppEnv: "test", ShutdownTimeout: 2 * time.Second}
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
