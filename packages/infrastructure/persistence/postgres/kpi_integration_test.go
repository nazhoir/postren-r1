package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	pgrepo "postren/packages/infrastructure/persistence/postgres"

	"postren/packages/application"
	"postren/packages/domain"
)

func TestKPIComputesFromTenantData(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan KPI", "yayasan-kpi")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	svc := application.NewKPIService(pgrepo.NewKPIRepository(testPool))

	empty, err := svc.Get(tenantCtx)
	if err != nil || empty.Attendance != 0 || empty.Overdue != 0 || empty.Admission != 0 || empty.GradeTrend != 0 {
		t.Fatalf("empty KPI = %+v err = %v", empty, err)
	}

	institution, err := testSvc.CreateInstitution(tenantCtx, foundation.ID, "SD KPI", "school", "SD")
	if err != nil {
		t.Fatal(err)
	}
	academic := application.NewAcademicService(pgrepo.NewAcademicRepository(testPool))
	year, err := academic.CreateAcademicYear(tenantCtx, institution.ID, "2026/2027", true)
	if err != nil {
		t.Fatal(err)
	}
	subject, err := academic.CreateSubject(tenantCtx, institution.ID, "Matematika", 75, 1)
	if err != nil {
		t.Fatal(err)
	}
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), testProtector(t), time.Now)
	student, err := people.Create(tenantCtx, "Siswa KPI", "Bandung", time.Now(), "3209000000000001", "3209000000000002")
	if err != nil {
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
	gradeID, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	_, err = conn.Exec(tenantCtx, `
		INSERT INTO grade (id, foundation_id, user_id, subject_id, academic_year_id, score, recorded_by)
		VALUES ($1, $2, $3, $4, $5, 82, $6)`, gradeID.String(), foundation.ID, student.ID, subject.ID, year.ID, student.ID)
	if err != nil {
		t.Fatal(err)
	}
	kpi, err := svc.Get(tenantCtx)
	if err != nil || kpi.GradeTrend != 82 {
		t.Fatalf("KPI = %+v err = %v", kpi, err)
	}
	if _, err := svc.Get(ctx); err == nil {
		t.Fatal("missing tenant context accepted")
	}
}
