#!/bin/sh
set -eu

# The application must not connect as POSTGRES_USER: superusers bypass RLS
# even with FORCE ROW LEVEL SECURITY (ADR-011).
# Creates two least-privilege non-superuser roles idempotently:
#   1. postren_app            - NOBYPASSRLS (tenant-scoped runtime traffic)
#   2. postren_platform_admin - BYPASSRLS (audited Super Admin console, ADR-019)
# Passwords are passed through psql -v and SQL format(%L), never interpolated
# directly into raw SQL strings.

if [ -z "${POSTGRES_APP_PASSWORD:-}" ]; then
  echo "POSTGRES_APP_PASSWORD must be set" >&2
  exit 1
fi

PLATFORM_PASSWORD="${POSTGRES_PLATFORM_ADMIN_PASSWORD:-${POSTGRES_PLATFORM_PASSWORD:-$POSTGRES_APP_PASSWORD}}"

psql -v ON_ERROR_STOP=1 \
  -v owner_role="$POSTGRES_USER" \
  -v app_pass="$POSTGRES_APP_PASSWORD" \
  -v platform_pass="$PLATFORM_PASSWORD" \
  --username "$POSTGRES_USER" \
  --dbname "$POSTGRES_DB" <<'EOSQL'
SELECT set_config('postren.owner_role', :'owner_role', false);
SELECT set_config('postren.app_pass', :'app_pass', false);
SELECT set_config('postren.platform_pass', :'platform_pass', false);

DO $$
DECLARE
  v_owner text := current_setting('postren.owner_role');
  v_app_pass text := current_setting('postren.app_pass');
  v_platform_pass text := current_setting('postren.platform_pass');
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'postren_app') THEN
    EXECUTE format(
      'CREATE ROLE postren_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS PASSWORD %L',
      v_app_pass
    );
  ELSE
    EXECUTE format(
      'ALTER ROLE postren_app WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS PASSWORD %L',
      v_app_pass
    );
  END IF;

  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'postren_platform_admin') THEN
    EXECUTE format(
      'CREATE ROLE postren_platform_admin LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE BYPASSRLS PASSWORD %L',
      v_platform_pass
    );
  ELSE
    EXECUTE format(
      'ALTER ROLE postren_platform_admin WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE BYPASSRLS PASSWORD %L',
      v_platform_pass
    );
  END IF;

  EXECUTE 'GRANT USAGE ON SCHEMA public TO postren_app';
  EXECUTE format(
    'ALTER DEFAULT PRIVILEGES FOR ROLE %I IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO postren_app',
    v_owner
  );
  EXECUTE format(
    'ALTER DEFAULT PRIVILEGES FOR ROLE %I IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO postren_app',
    v_owner
  );

  EXECUTE 'GRANT USAGE ON SCHEMA public TO postren_platform_admin';
  EXECUTE format(
    'ALTER DEFAULT PRIVILEGES FOR ROLE %I IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO postren_platform_admin',
    v_owner
  );
  EXECUTE format(
    'ALTER DEFAULT PRIVILEGES FOR ROLE %I IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO postren_platform_admin',
    v_owner
  );

  -- Apply least-privilege grants/revokes if tables already exist on re-run.
  EXECUTE 'GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO postren_app';
  EXECUTE 'GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO postren_app';
  EXECUTE 'GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO postren_platform_admin';
  EXECUTE 'GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO postren_platform_admin';

  IF to_regclass('public.audit_log') IS NOT NULL THEN
    REVOKE UPDATE, DELETE ON public.audit_log FROM postren_app;
  END IF;
  IF to_regclass('public.payment_ledger') IS NOT NULL THEN
    REVOKE UPDATE, DELETE ON public.payment_ledger FROM postren_app;
  END IF;
  IF to_regclass('public.consent') IS NOT NULL THEN
    REVOKE UPDATE, DELETE ON public.consent FROM postren_app;
  END IF;
  IF to_regclass('public.schema_migrations') IS NOT NULL THEN
    REVOKE ALL ON public.schema_migrations FROM postren_app;
    REVOKE ALL ON public.schema_migrations FROM postren_platform_admin;
  END IF;
END;
$$;
EOSQL
