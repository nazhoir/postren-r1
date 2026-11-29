-- Remediation hardening migration (Tahap 2B / schema-review-R1.1).
-- Converts all timestamp columns across the 22 existing tables to timestamptz,
-- fixes outbox_event mutability for OutboxWorker while preserving payload
-- immutability, enforces composite tenant foreign keys, adds blind-index and
-- hot-path indexes, hardens beta tables, adds 4 missing R1 tables with FORCE
-- RLS, and applies least-privilege revokes for postren_app.
-- Compatible with organization_integration_test.go splitStatements(): no
-- tagged dollar-quoting at top level and no semicolons inside plain string
-- literals outside $$ blocks.

-- ============================================================================
-- 1. Convert all timestamp (without time zone) columns to timestamptz (UTC)
-- ============================================================================

ALTER TABLE foundation
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamptz USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE "user"
  ALTER COLUMN ban_expires TYPE timestamptz USING ban_expires AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamptz USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE account
  ALTER COLUMN access_token_expires_at TYPE timestamptz USING access_token_expires_at AT TIME ZONE 'UTC',
  ALTER COLUMN refresh_token_expires_at TYPE timestamptz USING refresh_token_expires_at AT TIME ZONE 'UTC',
  ALTER COLUMN first_failure_at TYPE timestamptz USING first_failure_at AT TIME ZONE 'UTC',
  ALTER COLUMN locked_until TYPE timestamptz USING locked_until AT TIME ZONE 'UTC',
  ALTER COLUMN claimed_at TYPE timestamptz USING claimed_at AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamptz USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE session
  ALTER COLUMN expires_at TYPE timestamptz USING expires_at AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC';

ALTER TABLE verification
  ALTER COLUMN expires_at TYPE timestamptz USING expires_at AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC';

ALTER TABLE institution
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamptz USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE position
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamptz USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE assignment
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamptz USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE consent
  ALTER COLUMN recorded_at TYPE timestamptz USING recorded_at AT TIME ZONE 'UTC',
  ALTER COLUMN revoked_at TYPE timestamptz USING revoked_at AT TIME ZONE 'UTC',
  ALTER COLUMN expires_at TYPE timestamptz USING expires_at AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC';

ALTER TABLE academic_year
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamptz USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE classroom
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamptz USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE subject
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamptz USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE major
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamptz USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamptz USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE audit_log
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN expires_at TYPE timestamptz USING expires_at AT TIME ZONE 'UTC';

ALTER TABLE api_token
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN expires_at TYPE timestamptz USING expires_at AT TIME ZONE 'UTC',
  ALTER COLUMN revoked_at TYPE timestamptz USING revoked_at AT TIME ZONE 'UTC';

ALTER TABLE outbox_event
  ALTER COLUMN next_attempt_at TYPE timestamptz USING next_attempt_at AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN processed_at TYPE timestamptz USING processed_at AT TIME ZONE 'UTC',
  ALTER COLUMN expires_at TYPE timestamptz USING expires_at AT TIME ZONE 'UTC';

ALTER TABLE payment_ledger
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC';

ALTER TABLE invoice
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC';

ALTER TABLE attendance
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC';

ALTER TABLE ppdb_application
  ALTER COLUMN decided_at TYPE timestamptz USING decided_at AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC';

ALTER TABLE grade
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC';

ALTER TABLE webhook_subscription
  ALTER COLUMN created_at TYPE timestamptz USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN rotated_at TYPE timestamptz USING rotated_at AT TIME ZONE 'UTC';

-- ============================================================================
-- 2. Outbox worker trigger fix and retention/partition documentation
-- ============================================================================
-- audit_log_append_only and payment_ledger_append_only remain intact. Before
-- production scale (year 2-3), migrate audit_log and payment_ledger to annual
-- range partitioning on created_at for encrypted S3/R2 archival and drop-based
-- retention (5 years).
-- outbox_event retention is 30d (delivered) / 90d (dead_letter), purged after
-- expires_at by maintenance role or future monthly range partitioning.

