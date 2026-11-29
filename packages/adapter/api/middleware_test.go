package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"postren/packages/observability"
)

func middlewareApp(calls *int) *fiber.App {
	app := fiber.New()
	app.Use(observability.Middleware())
	app.Use("/api/v1", ErrorContract(), RejectCookie(), Idempotency(NewMemoryIdempotencyStore(time.Minute)))
	app.Get("/api/v1/missing", func(fiber.Ctx) error { return fiber.ErrNotFound })
	app.Post("/api/v1/mutate", func(c fiber.Ctx) error {
		*calls = *calls + 1
		return c.Status(http.StatusCreated).JSON(fiber.Map{"ok": true})
	})
	return app
}

func TestErrorContract(t *testing.T) {
	resp, err := middlewareApp(new(int)).Test(httptest.NewRequest(http.MethodGet, "/api/v1/missing", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var body map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if body["code"] != "NOT_FOUND" || body["request_id"] == "" {
		t.Fatalf("unexpected body: %v", body)
	}
}

func TestErrorContractStatusMapping(t *testing.T) {
	codes := map[int]string{
		http.StatusBadRequest:          "VALIDATION_ERROR",
		http.StatusUnauthorized:        "UNAUTHORIZED",
		http.StatusForbidden:           "FORBIDDEN",
		http.StatusNotFound:            "NOT_FOUND",
		http.StatusRequestTimeout:      "TIMEOUT",
		http.StatusConflict:            "CONFLICT",
		http.StatusUnprocessableEntity: "UNPROCESSABLE_ENTITY",
		http.StatusTooManyRequests:     "RATE_LIMITED",
		http.StatusInternalServerError: "INTERNAL",
		http.StatusServiceUnavailable:  "SERVICE_UNAVAILABLE",
	}
	app := fiber.New()
	app.Use(observability.Middleware())
	app.Use(ErrorContract())
	for status := range codes {
		app.Get(fmt.Sprintf("/status/%d", status), func(c fiber.Ctx) error {
			return fiber.NewError(status)
		})
	}
	for status, want := range codes {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, fmt.Sprintf("/status/%d", status), nil))
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]string
		_ = json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		if resp.StatusCode != status || body["code"] != want || body["request_id"] == "" {
			t.Fatalf("%d: status=%d body=%v, want %d/%s", status, resp.StatusCode, body, status, want)
		}
	}
}

func TestRejectCookie(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mutate", nil)
	req.AddCookie(&http.Cookie{Name: "session_id", Value: "abc"})
	resp, err := middlewareApp(new(int)).Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestIdempotencyReplaysFirstResultAndRejectsConflict(t *testing.T) {
	calls := 0
	app := middlewareApp(&calls)
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/mutate", strings.NewReader(`{"amount":1000}`))
		req.Header.Set("Idempotency-Key", "key-12345678")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("attempt %d: status %d", i+1, resp.StatusCode)
		}
		var body map[string]bool
		_ = json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		if !body["ok"] {
			t.Fatalf("attempt %d: body %v", i+1, body)
		}
	}
	if calls != 1 {
		t.Fatalf("handler called %d times, want 1", calls)
	}

	// Same key with a DIFFERENT payload must return 409 CONFLICT.
	conflictReq := httptest.NewRequest(http.MethodPost, "/api/v1/mutate", strings.NewReader(`{"amount":9999}`))
	conflictReq.Header.Set("Idempotency-Key", "key-12345678")
	resp, err := app.Test(conflictReq)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("conflict status = %d, want 409", resp.StatusCode)
	}
	var errBody map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&errBody)
	if errBody["code"] != "CONFLICT" || errBody["request_id"] == "" {
		t.Fatalf("unexpected conflict body: %v", errBody)
	}
}

func TestIdempotencyKeyIsScoped(t *testing.T) {
	calls := 0
	app := middlewareApp(&calls)
	for _, key := range []string{"key-a-12345678", "key-b-12345678"} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/mutate", strings.NewReader(`{}`))
		req.Header.Set("Idempotency-Key", key)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	if calls != 2 {
		t.Fatalf("handler called %d times, want 2", calls)
	}
}
