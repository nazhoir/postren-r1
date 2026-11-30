package domain_test

import (
	"testing"
	"time"

	"postren/packages/domain"
)

func TestAPIToken_IsExpired(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		expiresAt time.Time
		want      bool
	}{
		{name: "zero expiry never expires", expiresAt: time.Time{}, want: false},
		{name: "future expiry is not expired", expiresAt: now.Add(time.Hour), want: false},
		{name: "exact expiry is expired", expiresAt: now, want: true},
		{name: "past expiry is expired", expiresAt: now.Add(-time.Second), want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tok := &domain.APIToken{ExpiresAt: tc.expiresAt}
			if got := tok.IsExpired(now); got != tc.want {
				t.Fatalf("IsExpired() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAPIToken_IsRevoked(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		revokedAt time.Time
		want      bool
	}{
		{name: "zero revoked timestamp", revokedAt: time.Time{}, want: false},
		{name: "non-zero revoked timestamp", revokedAt: now, want: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tok := &domain.APIToken{RevokedAt: tc.revokedAt}
			if got := tok.IsRevoked(); got != tc.want {
				t.Fatalf("IsRevoked() = %v, want %v", got, tc.want)
			}
		})
	}
}
