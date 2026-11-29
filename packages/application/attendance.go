package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"postren/packages/domain"
)

// AttendanceStore stores daily attendance scoped by ctx tenant.
type AttendanceStore interface {
	Append(ctx context.Context, record *domain.Attendance) error
	List(ctx context.Context, userID string, from, to time.Time) ([]domain.Attendance, error)
}

type AttendanceService struct {
	store AttendanceStore
	audit *AuditService
	now   Clock
}

func NewAttendanceService(store AttendanceStore, audit *AuditService, now Clock) *AttendanceService {
	if now == nil {
		now = time.Now
	}
	return &AttendanceService{store: store, audit: audit, now: now}
}

func (s *AttendanceService) Record(ctx context.Context, actorID, userID string, date time.Time, status string) (*domain.Attendance, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	switch status {
	case "present", "sick", "excused", "absent", "late":
	default:
		return nil, errors.New("attendance status must be present, sick, excused, absent or late")
	}
	if actorID == "" || userID == "" {
		return nil, errors.New("attendance needs actor and user")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("attendance id: %w", err)
	}
	record := &domain.Attendance{
		ID: id.String(), FoundationID: foundationID, UserID: userID,
		AttendanceDate: date, Status: status, RecordedBy: actorID, CreatedAt: s.now(),
	}
	if err := s.store.Append(ctx, record); err != nil {
		return nil, err
	}
	if err := s.audit.Record(ctx, foundationID, actorID, "attendance.record", "attendance", record.ID,
		status, nil, record); err != nil {
		return nil, err
	}
	return record, nil
}

func (s *AttendanceService) List(ctx context.Context, userID string, from, to time.Time) ([]domain.Attendance, error) {
	if _, err := domain.TenantFromContext(ctx); err != nil {
		return nil, err
	}
	return s.store.List(ctx, userID, from, to)
}
