-- TASK-020/PL-048: registered webhook subscriptions. HMAC secret is held in
-- env, never in the database.
CREATE TABLE webhook_subscription (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  url text NOT NULL,
  events text NOT NULL,
  actor_id text NOT NULL REFERENCES "user"(id),
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'revoked')),
  created_at timestamp DEFAULT now() NOT NULL
);

CREATE INDEX webhook_subscription_foundation_idx ON webhook_subscription (foundation_id);

ALTER TABLE webhook_subscription ENABLE ROW LEVEL SECURITY;
ALTER TABLE webhook_subscription FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON webhook_subscription
  USING (foundation_id = current_setting('app.foundation_id', true)::text)
  WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text);
