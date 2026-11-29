package domain

import "time"

// AuditEntry mirrors the audit_log table. It is append-only (Q4).
type AuditEntry struct {
	ID           string    `db:"id"`
	FoundationID string    `db:"foundation_id"`
	ActorID      string    `db:"actor_id"`
	Action       string    `db:"action"`
	Entity       string    `db:"entity"`
	EntityID     string    `db:"entity_id"`
	Reason       string    `db:"reason"`
	Before       []byte    `db:"before"`
	After        []byte    `db:"after"`
	CreatedAt    time.Time `db:"created_at"`
	ExpiresAt    time.Time `db:"expires_at"`
}
