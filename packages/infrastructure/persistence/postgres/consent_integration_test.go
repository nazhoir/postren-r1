package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	pgrepo "postren/packages/infrastructure/persistence/postgres"

	"postren/packages/application"
	"postren/packages/domain"
)

type memoryAudit struct{ entries int }

func (m *memoryAudit) Append(context.Context, *domain.AuditEntry) error {
	m.entries++
	return nil
}

type consentAudit struct{ entries []*domain.AuditEntry }

func (m *consentAudit) Append(_ context.Context, entry *domain.AuditEntry) error {
	m.entries = append(m.entries, entry)
	return nil
}

func TestConsentGatesProcessingAndSubjectRights(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan PDP", "yayasan-pdp")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	protector := testProtector(t)
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), protector, time.Now)
	user, err := people.Create(tenantCtx, "Anak Satu", "Bandung", time.Now(), "3203000000000001", "3203000000000002")
	if err != nil {
		t.Fatal(err)
	}

	actor, err := people.Create(tenantCtx, "Wali Satu", "Bandung", time.Now(), "3203000000000003", "3203000000000004")
	if err != nil {
		t.Fatal(err)
	}
	audit := &consentAudit{}
	consents := application.NewConsentService(
		pgrepo.NewConsentRepository(testPool),
		application.NewAuditService(audit, time.Now),
		time.Now,
	)

	if err := consents.Require(tenantCtx, user.ID, "ppdb"); !errors.Is(err, application.ErrConsentMissing) {
		t.Fatalf("no consent: got %v", err)
	}
	if err := consents.Record(tenantCtx, user.ID, user.ID, "ppdb", true, "persetujuan wali"); err != nil {
		t.Fatal(err)
	}
	if err := consents.Require(tenantCtx, user.ID, "ppdb"); err != nil {
		t.Fatalf("granted consent rejected: %v", err)
	}
	if err := consents.Withdraw(tenantCtx, actor.ID, user.ID, "ppdb", "pencabutan wali"); err != nil {
		t.Fatal(err)
	}
	if err := consents.Require(tenantCtx, user.ID, "ppdb"); !errors.Is(err, application.ErrConsentDeclined) {
		t.Fatalf("withdrawn consent still accepted: %v", err)
	}

	export, err := consents.Export(tenantCtx, user.ID)
	if err != nil || export.NIY != user.NIY || len(export.Consents) != 2 {
		t.Fatalf("export = %+v err = %v", export, err)
	}
	if err := consents.Anonymize(tenantCtx, user.ID, user.ID, "permintaan hapus"); err != nil {
		t.Fatal(err)
	}
	conn, err := testPool.Acquire(tenantCtx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(tenantCtx, `SELECT set_config('app.foundation_id', $1, false)`, foundation.ID); err != nil {
		t.Fatal(err)
	}
	var name string
	var nikCipher []byte
	if err := conn.QueryRow(tenantCtx,
		`SELECT name, nik_ciphertext FROM "user" WHERE id = $1`, user.ID).Scan(&name, &nikCipher); err != nil {
		t.Fatal(err)
	}
	if name != "Anonymized" || len(nikCipher) != 0 {
		t.Fatalf("anonymization incomplete: name=%q cipher=%v", name, nikCipher)
	}
	if len(audit.entries) < 3 {
		t.Fatalf("audit entries = %d, want at least 3", len(audit.entries))
	}
	var withdrawalActor string
	for _, entry := range audit.entries {
		if entry.Action == "consent.withdraw" {
			withdrawalActor = entry.ActorID
		}
	}
	if withdrawalActor != actor.ID {
		t.Fatalf("withdraw audit actor = %q, want %q", withdrawalActor, actor.ID)
	}
}
