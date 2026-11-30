package application

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"testing"
	"time"

	"postren/packages/domain"
	"postren/packages/infrastructure/security"
)

type memoryWebhookStore struct {
	subs   map[string]*domain.WebhookSubscription
	nonces map[string]bool
}

func newMemoryWebhookStore() *memoryWebhookStore {
	return &memoryWebhookStore{
		subs:   map[string]*domain.WebhookSubscription{},
		nonces: map[string]bool{},
	}
}

func (m *memoryWebhookStore) Register(_ context.Context, sub *domain.WebhookSubscription) error {
	copy := *sub
	m.subs[sub.ID] = &copy
	return nil
}

func (m *memoryWebhookStore) FindByID(_ context.Context, id string) (*domain.WebhookSubscription, error) {
	sub, ok := m.subs[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copy := *sub
	return &copy, nil
}

func (m *memoryWebhookStore) List(context.Context) ([]domain.WebhookSubscription, error) {
	out := make([]domain.WebhookSubscription, 0, len(m.subs))
	for _, sub := range m.subs {
		out = append(out, *sub)
	}
	return out, nil
}

func (m *memoryWebhookStore) Delete(_ context.Context, id string) error {
	sub, ok := m.subs[id]
	if !ok {
		return domain.ErrNotFound
	}
	sub.Status = "revoked"
	return nil
}

func (m *memoryWebhookStore) Rotate(_ context.Context, id string, version int, at time.Time) error {
	sub, ok := m.subs[id]
	if !ok {
		return domain.ErrNotFound
	}
	sub.KeyVersion, sub.RotatedAt = version, at
	return nil
}

func (m *memoryWebhookStore) ClaimNonce(_ context.Context, subscriptionID, nonce string, _ time.Time) (bool, error) {
	key := subscriptionID + ":" + nonce
	if m.nonces[key] {
		return false, nil
	}
	m.nonces[key] = true
	return true, nil
}

func webhookFixture(store WebhookStore, signer *security.TenantWebhookSigner, now time.Time, opts ...WebhookOption) *WebhookService {
	return NewWebhookService(store, NewAuditService(&appendOnlyStore{}, func() time.Time { return now }), signer, "", func() time.Time { return now }, opts...)
}

func TestWebhookVerifyNonceReplay(t *testing.T) {
	signer, err := security.NewTenantWebhookSigner("a-long-enough-master-secret")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	body := []byte(`{"event":"payment.recorded"}`)
	ts := now.Unix()
	store := newMemoryWebhookStore()
	const subscriptionID = "sub-1"
	store.subs[subscriptionID] = &domain.WebhookSubscription{
		ID: subscriptionID, FoundationID: "foundation-1", URL: "https://hooks.example.com/hook",
		Events: "payment.recorded", KeyVersion: 1, Status: "active",
	}
	svc := webhookFixture(store, signer, now)
	ctx := domain.WithTenant(context.Background(), "foundation-1")

	cases := []struct {
		name      string
		nonce     string
		signature string
		wantErr   error
	}{
		{"first use", "nonce-1", signer.Sign("foundation-1", 1, body, ts, "nonce-1"), nil},
		{"replayed nonce", "nonce-1", signer.Sign("foundation-1", 1, body, ts, "nonce-1"), ErrWebhookNonceReplayed},
		{"fresh nonce", "nonce-2", signer.Sign("foundation-1", 1, body, ts, "nonce-2"), nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := svc.Verify(ctx, subscriptionID, body, ts, tc.nonce, tc.signature, now, 5*time.Minute)
			if tc.wantErr == nil && err != nil {
				t.Fatalf("verify: %v", err)
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("verify: got %v, want %v", err, tc.wantErr)
			}
		})
	}

	t.Run("invalid signature does not burn nonce", func(t *testing.T) {
		if err := svc.Verify(ctx, subscriptionID, body, ts, "nonce-3", "bad-signature", now, 5*time.Minute); err == nil {
			t.Fatal("bad signature accepted")
		}
		if err := svc.Verify(ctx, subscriptionID, body, ts, "nonce-3",
			signer.Sign("foundation-1", 1, body, ts, "nonce-3"), now, 5*time.Minute); err != nil {
			t.Fatalf("nonce burned by failed signature: %v", err)
		}
	})
}

