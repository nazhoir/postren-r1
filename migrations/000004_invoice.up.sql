-- TASK-019: invoice table for GET /api/v1/invoices. Amounts are real records,
-- not placeholder numbers (PL-038).

CREATE TABLE invoice (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  user_id text NOT NULL REFERENCES "user"(id),
  number text NOT NULL,
  amount numeric(14,2) NOT NULL CHECK (amount >= 0),
  currency text NOT NULL CHECK (char_length(currency) = 3),
  status text NOT NULL DEFAULT 'unpaid' CHECK (status IN ('unpaid', 'paid', 'overdue')),
  due_date date NOT NULL,
  created_at timestamp DEFAULT now() NOT NULL
);

CREATE INDEX invoice_foundation_idx ON invoice (foundation_id);
CREATE INDEX invoice_user_idx ON invoice (user_id);
CREATE UNIQUE INDEX invoice_foundation_number_idx ON invoice (foundation_id, number);

ALTER TABLE invoice ENABLE ROW LEVEL SECURITY;
ALTER TABLE invoice FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON invoice
  USING (foundation_id = current_setting('app.foundation_id', true)::text)
  WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text);
