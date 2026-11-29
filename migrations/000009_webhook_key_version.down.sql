ALTER TABLE webhook_subscription DROP COLUMN IF EXISTS rotated_at;
ALTER TABLE webhook_subscription DROP COLUMN IF EXISTS key_version;
