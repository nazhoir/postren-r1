package postgres

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

type AttendanceRepository struct {
	manager *Manager
}

func NewAttendanceRepository(pool *pgxpool.Pool) *AttendanceRepository {
	return &AttendanceRepository{manager: NewManager(pool)}
}

func (r *AttendanceRepository) Append(ctx context.Context, record *domain.Attendance) error {
	return r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO attendance (id, foundation_id, user_id, attendance_date, status, recorded_by, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			record.ID, record.FoundationID, record.UserID, record.AttendanceDate,
			record.Status, record.RecordedBy, record.CreatedAt)
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return err
	})
}

func (r *AttendanceRepository) List(ctx context.Context, userID string, from, to time.Time) ([]domain.Attendance, error) {
	var result []domain.Attendance
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		conditions := []string{"TRUE"}
		args := []any{}
		if userID != "" {
			conditions = append(conditions, "user_id = $"+strconv.Itoa(len(args)+1))
			args = append(args, userID)
		}
		if !from.IsZero() {
			conditions = append(conditions, "attendance_date >= $"+strconv.Itoa(len(args)+1))
			args = append(args, from)
		}
		if !to.IsZero() {
			conditions = append(conditions, "attendance_date <= $"+strconv.Itoa(len(args)+1))
			args = append(args, to)
		}
		query := `SELECT id, foundation_id, user_id, attendance_date, status, recorded_by, created_at
		          FROM attendance WHERE ` + strings.Join(conditions, " AND ") + ` ORDER BY attendance_date DESC`
		rows, err := tx.Query(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var record domain.Attendance
			if err := rows.Scan(&record.ID, &record.FoundationID, &record.UserID, &record.AttendanceDate,
				&record.Status, &record.RecordedBy, &record.CreatedAt); err != nil {
				return err
			}
			result = append(result, record)
		}
		return rows.Err()
	})
	return result, err
}
