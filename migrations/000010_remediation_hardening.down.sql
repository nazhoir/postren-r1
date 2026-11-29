-- Rollback for 000010_remediation_hardening.up.sql.
-- Symmetrically reverses all DDL changes introduced by 000010.
--
-- Rollback is data-conditional. Post-000010 writes may legally create rows the
-- old constraints reject (multiple grade periods, reused soft-deleted keys).
-- Fail early with a named reason instead of an opaque unique violation.
DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM grade GROUP BY foundation_id, user_id, subject_id, academic_year_id HAVING count(*) > 1) THEN
    RAISE EXCEPTION 'rollback 000010 blocked: multiple grade periods exist, archive extra periods first';
  END IF;
  IF EXISTS (SELECT 1 FROM foundation GROUP BY lower(name) HAVING count(*) > 1) THEN
    RAISE EXCEPTION 'rollback 000010 blocked: duplicate foundation names exist';
  END IF;
  IF EXISTS (SELECT 1 FROM "user" WHERE niy IS NOT NULL GROUP BY foundation_id, niy HAVING count(*) > 1) THEN
    RAISE EXCEPTION 'rollback 000010 blocked: duplicate NIY exists';
  END IF;
  IF EXISTS (SELECT 1 FROM "user" WHERE email IS NOT NULL GROUP BY foundation_id, email HAVING count(*) > 1) THEN
    RAISE EXCEPTION 'rollback 000010 blocked: duplicate email exists';
  END IF;
  IF EXISTS (SELECT 1 FROM "user" WHERE username IS NOT NULL GROUP BY foundation_id, username HAVING count(*) > 1) THEN
    RAISE EXCEPTION 'rollback 000010 blocked: duplicate username exists';
  END IF;
  IF EXISTS (SELECT 1 FROM account GROUP BY foundation_id, provider_id, account_id HAVING count(*) > 1) THEN
    RAISE EXCEPTION 'rollback 000010 blocked: duplicate provider account exists';
  END IF;
END;
$$;

-- Grants are owned by docker/db/init/01-app-role.sh (least privilege).
-- Re-granting here would widen postren_app rights after a rollback.

-- ============================================================================
-- 2. Drop the four new remediation tables
-- ============================================================================

DROP TABLE IF EXISTS classroom_enrollment;
DROP TABLE IF EXISTS guardian_student;
DROP TABLE IF EXISTS idempotency_key;
DROP TABLE IF EXISTS position_permission;

-- ============================================================================
-- 3. Restore single-column FKs on existing child tables
-- ============================================================================

ALTER TABLE webhook_subscription
  DROP CONSTRAINT IF EXISTS webhook_subscription_foundation_actor_fkey,
  ADD CONSTRAINT webhook_subscription_actor_id_fkey
    FOREIGN KEY (actor_id) REFERENCES "user"(id);

ALTER TABLE grade
  DROP CONSTRAINT IF EXISTS grade_foundation_user_fkey,
  DROP CONSTRAINT IF EXISTS grade_foundation_subject_fkey,
  DROP CONSTRAINT IF EXISTS grade_foundation_academic_year_fkey,
  DROP CONSTRAINT IF EXISTS grade_foundation_recorded_by_fkey,
  ADD CONSTRAINT grade_user_id_fkey FOREIGN KEY (user_id) REFERENCES "user"(id),
  ADD CONSTRAINT grade_subject_id_fkey FOREIGN KEY (subject_id) REFERENCES subject(id),
  ADD CONSTRAINT grade_academic_year_id_fkey FOREIGN KEY (academic_year_id) REFERENCES academic_year(id),
  ADD CONSTRAINT grade_recorded_by_fkey FOREIGN KEY (recorded_by) REFERENCES "user"(id);