DROP TRIGGER IF EXISTS outbox_event_append_only ON outbox_event;

ALTER TABLE outbox_event
  ADD CONSTRAINT outbox_event_status_check
  CHECK (status IN ('pending', 'processing', 'delivered', 'dead_letter'));

CREATE OR REPLACE FUNCTION protect_outbox_event() RETURNS trigger AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN
    IF OLD.expires_at IS NULL OR OLD.expires_at >= now() THEN
      RAISE EXCEPTION 'outbox_event rows cannot be deleted before expires_at';
    END IF;
    RETURN OLD;
  END IF;
  IF NEW.id IS DISTINCT FROM OLD.id
    OR NEW.foundation_id IS DISTINCT FROM OLD.foundation_id
    OR NEW.event_type IS DISTINCT FROM OLD.event_type
    OR NEW.payload IS DISTINCT FROM OLD.payload
    OR NEW.created_at IS DISTINCT FROM OLD.created_at THEN
    RAISE EXCEPTION 'outbox_event immutable columns cannot be modified';
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER outbox_event_protect_immutable
  BEFORE UPDATE OR DELETE ON outbox_event
  FOR EACH ROW EXECUTE FUNCTION protect_outbox_event();

-- ============================================================================
-- 3. Foundation, user, session, position, assignment hardening and hot indexes
-- ============================================================================

ALTER TABLE foundation DROP CONSTRAINT IF EXISTS foundation_subdomain_key;
CREATE UNIQUE INDEX foundation_subdomain_active_idx
  ON foundation (subdomain) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX foundation_name_active_idx
  ON foundation (lower(name)) WHERE deleted_at IS NULL;

ALTER TABLE "user"
  ADD COLUMN pii_key_version smallint NOT NULL DEFAULT 1
  CONSTRAINT user_pii_key_version_check CHECK (pii_key_version >= 1);

DROP INDEX IF EXISTS user_foundation_niy_idx;
ALTER TABLE "user" DROP CONSTRAINT IF EXISTS user_foundation_niy_key;
ALTER TABLE "user" DROP CONSTRAINT IF EXISTS user_foundation_email_key;
ALTER TABLE "user" DROP CONSTRAINT IF EXISTS user_foundation_username_key;

CREATE UNIQUE INDEX user_foundation_niy_active_idx
  ON "user" (foundation_id, niy) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX user_foundation_email_active_idx
  ON "user" (foundation_id, email) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX user_foundation_username_active_idx
  ON "user" (foundation_id, username) WHERE deleted_at IS NULL AND username IS NOT NULL;

ALTER TABLE account DROP CONSTRAINT IF EXISTS account_provider_account_key;
CREATE UNIQUE INDEX account_provider_account_active_idx
  ON account (foundation_id, provider_id, account_id) WHERE deleted_at IS NULL;

CREATE INDEX user_nik_blind_index_idx
  ON "user" (foundation_id, nik_blind_index)
  WHERE deleted_at IS NULL AND nik_blind_index IS NOT NULL;
CREATE INDEX user_kk_blind_index_idx
  ON "user" (foundation_id, kk_blind_index)
  WHERE deleted_at IS NULL AND kk_blind_index IS NOT NULL;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1 FROM "user"
    WHERE role IS NOT NULL AND role NOT IN ('platform_admin', 'staff', 'teacher', 'guardian', 'student')
  ) THEN
    RAISE EXCEPTION 'migration 000010 blocked: legacy role values need mapping before user_role_check';
  END IF;
END;
$$;
ALTER TABLE "user"
  ADD CONSTRAINT user_role_check
  CHECK (role IS NULL OR role IN ('platform_admin', 'staff', 'teacher', 'guardian', 'student'));

CREATE INDEX session_expires_at_idx ON session (expires_at);
COMMENT ON COLUMN session.token IS 'Stores 64-char hex SHA-256(raw_token) and never persists plaintext cookie tokens.';
ALTER TABLE session
  ADD CONSTRAINT session_token_sha256_check
  CHECK (char_length(token) = 64 AND token ~ '^[0-9a-f]{64}$');

