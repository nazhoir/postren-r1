package postgres_test

import (
	"context"
	"errors"
	"testing"

	pgrepo "postren/packages/infrastructure/persistence/postgres"

	"postren/packages/application"
	"postren/packages/domain"
)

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
