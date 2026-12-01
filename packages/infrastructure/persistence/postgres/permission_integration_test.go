package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"postren/packages/application"
	"postren/packages/domain"
	pgrepo "postren/packages/infrastructure/persistence/postgres"
)

func TestPositionPermissionRepositoryAndEvaluatorIntegration(t *testing.T) {
	resetDB(t)
	ctx := context.Background()

	foundA, err := testSvc.CreateFoundation(ctx, "Yayasan RBAC A", "rbac-a")
	if err != nil {
		t.Fatal(err)
	}
	foundB, err := testSvc.CreateFoundation(ctx, "Yayasan RBAC B", "rbac-b")
	if err != nil {
		t.Fatal(err)
	}
	ctxA := domain.WithActor(domain.WithTenant(ctx, foundA.ID), "")
	ctxB := domain.WithTenant(ctx, foundB.ID)

	instA, err := testSvc.CreateInstitution(ctxA, foundA.ID, "SD RBAC", "school", "SD")
	if err != nil {
		t.Fatal(err)
	}
	teacherPos, err := testSvc.CreateFoundationPosition(ctxA, foundA.ID, "Teacher")
	if err != nil {
		t.Fatal(err)
	}
	headPos, err := testSvc.CreateFoundationPosition(ctxA, foundA.ID, "Head")
	if err != nil {
		t.Fatal(err)
	}
	// Wire Head -> parent Teacher in DB so inheritance is exercised end-to-end.
	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('app.foundation_id', $1, true)", foundA.ID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "UPDATE position SET parent_id = $1 WHERE id = $2", teacherPos.ID, headPos.ID); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	posB, err := testSvc.CreateFoundationPosition(ctxB, foundB.ID, "Teacher B")
	if err != nil {
		t.Fatal(err)
	}

	userSvc := application.NewUserService(pgrepo.NewUserRepository(testPool), testProtector(t), time.Now)
	staffView, err := userSvc.Create(ctxA, "Ustadz Ali", "Bandung", time.Date(1990, 1, 2, 0, 0, 0, 0, time.UTC), "3201010101010001", "")
	if err != nil {
		t.Fatal(err)
	}
	ctxActorA := domain.WithActor(ctxA, staffView.ID)

	permRepo := pgrepo.NewPositionPermissionRepository(testPool)
	orgRepo := pgrepo.NewOrganizationRepository(testPool)
	auditSvc := application.NewAuditService(pgrepo.NewAuditRepository(testPool), time.Now)
	permSvc := application.NewPermissionService(permRepo, orgRepo, permRepo, time.Now).WithAudit(auditSvc)

	// Missing tenant context fails closed with ErrTenantMissing.
	if _, err := permRepo.ListByFoundation(ctx, foundA.ID); !errors.Is(err, domain.ErrTenantMissing) {
		t.Fatalf("missing tenant ListByFoundation err = %v, want ErrTenantMissing", err)
	}

	// Upsert Teacher and Head permissions under RLS.
	if err := permSvc.UpsertPermissions(ctxActorA, foundA.ID, teacherPos.ID, []domain.PositionPermission{
		{Action: "attendance:record", Scope: "classroom", Effect: domain.EffectAllow},
		{Action: "dorm:manage", Scope: "dormitory", Effect: domain.EffectAllow},
	}); err != nil {
		t.Fatalf("upsert teacher perms: %v", err)
	}
	if err := permSvc.UpsertPermissions(ctxActorA, foundA.ID, headPos.ID, []domain.PositionPermission{
		{Action: "academic:manage", Scope: "institution", Effect: domain.EffectAllow},
	}); err != nil {
		t.Fatalf("upsert head perms: %v", err)
	}
	if err := permSvc.UpsertPermissions(domain.WithActor(ctxB, ""), foundB.ID, posB.ID, []domain.PositionPermission{
		{Action: "*", Scope: "foundation", Effect: domain.EffectAllow},
	}); err != nil {
		t.Fatalf("upsert B perms: %v", err)
	}

	// ReplaceForPosition soft-deletes stale rules and replaces with new set.
	if err := permSvc.UpsertPermissions(ctxActorA, foundA.ID, teacherPos.ID, []domain.PositionPermission{
		{Action: "attendance:record", Scope: "classroom", Effect: domain.EffectAllow},
	}); err != nil {
		t.Fatalf("replace teacher perms: %v", err)
	}
	teacherPerms, err := permSvc.ListByPosition(ctxActorA, foundA.ID, teacherPos.ID)
	if err != nil || len(teacherPerms) != 1 || teacherPerms[0].Action != "attendance:record" {
		t.Fatalf("ListByPosition after replace = %+v err = %v", teacherPerms, err)
	}

	// Cross-tenant RLS isolation: tenant A cannot see or overwrite tenant B rules.
	allA, err := permSvc.ListByFoundation(ctxActorA, foundA.ID)
	if err != nil || len(allA) != 2 {
		t.Fatalf("ListByFoundation A = %+v err = %v", allA, err)
	}
	if err := permRepo.ReplaceForPosition(ctxA, foundA.ID, posB.ID, nil); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cross-tenant ReplaceForPosition err = %v, want ErrNotFound", err)
	}

	// Multi-assignment + inheritance + deny-overrides end-to-end against real DB.
	validFrom := time.Now().AddDate(0, 0, -1)
	if err := userSvc.Assign(ctxA, staffView.ID, instA.ID, headPos.ID, validFrom, nil); err != nil {
		t.Fatalf("assign head: %v", err)
	}
	assignments, err := permRepo.ListActiveAssignments(ctxA, staffView.ID)
	if err != nil || len(assignments) != 1 {
		t.Fatalf("ListActiveAssignments = %+v err = %v", assignments, err)
	}

	// Head inherits Teacher's attendance:record.
	ok, err := permSvc.EvaluateUserPermission(ctxA, foundA.ID, staffView.ID, "attendance:record", domain.ScopeClassroom, instA.ID)
	if err != nil || !ok {
		t.Fatalf("inherited attendance:record got %v err=%v", ok, err)
	}
	// Head has academic:manage at institution scope.
	ok, err = permSvc.EvaluateUserPermission(ctxA, foundA.ID, staffView.ID, "academic:manage", domain.ScopeInstitution, instA.ID)
	if err != nil || !ok {
		t.Fatalf("head academic:manage got %v err=%v", ok, err)
	}

	// Add explicit deny on second position; multi-assignment deny overrides allow.
	blockerPos, err := testSvc.CreateFoundationPosition(ctxA, foundA.ID, "Attendance Blocker")
	if err != nil {
		t.Fatal(err)
	}
	if err := permSvc.UpsertPermissions(ctxActorA, foundA.ID, blockerPos.ID, []domain.PositionPermission{
		{Action: "attendance:record", Scope: "classroom", Effect: domain.EffectDeny},
	}); err != nil {
		t.Fatal(err)
	}
	if err := userSvc.Assign(ctxA, staffView.ID, instA.ID, blockerPos.ID, validFrom, nil); err != nil {
		t.Fatal(err)
	}
	ok, err = permSvc.EvaluateUserPermission(ctxA, foundA.ID, staffView.ID, "attendance:record", domain.ScopeClassroom, instA.ID)
	if err != nil || ok {
		t.Fatalf("expected deny to override allow, got %v err=%v", ok, err)
	}

	// Expired assignment must be excluded using the application's local date,
	// not the DB server's UTC CURRENT_DATE (which can be a day behind).
	expiredPos, err := testSvc.CreateFoundationPosition(ctxA, foundA.ID, "Expired Position")
	if err != nil {
		t.Fatal(err)
	}
	past := time.Now().AddDate(0, 0, -2)
	yesterday := time.Now().AddDate(0, 0, -1)
	if err := userSvc.Assign(ctxA, staffView.ID, instA.ID, expiredPos.ID, past, &yesterday); err != nil {
		t.Fatal(err)
	}
	assignments, err = permRepo.ListActiveAssignments(ctxA, staffView.ID)
	if err != nil || len(assignments) != 2 {
		t.Fatalf("ListActiveAssignments with expired row = %+v err=%v, want 2 active rows", assignments, err)
	}
}
