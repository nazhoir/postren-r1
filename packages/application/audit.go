package application

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"postren/packages/domain"
)

// AuditStore appends entries. Implementations must scope writes to the tenant
// in ctx and reject any update of an existing entry (Q4 append-only).
type AuditStore interface {
	Append(ctx context.Context, entry *domain.AuditEntry) error
}

// AuditService records sensitive mutations with a compact before/after view.
type AuditService struct {
	store AuditStore
	now   Clock
}

func NewAuditService(store AuditStore, now Clock) *AuditService {
	if now == nil {
		now = time.Now
	}
	return &AuditService{store: store, now: now}
}

// Record appends one entry with a known actor. before and after are marshaled
// to JSON; passing nil stores NULL, which the reader can distinguish from an
// empty object.
func (s *AuditService) Record(ctx context.Context, foundationID, actorID, action, entity, entityID, reason string, before, after any) error {
	if foundationID == "" || actorID == "" || action == "" || entity == "" {
		return fmt.Errorf("audit: foundation, actor, action and entity are required")
	}
	return s.record(ctx, foundationID, actorID, action, entity, entityID, reason, before, after)
}

// RecordAnonymous appends an entry for an unauthenticated attempt, such as a
// failed claim. The actor is stored as NULL, never as a fabricated user ID.
func (s *AuditService) RecordAnonymous(ctx context.Context, foundationID, action, entity, entityID, reason string, before, after any) error {
	if foundationID == "" || action == "" || entity == "" {
		return fmt.Errorf("audit: foundation, action and entity are required")
	}
	return s.record(ctx, foundationID, "", action, entity, entityID, reason, before, after)
}

func (s *AuditService) record(ctx context.Context, foundationID, actorID, action, entity, entityID, reason string, before, after any) error {
	id, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("audit id: %w", err)
	}
	beforeJSON, err := marshalAuditValue(before)
	if err != nil {
		return err
	}
	afterJSON, err := marshalAuditValue(after)
	if err != nil {
		return err
	}
	return s.store.Append(ctx, &domain.AuditEntry{
		ID:           id.String(),
		FoundationID: foundationID,
		ActorID:      actorID,
		Action:       action,
		Entity:       entity,
		EntityID:     entityID,
		Reason:       reason,
		Before:       beforeJSON,
		After:        afterJSON,
		CreatedAt:    s.now(),
	})
}

func marshalAuditValue(value any) ([]byte, error) {
	if value == nil {
		return nil, nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("audit marshal: %w", err)
	}
	return data, nil
}
