// Package observability provides request IDs, JSON logging and liveness probes
// for Fiber v3 handlers.
package observability

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"regexp"
	"time"

	"github.com/gofiber/fiber/v3"
)

type requestIDKey struct{}
type loggerKey struct{}

var validRequestID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// RequestID returns the ID assigned by Middleware, or empty when called outside it.
func RequestID(c fiber.Ctx) string {
	if c == nil {
		return ""
	}
	id, _ := c.Locals(requestIDKey{}).(string)
	return id
}

// Logger returns the request-scoped logger, falling back to the default logger.
func Logger(c fiber.Ctx) *slog.Logger {
	if c == nil {
		return slog.Default()
	}
	if logger, ok := c.Locals(loggerKey{}).(*slog.Logger); ok {
		return logger
	}
	return slog.Default()
}

func newRequestID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "req_unavailable"
	}
	return "req_" + hex.EncodeToString(buf)
}

// Middleware assigns a request ID, exposes it in the response header and
// request locals, and logs one completion line with the same ID.
func Middleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		id := c.Get("X-Request-ID")
		if !validRequestID.MatchString(id) {
			id = newRequestID()
		}
		c.Set("X-Request-ID", id)
		c.Locals(requestIDKey{}, id)
		c.Locals(loggerKey{}, slog.Default().With("request_id", id))

		start := time.Now()
		err := c.Next()

		status := c.Response().StatusCode()
		if err != nil {
			var fiberErr *fiber.Error
			if errors.As(err, &fiberErr) {
				status = fiberErr.Code
			} else if status == fiber.StatusOK {
				status = fiber.StatusInternalServerError
			}
		}

		Logger(c).Info("request_completed",
			"method", c.Method(),
			"path", c.Path(),
			"status", status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
		return err
	}
}

// WriteError writes the minimal JSON error shape. Full status mapping belongs
// to the API task; this helper only guarantees a verifiable request ID.
func WriteError(c fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"code":       code,
		"message":    message,
		"request_id": RequestID(c),
	})
}

// Healthz is a liveness probe. It must stay public, tenant-independent and
// free of database checks so infrastructure can probe it before auth exists.
func Healthz(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":     "ok",
		"request_id": RequestID(c),
	})
}
