package domain

import "time"

// Grace period for the previous signing key after rotation (PL-049).
const WebhookRotationGrace = 5 * time.Minute

// WebhookStatusActive is the only subscription status eligible for delivery.
const WebhookStatusActive = "active"

// WebhookSubscription mirrors the webhook_subscription table.
type WebhookSubscription struct {
	ID           string    `db:"id" json:"id"`
	FoundationID string    `db:"foundation_id" json:"-"`
	URL          string    `db:"url" json:"url"`
	Events       string    `db:"events" json:"events"`
	ActorID      string    `db:"actor_id" json:"actor_id"`
	KeyVersion   int       `db:"key_version" json:"key_version"`
	RotatedAt    time.Time `db:"rotated_at" json:"rotated_at,omitempty"`
	Status       string    `db:"status" json:"status"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

// WebhookSubscriptionCreated is returned only on create/rotate. The raw
// secret is shown once and is never persisted or logged.
type WebhookSubscriptionCreated struct {
	Subscription WebhookSubscription `json:"subscription"`
	Secret       string              `json:"secret"`
}
