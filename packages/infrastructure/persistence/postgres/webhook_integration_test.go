package postgres_test

import (
	"context"
	"errors"
	"net/netip"
	"testing"
	"time"

	pgrepo "postren/packages/infrastructure/persistence/postgres"
	"postren/packages/infrastructure/security"

	"postren/packages/application"
	"postren/packages/domain"
)

func TestWebhookPerTenantSecretAndRotation(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Webhook", "yayasan-webhook")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), testProtector(t), time.Now)
	actor, err := people.Create(tenantCtx, "Admin Webhook", "Bandung", time.Now(), "3210000000000001", "3210000000000002")
	if err != nil {
		t.Fatal(err)
	}

	signer, err := security.NewTenantWebhookSigner("a-long-enough-master-secret")
	if err != nil {
		t.Fatal(err)
	}
	audit := &memoryAudit{}
	publicLookup := func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
	}
	svc := application.NewWebhookService(
		pgrepo.NewWebhookRepository(testPool), application.NewAuditService(audit, time.Now),
		signer, "https://hooks.example.com/postren", time.Now,
		application.WithWebhookDNSLookup(publicLookup),
	)
	created, err := svc.Register(tenantCtx, actor.ID, "", []string{"payment.recorded", "ppdb.decided"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Secret != signer.Secret(foundation.ID, 1) || created.Subscription.KeyVersion != 1 {
		t.Fatalf("unexpected created webhook: %+v", created)
	}
	if _, err := svc.Register(tenantCtx, actor.ID, "https://evil.example.com", []string{"payment.recorded"}); err == nil {
		t.Fatal("foreign destination accepted")
	}
	if _, err := svc.Register(tenantCtx, actor.ID, "", []string{"unknown.event"}); err == nil {
		t.Fatal("unknown event accepted")
	}

	now := time.Now()
	body := []byte(`{"event":"payment.recorded"}`)
	ts := now.Unix()
	nonce := "nonce-1"
	oldSignature := signer.Sign(foundation.ID, 1, body, ts, nonce)
	if err := svc.Verify(tenantCtx, created.Subscription.ID, body, ts, nonce, oldSignature, now, 5*time.Minute); err != nil {
		t.Fatalf("initial signature rejected: %v", err)
	}
	if err := svc.Verify(tenantCtx, created.Subscription.ID, body, ts, nonce, oldSignature, now, 5*time.Minute); !errors.Is(err, application.ErrWebhookNonceReplayed) {
		t.Fatalf("replayed nonce rejected with %v, want ErrWebhookNonceReplayed", err)
	}

	rotated, err := svc.Rotate(tenantCtx, actor.ID, created.Subscription.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rotated.Subscription.KeyVersion != 2 || rotated.Secret == created.Secret {
		t.Fatalf("rotation did not change key version: %+v", rotated)
	}
	graceNonce := "nonce-2"
	graceSignature := signer.Sign(foundation.ID, 1, body, ts, graceNonce)
	if err := svc.Verify(tenantCtx, created.Subscription.ID, body, ts, graceNonce, graceSignature, now, 5*time.Minute); err != nil {
		t.Fatalf("previous key rejected within grace: %v", err)
	}
	staleNonce := "nonce-3"
	staleSignature := signer.Sign(foundation.ID, 1, body, ts, staleNonce)
	if err := svc.Verify(tenantCtx, created.Subscription.ID, body, ts, staleNonce, staleSignature, now.Add(6*time.Minute), 5*time.Minute); err == nil {
		t.Fatal("previous key accepted after grace")
	}
	newNonce := "nonce-4"
	newSignature := signer.Sign(foundation.ID, 2, body, ts, newNonce)
	if err := svc.Verify(tenantCtx, created.Subscription.ID, body, ts, newNonce, newSignature, now, 5*time.Minute); err != nil {
		t.Fatalf("new key rejected: %v", err)
	}
	if audit.entries < 2 {
		t.Fatalf("audit entries = %d, want >= 2", audit.entries)
	}

	notConfigured := application.NewWebhookService(
		pgrepo.NewWebhookRepository(testPool), application.NewAuditService(audit, time.Now),
		signer, "", time.Now,
	)
	if _, err := notConfigured.Register(tenantCtx, actor.ID, "", []string{"payment.recorded"}); !errors.Is(err, application.ErrWebhookNotConfigured) {
		t.Fatalf("missing configuration: got %v", err)
	}
}
