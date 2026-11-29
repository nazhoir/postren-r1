package postgres

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postren/packages/domain"
)

type KPIRepository struct {
	manager *Manager
}

func NewKPIRepository(pool *pgxpool.Pool) *KPIRepository {
	return &KPIRepository{manager: NewManager(pool)}
}

func (r *KPIRepository) Compute(ctx context.Context) (*domain.KPI, error) {
	var kpi domain.KPI
	err := r.manager.WithinTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := SetTenant(ctx, tx); err != nil {
			return err
		}
		var attendance sql.NullFloat64
		queries := []struct {
			sql  string
			dest any
		}{
			{`SELECT count(*) FILTER (WHERE status IN ('present', 'late'))::float8
			        / NULLIF(count(*), 0) * 100 FROM attendance`, &attendance},
			{`SELECT count(*) FROM invoice WHERE status IN ('unpaid', 'overdue')`, &kpi.Overdue},
			{`SELECT count(*) FROM ppdb_application WHERE status = 'verified'`, &kpi.Admission},
			{`SELECT COALESCE(avg(score)::float8, 0) FROM grade`, &kpi.GradeTrend},
		}
		for _, query := range queries {
			if err := tx.QueryRow(ctx, query.sql).Scan(query.dest); err != nil {
				return err
			}
		}
		if attendance.Valid {
			kpi.Attendance = attendance.Float64
		}
		return nil
	})
	return &kpi, err
}
