package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"

	"postren/packages/domain"
	"postren/packages/infrastructure/persistence/postgres"
	"postren/packages/observability"
)

var errorCodes = map[int]string{
	http.StatusBadRequest:          "VALIDATION_ERROR",
	http.StatusUnauthorized:        "UNAUTHORIZED",
	http.StatusForbidden:           "FORBIDDEN",
	http.StatusNotFound:            "NOT_FOUND",
	http.StatusRequestTimeout:      "TIMEOUT",
	http.StatusConflict:            "CONFLICT",
	http.StatusUnprocessableEntity: "UNPROCESSABLE_ENTITY",
	http.StatusTooManyRequests:     "RATE_LIMITED",
	http.StatusNotImplemented:      "NOT_IMPLEMENTED",
	http.StatusInternalServerError: "INTERNAL",
	http.StatusServiceUnavailable:  "SERVICE_UNAVAILABLE",
}

// ErrorContract converts Fiber errors into the JSON shape from openapi.yaml.
func ErrorContract() fiber.Handler {
	return func(c fiber.Ctx) error {
		err := c.Next()
		if err == nil {
			return nil
		}
		var fiberErr *fiber.Error
		status := http.StatusInternalServerError
		if errors.As(err, &fiberErr) {
			status = fiberErr.Code
		}
		code, ok := errorCodes[status]
		if !ok {
			code = "INTERNAL"
			status = http.StatusInternalServerError
		}
		return observability.WriteError(c, status, code, http.StatusText(status))
	}
}

// RejectCookie keeps web sessions out of the API: credentials there are Bearer only.
func RejectCookie() fiber.Handler {
	return func(c fiber.Ctx) error {
		if c.Cookies("session_id") != "" {
			return observability.WriteError(c, http.StatusUnauthorized, "UNAUTHORIZED", "cookie credentials are not accepted on the API")
		}
		return c.Next()
	}
}

// Record is the cached result of the first mutation for an idempotency key.
type Record struct {
	RequestHash string
	Status      int
	Body        []byte
	ContentType string
}

// IdempotencyStore is the in-memory port for replaying the first result of a key.
type IdempotencyStore interface {
	Get(key string) (Record, bool)
	Put(key string, record Record)
}

// PersistentIdempotencyStore persists idempotency keys in PostgreSQL scoped to
// the tenant in ctx (ADR-009).
type PersistentIdempotencyStore interface {
	Get(ctx context.Context, key, method, path string) (*postgres.IdempotencyEntry, error)
	Put(ctx context.Context, entry postgres.IdempotencyEntry) error
}

type memoryStore struct {
	mu      sync.Mutex
	entries map[string]recordWithExpiry
	ttl     time.Duration
}

type recordWithExpiry struct {
	record  Record
	expires time.Time
}

// NewMemoryIdempotencyStore is the in-memory fallback store used in unit tests
// when no PostgreSQL pool is configured.
func NewMemoryIdempotencyStore(ttl time.Duration) IdempotencyStore {
	return &memoryStore{entries: map[string]recordWithExpiry{}, ttl: ttl}
}

func (s *memoryStore) Get(key string) (Record, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.entries[key]
	if !ok {
		return Record{}, false
	}
	if time.Now().After(entry.expires) {
		delete(s.entries, key)
		return Record{}, false
	}
	return entry.record, true
}

func (s *memoryStore) Put(key string, record Record) {
	s.mu.Lock()
	defer s.mu.Unlock()
	body := append([]byte(nil), record.Body...)
	s.entries[key] = recordWithExpiry{
		record: Record{
			RequestHash: record.RequestHash,
			Status:      record.Status,
			Body:        body,
			ContentType: record.ContentType,
		},
		expires: time.Now().Add(s.ttl),
	}
}

func computeRequestHash(method, path string, body []byte) string {
	h := sha256.New()
	_, _ = h.Write([]byte(method))
	_, _ = h.Write([]byte("\n"))
	_, _ = h.Write([]byte(path))
	_, _ = h.Write([]byte("\n"))
	_, _ = h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// Idempotency replays the first response for a repeated Idempotency-Key with
// identical payload and returns 409 CONFLICT when reused with a different payload.
func Idempotency(store IdempotencyStore) fiber.Handler {
	return IdempotencyWithDeps(store, nil)
}

// IdempotencyWithDeps uses PostgreSQL-backed idempotency persistence when
// deps.Idempotency and deps.Organizations are wired, falling back to store otherwise.
func IdempotencyWithDeps(store IdempotencyStore, deps *Deps) fiber.Handler {
	return func(c fiber.Ctx) error {
		switch c.Method() {
		case fiber.MethodPost, fiber.MethodPut, fiber.MethodPatch, fiber.MethodDelete:
		default:
			return c.Next()
		}
		key := c.Get("Idempotency-Key")
		if key == "" {
			return c.Next()
		}
		reqHash := computeRequestHash(c.Method(), c.Path(), c.Body())

		// Prefer PostgreSQL persistent store when wired and tenant is resolvable.
		if deps != nil && deps.Idempotency != nil && deps.Organizations != nil {
			if ctx, err := tenantContext(c, deps); err == nil {
				entry, getErr := deps.Idempotency.Get(ctx, key, c.Method(), c.Path())
				if getErr == nil && entry != nil {
					if entry.RequestHash != "" && entry.RequestHash != reqHash {
						return observability.WriteError(c, fiber.StatusConflict, "CONFLICT", "idempotency key reused with different request payload")
					}
					c.Status(entry.StatusCode)
					c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
					return c.Send(entry.ResponseBody)
				}
				if getErr == nil || errors.Is(getErr, domain.ErrNotFound) {
					if err := c.Next(); err != nil {
						return err
					}
					_ = deps.Idempotency.Put(ctx, postgres.IdempotencyEntry{
						Key:          key,
						Method:       c.Method(),
						Path:         c.Path(),
						RequestHash:  reqHash,
						StatusCode:   c.Response().StatusCode(),
						ResponseBody: append([]byte(nil), c.Response().Body()...),
					})
					return nil
				}
			}
		}

		if record, ok := store.Get(key); ok {
			if record.RequestHash != "" && record.RequestHash != reqHash {
				return observability.WriteError(c, fiber.StatusConflict, "CONFLICT", "idempotency key reused with different request payload")
			}
			c.Status(record.Status)
			if record.ContentType != "" {
				c.Set(fiber.HeaderContentType, record.ContentType)
			}
			return c.Send(record.Body)
		}
		if err := c.Next(); err != nil {
			return err
		}
		store.Put(key, Record{
			RequestHash: reqHash,
			Status:      c.Response().StatusCode(),
			Body:        append([]byte(nil), c.Response().Body()...),
			ContentType: c.Get(fiber.HeaderContentType),
		})
		return nil
	}
}