CREATE INDEX verification_expires_at_idx ON verification (expires_at);

ALTER TABLE position
  ADD CONSTRAINT position_no_self_parent_check
  CHECK (parent_id IS NULL OR parent_id <> id);
CREATE UNIQUE INDEX position_foundation_name_active_idx
  ON position (foundation_id, name) WHERE deleted_at IS NULL;

ALTER TABLE assignment
  ADD CONSTRAINT assignment_valid_range_check
  CHECK (valid_until IS NULL OR valid_until >= valid_from);
CREATE INDEX assignment_foundation_user_idx
  ON assignment (foundation_id, user_id) WHERE deleted_at IS NULL;

CREATE INDEX consent_user_purpose_recorded_idx
  ON consent (foundation_id, user_id, purpose, recorded_at DESC);
CREATE INDEX academic_year_foundation_inst_idx
  ON academic_year (foundation_id, institution_id) WHERE deleted_at IS NULL;
CREATE INDEX major_foundation_inst_idx
  ON major (foundation_id, institution_id) WHERE deleted_at IS NULL;
CREATE INDEX audit_log_foundation_created_idx
  ON audit_log (foundation_id, created_at DESC);
CREATE INDEX invoice_foundation_status_idx
  ON invoice (foundation_id, status);
CREATE INDEX ppdb_application_foundation_status_idx
  ON ppdb_application (foundation_id, status);

-- ============================================================================
-- 4. Parent composite unique keys (foundation_id, id) for tenant-safe FKs
-- ============================================================================

ALTER TABLE "user" ADD CONSTRAINT user_foundation_id_id_key UNIQUE (foundation_id, id);
ALTER TABLE institution ADD CONSTRAINT institution_foundation_id_id_key UNIQUE (foundation_id, id);
ALTER TABLE position ADD CONSTRAINT position_foundation_id_id_key UNIQUE (foundation_id, id);
ALTER TABLE academic_year ADD CONSTRAINT academic_year_foundation_id_id_key UNIQUE (foundation_id, id);
ALTER TABLE classroom ADD CONSTRAINT classroom_foundation_id_id_key UNIQUE (foundation_id, id);
ALTER TABLE subject ADD CONSTRAINT subject_foundation_id_id_key UNIQUE (foundation_id, id);
ALTER TABLE major ADD CONSTRAINT major_foundation_id_id_key UNIQUE (foundation_id, id);
ALTER TABLE invoice ADD CONSTRAINT invoice_foundation_id_id_key UNIQUE (foundation_id, id);

-- ============================================================================
-- 5. Beta table fixes (000002-000009)
-- ============================================================================

ALTER TABLE payment_ledger
  ADD COLUMN invoice_id text,
  ADD CONSTRAINT payment_ledger_foundation_invoice_fkey
    FOREIGN KEY (foundation_id, invoice_id) REFERENCES invoice(foundation_id, id);

-- The append-only trigger rejects UPDATE; suspend it only for this one-off
-- value migration from the legacy 'transfer' method to the OpenAPI contract.
ALTER TABLE payment_ledger DROP CONSTRAINT IF EXISTS payment_ledger_method_check;
ALTER TABLE payment_ledger DISABLE TRIGGER payment_ledger_append_only;
UPDATE payment_ledger SET method = 'transfer_manual' WHERE method = 'transfer';
ALTER TABLE payment_ledger ENABLE TRIGGER payment_ledger_append_only;

ALTER TABLE payment_ledger
  ADD CONSTRAINT payment_ledger_method_check
    CHECK (method IN ('cash', 'transfer_manual')),
  ADD CONSTRAINT payment_ledger_status_check
    CHECK (status IN ('recorded', 'verified', 'rejected', 'refunded'));
