package domain_test

import (
	"testing"
	"time"

	"postren/packages/domain"
)

func TestLoginAccount_IsLocked(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	future := now.Add(15 * time.Minute)
	past := now.Add(-1 * time.Minute)
	exact := now

	tests := []struct {
		name        string
		lockedUntil *time.Time
		want        bool
	}{
		{name: "nil locked until", lockedUntil: nil, want: false},
		{name: "locked until in future", lockedUntil: &future, want: true},
		{name: "locked until in past", lockedUntil: &past, want: false},
		{name: "locked until equal to now", lockedUntil: &exact, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			acc := &domain.LoginAccount{
				Account: domain.Account{LockedUntil: tc.lockedUntil},
			}
			if got := acc.IsLocked(now); got != tc.want {
				t.Fatalf("IsLocked() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestLoginAccount_ClearLockout(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	acc := &domain.LoginAccount{
		Account: domain.Account{
			FailedAttempts: 5,
			FirstFailureAt: &now,
			LockedUntil:    &now,
		},
	}

	acc.ClearLockout()

	if acc.FailedAttempts != 0 {
		t.Fatalf("FailedAttempts = %d, want 0", acc.FailedAttempts)
	}
	if acc.FirstFailureAt != nil {
		t.Fatalf("FirstFailureAt = %v, want nil", acc.FirstFailureAt)
	}
	if acc.LockedUntil != nil {
		t.Fatalf("LockedUntil = %v, want nil", acc.LockedUntil)
	}
}