ALTER TABLE ppdb_application
  DROP CONSTRAINT IF EXISTS ppdb_application_foundation_user_fkey,
  DROP CONSTRAINT IF EXISTS ppdb_application_foundation_institution_fkey,
  DROP CONSTRAINT IF EXISTS ppdb_application_foundation_major_fkey,
  DROP CONSTRAINT IF EXISTS ppdb_application_foundation_decision_by_fkey,
  ADD CONSTRAINT ppdb_application_user_id_fkey FOREIGN KEY (user_id) REFERENCES "user"(id),
  ADD CONSTRAINT ppdb_application_institution_id_fkey FOREIGN KEY (institution_id) REFERENCES institution(id),
  ADD CONSTRAINT ppdb_application_major_id_fkey FOREIGN KEY (major_id) REFERENCES major(id),
  ADD CONSTRAINT ppdb_application_decision_by_fkey FOREIGN KEY (decision_by) REFERENCES "user"(id);

ALTER TABLE attendance
  DROP CONSTRAINT IF EXISTS attendance_foundation_user_fkey,
  DROP CONSTRAINT IF EXISTS attendance_foundation_recorded_by_fkey,
  ADD CONSTRAINT attendance_user_id_fkey FOREIGN KEY (user_id) REFERENCES "user"(id),
  ADD CONSTRAINT attendance_recorded_by_fkey FOREIGN KEY (recorded_by) REFERENCES "user"(id);

ALTER TABLE invoice
  DROP CONSTRAINT IF EXISTS invoice_foundation_user_fkey,
  ADD CONSTRAINT invoice_user_id_fkey FOREIGN KEY (user_id) REFERENCES "user"(id);

ALTER TABLE payment_ledger
  DROP CONSTRAINT IF EXISTS payment_ledger_foundation_user_fkey,
  DROP CONSTRAINT IF EXISTS payment_ledger_foundation_actor_fkey,
  ADD CONSTRAINT payment_ledger_user_id_fkey FOREIGN KEY (user_id) REFERENCES "user"(id),
  ADD CONSTRAINT payment_ledger_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES "user"(id);

ALTER TABLE api_token
  DROP CONSTRAINT IF EXISTS api_token_foundation_user_fkey,
  ADD CONSTRAINT api_token_user_id_fkey FOREIGN KEY (user_id) REFERENCES "user"(id);

ALTER TABLE major
  DROP CONSTRAINT IF EXISTS major_foundation_institution_fkey,
  ADD CONSTRAINT major_institution_id_fkey FOREIGN KEY (institution_id) REFERENCES institution(id);

ALTER TABLE subject
  DROP CONSTRAINT IF EXISTS subject_foundation_institution_fkey,
  ADD CONSTRAINT subject_institution_id_fkey FOREIGN KEY (institution_id) REFERENCES institution(id);

ALTER TABLE classroom
  DROP CONSTRAINT IF EXISTS classroom_foundation_institution_fkey,
  DROP CONSTRAINT IF EXISTS classroom_foundation_academic_year_fkey,
  DROP CONSTRAINT IF EXISTS classroom_foundation_homeroom_teacher_fkey,
  ADD CONSTRAINT classroom_institution_id_fkey FOREIGN KEY (institution_id) REFERENCES institution(id),
  ADD CONSTRAINT classroom_academic_year_id_fkey FOREIGN KEY (academic_year_id) REFERENCES academic_year(id),
  ADD CONSTRAINT classroom_homeroom_teacher_id_fkey FOREIGN KEY (homeroom_teacher_id) REFERENCES "user"(id);

ALTER TABLE academic_year
  DROP CONSTRAINT IF EXISTS academic_year_foundation_institution_fkey,
  ADD CONSTRAINT academic_year_institution_id_fkey FOREIGN KEY (institution_id) REFERENCES institution(id);

ALTER TABLE consent
  DROP CONSTRAINT IF EXISTS consent_foundation_user_fkey,
  DROP CONSTRAINT IF EXISTS consent_foundation_actor_fkey,
  ADD CONSTRAINT consent_user_id_fkey FOREIGN KEY (user_id) REFERENCES "user"(id),
  ADD CONSTRAINT consent_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES "user"(id);