CREATE INDEX payment_ledger_foundation_invoice_idx
  ON payment_ledger (foundation_id, invoice_id) WHERE invoice_id IS NOT NULL;

ALTER TABLE invoice
  ADD COLUMN institution_id text,
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN deleted_at timestamptz,
  ADD CONSTRAINT invoice_foundation_institution_fkey
    FOREIGN KEY (foundation_id, institution_id) REFERENCES institution(foundation_id, id);

ALTER TABLE attendance
  ADD COLUMN classroom_id text,
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN deleted_at timestamptz,
  ADD CONSTRAINT attendance_foundation_classroom_fkey
    FOREIGN KEY (foundation_id, classroom_id) REFERENCES classroom(foundation_id, id);
DROP INDEX IF EXISTS attendance_user_date_idx;
ALTER TABLE attendance DROP CONSTRAINT IF EXISTS attendance_status_check;
UPDATE attendance SET status = 'excused' WHERE status = 'permit';
ALTER TABLE attendance
  ADD CONSTRAINT attendance_status_check
    CHECK (status IN ('present', 'sick', 'excused', 'absent', 'late'));

ALTER TABLE ppdb_application
  ADD COLUMN link_token_hash text,
  ADD COLUMN link_expires_at timestamptz,
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN deleted_at timestamptz;
CREATE UNIQUE INDEX ppdb_application_link_token_hash_idx
  ON ppdb_application (link_token_hash)
  WHERE link_token_hash IS NOT NULL AND deleted_at IS NULL;
ALTER TABLE ppdb_application DROP CONSTRAINT IF EXISTS ppdb_application_status_check;
ALTER TABLE ppdb_application
  ADD CONSTRAINT ppdb_application_status_check
    CHECK (status IN ('draft', 'submitted', 'verified', 'tested', 'interviewed',
                      'accepted', 'rejected', 're_registered', 'paid', 'placed', 'checked_in'));

ALTER TABLE grade
  ADD COLUMN period text NOT NULL DEFAULT 'default',
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN deleted_at timestamptz;
DROP INDEX IF EXISTS grade_user_subject_idx;
DROP INDEX IF EXISTS grade_unique_idx;
CREATE UNIQUE INDEX grade_unique_idx
  ON grade (foundation_id, user_id, subject_id, academic_year_id, period)
  WHERE deleted_at IS NULL;

ALTER TABLE webhook_subscription
  ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
  ADD COLUMN deleted_at timestamptz,
  ADD COLUMN grace_until timestamptz,
  ADD CONSTRAINT webhook_subscription_key_version_check CHECK (key_version >= 1);

-- ============================================================================
-- 6. Replace single-column FKs with composite tenant-scoped FKs
-- ============================================================================

ALTER TABLE account
  DROP CONSTRAINT IF EXISTS account_user_id_fkey,
  ADD CONSTRAINT account_foundation_user_fkey
    FOREIGN KEY (foundation_id, user_id) REFERENCES "user"(foundation_id, id);

ALTER TABLE session
  DROP CONSTRAINT IF EXISTS session_user_id_fkey,
  ADD CONSTRAINT session_foundation_user_fkey
    FOREIGN KEY (foundation_id, user_id) REFERENCES "user"(foundation_id, id);

ALTER TABLE position
  DROP CONSTRAINT IF EXISTS position_parent_id_fkey,
  ADD CONSTRAINT position_foundation_parent_fkey
    FOREIGN KEY (foundation_id, parent_id) REFERENCES position(foundation_id, id);

ALTER TABLE assignment
  DROP CONSTRAINT IF EXISTS assignment_user_id_fkey,
  DROP CONSTRAINT IF EXISTS assignment_institution_id_fkey,
  DROP CONSTRAINT IF EXISTS assignment_position_id_fkey,
  ADD CONSTRAINT assignment_foundation_user_fkey
    FOREIGN KEY (foundation_id, user_id) REFERENCES "user"(foundation_id, id),
  ADD CONSTRAINT assignment_foundation_institution_fkey
    FOREIGN KEY (foundation_id, institution_id) REFERENCES institution(foundation_id, id),
  ADD CONSTRAINT assignment_foundation_position_fkey
    FOREIGN KEY (foundation_id, position_id) REFERENCES position(foundation_id, id);

