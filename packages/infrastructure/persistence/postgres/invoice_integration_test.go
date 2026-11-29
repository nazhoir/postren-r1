package postgres_test

import (
	"context"
	"testing"

	pgrepo "postren/packages/infrastructure/persistence/postgres"

	"postren/packages/application"
	"postren/packages/domain"
)

func TestInvoiceTenantScope(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	a, err := testSvc.CreateFoundation(ctx, "Yayasan Invoice A", "invoice-a")
	if err != nil {
		t.Fatal(err)
	}
	b, err := testSvc.CreateFoundation(ctx, "Yayasan Invoice B", "invoice-b")
	if err != nil {
		t.Fatal(err)
	}
	repo := pgrepo.NewInvoiceRepository(testPool)
	svc := application.NewInvoiceService(repo)

	listA, err := svc.List(domain.WithTenant(ctx, a.ID))
	if err != nil {
		t.Fatal(err)
	}
	if len(listA) != 0 {
		t.Fatalf("tenant A has %d invoices before seed", len(listA))
	}
	listB, err := svc.List(domain.WithTenant(ctx, b.ID))
	if err != nil || len(listB) != 0 {
		t.Fatalf("tenant B invoices = %+v err = %v", listB, err)
	}
	if _, err := svc.List(ctx); err == nil {
		t.Fatal("missing tenant context accepted")
	}
}