ALTER TABLE assignment
  DROP CONSTRAINT IF EXISTS assignment_foundation_user_fkey,
  DROP CONSTRAINT IF EXISTS assignment_foundation_institution_fkey,
  DROP CONSTRAINT IF EXISTS assignment_foundation_position_fkey,
  ADD CONSTRAINT assignment_user_id_fkey FOREIGN KEY (user_id) REFERENCES "user"(id),
  ADD CONSTRAINT assignment_institution_id_fkey FOREIGN KEY (institution_id) REFERENCES institution(id),
  ADD CONSTRAINT assignment_position_id_fkey FOREIGN KEY (position_id) REFERENCES position(id);

ALTER TABLE position
  DROP CONSTRAINT IF EXISTS position_foundation_parent_fkey,
  ADD CONSTRAINT position_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES position(id);

ALTER TABLE session
  DROP CONSTRAINT IF EXISTS session_foundation_user_fkey,
  ADD CONSTRAINT session_user_id_fkey FOREIGN KEY (user_id) REFERENCES "user"(id);

ALTER TABLE account
  DROP CONSTRAINT IF EXISTS account_foundation_user_fkey,
  ADD CONSTRAINT account_user_id_fkey FOREIGN KEY (user_id) REFERENCES "user"(id);

-- ============================================================================
-- 4. Reverse beta table fixes (000002-000009)
-- ============================================================================

ALTER TABLE webhook_subscription
  DROP CONSTRAINT IF EXISTS webhook_subscription_key_version_check,
  DROP COLUMN IF EXISTS grace_until,
  DROP COLUMN IF EXISTS deleted_at,
  DROP COLUMN IF EXISTS updated_at;

DROP INDEX IF EXISTS grade_unique_idx;
CREATE UNIQUE INDEX grade_unique_idx
  ON grade (foundation_id, user_id, subject_id, academic_year_id);
CREATE INDEX grade_user_subject_idx ON grade (user_id, subject_id);
ALTER TABLE grade
  DROP COLUMN IF EXISTS deleted_at,
  DROP COLUMN IF EXISTS updated_at,
  DROP COLUMN IF EXISTS period;

DROP INDEX IF EXISTS ppdb_application_link_token_hash_idx;
ALTER TABLE ppdb_application DROP CONSTRAINT IF EXISTS ppdb_application_status_check;
ALTER TABLE ppdb_application
  ADD CONSTRAINT ppdb_application_status_check
    CHECK (status IN ('submitted', 'verified', 'rejected'));
ALTER TABLE ppdb_application
  DROP COLUMN IF EXISTS deleted_at,
  DROP COLUMN IF EXISTS updated_at,
  DROP COLUMN IF EXISTS link_expires_at,
  DROP COLUMN IF EXISTS link_token_hash;

CREATE INDEX attendance_user_date_idx ON attendance (user_id, attendance_date);
ALTER TABLE attendance DROP CONSTRAINT IF EXISTS attendance_status_check;
UPDATE attendance SET status = 'permit' WHERE status = 'excused';
ALTER TABLE attendance
  ADD CONSTRAINT attendance_status_check
    CHECK (status IN ('present', 'sick', 'permit', 'absent', 'late'));
ALTER TABLE attendance
  DROP CONSTRAINT IF EXISTS attendance_foundation_classroom_fkey,
  DROP COLUMN IF EXISTS deleted_at,
  DROP COLUMN IF EXISTS updated_at,
  DROP COLUMN IF EXISTS classroom_id;

ALTER TABLE invoice
  DROP CONSTRAINT IF EXISTS invoice_foundation_institution_fkey,
  DROP COLUMN IF EXISTS deleted_at,
  DROP COLUMN IF EXISTS updated_at,
  DROP COLUMN IF EXISTS institution_id;

DROP INDEX IF EXISTS payment_ledger_foundation_invoice_idx;
ALTER TABLE payment_ledger DROP CONSTRAINT IF EXISTS payment_ledger_method_check;
ALTER TABLE payment_ledger DISABLE TRIGGER payment_ledger_append_only;
UPDATE payment_ledger SET method = 'transfer' WHERE method = 'transfer_manual';
ALTER TABLE payment_ledger ENABLE TRIGGER payment_ledger_append_only;
ALTER TABLE payment_ledger
  ADD CONSTRAINT payment_ledger_method_check CHECK (method IN ('transfer', 'cash'));
