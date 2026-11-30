package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"postren/packages/application"
	"postren/packages/domain"
)

type fakeAttendanceStore struct {
	records   []*domain.Attendance
	appendErr error
	listErr   error
}

func (s *fakeAttendanceStore) Append(_ context.Context, record *domain.Attendance) error {
	if s.appendErr != nil {
		return s.appendErr
	}
	s.records = append(s.records, record)
	return nil
}

func (s *fakeAttendanceStore) List(_ context.Context, _ string, _, _ time.Time) ([]domain.Attendance, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	out := make([]domain.Attendance, 0, len(s.records))
	for _, r := range s.records {
		out = append(out, *r)
	}
	return out, nil
}

type fakeAuditStore struct {
	entries []*domain.AuditEntry
	err     error
}

func (s *fakeAuditStore) Append(_ context.Context, entry *domain.AuditEntry) error {
	if s.err != nil {
		return s.err
	}
	s.entries = append(s.entries, entry)
	return nil
}

func TestAttendanceService_Record(t *testing.T) {
	t.Parallel()

	fixedNow := time.Date(2026, 11, 30, 8, 0, 0, 0, time.UTC)
	date := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	storeErr := errors.New("db write failed")
	auditErr := errors.New("audit write failed")

	tests := []struct {
		name      string
		ctx       context.Context
		actorID   string
		userID    string
		status    string
		appendErr error
		auditErr  error
		wantErr   bool
	}{
		{
			name:    "records valid present attendance and writes audit",
			ctx:     domain.WithTenant(context.Background(), "fnd-1"),
			actorID: "teacher-1",
			userID:  "student-1",
			status:  "present",
		},
		{
			name:    "accepts late status",
			ctx:     domain.WithTenant(context.Background(), "fnd-1"),
			actorID: "teacher-1",
			userID:  "student-1",
			status:  "late",
		},
		{
			name:    "rejects missing tenant",
			ctx:     context.Background(),
			actorID: "teacher-1",
			userID:  "student-1",
			status:  "present",
			wantErr: true,
		},
		{
			name:    "rejects invalid status",
			ctx:     domain.WithTenant(context.Background(), "fnd-1"),
			actorID: "teacher-1",
			userID:  "student-1",
			status:  "truant",
			wantErr: true,
		},
		{
			name:    "rejects empty actor or user",
			ctx:     domain.WithTenant(context.Background(), "fnd-1"),
			actorID: "",
			userID:  "student-1",
			status:  "sick",
			wantErr: true,
		},
		{
			name:      "propagates store error",
			ctx:       domain.WithTenant(context.Background(), "fnd-1"),
			actorID:   "teacher-1",
			userID:    "student-1",
			status:    "excused",
			appendErr: storeErr,
			wantErr:   true,
		},
		{
			name:     "propagates audit error",
			ctx:      domain.WithTenant(context.Background(), "fnd-1"),
			actorID:  "teacher-1",
			userID:   "student-1",
			status:   "absent",
			auditErr: auditErr,
			wantErr:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			store := &fakeAttendanceStore{appendErr: tc.appendErr}
			auditStore := &fakeAuditStore{err: tc.auditErr}
			audit := application.NewAuditService(auditStore, func() time.Time { return fixedNow })
			svc := application.NewAttendanceService(store, audit, nil)

			got, err := svc.Record(tc.ctx, tc.actorID, tc.userID, date, tc.status)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Record() error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if got.ID == "" || got.FoundationID != "fnd-1" || got.Status != tc.status {
				t.Fatalf("unexpected attendance record: %+v", got)
			}
			if len(auditStore.entries) != 1 || auditStore.entries[0].Action != "attendance.record" {
				t.Fatalf("expected 1 attendance.record audit entry, got %+v", auditStore.entries)
			}
		})
	}
}

func TestAttendanceService_List(t *testing.T) {
	t.Parallel()

	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)

	t.Run("requires tenant in context", func(t *testing.T) {
		t.Parallel()

		svc := application.NewAttendanceService(&fakeAttendanceStore{}, nil, nil)
		_, err := svc.List(context.Background(), "student-1", from, to)
		if !errors.Is(err, domain.ErrTenantMissing) {
			t.Fatalf("List() error = %v, want ErrTenantMissing", err)
		}
	})

	t.Run("returns records from store", func(t *testing.T) {
		t.Parallel()

		store := &fakeAttendanceStore{
			records: []*domain.Attendance{{ID: "att-1", UserID: "student-1", Status: "present"}},
		}
		svc := application.NewAttendanceService(store, nil, nil)
		got, err := svc.List(domain.WithTenant(context.Background(), "fnd-1"), "student-1", from, to)
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if len(got) != 1 || got[0].ID != "att-1" {
			t.Fatalf("List() = %+v, want 1 record att-1", got)
		}
	})
}
