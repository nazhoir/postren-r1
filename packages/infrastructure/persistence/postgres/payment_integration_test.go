package postgres_test

import (
	"context"
	"testing"
	"time"

	pgrepo "postren/packages/infrastructure/persistence/postgres"

	"postren/packages/application"
	"postren/packages/domain"
)

func TestManualPaymentLedger(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Bayar", "yayasan-bayar")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), testProtector(t), time.Now)
	payer, err := people.Create(tenantCtx, "Wali Bayar", "Bandung", time.Now(), "3204000000000001", "3204000000000002")
	if err != nil {
		t.Fatal(err)
	}
	actor, err := people.Create(tenantCtx, "Bendahara", "Bandung", time.Now(), "3204000000000003", "3204000000000004")
	if err != nil {
		t.Fatal(err)
	}

	audit := &memoryAudit{}
	svc := application.NewPaymentService(pgrepo.NewPaymentRepository(testPool), application.NewAuditService(audit, time.Now))

	if _, err := svc.Record(tenantCtx, actor.ID, payer.ID, 0, "IDR", "cash", "", "nominal invalid"); err == nil {
		t.Fatal("zero amount accepted")
	}
	payment, err := svc.Record(tenantCtx, actor.ID, payer.ID, 250000, "IDR", "transfer_manual", "bukti-001", "pembayaran SPP")
	if err != nil {
		t.Fatal(err)
	}
	if payment.Status != "recorded" || payment.Method != "transfer_manual" {
		t.Fatalf("unexpected payment: %+v", payment)
	}
	list, err := svc.ListByUser(tenantCtx, payer.ID)
	if err != nil || len(list) != 1 || list[0].ID != payment.ID {
		t.Fatalf("list = %+v err = %v", list, err)
	}
	if audit.entries < 1 {
		t.Fatal("payment was not audited")
	}

	// Append-only: a second record is a new row, never an update of the first.
	if _, err := svc.Record(tenantCtx, actor.ID, payer.ID, 300000, "IDR", "cash", "", "koreksi"); err != nil {
		t.Fatal(err)
	}
	list, err = svc.ListByUser(tenantCtx, payer.ID)
	if err != nil || len(list) != 2 {
		t.Fatalf("append-only failed: list = %+v err = %v", list, err)
	}
}
