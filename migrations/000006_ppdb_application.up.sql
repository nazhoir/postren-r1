-- TASK-019: public admission applications. Child data is only created after
-- guardian consent is recorded (TASK-016/Q3).
CREATE TABLE ppdb_application (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  user_id text NOT NULL REFERENCES "user"(id),
  institution_id text NOT NULL REFERENCES institution(id),
  major_id text REFERENCES major(id),
  guardian_name text NOT NULL,
  guardian_email text NOT NULL,
  status text NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted', 'verified', 'rejected')),
  decision_by text REFERENCES "user"(id),
  decision_reason text,
  decided_at timestamp,
  created_at timestamp DEFAULT now() NOT NULL
);

CREATE INDEX ppdb_application_foundation_idx ON ppdb_application (foundation_id);
CREATE INDEX ppdb_application_user_idx ON ppdb_application (user_id);

ALTER TABLE ppdb_application ENABLE ROW LEVEL SECURITY;
ALTER TABLE ppdb_application FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON ppdb_application
  USING (foundation_id = current_setting('app.foundation_id', true)::text)
  WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text);
