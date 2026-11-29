package webauth

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func testApp() *fiber.App {
	app := fiber.New()
	app.Use(IssueCSRF(false))
	app.Get("/", func(c fiber.Ctx) error { return c.SendString("ok") })
	app.Post("/", RequireCSRF, func(c fiber.Ctx) error { return c.SendString("mutated") })
	return app
}

func TestIssueCSRFSetCookie(t *testing.T) {
	resp, err := testApp().Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	cookies := resp.Cookies()
	if len(cookies) == 0 || cookies[0].Name != csrfCookieName || cookies[0].Value == "" {
		t.Fatalf("missing CSRF cookie: %v", cookies)
	}
	if cookies[0].HttpOnly {
		t.Fatal("CSRF cookie must be readable by the client")
	}
	if cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("SameSite = %v, want Strict", cookies[0].SameSite)
	}
}

func TestRequireCSRF(t *testing.T) {
	app := testApp()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	token := resp.Cookies()[0].Value
	resp.Body.Close()

	cases := []struct {
		name   string
		header string
		want   int
	}{
		{"missing header", "", http.StatusForbidden},
		{"wrong header", "not-the-token", http.StatusForbidden},
		{"matching header", token, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			req.AddCookie(&http.Cookie{Name: csrfCookieName, Value: token})
			if tc.header != "" {
				req.Header.Set(csrfHeaderName, tc.header)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.want {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.want)
			}
			if tc.want == http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				if string(body) != "mutated" {
					t.Fatalf("body = %q", string(body))
				}
			}
		})
	}
}

func TestRequireCSRFHiddenField(t *testing.T) {
	app := testApp()
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatal(err)
	}
	token := resp.Cookies()[0].Value
	resp.Body.Close()

	cases := []struct {
		name       string
		cookie     string
		formToken  string
		header     string
		wantStatus int
	}{
		{"hidden field matches cookie", token, token, "", http.StatusOK},
		{"hidden field wrong", token, "wrong", "", http.StatusForbidden},
		{"hidden field without cookie", "", token, "", http.StatusForbidden},
		{"no token with cookie", token, "", "", http.StatusForbidden},
		{"header still works", token, "", token, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.NewReader("csrf_token=" + tc.formToken)
			req := httptest.NewRequest(http.MethodPost, "/", body)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if tc.cookie != "" {
				req.AddCookie(&http.Cookie{Name: csrfCookieName, Value: tc.cookie})
			}
			if tc.header != "" {
				req.Header.Set(csrfHeaderName, tc.header)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}
		})
	}
}

func TestNewSessionCookieIsHttpOnly(t *testing.T) {
	c := NewSessionCookie("token", true)
	if !c.HTTPOnly || !c.Secure || !strings.EqualFold(c.SameSite, "Strict") {
		t.Fatalf("unsafe session cookie: %+v", c)
	}
}
