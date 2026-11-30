package worker

import (
	"context"
	"errors"
	"testing"
	"time"
)

type deliverCall struct {
	foundationID string
	id           string
	eventType    string
	payload      []byte
}

type fakeDeliverer struct {
	calls  []deliverCall
	err    error
	onCall func()
}

func (d *fakeDeliverer) Deliver(_ context.Context, foundationID, id, eventType string, payload []byte) error {
	d.calls = append(d.calls, deliverCall{foundationID, id, eventType, append([]byte(nil), payload...)})
	if d.onCall != nil {
		d.onCall()
	}
	return d.err
}

type retryCall struct {
	id      string
	errText string
	next    time.Time
}

type deadCall struct {
	id      string
	errText string
}

type fakeStore struct {
	batches   [][]OutboxEvent
	claims    int
	limit     int
	claimNow  time.Time
	delivered []string
	retries   []retryCall
	dead      []deadCall
}

func (s *fakeStore) ClaimDue(_ context.Context, limit int, now time.Time) ([]OutboxEvent, error) {
	s.limit, s.claimNow = limit, now
	batch := s.claims
	s.claims++
	if batch >= len(s.batches) {
		return nil, nil
	}
	return s.batches[batch], nil
}

func (s *fakeStore) MarkDelivered(_ context.Context, id string, _ time.Time) error {
	s.delivered = append(s.delivered, id)
	return nil
}

func (s *fakeStore) ScheduleRetry(_ context.Context, id, errText string, next time.Time) error {
	s.retries = append(s.retries, retryCall{id, errText, next})
	return nil
}

func (s *fakeStore) DeadLetter(_ context.Context, id, errText string) error {
	s.dead = append(s.dead, deadCall{id, errText})
	return nil
}

func fixedNow() time.Time {
	return time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
}

func testEvent(id string, attempts int) OutboxEvent {
	return OutboxEvent{
		ID:           id,
		FoundationID: "foundation-1",
		EventType:    "user.created",
		Payload:      []byte(`{"user":"` + id + `"}`),
		Attempts:     attempts,
	}
}

func TestOutboxWorkerPollClaimOrderAndDelivery(t *testing.T) {
	store := &fakeStore{batches: [][]OutboxEvent{{testEvent("a", 1), testEvent("b", 1)}}}
	deliverer := &fakeDeliverer{}
	w := NewOutboxWorker(store, deliverer, time.Hour, 3, fixedNow)

	if err := w.poll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(deliverer.calls) != 2 || deliverer.calls[0].id != "a" || deliverer.calls[1].id != "b" {
		t.Fatalf("delivery order = %+v", deliverer.calls)
	}
	if c := deliverer.calls[0]; c.foundationID != "foundation-1" || c.eventType != "user.created" || string(c.payload) != `{"user":"a"}` {
		t.Fatalf("delivery args = %+v", c)
	}
	if len(store.delivered) != 2 || store.delivered[0] != "a" || store.delivered[1] != "b" {
		t.Fatalf("delivered = %v", store.delivered)
	}
	if len(store.retries) != 0 || len(store.dead) != 0 {
		t.Fatalf("unexpected retries=%v dead=%v", store.retries, store.dead)
	}
	if store.limit != defaultBatchSize || !store.claimNow.Equal(fixedNow()) {
		t.Fatalf("claim args limit=%d now=%v", store.limit, store.claimNow)
	}
}

func TestOutboxWorkerRetryAndDeadLetter(t *testing.T) {
	tests := []struct {
		name        string
		attempts    int
		wantRetryAt time.Time
		wantDead    bool
	}{
		{"first failure retries in a minute", 1, fixedNow().Add(time.Minute), false},
		{"second failure retries in five minutes", 2, fixedNow().Add(5 * time.Minute), false},
		{"exhausted attempts dead-letter", 3, time.Time{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{batches: [][]OutboxEvent{{testEvent("ev", tt.attempts)}}}
			deliverer := &fakeDeliverer{err: errors.New("boom")}
			w := NewOutboxWorker(store, deliverer, time.Hour, 3, fixedNow)

			if err := w.poll(context.Background()); err != nil {
				t.Fatal(err)
			}
			if len(store.delivered) != 0 {
				t.Fatalf("marked delivered on error: %v", store.delivered)
			}
			if len(deliverer.calls) != 1 {
				t.Fatalf("delivered %d times", len(deliverer.calls))
			}
			if tt.wantDead {
				if len(store.dead) != 1 || store.dead[0].id != "ev" || store.dead[0].errText != "boom" || len(store.retries) != 0 {
					t.Fatalf("dead=%v retries=%v", store.dead, store.retries)
				}
				return
			}
			if len(store.retries) != 1 || store.retries[0].id != "ev" || store.retries[0].errText != "boom" ||
				!store.retries[0].next.Equal(tt.wantRetryAt) || len(store.dead) != 0 {
				t.Fatalf("retries=%v dead=%v", store.retries, store.dead)
			}
		})
	}
}

func TestOutboxWorkerNoDuplicateDelivery(t *testing.T) {
	store := &fakeStore{batches: [][]OutboxEvent{{testEvent("one", 1)}}}
	deliverer := &fakeDeliverer{}
	w := NewOutboxWorker(store, deliverer, time.Hour, 3, fixedNow)

	for range 2 {
		if err := w.poll(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if len(deliverer.calls) != 1 || len(store.delivered) != 1 {
		t.Fatalf("calls=%d delivered=%v", len(deliverer.calls), store.delivered)
	}
}

func TestOutboxWorkerRunStopsOnCancel(t *testing.T) {
	t.Run("pre-cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		store := &fakeStore{}
		w := NewOutboxWorker(store, &fakeDeliverer{}, time.Millisecond, 3, fixedNow)
		done := make(chan error, 1)
		go func() { done <- w.Run(ctx) }()
		select {
		case err := <-done:
			if err != nil || store.claims != 0 {
				t.Fatalf("Run err=%v claims=%d", err, store.claims)
			}
		case <-time.After(time.Second):
			t.Fatal("Run did not stop on pre-cancelled context")
		}
	})

	t.Run("cancel while running", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		called := make(chan struct{}, 1)
		deliverer := &fakeDeliverer{onCall: func() {
			select {
			case called <- struct{}{}:
			default:
			}
		}}
		store := &fakeStore{batches: [][]OutboxEvent{{testEvent("one", 1)}}}
		w := NewOutboxWorker(store, deliverer, 5*time.Millisecond, 3, fixedNow)
		done := make(chan error, 1)
		go func() { done <- w.Run(ctx) }()
		select {
		case <-called:
		case <-time.After(time.Second):
			t.Fatal("worker never delivered")
		}
		cancel()
		select {
		case err := <-done:
			if err != nil || store.claims == 0 {
				t.Fatalf("Run err=%v claims=%d", err, store.claims)
			}
		case <-time.After(time.Second):
			t.Fatal("Run did not stop on cancellation")
		}
	})
}
