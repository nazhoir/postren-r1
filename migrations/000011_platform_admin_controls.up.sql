-- TM-09: encrypted TOTP secret for privileged accounts. `account.two_fa_enabled`
-- already exists in 000001 and is flipped by MFAService after enrollment.
-- `session.impersonated_by` already exists in 000001 and is now actually used.

ALTER TABLE account ADD COLUMN IF NOT EXISTS mfa_secret text;
