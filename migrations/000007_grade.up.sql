-- TASK-019: grade records for the KPI grade trend. Scores are real entries,
-- never placeholder numbers (PL-038).
CREATE TABLE grade (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  user_id text NOT NULL REFERENCES "user"(id),
  subject_id text NOT NULL REFERENCES subject(id),
  academic_year_id text NOT NULL REFERENCES academic_year(id),
  score numeric(5,2) NOT NULL CHECK (score BETWEEN 0 AND 100),
  recorded_by text NOT NULL REFERENCES "user"(id),
  created_at timestamp DEFAULT now() NOT NULL
);

CREATE INDEX grade_foundation_idx ON grade (foundation_id);
CREATE INDEX grade_user_subject_idx ON grade (user_id, subject_id);
CREATE UNIQUE INDEX grade_unique_idx ON grade (foundation_id, user_id, subject_id, academic_year_id);

ALTER TABLE grade ENABLE ROW LEVEL SECURITY;
ALTER TABLE grade FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON grade
  USING (foundation_id = current_setting('app.foundation_id', true)::text)
  WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text);
