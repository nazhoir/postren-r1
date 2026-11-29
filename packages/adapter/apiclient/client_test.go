package apiclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDoSendsBearerAndDecodes(t *testing.T) {
	var gotAuth, gotMethod, gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotMethod, gotPath = r.Header.Get("Authorization"), r.Method, r.URL.Path
		_, _ = w.Write([]byte(`{"data":[{"niy":"20260001"}]}`))
	}))
	defer server.Close()

	var out struct {
		Data []struct {
			NIY string `json:"niy"`
		} `json:"data"`
	}
	client := New(server.URL, "token-abc", time.Second)
	if err := client.Do(context.Background(), http.MethodGet, "/api/v1/students", nil, &out); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer token-abc" || gotMethod != http.MethodGet || gotPath != "/api/v1/students" {
		t.Fatalf("auth=%q method=%q path=%q", gotAuth, gotMethod, gotPath)
	}
	if len(out.Data) != 1 || out.Data[0].NIY != "20260001" {
		t.Fatalf("decoded %+v", out)
	}
}

func TestDoHidesUnauthorizedDetails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":"UNAUTHORIZED","message":"token-abc was rejected","request_id":"req_1"}`))
	}))
	defer server.Close()

	err := New(server.URL, "token-abc", time.Second).Do(context.Background(), http.MethodGet, "/x", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("got %T: %v", err, err)
	}
	if apiErr.Message != "authentication required" || strings.Contains(apiErr.Error(), "token-abc") {
		t.Fatalf("leaked details: %v", err)
	}
	if apiErr.Code != "UNAUTHORIZED" || apiErr.RequestID != "req_1" {
		t.Fatalf("contract lost: %+v", apiErr)
	}
}

func TestDoRespectsContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err := New(server.URL, "", time.Second).Do(ctx, http.MethodGet, "/slow", nil, nil)
	if err == nil {
		t.Fatal("timeout ignored")
	}
}

func TestDoPostsJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) != `{"grant_type":"password"}` {
			t.Errorf("body = %s", body)
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()
	input := map[string]string{"grant_type": "password"}
	if err := New(server.URL, "", time.Second).Do(context.Background(), http.MethodPost, "/api/v1/auth/token", input, nil); err != nil {
		t.Fatal(err)
	}
}

func TestHasRole(t *testing.T) {
	if !HasRole([]string{"teacher", "guardian"}, "teacher") {
		t.Fatal("teacher not found")
	}
	if HasRole([]string{"teacher"}, "student") {
		t.Fatal("unexpected role match")
	}
}
