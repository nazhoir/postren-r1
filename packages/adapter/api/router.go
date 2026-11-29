// Package api registers the /api/v1 contract from docs/technical/openapi.yaml.
// All 18 canonical OpenAPI 3.0.3 operations are registered; unbacked ones
// return a structured JSON 501 and never fall back to HTML.
package api

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"

	"postren/packages/adapter/ratelimit"
	"postren/packages/observability"
)

// Operation mirrors one openapi.yaml operationId.
type Operation struct {
	Method string
	Path   string
	ID     string
}

// Operations is the full 18-operation contract matching docs/technical/openapi.yaml v1.1.0.
var Operations = []Operation{
	{"GET", "/healthz", "healthz"},
	{"GET", "/readyz", "readyz"},
	{"POST", "/api/v1/auth/token", "issueApiToken"},
	{"DELETE", "/api/v1/auth/tokens/{id}", "revokeApiToken"},
	{"GET", "/api/v1/students", "listStudents"},
	{"POST", "/api/v1/ppdb/applications", "createPpdbApplication"},
	{"GET", "/api/v1/ppdb/applications/{id}", "getPpdbApplication"},
	{"POST", "/api/v1/ppdb/applications/{id}/decision", "decidePpdbApplication"},
	{"GET", "/api/v1/invoices", "listInvoices"},
	{"POST", "/api/v1/payments", "recordPayment"},
	{"POST", "/api/v1/payments/{id}/refund", "refundPayment"},
	{"GET", "/api/v1/attendance", "listAttendance"},
	{"POST", "/api/v1/attendance", "recordAttendance"},
	{"GET", "/api/v1/reports/kpi", "getKpiReport"},
	{"GET", "/api/v1/webhooks", "listWebhooks"},
	{"POST", "/api/v1/webhooks", "createWebhook"},
	{"DELETE", "/api/v1/webhooks/{id}", "deleteWebhook"},
	{"POST", "/api/v1/webhooks/{id}/rotate", "rotateWebhook"},
}

var pathParam = regexp.MustCompile(`\{([a-zA-Z_]+)\}`)

func fiberPath(path string) string {
	return pathParam.ReplaceAllString(path, ":$1")
}

// Register adds every contract operation except /healthz (registered by web app).
// /readyz is registered here when not already registered so callers get a
// consistent readiness probe backed by Deps.Readiness.
func Register(app *fiber.App, deps ...*Deps) {
	var d *Deps
	if len(deps) > 0 {
		d = deps[0]
	}

	app.Get("/readyz", ReadyzHandler(readinessOf(d)))

	app.Use("/api/v1", ErrorContract(), ratelimit.API(), RejectCookie(), IdempotencyWithDeps(NewMemoryIdempotencyStore(24*time.Hour), d))
	// Public admission form is unauthenticated, so it gets the stricter per-IP
	// limit. Registered after the general group; /healthz and /readyz are outside /api/v1.
	app.Use("/api/v1/ppdb", ratelimit.PPDB())
	for _, op := range Operations {
		if op.ID == "healthz" || op.ID == "readyz" {
			continue
		}
		handler := stub(op.ID)
		if d != nil {
			handler = realHandler(op.ID, d)
		}
		app.Add([]string{op.Method}, fiberPath(op.Path), handler)
	}
}

func readinessOf(d *Deps) ReadinessChecker {
	if d == nil {
		return nil
	}
	return d.Readiness
}

func stub(id string) fiber.Handler {
	return func(c fiber.Ctx) error {
		if err := validate(c); err != nil {
			return observability.WriteError(c, fiber.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		}
		return observability.WriteError(c, fiber.StatusNotImplemented, "NOT_IMPLEMENTED",
			fmt.Sprintf("operation %s is not implemented in R1", id))
	}
}

func validate(c fiber.Ctx) error {
	if c.Method() == fiber.MethodPost {
		var body map[string]any
		if len(c.Body()) == 0 || json.Unmarshal(c.Body(), &body) != nil {
			return fmt.Errorf("request body must be a JSON object")
		}
	}
	for _, key := range []string{"page", "page_size"} {
		raw := c.Query(key)
		if raw == "" {
			continue
		}
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			return fmt.Errorf("invalid %s", key)
		}
		if key == "page_size" && value > maxPageSize {
			return fmt.Errorf("invalid %s", key)
		}
	}
	return nil
}
