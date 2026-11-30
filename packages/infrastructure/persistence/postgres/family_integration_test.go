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

func TestFamilyLinksAndEnrollmentHistory(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Keluarga", "yayasan-keluarga")
	if err != nil {
		t.Fatal(err)
	}
	tenantCtx := domain.WithTenant(ctx, foundation.ID)
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), testProtector(t), time.Now)
	guardian, err := people.Create(tenantCtx, "Wali Keluarga", "Bandung", time.Date(1980, 1, 2, 0, 0, 0, 0, time.UTC), "3207000000000021", "")
	if err != nil {
		t.Fatal(err)
	}
	student, err := people.Create(tenantCtx, "Siswa Keluarga", "Bandung", time.Date(2012, 3, 4, 0, 0, 0, 0, time.UTC), "3207000000000022", "")
	if err != nil {
		t.Fatal(err)
	}
	institution, err := testSvc.CreateInstitution(tenantCtx, foundation.ID, "SD Keluarga", "school", "SD")
	if err != nil {
		t.Fatal(err)
	}
	academic := application.NewAcademicService(pgrepo.NewAcademicRepository(testPool))
	year, err := academic.CreateAcademicYear(tenantCtx, institution.ID, "2026/2027", true)
	if err != nil {
		t.Fatal(err)
	}
	first, err := academic.CreateClassroom(tenantCtx, institution.ID, year.ID, "1A", 20, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := academic.CreateClassroom(tenantCtx, institution.ID, year.ID, "1B", 20, "")
	if err != nil {
		t.Fatal(err)
	}

	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SELECT set_config('app.foundation_id', $1, true)", foundation.ID); err != nil {
		t.Fatal(err)
	}
	leftAt := time.Now().UTC().Add(-time.Hour)
	for _, row := range []struct {
		id        string
		classroom string
		status    string
		leftAt    *time.Time
	}{
		{"enr-old", first.ID, "transferred", &leftAt},
		{"enr-current", second.ID, "active", nil},
	} {
		if _, err := tx.Exec(ctx, `
			INSERT INTO classroom_enrollment (id, foundation_id, classroom_id, student_user_id,
			                                  academic_year_id, status, enrolled_at, left_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, now(), $7, now())`,
			row.id, foundation.ID, row.classroom, student.ID, year.ID, row.status, row.leftAt); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	svc := application.NewFamilyService(pgrepo.NewFamilyRepository(testPool),
		application.NewAuditService(&memoryAudit{}, time.Now), time.Now)
	if err := svc.LinkGuardian(tenantCtx, guardian.ID, student.ID, "father", true, true, true); err != nil {
		t.Fatal(err)
	}
	if err := svc.LinkGuardian(tenantCtx, guardian.ID, student.ID, "mother", false, false, false); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate link: got %v", err)
	}
	if err := svc.LinkGuardian(tenantCtx, guardian.ID, guardian.ID, "guardian", false, false, false); !errors.Is(err, application.ErrSelfLink) {
		t.Fatalf("self link: got %v", err)
	}

	links, err := svc.ListChildren(tenantCtx, guardian.ID)
	if err != nil || len(links) != 1 || links[0].StudentUserID != student.ID || !links[0].Primary {
		t.Fatalf("children = %+v, err = %v", links, err)
	}
	if !links[0].EmergencyContact || !links[0].CostBearer {
		t.Fatalf("contact roles were not persisted: %+v", links[0])
	}
	history, err := svc.ListEnrollmentHistory(tenantCtx, student.ID)
	if err != nil || len(history) != 2 {
		t.Fatalf("history = %+v, err = %v", history, err)
	}
	var transferred domain.EnrollmentRecord
	for _, record := range history {
		if record.Status == "transferred" {
			transferred = record
		}
	}
	if transferred.ID != "enr-old" || transferred.LeftAt == nil {
		t.Fatalf("old enrollment not append-only: %+v", transferred)
	}
}
