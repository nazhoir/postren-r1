-- TASK-019: attendance records for GET/POST /api/v1/attendance.
CREATE TABLE attendance (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  user_id text NOT NULL REFERENCES "user"(id),
  attendance_date date NOT NULL,
  status text NOT NULL CHECK (status IN ('present', 'sick', 'permit', 'absent', 'late')),
  recorded_by text NOT NULL REFERENCES "user"(id),
  created_at timestamp DEFAULT now() NOT NULL
);

CREATE INDEX attendance_foundation_idx ON attendance (foundation_id);
CREATE INDEX attendance_user_date_idx ON attendance (user_id, attendance_date);
CREATE UNIQUE INDEX attendance_user_date_unique_idx ON attendance (foundation_id, user_id, attendance_date);

ALTER TABLE attendance ENABLE ROW LEVEL SECURITY;
ALTER TABLE attendance FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON attendance
  USING (foundation_id = current_setting('app.foundation_id', true)::text)
  WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text);
