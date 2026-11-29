package application

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"postren/packages/domain"
)

type appendOnlyStore struct {
	entries []domain.AuditEntry
}

func (s *appendOnlyStore) Append(_ context.Context, entry *domain.AuditEntry) error {
	for _, existing := range s.entries {
		if existing.ID == entry.ID {
			return errors.New("audit: entry already exists")
		}
	}
	s.entries = append(s.entries, *entry)
	return nil
}

func TestAuditRecordAppendsOnce(t *testing.T) {
	store := &appendOnlyStore{}
	now := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	svc := NewAuditService(store, func() time.Time { return now })
	err := svc.Record(context.Background(), "foundation-1", "user-1", "grade.update", "grade", "g-1", "koreksi nilai",
		map[string]int{"score": 70}, map[string]int{"score": 82})
	if err != nil {
		t.Fatal(err)
	}
	if len(store.entries) != 1 {
		t.Fatalf("entries = %d", len(store.entries))
	}
	entry := store.entries[0]
	if !strings.Contains(string(entry.Before), "70") || !strings.Contains(string(entry.After), "82") {
		t.Fatalf("before=%s after=%s", entry.Before, entry.After)
	}
	if len(entry.ID) != 36 || entry.ID[14] != '7' {
		t.Fatalf("id %q is not UUIDv7", entry.ID)
	}
	if !entry.CreatedAt.Equal(now) {
		t.Fatalf("created_at = %v", entry.CreatedAt)
	}
}

func TestAuditCorrectionDoesNotOverwrite(t *testing.T) {
	store := &appendOnlyStore{}
	svc := NewAuditService(store, time.Now)
	for _, score := range []int{70, 82} {
		if err := svc.Record(context.Background(), "foundation-1", "user-1", "grade.update", "grade", "g-1", "koreksi", nil, map[string]int{"score": score}); err != nil {
			t.Fatal(err)
		}
	}
	if len(store.entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(store.entries))
	}
	if store.entries[0].ID == store.entries[1].ID {
		t.Fatal("correction reused the first id")
	}
}

func TestAuditRecordValidatesInput(t *testing.T) {
	svc := NewAuditService(&appendOnlyStore{}, time.Now)
	if err := svc.Record(context.Background(), "", "user-1", "action", "entity", "", "", nil, nil); err == nil {
		t.Fatal("empty foundation accepted")
	}
	if err := svc.Record(context.Background(), "f", "u", "a", "e", "", "", make(chan int), nil); err == nil {
		t.Fatal("unmarshalable value accepted")
	}
}