ALTER TABLE payment_ledger
  DROP CONSTRAINT IF EXISTS payment_ledger_status_check,
  DROP CONSTRAINT IF EXISTS payment_ledger_foundation_invoice_fkey,
  DROP COLUMN IF EXISTS invoice_id;

-- ============================================================================
-- 5. Drop parent composite unique keys
-- ============================================================================

ALTER TABLE invoice DROP CONSTRAINT IF EXISTS invoice_foundation_id_id_key;
ALTER TABLE major DROP CONSTRAINT IF EXISTS major_foundation_id_id_key;
ALTER TABLE subject DROP CONSTRAINT IF EXISTS subject_foundation_id_id_key;
ALTER TABLE classroom DROP CONSTRAINT IF EXISTS classroom_foundation_id_id_key;
ALTER TABLE academic_year DROP CONSTRAINT IF EXISTS academic_year_foundation_id_id_key;
ALTER TABLE position DROP CONSTRAINT IF EXISTS position_foundation_id_id_key;
ALTER TABLE institution DROP CONSTRAINT IF EXISTS institution_foundation_id_id_key;
ALTER TABLE "user" DROP CONSTRAINT IF EXISTS user_foundation_id_id_key;

-- ============================================================================
-- 6. Reverse foundation, user, session, position, assignment & hot indexes
-- ============================================================================

DROP INDEX IF EXISTS ppdb_application_foundation_status_idx;
DROP INDEX IF EXISTS invoice_foundation_status_idx;
DROP INDEX IF EXISTS audit_log_foundation_created_idx;
DROP INDEX IF EXISTS major_foundation_inst_idx;
DROP INDEX IF EXISTS academic_year_foundation_inst_idx;
DROP INDEX IF EXISTS consent_user_purpose_recorded_idx;

DROP INDEX IF EXISTS assignment_foundation_user_idx;
ALTER TABLE assignment DROP CONSTRAINT IF EXISTS assignment_valid_range_check;

DROP INDEX IF EXISTS position_foundation_name_active_idx;
ALTER TABLE position DROP CONSTRAINT IF EXISTS position_no_self_parent_check;

DROP INDEX IF EXISTS verification_expires_at_idx;

COMMENT ON COLUMN session.token IS NULL;
ALTER TABLE session DROP CONSTRAINT IF EXISTS session_token_sha256_check;
DROP INDEX IF EXISTS session_expires_at_idx;

ALTER TABLE "user" DROP CONSTRAINT IF EXISTS user_role_check;
DROP INDEX IF EXISTS user_kk_blind_index_idx;
DROP INDEX IF EXISTS user_nik_blind_index_idx;
DROP INDEX IF EXISTS user_foundation_username_active_idx;
DROP INDEX IF EXISTS user_foundation_email_active_idx;
DROP INDEX IF EXISTS user_foundation_niy_active_idx;
DROP INDEX IF EXISTS account_provider_account_active_idx;
ALTER TABLE account
  ADD CONSTRAINT account_provider_account_key UNIQUE (foundation_id, provider_id, account_id);
ALTER TABLE "user"
  ADD CONSTRAINT user_foundation_niy_key UNIQUE (foundation_id, niy),
  ADD CONSTRAINT user_foundation_email_key UNIQUE (foundation_id, email),
  ADD CONSTRAINT user_foundation_username_key UNIQUE (foundation_id, username);
CREATE INDEX user_foundation_niy_idx ON "user" (foundation_id, niy);
ALTER TABLE "user" DROP CONSTRAINT IF EXISTS user_pii_key_version_check;
ALTER TABLE "user" DROP COLUMN IF EXISTS pii_key_version;

