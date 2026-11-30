// Package webauth holds Fiber-level web session and CSRF protections.
package webauth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"

	"github.com/gofiber/fiber/v3"
)

const (
	csrfCookieName         = "csrf_token"
	csrfHeaderName         = "X-CSRF-Token"
	sessionCookie          = "session_id"
	activeFoundationCookie = "active_foundation"
)

func newToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// IssueCSRF puts a double-submit token in a readable cookie. It stays readable
// because the client must echo it in a header; the session cookie is not.
func IssueCSRF(secure bool) fiber.Handler {
	return func(c fiber.Ctx) error {
		if c.Cookies(csrfCookieName) == "" {
			token, err := newToken()
			if err != nil {
				return err
			}
			c.Cookie(&fiber.Cookie{
				Name: csrfCookieName, Value: token, Path: "/",
				HTTPOnly: false, Secure: secure, SameSite: "Strict",
			})
		}
		return c.Next()
	}
}

// RequireCSRF rejects mutating requests whose header does not match the cookie.
func RequireCSRF(c fiber.Ctx) error {
	switch c.Method() {
	case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
		return c.Next()
	}
	cookie := c.Cookies(csrfCookieName)
	if cookie == "" {
		return c.SendStatus(fiber.StatusForbidden)
	}
	// Native HTML forms cannot set a header, so a hidden csrf_token field is
	// accepted as an equivalent double-submit token.
	token := c.Get(csrfHeaderName)
	if token == "" {
		token = c.FormValue(csrfCookieName)
	}
	if token == "" || subtle.ConstantTimeCompare([]byte(cookie), []byte(token)) != 1 {
		return c.SendStatus(fiber.StatusForbidden)
	}
	return c.Next()
}

// NewSessionCookie is HttpOnly, Secure in production, and SameSite=Strict.
func NewSessionCookie(token string, secure bool) *fiber.Cookie {
	return &fiber.Cookie{
		Name: sessionCookie, Value: token, Path: "/",
		HTTPOnly: true, Secure: secure, SameSite: "Strict",
	}
}

// NewActiveFoundationCookie binds the switched foundation ID in an HttpOnly,
// SameSite=Strict cookie.
func NewActiveFoundationCookie(foundationID string, secure bool) *fiber.Cookie {
	return &fiber.Cookie{
		Name: activeFoundationCookie, Value: foundationID, Path: "/",
		HTTPOnly: true, Secure: secure, SameSite: "Strict",
	}
}

// ClearActiveFoundationCookie expires the active_foundation cookie immediately.
func ClearActiveFoundationCookie(secure bool) *fiber.Cookie {
	return &fiber.Cookie{
		Name: activeFoundationCookie, Value: "", Path: "/",
		HTTPOnly: true, Secure: secure, SameSite: "Strict", MaxAge: -1,
	}
}
