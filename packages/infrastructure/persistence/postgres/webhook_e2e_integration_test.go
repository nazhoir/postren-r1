package postgres_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"postren/packages/application"
	"postren/packages/domain"
	pgrepo "postren/packages/infrastructure/persistence/postgres"
	"postren/packages/infrastructure/security"
	"postren/packages/infrastructure/worker"
)

type e2eDelivery struct {
	body  []byte
	sig   string
	ts    string
	nonce string
}

func queryOutboxText(ctx context.Context, t *testing.T, query, arg string) string {
	t.Helper()
	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if err := pgrepo.SetTenant(ctx, tx); err != nil {
		t.Fatal(err)
	}
	var value string
	if err := tx.QueryRow(ctx, query, arg).Scan(&value); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return value
}

type e2eDeliverer struct {
	service      *application.WebhookService
	foundationID string
}

func (d e2eDeliverer) Deliver(ctx context.Context, _ string, _ string, eventType string, payload []byte) error {
	return d.service.DeliverToFoundation(
		domain.WithTenant(ctx, d.foundationID), d.foundationID, eventType, payload,
	)
}

func TestPaymentOutboxToSignedWebhook(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Webhook E2E", "yayasan-webhook-e2e")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), testProtector(t), time.Now)
	payer, err := people.Create(tenantCtx, "Wali E2E", "Bandung", time.Now(), "3210000000000101", "3210000000000102")
	if err != nil {
		t.Fatal(err)
	}
	actor, err := people.Create(tenantCtx, "Bendahara E2E", "Bandung", time.Now(), "3210000000000103", "3210000000000104")
	if err != nil {
		t.Fatal(err)
	}

	received := make(chan e2eDelivery, 1)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received <- e2eDelivery{
			body: body, sig: r.Header.Get("X-Webhook-Signature"),
			ts: r.Header.Get("X-Webhook-Timestamp"), nonce: r.Header.Get("X-Webhook-Nonce"),
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	signer, err := security.NewTenantWebhookSigner("e2e-master-secret-long-enough")
	if err != nil {
		t.Fatal(err)
	}
	svc := application.NewWebhookService(
		pgrepo.NewWebhookRepository(testPool), application.NewAuditService(&memoryAudit{}, time.Now),
		signer, "", time.Now, application.WithWebhookHTTPClient(server.Client()),
	)
	subID, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	sub := &domain.WebhookSubscription{
		ID: subID.String(), FoundationID: foundation.ID, URL: server.URL,
		Events: "payment.recorded", ActorID: actor.ID, KeyVersion: 1, Status: domain.WebhookStatusActive,
	}
	if err := pgrepo.NewWebhookRepository(testPool).Register(tenantCtx, sub); err != nil {
		t.Fatal(err)
	}

	payments := application.NewPaymentService(pgrepo.NewPaymentRepository(testPool), application.NewAuditService(&memoryAudit{}, time.Now))
	payment, err := payments.Record(tenantCtx, actor.ID, payer.ID, 125000, "IDR", "cash", "", "webhook e2e")
	if err != nil {
		t.Fatal(err)
	}

	query := `SELECT event_type FROM outbox_event WHERE payload->>'payment_id' = $1`
	if eventType := queryOutboxText(tenantCtx, t, query, payment.ID); eventType != "payment.recorded" {
		t.Fatalf("outbox event type = %q", eventType)
	}
	payload := queryOutboxText(tenantCtx, t, `SELECT payload::text FROM outbox_event WHERE payload->>'payment_id' = $1`, payment.ID)
	if !strings.Contains(payload, payment.ID) {
		t.Fatalf("unexpected outbox payload: %s", payload)
	}

	workerCtx, cancel := context.WithCancel(tenantCtx)
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = worker.NewOutboxWorker(
			pgrepo.NewOutboxRepository(testPool),
			e2eDeliverer{service: svc, foundationID: foundation.ID},
			10*time.Millisecond, 1, time.Now,
		).Run(workerCtx)
	}()

	var got e2eDelivery
	select {
	case got = <-received:
	case <-time.After(5 * time.Second):
		t.Fatal("signed webhook was not delivered")
	}

	statusQuery := `SELECT status FROM outbox_event WHERE payload->>'payment_id' = $1`
	deadline := time.Now().Add(2 * time.Second)
	status := ""
	for time.Now().Before(deadline) {
		status = queryOutboxText(tenantCtx, t, statusQuery, payment.ID)
		if status == "delivered" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done

	ts, err := strconv.ParseInt(got.ts, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Verify(tenantCtx, sub.ID, got.body, ts, got.nonce, strings.TrimPrefix(got.sig, "sha256="), time.Now(), 5*time.Minute); err != nil {
		t.Fatalf("delivered signature rejected: %v", err)
	}
	if status != "delivered" {
		t.Fatalf("outbox status = %q, want delivered", status)
	}
}

func TestOutboxCleanupPurgesExpiredRows(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Cleanup", "yayasan-cleanup")
	if err != nil {
		t.Fatal(err)
	}
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	insertOutboxRow(tenantCtx, t, id.String(), foundation.ID, `{}`, 0, -24*time.Hour)
	n, err := pgrepo.NewOutboxRepository(testPool).Cleanup(tenantCtx)
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("expired outbox row was not purged")
	}
	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if err := pgrepo.SetTenant(tenantCtx, tx); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM outbox_event WHERE id = $1`, id.String()).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatal("expired outbox row still present")
	}
}