func TestWebhookRegisterRejectsPrivateDNS(t *testing.T) {
	signer, err := security.NewTenantWebhookSigner("a-long-enough-master-secret")
	if err != nil {
		t.Fatal(err)
	}
	ctx := domain.WithTenant(context.Background(), "foundation-1")
	public := netip.MustParseAddr("93.184.216.34")
	cases := []struct {
		name    string
		addrs   []netip.Addr
		wantErr bool
	}{
		{"public address", []netip.Addr{public}, false},
		{"cloud metadata", []netip.Addr{netip.MustParseAddr("169.254.169.254")}, true},
		{"loopback", []netip.Addr{netip.MustParseAddr("127.0.0.1")}, true},
		{"mixed public and private", []netip.Addr{public, netip.MustParseAddr("10.0.0.1")}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lookup := func(context.Context, string, string) ([]netip.Addr, error) { return tc.addrs, nil }
			svc := webhookFixture(newMemoryWebhookStore(), signer, time.Now(), WithWebhookDNSLookup(lookup))
			_, err := svc.Register(ctx, "actor-1", "https://hooks.example.com/hook", []string{"payment.recorded"})
			if tc.wantErr && !errors.Is(err, security.ErrInvalidWebhookURL) {
				t.Fatalf("register: got %v, want ErrInvalidWebhookURL", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("public destination rejected: %v", err)
			}
		})
	}
}

type capturedWebhookRequest struct {
	method string
	header http.Header
	body   []byte
}

