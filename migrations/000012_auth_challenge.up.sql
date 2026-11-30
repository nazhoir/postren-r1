-- MFA login challenges: a short-lived, single-use state between password
-- verification and issuance of a full session. No full session exists yet.
CREATE TABLE auth_challenge (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  user_id text NOT NULL REFERENCES "user"(id),
  niy text NOT NULL,
  email text NOT NULL,
  challenge_hash text NOT NULL UNIQUE,
  method text NOT NULL CHECK (method IN ('totp', 'email_otp')),
  otp_hash text,
  expires_at timestamp NOT NULL,
  otp_expires_at timestamp,
  attempts integer DEFAULT 0 NOT NULL,
  resend_at timestamp,
  consumed_at timestamp,
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL
);
CREATE INDEX auth_challenge_foundation_user_idx ON auth_challenge (foundation_id, user_id);
CREATE INDEX auth_challenge_expires_idx ON auth_challenge (expires_at);

ALTER TABLE auth_challenge ENABLE ROW LEVEL SECURITY;
ALTER TABLE auth_challenge FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON auth_challenge
  USING (foundation_id = current_setting('app.foundation_id', true)::text)
  WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text);
