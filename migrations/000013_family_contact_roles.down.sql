ALTER TABLE guardian_student
  DROP COLUMN IF EXISTS is_cost_bearer,
  DROP COLUMN IF EXISTS is_emergency_contact;
