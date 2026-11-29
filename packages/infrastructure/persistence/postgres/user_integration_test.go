package postgres_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	pgrepo "postren/packages/infrastructure/persistence/postgres"
	"postren/packages/infrastructure/security"

	"postren/packages/application"
	"postren/packages/domain"
)

func testProtector(t *testing.T) *security.PIIProtector {
	t.Helper()
	first := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32))
	second := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))
	protector, err := security.NewPIIProtector(first, second)
	if err != nil {
		t.Fatal(err)
	}
	return protector
}

func TestPersonNIYAndDuplicateNIK(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan NIY", "yayasan-niy")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	svc := application.NewUserService(pgrepo.NewUserRepository(testPool), testProtector(t), time.Now)

	view, err := svc.Create(tenantCtx, "Siswa Satu", "Bandung", time.Date(2015, 3, 12, 0, 0, 0, 0, time.UTC), "3201012345678901", "3201012345678902")
	if err != nil {
		t.Fatal(err)
	}
	if view.NIY == "" || view.Name != "Siswa Satu" {
		t.Fatalf("unexpected view: %+v", view)
	}
	if len(view.NIY) != 8 || view.NIY[:4] != "2026" {
		t.Fatalf("NIY = %q, want year-prefixed", view.NIY)
	}
	if _, err := svc.Create(tenantCtx, "Siswa Dua", "Bandung", time.Now(), "3201012345678901", "3201012345678903"); !errors.Is(err, application.ErrDuplicateNIK) {
		t.Fatalf("duplicate NIK: got %v", err)
	}
	second, err := svc.Create(tenantCtx, "Siswa Dua", "Bandung", time.Now(), "3201999999999999", "3201999999999998")
	if err != nil || second.NIY <= view.NIY {
		t.Fatalf("second user: view=%+v err=%v", second, err)
	}

	list, err := svc.List(tenantCtx)
	if err != nil || len(list) != 2 {
		t.Fatalf("list = %+v, err = %v", list, err)
	}
	found, err := svc.FindByNIY(tenantCtx, view.NIY)
	if err != nil || found.ID != view.ID {
		t.Fatalf("find by NIY: %+v err=%v", found, err)
	}
}

func TestPersonPlacementAndTenantIsolation(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundationA, err := testSvc.CreateFoundation(ctx, "Yayasan A", "yayasan-a")
	if err != nil {
		t.Fatal(err)
	}
	foundationB, err := testSvc.CreateFoundation(ctx, "Yayasan B", "yayasan-b")
	if err != nil {
		t.Fatal(err)
	}
	ctxA := domain.WithTenant(ctx, foundationA.ID)
	ctxB := domain.WithTenant(ctx, foundationB.ID)
	svc := application.NewUserService(pgrepo.NewUserRepository(testPool), testProtector(t), time.Now)

	a, err := svc.Create(ctxA, "Siswa A", "Bandung", time.Now(), "3201000000000001", "3201000000000002")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctxB, "Siswa B", "Bandung", time.Now(), "3202000000000001", "3202000000000002"); err != nil {
		t.Fatal(err)
	}
	listA, err := svc.List(ctxA)
	if err != nil || len(listA) != 1 || listA[0].ID != a.ID {
		t.Fatalf("tenant A list = %+v err=%v", listA, err)
	}

	institution, err := testSvc.CreateInstitution(ctxA, foundationA.ID, "SD A", "school", "SD")
	if err != nil {
		t.Fatal(err)
	}
	position, err := testSvc.CreateFoundationPosition(ctxA, foundationA.ID, "Guru")
	if err != nil {
		t.Fatal(err)
	}
	validFrom := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := svc.Assign(ctxA, a.ID, institution.ID, position.ID, validFrom, nil); err != nil {
		t.Fatal(err)
	}
	active, err := svc.ActiveAssignment(ctxA, a.ID)
	if err != nil || active.UserID != a.ID || active.InstitutionID != institution.ID {
		t.Fatalf("active assignment = %+v err=%v", active, err)
	}
}
