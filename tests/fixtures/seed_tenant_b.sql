-- Tenant B fixture for isolation tests (PL-048/Q13). Used only by tests.
-- Ids are UUIDv7 from the same deterministic sequence as seed.sql.
-- Safe to re-run (idempotent via ON CONFLICT DO NOTHING) and compatible with
-- migration 000010_remediation_hardening.
BEGIN;
SET LOCAL app.foundation_id = '01a22499-f855-7055-95ac-b7c2cdd8e3ee';

INSERT INTO foundation (id, name, subdomain, updated_at) VALUES
  ('01a22499-f855-7055-95ac-b7c2cdd8e3ee', 'Yayasan Uji Isolasi', 'tenant-b', now())
ON CONFLICT DO NOTHING;

INSERT INTO "user" (id, foundation_id, niy, name, email, email_verified, role, username, pii_key_version, updated_at) VALUES
  ('01a22499-f858-7058-981b-26313c47525d', '01a22499-f855-7055-95ac-b7c2cdd8e3ee', '29990001', 'Siswa Tenant B', 'siswa@tenant-b.postren.example', true, 'student', '29990001', 1, now())
ON CONFLICT DO NOTHING;

INSERT INTO institution (id, foundation_id, name, type, education_level, updated_at) VALUES
  ('01a22499-f856-7056-96d1-dce7f2fd0813', '01a22499-f855-7055-95ac-b7c2cdd8e3ee', 'SMP Tenant B', 'school', 'SMP', now())
ON CONFLICT DO NOTHING;

INSERT INTO position (id, foundation_id, name, updated_at) VALUES
  ('01a22499-f857-7057-97f6-010c17222d38', '01a22499-f855-7055-95ac-b7c2cdd8e3ee', 'Teacher', now())
ON CONFLICT DO NOTHING;

INSERT INTO position_permission (id, foundation_id, position_id, action, scope, effect, updated_at) VALUES
  ('01a22499-f86c-706c-acdd-000000000013', '01a22499-f855-7055-95ac-b7c2cdd8e3ee', '01a22499-f857-7057-97f6-010c17222d38', 'attendance:record', 'classroom', 'allow', now())
ON CONFLICT DO NOTHING;

COMMIT;
