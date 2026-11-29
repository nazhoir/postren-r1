package security

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
	"time"
)

func TestTenantWebhookSignerIsolation(t *testing.T) {
	signer, err := NewTenantWebhookSigner("a-long-enough-master-secret")
	if err != nil {
		t.Fatal(err)
	}
	secretA1 := signer.Secret("tenant-a", 1)
	secretB1 := signer.Secret("tenant-b", 1)
	secretA2 := signer.Secret("tenant-a", 2)
	if secretA1 == secretB1 || secretA1 == secretA2 {
		t.Fatal("secrets are not distinct per tenant and version")
	}
	if secretA1 != signer.Secret("tenant-a", 1) {
		t.Fatal("secret is not deterministic")
	}
}

func TestTenantWebhookVerify(t *testing.T) {
	signer, _ := NewTenantWebhookSigner("a-long-enough-master-secret")
	now := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	body := []byte(`{"event":"payment.recorded"}`)
	ts := now.Unix()
	signature := signer.Sign("tenant-a", 1, body, ts, "nonce-1")

	if err := signer.Verify("tenant-a", []int{1}, body, ts, "nonce-1", signature, now, 5*time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := signer.Verify("tenant-b", []int{1}, body, ts, "nonce-1", signature, now, 5*time.Minute); err == nil {
		t.Fatal("signature accepted for another tenant")
	}
	if err := signer.Verify("tenant-a", []int{2}, body, ts, "nonce-1", signature, now, 5*time.Minute); err == nil {
		t.Fatal("signature accepted for another version")
	}
	rotated := signer.Sign("tenant-a", 2, body, ts, "nonce-1")
	if err := signer.Verify("tenant-a", []int{2, 1}, body, ts, "nonce-1", rotated, now, 5*time.Minute); err != nil {
		t.Fatalf("rotated signature rejected: %v", err)
	}
	if err := signer.Verify("tenant-a", []int{2, 1}, body, ts, "nonce-1", signature, now, 5*time.Minute); err != nil {
		t.Fatalf("previous signature rejected within grace: %v", err)
	}
	if err := signer.Verify("tenant-a", []int{2}, body, ts, "nonce-1", signature, now, 5*time.Minute); err == nil {
		t.Fatal("previous signature accepted outside grace")
	}
	if err := signer.Verify("tenant-a", []int{1}, []byte(`{}`), ts, "nonce-1", signature, now, 5*time.Minute); err == nil {
		t.Fatal("tampered body accepted")
	}
	if err := signer.Verify("tenant-a", []int{1}, body, ts-3600, "nonce-1", signature, now, 5*time.Minute); err == nil {
		t.Fatal("stale timestamp accepted")
	}
}

func TestTenantWebhookSignerRequiresMaster(t *testing.T) {
	if _, err := NewTenantWebhookSigner("short"); err == nil {
		t.Fatal("short master accepted")
	}
}

func TestValidateWebhookURL(t *testing.T) {
	cases := []struct {
		name    string
		rawURL  string
		wantErr bool
	}{
		{"valid https public host", "https://hooks.example.com/postren", false},
		{"valid https public IP", "https://93.184.216.34/postren", false},
		{"http scheme rejected", "http://hooks.example.com/postren", true},
		{"file scheme rejected", "file:///etc/passwd", true},
		{"gopher scheme rejected", "gopher://127.0.0.1:6379/", true},
		{"credentials in URL rejected", "https://user:pass@hooks.example.com/postren", true},
		{"localhost rejected", "https://localhost/postren", true},
		{"subdomain localhost rejected", "https://api.localhost/postren", true},
		{"local domain rejected", "https://printer.local/postren", true},
		{"internal domain rejected", "https://metadata.google.internal/computeMetadata/v1/", true},
		{"loopback ipv4 rejected", "https://127.0.0.1/postren", true},
		{"rfc1918 10/8 rejected", "https://10.0.0.1/postren", true},
		{"rfc1918 172.16/12 rejected", "https://172.16.0.1/postren", true},
		{"rfc1918 192.168/16 rejected", "https://192.168.1.10/postren", true},
		{"cgnat 100.64/10 rejected", "https://100.64.0.1/postren", true},
		{"cloud metadata rejected", "https://169.254.169.254/latest/meta-data/", true},
		{"unspecified ipv4 rejected", "https://0.0.0.0/postren", true},
		{"loopback ipv6 rejected", "https://[::1]/postren", true},
		{"link-local ipv6 rejected", "https://[fe80::1]/postren", true},
		{"ula ipv6 rejected", "https://[fc00::1]/postren", true},
		{"ipv4-mapped loopback rejected", "https://[::ffff:127.0.0.1]/postren", true},
		{"empty url rejected", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateWebhookURL(tc.rawURL)
			if tc.wantErr && err == nil {
				t.Fatalf("ValidateWebhookURL(%q) = nil, want error", tc.rawURL)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("ValidateWebhookURL(%q) = %v, want nil", tc.rawURL, err)
			}
		})
	}
}

func TestValidateWebhookURLWithLookupBlocksDNSRebinding(t *testing.T) {
	privateLookup := func(_ context.Context, _, _ string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("169.254.169.254")}, nil
	}
	if err := ValidateWebhookURLWithLookup(context.Background(), "https://rebind.example.com/hook", privateLookup); !errors.Is(err, ErrInvalidWebhookURL) {
		t.Fatalf("expected ErrInvalidWebhookURL for private DNS resolution, got %v", err)
	}

	publicLookup := func(_ context.Context, _, _ string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
	}
	if err := ValidateWebhookURLWithLookup(context.Background(), "https://hooks.example.com/postren", publicLookup); err != nil {
		t.Fatalf("public DNS resolution rejected: %v", err)
	}
}

func TestSafeHTTPClientBlocksLoopbackAndRedirects(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := NewSafeHTTPClient(2 * time.Second)
	resp, err := client.Get(srv.URL)
	if err == nil {
		resp.Body.Close()
		t.Fatal("SafeHTTPClient allowed dialing loopback TLS server")
	}
	if !errors.Is(err, ErrInvalidWebhookURL) {
		t.Fatalf("expected ErrInvalidWebhookURL, got %v", err)
	}

	// Verify redirects are disabled explicitly via CheckRedirect.
	req, _ := http.NewRequest(http.MethodPost, "https://hooks.example.com/postren", nil)
	if err := client.CheckRedirect(req, []*http.Request{req}); !errors.Is(err, ErrWebhookRedirectBlocked) {
		t.Fatalf("CheckRedirect returned %v, want ErrWebhookRedirectBlocked", err)
	}
}
