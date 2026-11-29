-- Postren R1 schema, better-auth shaped (PL-044), adapted for multi-tenancy.
-- Q1 shared schema + RLS, no partitioning; Q6 UUIDv7 ids are stored as text to
-- match the better-auth shape; Q7 NIK/KK use app-layer AES-256-GCM + HMAC.
-- Human review required before `up`.

CREATE FUNCTION reject_mutation() RETURNS trigger AS $$
BEGIN
  RAISE EXCEPTION '% is append-only', TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE foundation (
  id text PRIMARY KEY,
  name text NOT NULL,
  subdomain text NOT NULL UNIQUE,
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL,
  deleted_at timestamp
);

CREATE TABLE "user" (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  niy text NOT NULL,
  name text NOT NULL,
  email text NOT NULL,
  email_verified boolean DEFAULT false NOT NULL,
  image text,
  role text,
  banned boolean DEFAULT false,
  ban_reason text,
  ban_expires timestamp,
  username text,
  recovery_email text,
  birth_place text,
  birth_date date,
  nik_ciphertext bytea,
  nik_blind_index bytea,
  kk_ciphertext bytea,
  kk_blind_index bytea,
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL,
  deleted_at timestamp,
  CONSTRAINT user_foundation_niy_key UNIQUE (foundation_id, niy),
  CONSTRAINT user_foundation_email_key UNIQUE (foundation_id, email),
  CONSTRAINT user_foundation_username_key UNIQUE (foundation_id, username)
);
CREATE INDEX user_foundation_idx ON "user" (foundation_id);
CREATE INDEX user_foundation_niy_idx ON "user" (foundation_id, niy);

CREATE TABLE account (
  id text PRIMARY KEY,
  account_id text NOT NULL,
  provider_id text NOT NULL,
  user_id text NOT NULL REFERENCES "user"(id),
  foundation_id text NOT NULL REFERENCES foundation(id),
  access_token text,
  refresh_token text,
  id_token text,
  access_token_expires_at timestamp,
  refresh_token_expires_at timestamp,
  scope text,
  -- Argon2id hash for the credential provider, never plaintext.
  password text,
  must_change_password boolean DEFAULT true NOT NULL,
  failed_attempts integer DEFAULT 0 NOT NULL,
  first_failure_at timestamp,
  locked_until timestamp,
  two_fa_enabled boolean DEFAULT false NOT NULL,
  claimed_at timestamp,
  status text DEFAULT 'unclaimed' NOT NULL,
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL,
  deleted_at timestamp,
  CONSTRAINT account_provider_account_key UNIQUE (foundation_id, provider_id, account_id)
);
CREATE INDEX account_foundation_idx ON account (foundation_id);
CREATE INDEX account_user_idx ON account (user_id);

CREATE TABLE session (
  id text PRIMARY KEY,
  expires_at timestamp NOT NULL,
  token text NOT NULL UNIQUE,
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL,
  ip_address text,
  user_agent text,
  user_id text NOT NULL REFERENCES "user"(id),
  impersonated_by text REFERENCES "user"(id),
  active_organization_id text,
  foundation_id text NOT NULL REFERENCES foundation(id)
);
CREATE INDEX session_foundation_idx ON session (foundation_id);
CREATE INDEX session_user_idx ON session (user_id);

CREATE TABLE verification (
  id text PRIMARY KEY,
  identifier text NOT NULL,
  value text NOT NULL,
  expires_at timestamp NOT NULL,
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL,
  foundation_id text NOT NULL REFERENCES foundation(id)
);
CREATE INDEX verification_foundation_identifier_idx ON verification (foundation_id, identifier);

CREATE TABLE institution (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  name text NOT NULL,
  type text NOT NULL,
  education_level text NOT NULL,
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL,
  deleted_at timestamp
);
CREATE INDEX institution_foundation_idx ON institution (foundation_id);

CREATE TABLE position (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  name text NOT NULL,
  parent_id text REFERENCES position(id),
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL,
  deleted_at timestamp
);
CREATE INDEX position_foundation_idx ON position (foundation_id);

CREATE TABLE assignment (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  user_id text NOT NULL REFERENCES "user"(id),
  institution_id text NOT NULL REFERENCES institution(id),
  position_id text NOT NULL REFERENCES position(id),
  valid_from date NOT NULL,
  valid_until date,
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL,
  deleted_at timestamp
);
CREATE INDEX assignment_foundation_idx ON assignment (foundation_id);

