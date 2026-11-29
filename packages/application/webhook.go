package application

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"postren/packages/domain"
	"postren/packages/infrastructure/security"
)

var ErrWebhookNotConfigured = errors.New("webhook destination or master secret not configured")

var allowedEvents = map[string]bool{
	"student.created":     true,
	"ppdb.decided":        true,
	"payment.recorded":    true,
	"attendance.recorded": true,
}

// WebhookStore persists tenant-scoped subscriptions and key versions.
type WebhookStore interface {
	Register(ctx context.Context, subscription *domain.WebhookSubscription) error
	FindByID(ctx context.Context, id string) (*domain.WebhookSubscription, error)
	List(ctx context.Context) ([]domain.WebhookSubscription, error)
	Delete(ctx context.Context, id string) error
	Rotate(ctx context.Context, id string, version int, at time.Time) error
}

type WebhookService struct {
	store       WebhookStore
	audit       *AuditService
	signer      *security.TenantWebhookSigner
	destination string
	now         Clock
}

func NewWebhookService(store WebhookStore, audit *AuditService, signer *security.TenantWebhookSigner, destination string, now Clock) *WebhookService {
	if now == nil {
		now = time.Now
	}
	return &WebhookService{store: store, audit: audit, signer: signer, destination: destination, now: now}
}

// AllowedVersions keeps the previous key valid for the rotation grace period.
func AllowedVersions(subscription *domain.WebhookSubscription, now time.Time) []int {
	if !subscription.RotatedAt.IsZero() && now.Sub(subscription.RotatedAt) <= domain.WebhookRotationGrace && subscription.KeyVersion > 1 {
		return []int{subscription.KeyVersion, subscription.KeyVersion - 1}
	}
	return []int{subscription.KeyVersion}
}

// Verify checks a signed payload against the subscription's allowed versions.
func (s *WebhookService) Verify(ctx context.Context, id string, body []byte, timestamp int64, nonce, signature string, now time.Time, tolerance time.Duration) error {
	if s.signer == nil {
		return ErrWebhookNotConfigured
	}
	subscription, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}
	return s.signer.Verify(subscription.FoundationID, AllowedVersions(subscription, now), body, timestamp, nonce, signature, now, tolerance)
}

// List returns all webhook subscriptions in the active foundation without raw secrets.
func (s *WebhookService) List(ctx context.Context) ([]domain.WebhookSubscription, error) {
	if _, err := domain.TenantFromContext(ctx); err != nil {
		return nil, err
	}
	return s.store.List(ctx)
}

// Register validates HTTPS + anti-SSRF on the destination and stores the
// subscription. The raw secret is returned once and never persisted.
func (s *WebhookService) Register(ctx context.Context, actorID, destination string, events []string) (*domain.WebhookSubscriptionCreated, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if s.signer == nil {
		return nil, ErrWebhookNotConfigured
	}
	target := strings.TrimSpace(destination)
	if target == "" {
		if s.destination == "" {
			return nil, ErrWebhookNotConfigured
		}
		target = s.destination
	} else if s.destination != "" && target != s.destination {
		return nil, errors.New("webhook destination does not match configuration")
	}
	if err := security.ValidateWebhookURL(target); err != nil {
		return nil, err
	}
	cleaned, err := normalizeEvents(events)
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	subscription := &domain.WebhookSubscription{
		ID: id.String(), FoundationID: foundationID, URL: target,
		Events: strings.Join(cleaned, ","), ActorID: actorID,
		KeyVersion: 1, Status: "active", CreatedAt: s.now(),
	}
	if err := s.store.Register(ctx, subscription); err != nil {
		return nil, err
	}
	if err := s.audit.Record(ctx, foundationID, actorID, "webhook.register", "webhook_subscription", subscription.ID,
		strings.Join(cleaned, ","), nil, subscription); err != nil {
		return nil, err
	}
	return &domain.WebhookSubscriptionCreated{
		Subscription: *subscription,
		Secret:       s.signer.Secret(foundationID, subscription.KeyVersion),
	}, nil
}

// Delete revokes a webhook subscription in the active foundation and logs an audit entry.
func (s *WebhookService) Delete(ctx context.Context, actorID, id string) (*domain.WebhookSubscription, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if actorID == "" {
		return nil, errors.New("webhook deletion needs an actor")
	}
	subscription, err := s.store.FindByID(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if subscription.FoundationID != foundationID {
		return nil, domain.ErrNotFound
	}
	if err := s.store.Delete(ctx, id); err != nil {
		return nil, err
	}
	subscription.Status = "revoked"
	if err := s.audit.Record(ctx, foundationID, actorID, "webhook.revoke", "webhook_subscription", id,
		"revoked", nil, subscription.Status); err != nil {
		return nil, err
	}
	return subscription, nil
}

// Rotate advances the tenant's key version. The previous key stays valid for
// the grace period defined in domain.WebhookRotationGrace.
func (s *WebhookService) Rotate(ctx context.Context, actorID, id string) (*domain.WebhookSubscriptionCreated, error) {
	foundationID, err := domain.TenantFromContext(ctx)
	if err != nil {
		return nil, err
	}
	if s.signer == nil {
		return nil, ErrWebhookNotConfigured
	}
	subscription, err := s.store.FindByID(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if subscription.FoundationID != foundationID {
		return nil, domain.ErrNotFound
	}
	if actorID == "" {
		return nil, errors.New("webhook rotation needs an actor")
	}
	now := s.now()
	version := subscription.KeyVersion + 1
	if err := s.store.Rotate(ctx, id, version, now); err != nil {
		return nil, err
	}
	subscription.KeyVersion, subscription.RotatedAt = version, now
	if err := s.audit.Record(ctx, foundationID, actorID, "webhook.rotate", "webhook_subscription", id,
		"key version "+strconv.Itoa(version), nil, version); err != nil {
		return nil, err
	}
	return &domain.WebhookSubscriptionCreated{
		Subscription: *subscription,
		Secret:       s.signer.Secret(foundationID, version),
	}, nil
}

func normalizeEvents(events []string) ([]string, error) {
	if len(events) == 0 {
		return nil, errors.New("at least one event is required")
	}
	cleaned := make([]string, 0, len(events))
	seen := map[string]bool{}
	for _, event := range events {
		event = strings.TrimSpace(event)
		if !allowedEvents[event] || seen[event] {
			return nil, errors.New("unsupported or duplicate event: " + event)
		}
		seen[event] = true
		cleaned = append(cleaned, event)
	}
	return cleaned, nil
}
