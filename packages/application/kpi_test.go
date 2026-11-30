package application_test

import (
	"context"
	"errors"
	"testing"

	"postren/packages/application"
	"postren/packages/domain"
)

type fakeKPIStore struct {
	kpi *domain.KPI
	err error
}

func (s *fakeKPIStore) Compute(_ context.Context) (*domain.KPI, error) {
	return s.kpi, s.err
}

func TestKPIService_Get(t *testing.T) {
	t.Parallel()

	storeErr := errors.New("aggregate failed")

	tests := []struct {
		name     string
		ctx      context.Context
		kpi      *domain.KPI
		storeErr error
		wantErr  error
	}{
		{
			name: "returns computed KPI",
			ctx:  domain.WithTenant(context.Background(), "fnd-1"),
			kpi:  &domain.KPI{Attendance: 95.5, Admission: 42},
		},
		{
			name:    "rejects missing tenant",
			ctx:     context.Background(),
			wantErr: domain.ErrTenantMissing,
		},
		{
			name:     "propagates store error",
			ctx:      domain.WithTenant(context.Background(), "fnd-1"),
			storeErr: storeErr,
			wantErr:  storeErr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			svc := application.NewKPIService(&fakeKPIStore{kpi: tc.kpi, err: tc.storeErr})
			got, err := svc.Get(tc.ctx)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Get() error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil && got != tc.kpi {
				t.Fatalf("Get() = %+v, want %+v", got, tc.kpi)
			}
		})
	}
}