CREATE TABLE consent (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  user_id text NOT NULL REFERENCES "user"(id),
  purpose text NOT NULL,
  status text NOT NULL CHECK (status IN ('granted', 'declined')),
  actor_id text REFERENCES "user"(id),
  reason text,
  recorded_at timestamp NOT NULL DEFAULT now(),
  revoked_at timestamp,
  expires_at timestamp,
  created_at timestamp NOT NULL DEFAULT now()
);
CREATE INDEX consent_foundation_idx ON consent (foundation_id);

CREATE TABLE academic_year (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  institution_id text NOT NULL REFERENCES institution(id),
  name text NOT NULL,
  active boolean NOT NULL DEFAULT false,
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL,
  deleted_at timestamp
);
CREATE INDEX academic_year_foundation_idx ON academic_year (foundation_id);
CREATE UNIQUE INDEX academic_year_one_active_idx ON academic_year (institution_id) WHERE active AND deleted_at IS NULL;

CREATE TABLE classroom (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  institution_id text NOT NULL REFERENCES institution(id),
  academic_year_id text NOT NULL REFERENCES academic_year(id),
  name text NOT NULL,
  capacity integer NOT NULL CHECK (capacity > 0),
  homeroom_teacher_id text REFERENCES "user"(id),
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL,
  deleted_at timestamp
);
CREATE INDEX classroom_foundation_idx ON classroom (foundation_id);

CREATE TABLE subject (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  institution_id text NOT NULL REFERENCES institution(id),
  name text NOT NULL,
  passing_score integer NOT NULL CHECK (passing_score BETWEEN 0 AND 100),
  weight numeric(5,2) NOT NULL CHECK (weight > 0),
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL,
  deleted_at timestamp
);
CREATE INDEX subject_foundation_idx ON subject (foundation_id);

CREATE TABLE major (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  institution_id text NOT NULL REFERENCES institution(id),
  name text NOT NULL,
  quota integer CHECK (quota IS NULL OR quota >= 0),
  active boolean NOT NULL DEFAULT true,
  created_at timestamp DEFAULT now() NOT NULL,
  updated_at timestamp NOT NULL,
  deleted_at timestamp
);
CREATE INDEX major_foundation_idx ON major (foundation_id);

CREATE TABLE audit_log (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  actor_id text REFERENCES "user"(id),
  action text NOT NULL,
  entity text NOT NULL,
  entity_id text,
  reason text,
  before jsonb,
  after jsonb,
  created_at timestamp DEFAULT now() NOT NULL,
  expires_at timestamp
);
CREATE INDEX audit_log_foundation_idx ON audit_log (foundation_id);
CREATE TRIGGER audit_log_append_only BEFORE UPDATE OR DELETE ON audit_log
  FOR EACH ROW EXECUTE FUNCTION reject_mutation();

CREATE TABLE api_token (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  hash text NOT NULL UNIQUE,
  created_at timestamp DEFAULT now() NOT NULL,
  expires_at timestamp NOT NULL,
  revoked_at timestamp
);
CREATE INDEX api_token_foundation_idx ON api_token (foundation_id);

CREATE TABLE outbox_event (
  id text PRIMARY KEY,
  foundation_id text NOT NULL REFERENCES foundation(id),
  event_type text NOT NULL,
  payload jsonb NOT NULL,
  status text DEFAULT 'pending' NOT NULL,
  attempts integer DEFAULT 0 NOT NULL,
  last_error text,
  next_attempt_at timestamp,
  created_at timestamp DEFAULT now() NOT NULL,
  processed_at timestamp,
  expires_at timestamp
);
CREATE INDEX outbox_event_foundation_idx ON outbox_event (foundation_id);
CREATE INDEX outbox_event_foundation_status_created_idx ON outbox_event (foundation_id, status, created_at);
CREATE TRIGGER outbox_event_append_only BEFORE UPDATE OR DELETE ON outbox_event
  FOR EACH ROW EXECUTE FUNCTION reject_mutation();

-- Q1: RLS as the second defense. FORCE makes the owner obey it too.
DO $$
DECLARE
  t text;
BEGIN
  FOR t IN SELECT unnest(ARRAY[
    'user','account','session','verification','institution','position',
    'assignment','consent','academic_year','classroom','subject','major',
    'audit_log','api_token','outbox_event'
  ]) LOOP
    EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
    EXECUTE format($p$
      CREATE POLICY tenant_isolation ON %I
      USING (foundation_id = current_setting('app.foundation_id', true)::text)
      WITH CHECK (foundation_id = current_setting('app.foundation_id', true)::text)
    $p$, t);
  END LOOP;
END;
$$;
