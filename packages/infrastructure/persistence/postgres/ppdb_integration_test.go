package postgres_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"postren/packages/adapter/captcha"
	pgrepo "postren/packages/infrastructure/persistence/postgres"

	"postren/packages/application"
	"postren/packages/domain"
)

func TestPPDBConsentGateAndDecision(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan PPDB", "yayasan-ppdb")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	institution, err := testSvc.CreateInstitution(tenantCtx, foundation.ID, "SD PPDB", "school", "SD")
	if err != nil {
		t.Fatal(err)
	}
	academic := application.NewAcademicService(pgrepo.NewAcademicRepository(testPool))
	major, err := academic.CreateMajor(tenantCtx, institution.ID, "IPA", 12)
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer server.Close()
	turnstile, err := captcha.NewTurnstileVerifier(captcha.Config{SecretKey: "test-secret", Endpoint: server.URL})
	if err != nil {
		t.Fatal(err)
	}

	protector := testProtector(t)
	users := application.NewUserService(pgrepo.NewUserRepository(testPool), protector, time.Now)
	audit := &memoryAudit{}
	auditSvc := application.NewAuditService(audit, time.Now)
	consents := application.NewConsentService(pgrepo.NewConsentRepository(testPool), auditSvc, time.Now)
	svc := application.NewPPDBService(
		pgrepo.NewPPDBRepository(testPool), users, consents, turnstile, auditSvc, time.Now,
	)
	birth := time.Date(2015, 3, 12, 0, 0, 0, 0, time.UTC)

	if _, err := svc.Create(tenantCtx, "Anak PPDB", "Bandung", birth, "3208000000000001", "",
		"Wali", "wali@example.com", institution.ID, "", "token", "127.0.0.1", false); err != application.ErrConsentDeclined {
		t.Fatalf("missing consent: got %v", err)
	}
	app, err := svc.Create(tenantCtx, "Anak PPDB", "Bandung", birth, "3208000000000001", "",
		"Wali", "wali@example.com", institution.ID, major.ID, "token", "127.0.0.1", true)
	if err != nil {
		t.Fatal(err)
	}
	if app.Status != "submitted" {
		t.Fatalf("status = %s", app.Status)
	}
	if err := consents.Require(tenantCtx, app.UserID, "admission"); err != nil {
		t.Fatalf("consent was not recorded: %v", err)
	}

	status, err := svc.GetStatus(tenantCtx, app.ID)
	if err != nil || status.ID != app.ID {
		t.Fatalf("get status = %+v err = %v", status, err)
	}
	decided, err := svc.Decide(tenantCtx, app.UserID, app.ID, "verified", "berkas lengkap")
	if err != nil || decided.Status != "verified" {
		t.Fatalf("decision = %+v err = %v", decided, err)
	}
	if audit.entries < 3 {
		t.Fatalf("audit entries = %d, want >= 3", audit.entries)
	}
}
