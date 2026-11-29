package observability

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func withBufferLogger(t *testing.T, buf *bytes.Buffer) {
	t.Helper()
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
}

func TestRequestIDMatchesLogAndErrorResponse(t *testing.T) {
	var logs bytes.Buffer
	withBufferLogger(t, &logs)

	app := fiber.New()
	app.Use(Middleware())
	app.Get("/missing", func(c fiber.Ctx) error {
		return WriteError(c, fiber.StatusNotFound, "NOT_FOUND", "missing")
	})

	request := httptest.NewRequest(http.MethodGet, "/missing", nil)
	request.Header.Set("X-Request-ID", "req_qa_001")
	resp, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if got := resp.Header.Get("X-Request-ID"); got != "req_qa_001" {
		t.Fatalf("header request ID = %q, want req_qa_001", got)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["request_id"] != "req_qa_001" {
		t.Fatalf("body request_id = %q, want req_qa_001", body["request_id"])
	}
	if body["code"] != "NOT_FOUND" {
		t.Fatalf("code = %q, want NOT_FOUND", body["code"])
	}
	if !strings.Contains(logs.String(), `"request_id":"req_qa_001"`) {
		t.Fatalf("log missing request ID: %s", logs.String())
	}
}

func TestGeneratedRequestIDIsUnique(t *testing.T) {
	var logs bytes.Buffer
	withBufferLogger(t, &logs)

	app := fiber.New()
	app.Use(Middleware())
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	seen := map[string]bool{}
	for range 2 {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("X-Request-ID", "bad id!")
		resp, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		id := resp.Header.Get("X-Request-ID")
		resp.Body.Close()

		if !validRequestID.MatchString(id) {
			t.Fatalf("generated ID %q is not valid", id)
		}
		if seen[id] {
			t.Fatalf("duplicate generated ID %q", id)
		}
		seen[id] = true
	}
}

func TestTokenIsNotLogged(t *testing.T) {
	var logs bytes.Buffer
	withBufferLogger(t, &logs)

	sentinel := "SENTINEL_DO_NOT_LOG_12345"
	app := fiber.New()
	app.Use(Middleware())
	app.Post("/api", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	request := httptest.NewRequest(http.MethodPost, "/api?token="+sentinel, strings.NewReader(sentinel))
	request.Header.Set("Authorization", "Bearer "+sentinel)
	resp, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if strings.Contains(logs.String(), sentinel) {
		t.Fatalf("token leaked into logs: %s", logs.String())
	}
}

func TestHealthzIsPublicJSON(t *testing.T) {
	var logs bytes.Buffer
	withBufferLogger(t, &logs)

	app := fiber.New()
	app.Use(Middleware())
	app.Get("/healthz", Healthz)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("Content-Type = %q, want JSON", got)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Fatalf("status = %q, want ok", body["status"])
	}
	if body["request_id"] == "" {
		t.Fatal("healthz response missing request_id")
	}
	if resp.Header.Get("X-Request-ID") != body["request_id"] {
		t.Fatal("header and body request_id differ")
	}
}