DROP INDEX IF EXISTS foundation_name_active_idx;
DROP INDEX IF EXISTS foundation_subdomain_active_idx;
ALTER TABLE foundation ADD CONSTRAINT foundation_subdomain_key UNIQUE (subdomain);

-- ============================================================================
-- 7. Restore original outbox_event trigger and remove status check
-- ============================================================================

DROP TRIGGER IF EXISTS outbox_event_protect_immutable ON outbox_event;
DROP FUNCTION IF EXISTS protect_outbox_event();
ALTER TABLE outbox_event DROP CONSTRAINT IF EXISTS outbox_event_status_check;
CREATE TRIGGER outbox_event_append_only BEFORE UPDATE OR DELETE ON outbox_event
  FOR EACH ROW EXECUTE FUNCTION reject_mutation();

-- ============================================================================
-- 8. Revert timestamptz columns back to timestamp (without time zone, UTC)
-- ============================================================================

ALTER TABLE webhook_subscription
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN rotated_at TYPE timestamp USING rotated_at AT TIME ZONE 'UTC';

ALTER TABLE grade
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC';

ALTER TABLE ppdb_application
  ALTER COLUMN decided_at TYPE timestamp USING decided_at AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC';

ALTER TABLE attendance
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC';

ALTER TABLE invoice
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC';

ALTER TABLE payment_ledger
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC';

ALTER TABLE outbox_event
  ALTER COLUMN next_attempt_at TYPE timestamp USING next_attempt_at AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN processed_at TYPE timestamp USING processed_at AT TIME ZONE 'UTC',
  ALTER COLUMN expires_at TYPE timestamp USING expires_at AT TIME ZONE 'UTC';

ALTER TABLE api_token
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN expires_at TYPE timestamp USING expires_at AT TIME ZONE 'UTC',
  ALTER COLUMN revoked_at TYPE timestamp USING revoked_at AT TIME ZONE 'UTC';

ALTER TABLE audit_log
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN expires_at TYPE timestamp USING expires_at AT TIME ZONE 'UTC';

ALTER TABLE major
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamp USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamp USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE subject
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamp USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamp USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE classroom
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamp USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamp USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE academic_year
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamp USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamp USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE consent
  ALTER COLUMN recorded_at TYPE timestamp USING recorded_at AT TIME ZONE 'UTC',
  ALTER COLUMN revoked_at TYPE timestamp USING revoked_at AT TIME ZONE 'UTC',
  ALTER COLUMN expires_at TYPE timestamp USING expires_at AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC';

ALTER TABLE assignment
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamp USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamp USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE position
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamp USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamp USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE institution
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamp USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamp USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE verification
  ALTER COLUMN expires_at TYPE timestamp USING expires_at AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamp USING updated_at AT TIME ZONE 'UTC';

ALTER TABLE session
  ALTER COLUMN expires_at TYPE timestamp USING expires_at AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamp USING updated_at AT TIME ZONE 'UTC';

ALTER TABLE account
  ALTER COLUMN access_token_expires_at TYPE timestamp USING access_token_expires_at AT TIME ZONE 'UTC',
  ALTER COLUMN refresh_token_expires_at TYPE timestamp USING refresh_token_expires_at AT TIME ZONE 'UTC',
  ALTER COLUMN first_failure_at TYPE timestamp USING first_failure_at AT TIME ZONE 'UTC',
  ALTER COLUMN locked_until TYPE timestamp USING locked_until AT TIME ZONE 'UTC',
  ALTER COLUMN claimed_at TYPE timestamp USING claimed_at AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamp USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamp USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE "user"
  ALTER COLUMN ban_expires TYPE timestamp USING ban_expires AT TIME ZONE 'UTC',
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamp USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamp USING deleted_at AT TIME ZONE 'UTC';

ALTER TABLE foundation
  ALTER COLUMN created_at TYPE timestamp USING created_at AT TIME ZONE 'UTC',
  ALTER COLUMN updated_at TYPE timestamp USING updated_at AT TIME ZONE 'UTC',
  ALTER COLUMN deleted_at TYPE timestamp USING deleted_at AT TIME ZONE 'UTC';
