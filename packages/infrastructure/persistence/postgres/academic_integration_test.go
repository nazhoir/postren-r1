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

func TestStudentMajorEnrollmentIsUniquePerInstitution(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Jurusan", "jurusan")
	if err != nil {
		t.Fatal(err)
	}
	tctx := domain.WithTenant(ctx, foundation.ID)
	institution, err := testSvc.CreateInstitution(tctx, foundation.ID, "SMP Jurusan", "school", "SMP")
	if err != nil {
		t.Fatal(err)
	}
	major, err := application.NewAcademicService(pgrepo.NewAcademicRepository(testPool)).
		CreateMajor(tctx, institution.ID, "IPA", 1)
	if err != nil {
		t.Fatal(err)
	}
	people := application.NewUserService(pgrepo.NewUserRepository(testPool), testProtector(t), time.Now)
	student, err := people.Create(tctx, "Siswa Jurusan", "Bandung", time.Date(2012, 1, 2, 0, 0, 0, 0, time.UTC), "3210000000000401", "")
	if err != nil {
		t.Fatal(err)
	}

	svc := application.NewAcademicService(pgrepo.NewAcademicRepository(testPool))
	first, err := svc.EnrollStudentInMajor(tctx, institution.ID, student.ID, major.ID)
	if err != nil || first.MajorID != major.ID {
		t.Fatalf("first enrollment = %+v err = %v", first, err)
	}
	if _, err := svc.EnrollStudentInMajor(tctx, institution.ID, student.ID, major.ID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("second enrollment = %v, want ErrConflict", err)
	}
	found, err := pgrepo.NewAcademicRepository(testPool).FindStudentMajor(tctx, institution.ID, student.ID)
	if err != nil || found.ID != first.ID {
		t.Fatalf("stored enrollment = %+v err = %v", found, err)
	}
}

func TestSetActiveAcademicYear(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundation, err := testSvc.CreateFoundation(ctx, "Yayasan Tahun Ajaran", "tahun-ajaran")
	if err != nil {
		t.Fatal(err)
	}
	tctx := domain.WithTenant(ctx, foundation.ID)
	institution, err := testSvc.CreateInstitution(tctx, foundation.ID, "SD Tahun Ajaran", "school", "SD")
	if err != nil {
		t.Fatal(err)
	}
	svc := application.NewAcademicService(pgrepo.NewAcademicRepository(testPool))
	first, err := svc.CreateAcademicYear(tctx, institution.ID, "2026/2027", false)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.CreateAcademicYear(tctx, institution.ID, "2027/2028", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.SetActiveAcademicYear(tctx, institution.ID, first.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetActiveAcademicYear(tctx, institution.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	years, err := svc.ListAcademicYears(tctx, institution.ID)
	if err != nil || len(years) != 2 {
		t.Fatalf("years = %+v err = %v", years, err)
	}
	active := 0
	for _, year := range years {
		if year.Active {
			active++
			if year.ID != second.ID {
				t.Fatalf("active year = %q, want %q", year.ID, second.ID)
			}
		}
	}
	if active != 1 {
		t.Fatalf("active years = %d, want 1", active)
	}
	if err := svc.SetActiveAcademicYear(tctx, "unknown-institution", second.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown institution: got %v", err)
	}
	if err := svc.SetActiveAcademicYear(ctx, institution.ID, second.ID); !errors.Is(err, domain.ErrTenantMissing) {
		t.Fatalf("no tenant context: got %v", err)
	}
}

func TestAcademicRulesAndTenantIsolation(t *testing.T) {
	resetDB(t)
	ctx := context.Background()
	foundationA, err := testSvc.CreateFoundation(ctx, "Yayasan Akademik A", "akademik-a")
	if err != nil {
		t.Fatal(err)
	}
	foundationB, err := testSvc.CreateFoundation(ctx, "Yayasan Akademik B", "akademik-b")
	if err != nil {
		t.Fatal(err)
	}
	ctxA := domain.WithTenant(ctx, foundationA.ID)
	ctxB := domain.WithTenant(ctx, foundationB.ID)

	institution, err := testSvc.CreateInstitution(ctxA, foundationA.ID, "SD Akademik", "school", "SD")
	if err != nil {
		t.Fatal(err)
	}
	svc := application.NewAcademicService(pgrepo.NewAcademicRepository(testPool))

	year, err := svc.CreateAcademicYear(ctxA, institution.ID, "2026/2027", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateAcademicYear(ctxA, institution.ID, "2027/2028", true); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("second active year: got %v", err)
	}
	years, err := svc.ListAcademicYears(ctxA, institution.ID)
	if err != nil || len(years) != 1 {
		t.Fatalf("years = %+v err = %v", years, err)
	}

	if _, err := svc.CreateClassroom(ctxA, institution.ID, year.ID, "1A", 0, ""); err == nil {
		t.Fatal("zero capacity accepted")
	}
	if _, err := svc.CreateClassroom(ctxA, institution.ID, year.ID, "1A", 24, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateSubject(ctxA, institution.ID, "Matematika", 101, 1.0); err == nil {
		t.Fatal("KKM 101 accepted")
	}
	if _, err := svc.CreateSubject(ctxA, institution.ID, "Matematika", 75, 1.0); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateMajor(ctxA, institution.ID, "IPA", -1); err == nil {
		t.Fatal("negative quota accepted")
	}
	if _, err := svc.CreateMajor(ctxA, institution.ID, "IPA", 12); err != nil {
		t.Fatal(err)
	}
	majorsA, err := svc.ListMajors(ctxA, institution.ID)
	if err != nil || len(majorsA) != 1 {
		t.Fatalf("majors A = %+v err = %v", majorsA, err)
	}
	majorsB, err := svc.ListMajors(ctxB, institution.ID)
	if err != nil || len(majorsB) != 0 {
		t.Fatalf("tenant B sees majors A: %+v err = %v", majorsB, err)
	}
}
