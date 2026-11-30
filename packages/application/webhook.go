package application

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"postren/packages/domain"
	"postren/packages/infrastructure/security"
)

var (
	ErrWebhookNotConfigured        = errors.New("webhook destination or master secret not configured")
	ErrWebhookNonceReplayed        = errors.New("webhook nonce already used")
	ErrWebhookEventNotAllowed      = errors.New("webhook event not allowed for subscription")
	ErrWebhookSubscriptionInactive = errors.New("webhook subscription is not active")
)

// Nonces outlive the 5-minute rotation grace plus clock skew tolerance.
const webhookNonceTTL = 10 * time.Minute

const webhookDeliveryTimeout = 10 * time.Second

var allowedEvents = map[string]bool{
	"student.created":     true,
	"ppdb.decided":        true,
	"payment.recorded":    true,
	"attendance.recorded": true,
}

// WebhookStore persists tenant-scoped subscriptions, key versions and used nonces.
type WebhookStore interface {
	Register(ctx context.Context, subscription *domain.WebhookSubscription) error
	FindByID(ctx context.Context, id string) (*domain.WebhookSubscription, error)
	List(ctx context.Context) ([]domain.WebhookSubscription, error)
	Delete(ctx context.Context, id string) error
	Rotate(ctx context.Context, id string, version int, at time.Time) error
	ClaimNonce(ctx context.Context, subscriptionID, nonce string, expiresAt time.Time) (bool, error)
}

type WebhookService struct {
	store       WebhookStore
	audit       *AuditService
	signer      *security.TenantWebhookSigner
	destination string
	now         Clock
	dnsLookup   func(context.Context, string, string) ([]netip.Addr, error)
	httpClient  *http.Client
}

// WebhookOption customizes test seams; production uses the real DNS resolver
// and security.NewSafeHTTPClient.
type WebhookOption func(*WebhookService)

func WithWebhookDNSLookup(lookup func(context.Context, string, string) ([]netip.Addr, error)) WebhookOption {
	return func(s *WebhookService) { s.dnsLookup = lookup }
}

func WithWebhookHTTPClient(client *http.Client) WebhookOption {
	return func(s *WebhookService) { s.httpClient = client }
}

func NewWebhookService(store WebhookStore, audit *AuditService, signer *security.TenantWebhookSigner, destination string, now Clock, opts ...WebhookOption) *WebhookService {
	if now == nil {
		now = time.Now
	}
	s := &WebhookService{store: store, audit: audit, signer: signer, destination: destination, now: now}
	for _, opt := range opts {
		opt(s)
	}
	if s.dnsLookup == nil {
		s.dnsLookup = net.DefaultResolver.LookupNetIP
	}
	if s.httpClient == nil {
		s.httpClient = security.NewSafeHTTPClient(webhookDeliveryTimeout)
	}
	return s
}

// AllowedVersions keeps the previous key valid for the rotation grace period.
func AllowedVersions(subscription *domain.WebhookSubscription, now time.Time) []int {
	if !subscription.RotatedAt.IsZero() && now.Sub(subscription.RotatedAt) <= domain.WebhookRotationGrace && subscription.KeyVersion > 1 {
		return []int{subscription.KeyVersion, subscription.KeyVersion - 1}
	}
	return []int{subscription.KeyVersion}
}

// Verify checks a signed payload against the subscription's allowed versions,
// then claims the nonce so the same signature cannot be replayed.
func (s *WebhookService) Verify(ctx context.Context, id string, body []byte, timestamp int64, nonce, signature string, now time.Time, tolerance time.Duration) error {
	if s.signer == nil {
		return ErrWebhookNotConfigured
	}
	subscription, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.signer.Verify(subscription.FoundationID, AllowedVersions(subscription, now), body, timestamp, nonce, signature, now, tolerance); err != nil {
		return err
	}
	claimed, err := s.store.ClaimNonce(ctx, id, nonce, now.Add(webhookNonceTTL))
	if err != nil {
		return err
	}
	if !claimed {
		return ErrWebhookNonceReplayed
	}
	return nil
}

// List returns all webhook subscriptions in the active foundation without raw secrets.
func (s *WebhookService) List(ctx context.Context) ([]domain.WebhookSubscription, error) {
	if _, err := domain.TenantFromContext(ctx); err != nil {
		return nil, err
	}
	return s.store.List(ctx)
}

// DeliverToFoundation fans an outbox event out to the active subscriptions of
// one foundation. Outbox rows carry a foundation, not a subscription ID, so
// delivery cannot resolve a receiver from the row ID alone.
func (s *WebhookService) DeliverToFoundation(ctx context.Context, foundationID, eventType string, payload []byte) error {
	if _, err := domain.TenantFromContext(ctx); err != nil {
		return err
	}
	if s.signer == nil {
		return ErrWebhookNotConfigured
	}
	subscriptions, err := s.store.List(ctx)
	if err != nil {
		return err
	}
	for i := range subscriptions {
		sub := &subscriptions[i]
		if sub.FoundationID != foundationID || sub.Status != domain.WebhookStatusActive || !webhookAllowsEvent(sub.Events, eventType) {
			continue
		}
		if err := s.Deliver(ctx, sub.ID, eventType, payload); err != nil {
			return err
		}
	}
	return nil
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
	// Resolve at registration too: literal-only checks are vulnerable to DNS rebinding.
	if err := security.ValidateWebhookURLWithLookup(ctx, target, s.dnsLookup); err != nil {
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

// Deliver sends a signed event to the subscription using the SSRF-safe HTTP
// client. It is the single outbound path used by the outbox worker.
func (s *WebhookService) Deliver(ctx context.Context, id, eventType string, payload []byte) error {
	if s.signer == nil {
		return ErrWebhookNotConfigured
	}
	subscription, err := s.store.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if subscription.Status != domain.WebhookStatusActive {
		return fmt.Errorf("%w: subscription %s is %s", ErrWebhookSubscriptionInactive, id, subscription.Status)
	}
	if !webhookAllowsEvent(subscription.Events, eventType) {
		return fmt.Errorf("%w: %s", ErrWebhookEventNotAllowed, eventType)
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Errorf("generate webhook nonce: %w", err)
	}
	nonce := hex.EncodeToString(buf)
	ts := s.now().Unix()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, subscription.URL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build webhook request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Signature", "sha256="+s.signer.Sign(subscription.FoundationID, subscription.KeyVersion, payload, ts, nonce))
	req.Header.Set("X-Webhook-Timestamp", strconv.FormatInt(ts, 10))
	req.Header.Set("X-Webhook-Nonce", nonce)
	req.Header.Set("X-Webhook-Key-Version", strconv.Itoa(subscription.KeyVersion))

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("deliver webhook: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("webhook delivery returned status %d", resp.StatusCode)
	}
	return nil
}

func webhookAllowsEvent(events, eventType string) bool {
	for _, event := range strings.Split(events, ",") {
		if strings.TrimSpace(event) == eventType {
			return true
		}
	}
	return false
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
