-- TASK-049 / TM-01: append-only manual payment ledger (PL-039).
-- Approved as entity ke-15 outside the original 14-entity R1 schema.

CREATE TABLE payment_ledger (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  user_id text NOT NULL REFERENCES "user"(id),
  amount numeric(14,2) NOT NULL CHECK (amount > 0),
  currency text NOT NULL CHECK (char_length(currency) = 3),
  method text NOT NULL CHECK (method IN ('transfer', 'cash')),
  status text NOT NULL DEFAULT 'recorded',
  proof_ref text,
  actor_id text NOT NULL REFERENCES "user"(id),
  reason text,
  created_at timestamp DEFAULT now() NOT NULL
);

CREATE INDEX payment_ledger_foundation_idx ON payment_ledger (foundation_id);
CREATE INDEX payment_ledger_user_idx ON payment_ledger (user_id);

CREATE TRIGGER payment_ledger_append_only BEFORE UPDATE OR DELETE ON payment_ledger
  FOR EACH ROW EXECUTE FUNCTION reject_mutation();

ALTER TABLE payment_ledger ENABLE ROW LEVEL SECURITY;
ALTER TABLE payment_ledger FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON payment_ledger
  USING (foundation_id = current_setting('app.foundation_id', true)::text)
  WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text);
