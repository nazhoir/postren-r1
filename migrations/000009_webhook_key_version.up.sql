-- PL-049: per-tenant webhook signing keys are derived from a master secret and
-- a version stored on each subscription.
ALTER TABLE webhook_subscription ADD COLUMN key_version integer NOT NULL DEFAULT 1;
ALTER TABLE webhook_subscription ADD COLUMN rotated_at timestamp;