ALTER TABLE consent
  DROP CONSTRAINT IF EXISTS consent_user_id_fkey,
  DROP CONSTRAINT IF EXISTS consent_actor_id_fkey,
  ADD CONSTRAINT consent_foundation_user_fkey
    FOREIGN KEY (foundation_id, user_id) REFERENCES "user"(foundation_id, id),
  ADD CONSTRAINT consent_foundation_actor_fkey
    FOREIGN KEY (foundation_id, actor_id) REFERENCES "user"(foundation_id, id);

ALTER TABLE academic_year
  DROP CONSTRAINT IF EXISTS academic_year_institution_id_fkey,
  ADD CONSTRAINT academic_year_foundation_institution_fkey
    FOREIGN KEY (foundation_id, institution_id) REFERENCES institution(foundation_id, id);

ALTER TABLE classroom
  DROP CONSTRAINT IF EXISTS classroom_institution_id_fkey,
  DROP CONSTRAINT IF EXISTS classroom_academic_year_id_fkey,
  DROP CONSTRAINT IF EXISTS classroom_homeroom_teacher_id_fkey,
  ADD CONSTRAINT classroom_foundation_institution_fkey
    FOREIGN KEY (foundation_id, institution_id) REFERENCES institution(foundation_id, id),
  ADD CONSTRAINT classroom_foundation_academic_year_fkey
    FOREIGN KEY (foundation_id, academic_year_id) REFERENCES academic_year(foundation_id, id),
  ADD CONSTRAINT classroom_foundation_homeroom_teacher_fkey
    FOREIGN KEY (foundation_id, homeroom_teacher_id) REFERENCES "user"(foundation_id, id);

ALTER TABLE subject
  DROP CONSTRAINT IF EXISTS subject_institution_id_fkey,
  ADD CONSTRAINT subject_foundation_institution_fkey
    FOREIGN KEY (foundation_id, institution_id) REFERENCES institution(foundation_id, id);

ALTER TABLE major
  DROP CONSTRAINT IF EXISTS major_institution_id_fkey,
  ADD CONSTRAINT major_foundation_institution_fkey
    FOREIGN KEY (foundation_id, institution_id) REFERENCES institution(foundation_id, id);

ALTER TABLE api_token
  DROP CONSTRAINT IF EXISTS api_token_user_id_fkey,
  ADD CONSTRAINT api_token_foundation_user_fkey
    FOREIGN KEY (foundation_id, user_id) REFERENCES "user"(foundation_id, id);

ALTER TABLE payment_ledger
  DROP CONSTRAINT IF EXISTS payment_ledger_user_id_fkey,
  DROP CONSTRAINT IF EXISTS payment_ledger_actor_id_fkey,
  ADD CONSTRAINT payment_ledger_foundation_user_fkey
    FOREIGN KEY (foundation_id, user_id) REFERENCES "user"(foundation_id, id),
  ADD CONSTRAINT payment_ledger_foundation_actor_fkey
    FOREIGN KEY (foundation_id, actor_id) REFERENCES "user"(foundation_id, id);

ALTER TABLE invoice
  DROP CONSTRAINT IF EXISTS invoice_user_id_fkey,
  ADD CONSTRAINT invoice_foundation_user_fkey
    FOREIGN KEY (foundation_id, user_id) REFERENCES "user"(foundation_id, id);

ALTER TABLE attendance
  DROP CONSTRAINT IF EXISTS attendance_user_id_fkey,
  DROP CONSTRAINT IF EXISTS attendance_recorded_by_fkey,
  ADD CONSTRAINT attendance_foundation_user_fkey
    FOREIGN KEY (foundation_id, user_id) REFERENCES "user"(foundation_id, id),
  ADD CONSTRAINT attendance_foundation_recorded_by_fkey
    FOREIGN KEY (foundation_id, recorded_by) REFERENCES "user"(foundation_id, id);

