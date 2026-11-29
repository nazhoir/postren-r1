package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"

	"postren/packages/adapter/ratelimit"
	"postren/packages/observability"
)

func newApp() *fiber.App {
	app := fiber.New()
	app.Use(observability.Middleware())
	app.Get("/healthz", observability.Healthz)
	Register(app)
	return app
}

func TestOperationsMatchContract(t *testing.T) {
	if len(Operations) != 18 {
		t.Fatalf("got %d operations, want 18", len(Operations))
	}
	seen := map[string]bool{}
	for _, op := range Operations {
		if seen[op.ID] {
			t.Fatalf("duplicate operationId %s", op.ID)
		}
		seen[op.ID] = true
	}
}

func TestEveryOperationReturnsJSON(t *testing.T) {
	app := newApp()
	for _, op := range Operations {
		path := strings.ReplaceAll(op.Path, "{id}", "01a22499-f801-7001-8188-939ea9b4bfca")
		req := httptest.NewRequest(op.Method, path, strings.NewReader(`{}`))
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("%s: %v", op.ID, err)
		}
		contentType := resp.Header.Get(fiber.HeaderContentType)
		if !strings.Contains(contentType, "application/json") {
			t.Fatalf("%s: content-type %q", op.ID, contentType)
		}
		want := http.StatusNotImplemented
		switch op.ID {
		case "healthz":
			want = http.StatusOK
		case "readyz":
			want = http.StatusServiceUnavailable
		}
		if resp.StatusCode != want {
			t.Fatalf("%s: status %d, want %d", op.ID, resp.StatusCode, want)
		}
		var body map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		if body["request_id"] == "" || body["request_id"] == nil {
			t.Fatalf("%s: no request_id in %v", op.ID, body)
		}
	}
}

func TestRateLimitWiredOnAPIPrefix(t *testing.T) {
	app := newApp()
	for i := 0; i <= ratelimit.APIMax; i++ {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/students", nil))
		if err != nil {
			t.Fatal(err)
		}
		if i < ratelimit.APIMax && resp.StatusCode != http.StatusNotImplemented {
			t.Fatalf("request %d: status %d", i+1, resp.StatusCode)
		}
		if i == ratelimit.APIMax {
			var body map[string]string
			_ = json.NewDecoder(resp.Body).Decode(&body)
			if resp.StatusCode != http.StatusTooManyRequests || body["code"] != "RATE_LIMITED" || body["request_id"] == "" {
				t.Fatalf("status=%d body=%v", resp.StatusCode, body)
			}
		}
		resp.Body.Close()
	}
}

func TestPPDBLimitWiredOnPublicPrefix(t *testing.T) {
	app := newApp()
	for i := 0; i < ratelimit.PPDBMax; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ppdb/applications", strings.NewReader(`{}`))
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotImplemented {
			t.Fatalf("request %d: status %d, want 501", i+1, resp.StatusCode)
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ppdb/applications", strings.NewReader(`{}`))
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests || body["code"] != "RATE_LIMITED" || body["request_id"] == "" {
		t.Fatalf("status=%d body=%v", resp.StatusCode, body)
	}
	// The stricter PPDB limit must not leak into the public liveness probe.
	resp, err = app.Test(httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("healthz status = %d, want 200", resp.StatusCode)
	}
}

func TestStubValidatesInput(t *testing.T) {
	app := newApp()
	cases := []struct {
		name string
		path string
		body string
	}{
		{"empty body", "/api/v1/auth/token", ""},
		{"malformed body", "/api/v1/auth/token", "not-json"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body))
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", resp.StatusCode)
			}
			var body map[string]string
			_ = json.NewDecoder(resp.Body).Decode(&body)
			if body["code"] != "VALIDATION_ERROR" || body["request_id"] == "" {
				t.Fatalf("unexpected body: %v", body)
			}
		})
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/students?page=0", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad pagination status = %d", resp.StatusCode)
	}
}
