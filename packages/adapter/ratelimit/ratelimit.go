// Package ratelimit wires the Fiber limiter to the R1 contract (PL-036, TASK-044).
package ratelimit

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"

	"postren/packages/observability"
)

const (
	// APIMax is the per-token limit for /api/v1.
	APIMax = 60
	// PPDBMax is the per-IP limit for the public admission form.
	PPDBMax = 10
	// LoginMax is the per-IP brute-force limit for POST /login (TASK-044).
	LoginMax = 10
	// Window is the fixed counting window for rate limits.
	Window = time.Minute
)

func limitReached(c fiber.Ctx) error {
	return observability.WriteError(c, fiber.StatusTooManyRequests, "RATE_LIMITED", "Too many requests")
}

// API limits requests per opaque Bearer token, falling back to the client IP
// when no token is present. The cookie is never a valid API credential.
func API() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:          APIMax,
		Expiration:   Window,
		KeyGenerator: tokenOrIP,
		LimitReached: limitReached,
	})
}

// PPDB limits the public admission form per client IP.
func PPDB() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:          PPDBMax,
		Expiration:   Window,
		KeyGenerator: func(c fiber.Ctx) string { return "ip:" + c.IP() },
		LimitReached: limitReached,
	})
}

// Login limits web login attempts per client IP to deter credential stuffing
// and brute-force attacks (TASK-044).
func Login() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:          LoginMax,
		Expiration:   Window,
		KeyGenerator: func(c fiber.Ctx) string { return "login:ip:" + c.IP() },
		LimitReached: limitReached,
	})
}

func tokenOrIP(c fiber.Ctx) string {
	const prefix = "Bearer "
	raw := c.Get(fiber.HeaderAuthorization)
	if token := strings.TrimSpace(strings.TrimPrefix(raw, prefix)); token != "" && strings.HasPrefix(raw, prefix) {
		return "token:" + token
	}
	return "ip:" + c.IP()
}