ALTER TABLE ppdb_application
  DROP CONSTRAINT IF EXISTS ppdb_application_user_id_fkey,
  DROP CONSTRAINT IF EXISTS ppdb_application_institution_id_fkey,
  DROP CONSTRAINT IF EXISTS ppdb_application_major_id_fkey,
  DROP CONSTRAINT IF EXISTS ppdb_application_decision_by_fkey,
  ADD CONSTRAINT ppdb_application_foundation_user_fkey
    FOREIGN KEY (foundation_id, user_id) REFERENCES "user"(foundation_id, id),
  ADD CONSTRAINT ppdb_application_foundation_institution_fkey
    FOREIGN KEY (foundation_id, institution_id) REFERENCES institution(foundation_id, id),
  ADD CONSTRAINT ppdb_application_foundation_major_fkey
    FOREIGN KEY (foundation_id, major_id) REFERENCES major(foundation_id, id),
  ADD CONSTRAINT ppdb_application_foundation_decision_by_fkey
    FOREIGN KEY (foundation_id, decision_by) REFERENCES "user"(foundation_id, id);

ALTER TABLE grade
  DROP CONSTRAINT IF EXISTS grade_user_id_fkey,
  DROP CONSTRAINT IF EXISTS grade_subject_id_fkey,
  DROP CONSTRAINT IF EXISTS grade_academic_year_id_fkey,
  DROP CONSTRAINT IF EXISTS grade_recorded_by_fkey,
  ADD CONSTRAINT grade_foundation_user_fkey
    FOREIGN KEY (foundation_id, user_id) REFERENCES "user"(foundation_id, id),
  ADD CONSTRAINT grade_foundation_subject_fkey
    FOREIGN KEY (foundation_id, subject_id) REFERENCES subject(foundation_id, id),
  ADD CONSTRAINT grade_foundation_academic_year_fkey
    FOREIGN KEY (foundation_id, academic_year_id) REFERENCES academic_year(foundation_id, id),
  ADD CONSTRAINT grade_foundation_recorded_by_fkey
    FOREIGN KEY (foundation_id, recorded_by) REFERENCES "user"(foundation_id, id);

ALTER TABLE webhook_subscription
  DROP CONSTRAINT IF EXISTS webhook_subscription_actor_id_fkey,
  ADD CONSTRAINT webhook_subscription_foundation_actor_fkey
    FOREIGN KEY (foundation_id, actor_id) REFERENCES "user"(foundation_id, id);

-- ============================================================================
-- 7. Four new remediation tables with FORCE RLS
-- ============================================================================

CREATE TABLE position_permission (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  position_id text NOT NULL,
  action text NOT NULL,
  scope text NOT NULL CHECK (scope IN ('foundation', 'institution', 'major', 'classroom', 'subject', 'dormitory', 'store', 'self')),
  effect text NOT NULL CHECK (effect IN ('allow', 'deny')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  CONSTRAINT position_permission_foundation_position_fkey
    FOREIGN KEY (foundation_id, position_id) REFERENCES position(foundation_id, id)
);
CREATE INDEX position_permission_foundation_idx ON position_permission (foundation_id);
CREATE UNIQUE INDEX position_permission_active_unique_idx
  ON position_permission (foundation_id, position_id, action, scope)
  WHERE deleted_at IS NULL;
ALTER TABLE position_permission ENABLE ROW LEVEL SECURITY;
ALTER TABLE position_permission FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON position_permission
  USING (foundation_id = current_setting('app.foundation_id', true)::text)
  WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text);

