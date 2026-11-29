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

func TestAttendanceRecordAndList(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Absen", "yayasan-absen")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), testProtector(t), time.Now)
	student, err := people.Create(tenantCtx, "Siswa Absen", "Bandung", time.Now(), "3207000000000001", "3207000000000002")
	if err != nil {
		t.Fatal(err)
	}
	actor, err := people.Create(tenantCtx, "Guru Absen", "Bandung", time.Now(), "3207000000000003", "3207000000000004")
	if err != nil {
		t.Fatal(err)
	}

	audit := &memoryAudit{}
	svc := application.NewAttendanceService(pgrepo.NewAttendanceRepository(testPool), application.NewAuditService(audit, time.Now), time.Now)
	date := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	record, err := svc.Record(tenantCtx, actor.ID, student.ID, date, "present")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Record(tenantCtx, actor.ID, student.ID, date, "sick"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate attendance: got %v", err)
	}
	list, err := svc.List(tenantCtx, student.ID, date, date)
	if err != nil || len(list) != 1 || list[0].ID != record.ID {
		t.Fatalf("list = %+v err = %v", list, err)
	}
	if audit.entries < 1 {
		t.Fatal("attendance not audited")
	}
}
