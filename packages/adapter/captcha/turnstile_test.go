package captcha

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVerifyAcceptsToken(t *testing.T) {
	var gotSecret, gotResponse, gotRemoteIP string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotSecret = r.Form.Get("secret")
		gotResponse = r.Form.Get("response")
		gotRemoteIP = r.Form.Get("remoteip")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer server.Close()

	v, err := NewTurnstileVerifier(Config{SecretKey: "secret", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Verify(context.Background(), "token", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if gotSecret != "secret" || gotResponse != "token" || gotRemoteIP != "127.0.0.1" {
		t.Fatalf("secret=%q response=%q remoteip=%q", gotSecret, gotResponse, gotRemoteIP)
	}
}

func TestVerifyRejectsFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"success":false,"error-codes":["invalid-input-response"]}`))
	}))
	defer server.Close()
	v, _ := NewTurnstileVerifier(Config{SecretKey: "secret", Endpoint: server.URL})
	err := v.Verify(context.Background(), "bad", "")
	if err == nil || !strings.Contains(err.Error(), "invalid-input-response") {
		t.Fatalf("got %v", err)
	}
}

func TestNewTurnstileVerifierRequiresSecret(t *testing.T) {
	if _, err := NewTurnstileVerifier(Config{}); err == nil {
		t.Fatal("empty secret accepted")
	}
}