CREATE TABLE idempotency_key (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  key text NOT NULL,
  method text NOT NULL,
  path text NOT NULL,
  request_hash text NOT NULL,
  status_code integer NOT NULL,
  response_body jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL,
  CONSTRAINT idempotency_key_tenant_key_method_path_key UNIQUE (foundation_id, key, method, path)
);
CREATE INDEX idempotency_key_foundation_idx ON idempotency_key (foundation_id);
CREATE INDEX idempotency_key_expires_at_idx ON idempotency_key (expires_at);
ALTER TABLE idempotency_key ENABLE ROW LEVEL SECURITY;
ALTER TABLE idempotency_key FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON idempotency_key
  USING (foundation_id = current_setting('app.foundation_id', true)::text)
  WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text);

CREATE TABLE guardian_student (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  guardian_user_id text NOT NULL,
  student_user_id text NOT NULL,
  relationship text NOT NULL CHECK (relationship IN ('father', 'mother', 'guardian', 'other')),
  is_primary boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  CONSTRAINT guardian_student_distinct_users_check CHECK (guardian_user_id <> student_user_id),
  CONSTRAINT guardian_student_foundation_guardian_fkey
    FOREIGN KEY (foundation_id, guardian_user_id) REFERENCES "user"(foundation_id, id),
  CONSTRAINT guardian_student_foundation_student_fkey
    FOREIGN KEY (foundation_id, student_user_id) REFERENCES "user"(foundation_id, id)
);
CREATE INDEX guardian_student_foundation_idx ON guardian_student (foundation_id);
CREATE INDEX guardian_student_student_idx
  ON guardian_student (foundation_id, student_user_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX guardian_student_active_unique_idx
  ON guardian_student (foundation_id, guardian_user_id, student_user_id)
  WHERE deleted_at IS NULL;
ALTER TABLE guardian_student ENABLE ROW LEVEL SECURITY;
ALTER TABLE guardian_student FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON guardian_student
  USING (foundation_id = current_setting('app.foundation_id', true)::text)
  WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text);

CREATE TABLE classroom_enrollment (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  classroom_id text NOT NULL,
  student_user_id text NOT NULL,
  academic_year_id text,
  major_id text,
  status text NOT NULL DEFAULT 'active'
    CHECK (status IN ('active', 'transferred', 'graduated', 'withdrawn')),
  enrolled_at timestamptz NOT NULL DEFAULT now(),
  left_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz,
  CONSTRAINT classroom_enrollment_foundation_classroom_fkey
    FOREIGN KEY (foundation_id, classroom_id) REFERENCES classroom(foundation_id, id),
  CONSTRAINT classroom_enrollment_foundation_student_fkey
    FOREIGN KEY (foundation_id, student_user_id) REFERENCES "user"(foundation_id, id),
  CONSTRAINT classroom_enrollment_foundation_academic_year_fkey
    FOREIGN KEY (foundation_id, academic_year_id) REFERENCES academic_year(foundation_id, id),
  CONSTRAINT classroom_enrollment_foundation_major_fkey
    FOREIGN KEY (foundation_id, major_id) REFERENCES major(foundation_id, id)
);
CREATE INDEX classroom_enrollment_foundation_idx ON classroom_enrollment (foundation_id);
CREATE INDEX classroom_enrollment_student_idx
  ON classroom_enrollment (foundation_id, student_user_id) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX classroom_enrollment_active_unique_idx
  ON classroom_enrollment (foundation_id, classroom_id, student_user_id)
  WHERE deleted_at IS NULL;
ALTER TABLE classroom_enrollment ENABLE ROW LEVEL SECURITY;
ALTER TABLE classroom_enrollment FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON classroom_enrollment
  USING (foundation_id = current_setting('app.foundation_id', true)::text)
  WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text);

-- ============================================================================
-- 8. Least-privilege revokes for postren_app on existing databases
-- ============================================================================

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'postren_app') THEN
    REVOKE UPDATE, DELETE ON audit_log, payment_ledger, consent FROM postren_app;
    IF to_regclass('public.schema_migrations') IS NOT NULL THEN
      REVOKE ALL ON public.schema_migrations FROM postren_app;
    END IF;
  END IF;
END;
$$;