func TestWebhookDeliverSignsAndPosts(t *testing.T) {
	signer, err := security.NewTenantWebhookSigner("a-long-enough-master-secret")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	payload := []byte(`{"event":"payment.recorded"}`)
	requests := make(chan capturedWebhookRequest, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests <- capturedWebhookRequest{method: r.Method, header: r.Header.Clone(), body: body}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	store := newMemoryWebhookStore()
	const subscriptionID = "sub-1"
	store.subs[subscriptionID] = &domain.WebhookSubscription{
		ID: subscriptionID, FoundationID: "foundation-1", URL: server.URL,
		Events: "payment.recorded,ppdb.decided", KeyVersion: 2, Status: "active",
	}
	svc := webhookFixture(store, signer, now, WithWebhookHTTPClient(server.Client()))
	ctx := domain.WithTenant(context.Background(), "foundation-1")
	if err := svc.Deliver(ctx, subscriptionID, "payment.recorded", payload); err != nil {
		t.Fatalf("deliver: %v", err)
	}

	got := <-requests
	if got.method != http.MethodPost || string(got.body) != string(payload) {
		t.Fatalf("request = %s %s, want POST %s", got.method, got.body, payload)
	}
	if got.header.Get("Content-Type") != "application/json" {
		t.Fatalf("content type = %q", got.header.Get("Content-Type"))
	}
	if got.header.Get("X-Webhook-Timestamp") != strconv.FormatInt(now.Unix(), 10) {
		t.Fatalf("timestamp = %q", got.header.Get("X-Webhook-Timestamp"))
	}
	if got.header.Get("X-Webhook-Key-Version") != "2" {
		t.Fatalf("key version = %q", got.header.Get("X-Webhook-Key-Version"))
	}
	nonce := got.header.Get("X-Webhook-Nonce")
	if nonce == "" {
		t.Fatal("missing nonce header")
	}
	signature := got.header.Get("X-Webhook-Signature")
	if !strings.HasPrefix(signature, "sha256=") {
		t.Fatalf("signature header = %q", signature)
	}
	if err := signer.Verify("foundation-1", []int{2}, payload, now.Unix(), nonce,
		strings.TrimPrefix(signature, "sha256="), now, 5*time.Minute); err != nil {
		t.Fatalf("delivered signature invalid: %v", err)
	}
}

func TestWebhookDeliverRejectsDisallowedEventAndNon2xx(t *testing.T) {
	signer, err := security.NewTenantWebhookSigner("a-long-enough-master-secret")
	if err != nil {
		t.Fatal(err)
	}
	ctx := domain.WithTenant(context.Background(), "foundation-1")
	cases := []struct {
		name         string
		event        string
		status       int
		wantSentinel error
		wantFailure  bool
	}{
		{"event not allowed", "student.created", http.StatusOK, ErrWebhookEventNotAllowed, true},
		{"non 2xx response", "payment.recorded", http.StatusInternalServerError, nil, true},
		{"revoked subscription", "payment.recorded", http.StatusOK, ErrWebhookSubscriptionInactive, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requests := make(chan capturedWebhookRequest, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests <- capturedWebhookRequest{method: r.Method}
				w.WriteHeader(tc.status)
			}))
			defer server.Close()
			store := newMemoryWebhookStore()
			status := "active"
			if tc.name == "revoked subscription" {
				status = "revoked"
			}
			store.subs["sub-1"] = &domain.WebhookSubscription{
				ID: "sub-1", FoundationID: "foundation-1", URL: server.URL,
				Events: "payment.recorded", KeyVersion: 1, Status: status,
			}
			svc := webhookFixture(store, signer, time.Now(), WithWebhookHTTPClient(server.Client()))
			err := svc.Deliver(ctx, "sub-1", tc.event, []byte(`{}`))
			if tc.wantSentinel != nil && !errors.Is(err, tc.wantSentinel) {
				t.Fatalf("deliver: got %v, want %v", err, tc.wantSentinel)
			}
			if tc.wantSentinel == nil && tc.wantFailure && err == nil {
				t.Fatal("deliver: non-2xx response accepted")
			}
			if (tc.event == "student.created" || tc.name == "revoked subscription") && len(requests) != 0 {
				t.Fatal("request reached the receiver despite an early rejection")
			}
		})
	}
}

func TestWebhookDeliverUsesSafeClient(t *testing.T) {
	signer, err := security.NewTenantWebhookSigner("a-long-enough-master-secret")
	if err != nil {
		t.Fatal(err)
	}
	requests := make(chan capturedWebhookRequest, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests <- capturedWebhookRequest{}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	store := newMemoryWebhookStore()
	store.subs["sub-1"] = &domain.WebhookSubscription{
		ID: "sub-1", FoundationID: "foundation-1", URL: server.URL,
		Events: "payment.recorded", KeyVersion: 1, Status: "active",
	}
	svc := webhookFixture(store, signer, time.Now())
	ctx := domain.WithTenant(context.Background(), "foundation-1")
	if err := svc.Deliver(ctx, "sub-1", "payment.recorded", []byte(`{}`)); !errors.Is(err, security.ErrInvalidWebhookURL) {
		t.Fatalf("loopback delivery: got %v, want ErrInvalidWebhookURL", err)
	}
	if len(requests) != 0 {
		t.Fatal("loopback delivery reached the receiver")
	}
	req, _ := http.NewRequest(http.MethodPost, "https://hooks.example.com/hook", nil)
	if err := svc.httpClient.CheckRedirect(req, []*http.Request{req}); !errors.Is(err, security.ErrWebhookRedirectBlocked) {
		t.Fatalf("default client CheckRedirect = %v, want ErrWebhookRedirectBlocked", err)
	}
}

func TestWebhookDeliverRefusesRedirect(t *testing.T) {
	signer, err := security.NewTenantWebhookSigner("a-long-enough-master-secret")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://hooks.example.com/other", http.StatusFound)
	}))
	defer server.Close()
	client := server.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return security.ErrWebhookRedirectBlocked }

	store := newMemoryWebhookStore()
	store.subs["sub-1"] = &domain.WebhookSubscription{
		ID: "sub-1", FoundationID: "foundation-1", URL: server.URL,
		Events: "payment.recorded", KeyVersion: 1, Status: "active",
	}
	svc := webhookFixture(store, signer, time.Now(), WithWebhookHTTPClient(client))
	err = svc.Deliver(domain.WithTenant(context.Background(), "foundation-1"), "sub-1", "payment.recorded", []byte(`{}`))
	if !errors.Is(err, security.ErrWebhookRedirectBlocked) {
		t.Fatalf("redirect delivery: got %v, want ErrWebhookRedirectBlocked", err)
	}
}

