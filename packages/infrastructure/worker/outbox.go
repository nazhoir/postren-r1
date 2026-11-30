// Package worker runs bounded background jobs such as outbox delivery.
package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

const (
	defaultBatchSize   = 100
	defaultInterval    = time.Minute
	defaultMaxAttempts = 3
)

// backoffSteps maps a failed attempt count to its next retry delay (1m, 5m, 25m).
var backoffSteps = [...]time.Duration{time.Minute, 5 * time.Minute, 25 * time.Minute}

// OutboxEvent is one claimed outbox row. The repository aliases this type so
// consumers and producers agree on the delivery unit without a second struct.
type OutboxEvent struct {
	ID           string
	FoundationID string
	EventType    string
	Payload      []byte
	Attempts     int
}

// OutboxStore is the persistence seam consumed by OutboxWorker.
type OutboxStore interface {
	ClaimDue(ctx context.Context, limit int, now time.Time) ([]OutboxEvent, error)
	MarkDelivered(ctx context.Context, id string, now time.Time) error
	ScheduleRetry(ctx context.Context, id, errText string, next time.Time) error
	DeadLetter(ctx context.Context, id, errText string) error
}

// Deliverer attempts one webhook delivery. The application layer supplies the
// adapter that signs the request and uses the SSRF-safe HTTP client.
type Deliverer interface {
	Deliver(ctx context.Context, foundationID, id, eventType string, payload []byte) error
}

// OutboxWorker drains due outbox rows on a ticker. It spawns no goroutines.
type OutboxWorker struct {
	store       OutboxStore
	deliverer   Deliverer
	interval    time.Duration
	maxAttempts int
	now         func() time.Time
	batchSize   int
}

// NewOutboxWorker builds a worker; zero values fall back to safe defaults.
func NewOutboxWorker(repo OutboxStore, deliverer Deliverer, interval time.Duration, maxAttempts int, now func() time.Time) *OutboxWorker {
	if interval <= 0 {
		interval = defaultInterval
	}
	if maxAttempts <= 0 {
		maxAttempts = defaultMaxAttempts
	}
	if now == nil {
		now = time.Now
	}
	return &OutboxWorker{
		store:       repo,
		deliverer:   deliverer,
		interval:    interval,
		maxAttempts: maxAttempts,
		now:         now,
		batchSize:   defaultBatchSize,
	}
}

// Run polls immediately and on each tick until ctx is cancelled, then returns
// nil. Transient storage errors are logged and retried on the next tick.
func (w *OutboxWorker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		if err := w.poll(ctx); err != nil && !errors.Is(err, context.Canceled) {
			slog.Warn("outbox poll failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (w *OutboxWorker) poll(ctx context.Context) error {
	due, err := w.store.ClaimDue(ctx, w.batchSize, w.now())
	if err != nil {
		return fmt.Errorf("claim outbox batch: %w", err)
	}
	for _, ev := range due {
		if err := ctx.Err(); err != nil {
			return err
		}
		deliverErr := w.deliverer.Deliver(ctx, ev.FoundationID, ev.ID, ev.EventType, ev.Payload)
		if deliverErr == nil {
			if err := w.store.MarkDelivered(ctx, ev.ID, w.now()); err != nil {
				return fmt.Errorf("mark outbox %s delivered: %w", ev.ID, err)
			}
			continue
		}
		errText := deliverErr.Error()
		if ev.Attempts >= w.maxAttempts {
			if err := w.store.DeadLetter(ctx, ev.ID, errText); err != nil {
				return fmt.Errorf("dead-letter outbox %s: %w", ev.ID, err)
			}
			continue
		}
		next := w.now().Add(backoff(ev.Attempts))
		if err := w.store.ScheduleRetry(ctx, ev.ID, errText, next); err != nil {
			return fmt.Errorf("schedule outbox %s retry: %w", ev.ID, err)
		}
	}
	return nil
}

func backoff(attempts int) time.Duration {
	if attempts <= 0 {
		return backoffSteps[0]
	}
	if attempts > len(backoffSteps) {
		attempts = len(backoffSteps)
	}
	return backoffSteps[attempts-1]
}
