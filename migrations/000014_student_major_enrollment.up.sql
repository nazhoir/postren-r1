-- R1: one active major per student per institution (TASK-017, Q9).
CREATE TABLE student_major_enrollment (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  institution_id text NOT NULL,
  student_user_id text NOT NULL,
  major_id text NOT NULL,
  enrolled_at timestamptz NOT NULL DEFAULT now(),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  CONSTRAINT student_major_enrollment_foundation_institution_fkey
    FOREIGN KEY (foundation_id, institution_id) REFERENCES institution(foundation_id, id),
  CONSTRAINT student_major_enrollment_foundation_student_fkey
    FOREIGN KEY (foundation_id, student_user_id) REFERENCES "user"(foundation_id, id),
  CONSTRAINT student_major_enrollment_foundation_major_fkey
    FOREIGN KEY (foundation_id, major_id) REFERENCES major(foundation_id, id)
);
CREATE UNIQUE INDEX student_major_enrollment_active_unique_idx
  ON student_major_enrollment (foundation_id, institution_id, student_user_id)
  WHERE deleted_at IS NULL;
CREATE INDEX student_major_enrollment_major_idx
  ON student_major_enrollment (foundation_id, major_id) WHERE deleted_at IS NULL;
ALTER TABLE student_major_enrollment ENABLE ROW LEVEL SECURITY;
ALTER TABLE student_major_enrollment FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON student_major_enrollment
  USING (foundation_id = current_setting('app.foundation_id', true)::text)
  WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text);