func TestWebhookListRotateDeleteAndFanOut(t *testing.T) {
	signer, err := security.NewTenantWebhookSigner("a-long-enough-master-secret")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	var hits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	store := newMemoryWebhookStore()
	store.subs["sub-1"] = &domain.WebhookSubscription{
		ID: "sub-1", FoundationID: "foundation-1", URL: server.URL,
		Events: "payment.recorded", KeyVersion: 1, Status: domain.WebhookStatusActive,
	}
	store.subs["sub-other"] = &domain.WebhookSubscription{
		ID: "sub-other", FoundationID: "foundation-2", URL: server.URL,
		Events: "payment.recorded", KeyVersion: 1, Status: domain.WebhookStatusActive,
	}
	store.subs["sub-revoked"] = &domain.WebhookSubscription{
		ID: "sub-revoked", FoundationID: "foundation-1", URL: server.URL,
		Events: "payment.recorded", KeyVersion: 1, Status: "revoked",
	}

	svc := webhookFixture(store, signer, now, WithWebhookHTTPClient(server.Client()))
	ctx := domain.WithTenant(context.Background(), "foundation-1")

	if _, err := svc.List(context.Background()); !errors.Is(err, domain.ErrTenantMissing) {
		t.Fatalf("List without tenant = %v, want ErrTenantMissing", err)
	}
	list, err := svc.List(ctx)
	if err != nil || len(list) != 3 {
		t.Fatalf("List() = %d, err = %v", len(list), err)
	}

	if err := svc.DeliverToFoundation(context.Background(), "foundation-1", "payment.recorded", []byte(`{}`)); !errors.Is(err, domain.ErrTenantMissing) {
		t.Fatalf("DeliverToFoundation without tenant = %v", err)
	}
	if err := svc.DeliverToFoundation(ctx, "foundation-1", "payment.recorded", []byte(`{}`)); err != nil {
		t.Fatalf("DeliverToFoundation() = %v", err)
	}
	if hits != 1 {
		t.Fatalf("fan-out hits = %d, want 1", hits)
	}

	rotated, err := svc.Rotate(ctx, "admin-1", "sub-1")
	if err != nil || rotated.Subscription.KeyVersion != 2 || rotated.Secret == "" {
		t.Fatalf("Rotate() = %+v, err = %v", rotated, err)
	}
	if _, err := svc.Rotate(ctx, "admin-1", "sub-other"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Rotate cross-tenant = %v, want ErrNotFound", err)
	}
	if _, err := svc.Rotate(ctx, "", "sub-1"); err == nil {
		t.Fatal("Rotate without actor accepted")
	}

	deleted, err := svc.Delete(ctx, "admin-1", "sub-1")
	if err != nil || deleted.Status != "revoked" {
		t.Fatalf("Delete() = %+v, err = %v", deleted, err)
	}
	if _, err := svc.Delete(ctx, "admin-1", "sub-other"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Delete cross-tenant = %v, want ErrNotFound", err)
	}
	if _, err := svc.Delete(ctx, "", "sub-1"); err == nil {
		t.Fatal("Delete without actor accepted")
	}
}
