-- R1: a guardian link can also mark the emergency contact and/or the party
-- responsible for costs. Both default to false for existing links.
ALTER TABLE guardian_student
  ADD COLUMN IF NOT EXISTS is_emergency_contact boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS is_cost_bearer boolean NOT NULL DEFAULT false;
