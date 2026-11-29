package ratelimit

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"postren/packages/observability"
)

func newApp(handler fiber.Handler) *fiber.App {
	app := fiber.New()
	app.Use(observability.Middleware())
	app.Use(handler)
	app.Get("/", func(c fiber.Ctx) error { return c.SendString("ok") })
	app.Post("/ppdb", func(c fiber.Ctx) error { return c.SendString("ok") })
	return app
}

func request(t *testing.T, app *fiber.App, method, path, token string) (int, map[string]string) {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	return resp.StatusCode, body
}

func TestAPILimitPerToken(t *testing.T) {
	app := newApp(API())
	for i := 0; i < APIMax; i++ {
		status, _ := request(t, app, http.MethodGet, "/", "token-a")
		if status != http.StatusOK {
			t.Fatalf("request %d: status %d", i+1, status)
		}
	}
	status, body := request(t, app, http.MethodGet, "/", "token-a")
	if status != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", status)
	}
	if body["code"] != "RATE_LIMITED" || body["request_id"] == "" {
		t.Fatalf("unexpected error body: %v", body)
	}
	status, _ = request(t, app, http.MethodGet, "/", "token-b")
	if status != http.StatusOK {
		t.Fatalf("other token got %d", status)
	}
}

func TestPPDBLimitPerIP(t *testing.T) {
	app := newApp(PPDB())
	for i := 0; i < PPDBMax; i++ {
		status, _ := request(t, app, http.MethodPost, "/ppdb", "")
		if status != http.StatusOK {
			t.Fatalf("request %d: status %d", i+1, status)
		}
	}
	status, body := request(t, app, http.MethodPost, "/ppdb", "")
	if status != http.StatusTooManyRequests || body["request_id"] == "" {
		t.Fatalf("status=%d body=%v", status, body)
	}
}

func TestLoginLimitPerIP(t *testing.T) {
	app := newApp(Login())
	for i := 0; i < LoginMax; i++ {
		status, _ := request(t, app, http.MethodPost, "/ppdb", "")
		if status != http.StatusOK {
			t.Fatalf("request %d: status %d", i+1, status)
		}
	}
	status, body := request(t, app, http.MethodPost, "/ppdb", "")
	if status != http.StatusTooManyRequests || body["code"] != "RATE_LIMITED" || body["request_id"] == "" {
		t.Fatalf("status=%d body=%v", status, body)
	}
}
