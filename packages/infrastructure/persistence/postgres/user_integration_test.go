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

func TestUserListToleratesNullBirthDate(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan NULL", "yayasan-null-birth")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)

	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT set_config('app.foundation_id', $1, true)", foundation.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO "user" (id, foundation_id, niy, name, email, birth_date, updated_at)
		VALUES ('user-null-birth', $1, '99999999', 'Tanpa Tanggal Lahir', 'null-birth@example.invalid', NULL, now())`, foundation.ID); err != nil {
		t.Fatal(err)
	}
	wantDate := time.Date(2015, 3, 12, 0, 0, 0, 0, time.UTC)
	if _, err := tx.Exec(ctx, `
		INSERT INTO "user" (id, foundation_id, niy, name, email, birth_date, updated_at)
		VALUES ('user-dated', $1, '20260021', 'Bertanggal Lahir', 'dated@example.invalid', $2, now())`, foundation.ID, wantDate); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	list, err := pgrepo.NewUserRepository(testPool).List(tenantCtx)
	if err != nil {
		t.Fatalf("List with NULL birth_date: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("List returned %d users, want 2: %+v", len(list), list)
	}
	byID := make(map[string]domain.UserView, len(list))
	for _, view := range list {
		byID[view.ID] = view
	}
	nullBirth, ok := byID["user-null-birth"]
	if !ok {
		t.Fatalf("user with NULL birth_date missing from List: %+v", list)
	}
	if !nullBirth.BirthDate.IsZero() {
		t.Fatalf("NULL birth_date -> BirthDate %v, want zero time", nullBirth.BirthDate)
	}
	if nullBirth.BirthPlace != "" {
		t.Fatalf("NULL birth_place -> BirthPlace %q, want empty", nullBirth.BirthPlace)
	}
	dated, ok := byID["user-dated"]
	if !ok {
		t.Fatalf("user with birth_date missing from List: %+v", list)
	}
	if !dated.BirthDate.Equal(wantDate) {
		t.Fatalf("BirthDate = %v, want %v", dated.BirthDate, wantDate)
	}
}

func TestHasActiveMembershipAndTenantIsolation(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundA, err := testSvc.CreateFoundation(ctx, "Yayasan Mem A", "mem-a")
	if err != nil {
		t.Fatal(err)
	}
	foundB, err := testSvc.CreateFoundation(ctx, "Yayasan Mem B", "mem-b")
	if err != nil {
		t.Fatal(err)
	}
	ctxA := domain.WithTenant(ctx, foundA.ID)
	ctxB := domain.WithTenant(ctx, foundB.ID)

	instA, err := testSvc.CreateInstitution(ctxA, foundA.ID, "SD Mem", "school", "SD")
	if err != nil {
		t.Fatal(err)
	}
	posA, err := testSvc.CreateFoundationPosition(ctxA, foundA.ID, "Staff")
	if err != nil {
		t.Fatal(err)
	}

	userRepo := pgrepo.NewUserRepository(testPool)
	userSvc := application.NewUserService(userRepo, testProtector(t), time.Now)

	// Seed users with explicit roles inside foundation A.
	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.foundation_id', $1, true)", foundA.ID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO "user" (id, foundation_id, niy, name, email, role, updated_at)
		VALUES
			('u-staff', $1, '20261001', 'Staff Aktif', 'staff@mem-a.invalid', 'staff', now()),
			('u-student', $1, '20261002', 'Siswa Aktif', 'siswa@mem-a.invalid', 'student', now()),
			('u-banned', $1, '20261003', 'User Banned', 'banned@mem-a.invalid', 'staff', now()),
			('u-deleted', $1, '20261004', 'User Deleted', 'deleted@mem-a.invalid', 'staff', now())`, foundA.ID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE "user" SET banned = true, ban_expires = now() + interval '1 day' WHERE id = 'u-banned'`); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE "user" SET deleted_at = now() WHERE id = 'u-deleted'`); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	// Student without assignment rows is an active member of A, not B.
	ok, err := userSvc.HasActiveMembership(ctxA, "u-student")
	if err != nil || !ok {
		t.Fatalf("student in A got %v err=%v, want true", ok, err)
	}
	ok, err = userSvc.HasActiveMembership(ctxB, "u-student")
	if err != nil || ok {
		t.Fatalf("student in B (RLS) got %v err=%v, want false", ok, err)
	}

	// Banned and soft-deleted users fail membership and role lookup.
	if ok, err := userSvc.HasActiveMembership(ctxA, "u-banned"); err != nil || ok {
		t.Fatalf("banned user membership = %v err=%v, want false", ok, err)
	}
	if _, err := userRepo.FindRoleByID(ctxA, "u-banned"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("banned user FindRoleByID err = %v, want ErrNotFound", err)
	}
	if ok, err := userSvc.HasActiveMembership(ctxA, "u-deleted"); err != nil || ok {
		t.Fatalf("deleted user membership = %v err=%v, want false", ok, err)
	}

	// Expired assignment -> HasActiveMembership returns false and FindActiveAssignment returns ErrNotFound.
	past := time.Now().AddDate(0, 0, -2)
	yesterday := time.Now().AddDate(0, 0, -1)
	if err := userSvc.Assign(ctxA, "u-staff", instA.ID, posA.ID, past, &yesterday); err != nil {
		t.Fatal(err)
	}
	if ok, err := userSvc.HasActiveMembership(ctxA, "u-staff"); err != nil || ok {
		t.Fatalf("expired assignment membership = %v err=%v, want false", ok, err)
	}
	if _, err := userSvc.ActiveAssignment(ctxA, "u-staff"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expired FindActiveAssignment err = %v, want ErrNotFound", err)
	}

	// Future assignment -> also inactive.
	tomorrow := time.Now().AddDate(0, 0, 1)
	if err := userSvc.Assign(ctxA, "u-staff", instA.ID, posA.ID, tomorrow, nil); err != nil {
		t.Fatal(err)
	}
	if ok, err := userSvc.HasActiveMembership(ctxA, "u-staff"); err != nil || ok {
		t.Fatalf("future assignment membership = %v err=%v, want false", ok, err)
	}

	// Active assignment -> membership true and ListActiveAssignments returns 1 row.
	if err := userSvc.Assign(ctxA, "u-staff", instA.ID, posA.ID, past, nil); err != nil {
		t.Fatal(err)
	}
	if ok, err := userSvc.HasActiveMembership(ctxA, "u-staff"); err != nil || !ok {
		t.Fatalf("active assignment membership = %v err=%v, want true", ok, err)
	}
	activeList, err := userRepo.ListActiveAssignments(ctxA, "u-staff")
	if err != nil || len(activeList) != 1 {
		t.Fatalf("ListActiveAssignments = %+v err=%v, want 1", activeList, err)
	}
}
