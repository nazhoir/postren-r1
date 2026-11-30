package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"postren/packages/domain"
)

type familyStoreFake struct {
	links       []domain.GuardianLink
	enrollments []domain.EnrollmentRecord
}

func (f *familyStoreFake) Link(_ context.Context, link *domain.GuardianLink) error {
	for _, existing := range f.links {
		if existing.GuardianUserID == link.GuardianUserID && existing.StudentUserID == link.StudentUserID {
			return domain.ErrConflict
		}
	}
	f.links = append(f.links, *link)
	return nil
}

func (f *familyStoreFake) ListByGuardian(_ context.Context, guardianUserID string) ([]domain.GuardianLink, error) {
	var result []domain.GuardianLink
	for _, link := range f.links {
		if link.GuardianUserID == guardianUserID {
			result = append(result, link)
		}
	}
	return result, nil
}

func (f *familyStoreFake) ListEnrollmentHistory(_ context.Context, studentUserID string) ([]domain.EnrollmentRecord, error) {
	var result []domain.EnrollmentRecord
	for _, record := range f.enrollments {
		if record.StudentUserID == studentUserID {
			result = append(result, record)
		}
	}
	return result, nil
}

func TestFamilyServiceTableDriven(t *testing.T) {
	now := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	const foundation = "foundation-1"
	const guardian = "guardian-1"
	const student = "student-1"

	cases := []struct {
		name         string
		guardian     string
		student      string
		relationship string
		existing     []domain.GuardianLink
		listOnly     bool
		wantErr      error
		wantLinks    int
		wantAudit    int
	}{
		{name: "link", guardian: guardian, student: student, relationship: "father", wantLinks: 1, wantAudit: 1},
		{name: "duplicate", guardian: guardian, student: student, relationship: "mother", existing: []domain.GuardianLink{{GuardianUserID: guardian, StudentUserID: student}}, wantErr: domain.ErrConflict, wantLinks: 1},
		{name: "self link", guardian: guardian, student: guardian, relationship: "guardian", wantErr: ErrSelfLink},
		{name: "invalid relationship", guardian: guardian, student: student, relationship: "sibling", wantErr: ErrInvalidRelationship},
		{name: "list children", guardian: guardian, listOnly: true, existing: []domain.GuardianLink{
			{GuardianUserID: guardian, StudentUserID: student},
			{GuardianUserID: guardian, StudentUserID: "student-2"},
			{GuardianUserID: "guardian-2", StudentUserID: "student-3"},
		}, wantLinks: 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &familyStoreFake{links: append([]domain.GuardianLink(nil), tc.existing...)}
			auditStore := &appendOnlyStore{}
			svc := NewFamilyService(repo, NewAuditService(auditStore, func() time.Time { return now }), func() time.Time { return now })
			ctx := domain.WithTenant(context.Background(), foundation)

			var err error
			if !tc.listOnly {
				err = svc.LinkGuardian(ctx, tc.guardian, tc.student, tc.relationship, true, false, false)
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			links, err := svc.ListChildren(ctx, tc.guardian)
			if err != nil || len(links) != tc.wantLinks {
				t.Fatalf("children = %d, err = %v, want %d", len(links), err, tc.wantLinks)
			}
			if len(auditStore.entries) != tc.wantAudit {
				t.Fatalf("audit entries = %d, want %d", len(auditStore.entries), tc.wantAudit)
			}
		})
	}
}

func TestFamilyEnrollmentHistoryAppendOnly(t *testing.T) {
	now := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	leftAt := now.Add(-time.Hour)
	repo := &familyStoreFake{enrollments: []domain.EnrollmentRecord{
		{ID: "e-1", StudentUserID: "student-1", Status: "transferred", EnrolledAt: now.Add(-2 * time.Hour), LeftAt: &leftAt},
		{ID: "e-2", StudentUserID: "student-1", Status: "active", EnrolledAt: now},
		{ID: "e-3", StudentUserID: "student-2", Status: "active", EnrolledAt: now},
	}}
	svc := NewFamilyService(repo, nil, func() time.Time { return now })
	ctx := domain.WithTenant(context.Background(), "foundation-1")

	history, err := svc.ListEnrollmentHistory(ctx, "student-1")
	if err != nil || len(history) != 2 {
		t.Fatalf("history = %+v, err = %v", history, err)
	}
	var old domain.EnrollmentRecord
	for _, record := range history {
		if record.ID == "e-1" {
			old = record
		}
	}
	if old.Status != "transferred" || old.LeftAt == nil {
		t.Fatal("old enrollment was overwritten")
	}
}
