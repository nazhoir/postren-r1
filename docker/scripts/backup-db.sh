#!/usr/bin/env bash
# Automated encrypted daily PostgreSQL backup to S3/R2 for Postren.
#
# Usage (host cron, e.g. daily 02:00 WIB / 19:00 UTC):
#   0 19 * * * /opt/postren/docker/scripts/backup-db.sh >> /var/log/postren-backup.log 2>&1
#
# Required environment variables:
#   BACKUP_AGE_RECIPIENT   - age public key (age1...) used to encrypt backups
#                            (or set BACKUP_ENCRYPTION_TOOL=gpg and BACKUP_GPG_RECIPIENT)
#   S3_BUCKET              - Target S3/R2 bucket name
#   S3_ENDPOINT            - S3/R2 endpoint URL (e.g. https://<account>.r2.cloudflarestorage.com)
#   AWS_ACCESS_KEY_ID      - Or S3_ACCESS_KEY (automatically mapped)
#   AWS_SECRET_ACCESS_KEY  - Or S3_SECRET_KEY (automatically mapped)
#   POSTGRES_USER          - Database superuser/dump role (default: postgres)
#   POSTGRES_DB            - Database name (default: postren)
#
# Optional environment variables:
#   BACKUP_VIA_DOCKER      - "true" (default) to dump via `docker compose -f compose.prod.yml exec -T db`
#                            "false" to use host `pg_dump` with DATABASE_URL / PG* env vars
#   COMPOSE_FILE           - Compose file path when BACKUP_VIA_DOCKER=true (default: compose.prod.yml)
#   BACKUP_PREFIX          - Remote key prefix (default: postgres/daily)
#   BACKUP_RETENTION_DAYS  - Retention window in days (default: 30)
#   BACKUP_UPLOAD_TOOL     - "aws" (default) or "rclone" (requires RCLONE_REMOTE)
#   BACKUP_ENCRYPTION_TOOL - "age" (default) or "gpg"
#
# ==============================================================================
# RESTORE PROCEDURE (verify on a staging instance before touching production)
# ==============================================================================
# 1. Download the encrypted backup and its SHA-256 checksum from S3/R2:
#      aws s3 cp --endpoint-url "$S3_ENDPOINT" \
#        "s3://${S3_BUCKET}/postgres/daily/postren_YYYYMMDDTHHMMSSZ.dump.age" .
#      aws s3 cp --endpoint-url "$S3_ENDPOINT" \
#        "s3://${S3_BUCKET}/postgres/daily/postren_YYYYMMDDTHHMMSSZ.dump.age.sha256" .
#
# 2. Verify archive integrity before decryption:
#      sha256sum -c postren_YYYYMMDDTHHMMSSZ.dump.age.sha256
#
# 3. Decrypt using the offline age private key (NEVER store key.txt on the VPS):
#      age -d -i /path/to/offline-backup-key.txt \
#        -o postren_restore.dump postren_YYYYMMDDTHHMMSSZ.dump.age
#
# 4. Restore into PostgreSQL (replace target DB URL/container carefully):
#      docker compose -f compose.prod.yml exec -T db \
#        pg_restore --clean --if-exists --no-owner --no-acl \
#        -U "${POSTGRES_USER}" -d "${POSTGRES_DB}" < postren_restore.dump
#
# 5. Shred temporary decrypted dump:
#      rm -f postren_restore.dump
# ==============================================================================

set -euo pipefail
umask 077

BACKUP_VIA_DOCKER="${BACKUP_VIA_DOCKER:-true}"
COMPOSE_FILE="${COMPOSE_FILE:-compose.prod.yml}"
POSTGRES_USER="${POSTGRES_USER:-postgres}"
POSTGRES_DB="${POSTGRES_DB:-postren}"
BACKUP_PREFIX="${BACKUP_PREFIX:-postgres/daily}"
BACKUP_RETENTION_DAYS="${BACKUP_RETENTION_DAYS:-30}"
BACKUP_UPLOAD_TOOL="${BACKUP_UPLOAD_TOOL:-aws}"
BACKUP_ENCRYPTION_TOOL="${BACKUP_ENCRYPTION_TOOL:-age}"

export AWS_ACCESS_KEY_ID="${AWS_ACCESS_KEY_ID:-${S3_ACCESS_KEY:-}}"
export AWS_SECRET_ACCESS_KEY="${AWS_SECRET_ACCESS_KEY:-${S3_SECRET_KEY:-}}"
export AWS_DEFAULT_REGION="${AWS_DEFAULT_REGION:-${S3_REGION:-auto}}"

: "${S3_BUCKET:?S3_BUCKET is required}"

TIMESTAMP="$(date -u +%Y%m%dT%H%M%SZ)"
WORKDIR="$(mktemp -d -t postren-backup-XXXXXX)"
cleanup() {
  rm -rf "$WORKDIR"
}
trap cleanup EXIT

RAW_DUMP="${WORKDIR}/${POSTGRES_DB}_${TIMESTAMP}.dump"

echo "[$(date -u +%FT%TZ)] Starting PostgreSQL dump for database '${POSTGRES_DB}'..."
if [[ "$BACKUP_VIA_DOCKER" == "true" ]]; then
  docker compose -f "$COMPOSE_FILE" exec -T db \
    pg_dump -Fc --no-owner --no-acl -U "$POSTGRES_USER" -d "$POSTGRES_DB" > "$RAW_DUMP"
else
  : "${DATABASE_URL:?DATABASE_URL is required when BACKUP_VIA_DOCKER=false}"
  pg_dump -Fc --no-owner --no-acl "$DATABASE_URL" > "$RAW_DUMP"
fi

if [[ ! -s "$RAW_DUMP" ]]; then
  echo "ERROR: pg_dump produced an empty archive" >&2
  exit 1
fi

case "$BACKUP_ENCRYPTION_TOOL" in
  age)
    : "${BACKUP_AGE_RECIPIENT:?BACKUP_AGE_RECIPIENT is required for age encryption}"
    ENC_FILE="${RAW_DUMP}.age"
    age -r "$BACKUP_AGE_RECIPIENT" -o "$ENC_FILE" "$RAW_DUMP"
    ;;
  gpg)
    : "${BACKUP_GPG_RECIPIENT:?BACKUP_GPG_RECIPIENT is required for gpg encryption}"
    ENC_FILE="${RAW_DUMP}.gpg"
    gpg --batch --yes --trust-model always --encrypt --recipient "$BACKUP_GPG_RECIPIENT" \
      --output "$ENC_FILE" "$RAW_DUMP"
    ;;
  *)
    echo "ERROR: unsupported BACKUP_ENCRYPTION_TOOL '${BACKUP_ENCRYPTION_TOOL}' (use 'age' or 'gpg')" >&2
    exit 1
    ;;
esac

rm -f "$RAW_DUMP"

BASENAME="$(basename "$ENC_FILE")"
CHECKSUM_FILE="${ENC_FILE}.sha256"
(cd "$WORKDIR" && sha256sum "$BASENAME" > "${BASENAME}.sha256")
(cd "$WORKDIR" && sha256sum -c "${BASENAME}.sha256")

REMOTE_BASE="${BACKUP_PREFIX}/${BASENAME}"
echo "[$(date -u +%FT%TZ)] Uploading ${BASENAME} and checksum to bucket '${S3_BUCKET}'..."

case "$BACKUP_UPLOAD_TOOL" in
  aws)
    AWS_ARGS=()
    if [[ -n "${S3_ENDPOINT:-}" ]]; then
      AWS_ARGS+=(--endpoint-url "$S3_ENDPOINT")
    fi
    aws "${AWS_ARGS[@]}" s3 cp "$ENC_FILE" "s3://${S3_BUCKET}/${REMOTE_BASE}" --only-show-errors
    aws "${AWS_ARGS[@]}" s3 cp "$CHECKSUM_FILE" "s3://${S3_BUCKET}/${REMOTE_BASE}.sha256" --only-show-errors

    # Enforce retention window (configure S3/R2 lifecycle rules as defense-in-depth).
    CUTOFF_DATE="$(date -u -d "${BACKUP_RETENTION_DAYS} days ago" +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || date -u -v-"${BACKUP_RETENTION_DAYS}"d +%Y-%m-%dT%H:%M:%SZ)"
    aws "${AWS_ARGS[@]}" s3api list-objects-v2 \
      --bucket "$S3_BUCKET" \
      --prefix "${BACKUP_PREFIX}/" \
      --query "Contents[?LastModified<='${CUTOFF_DATE}'].Key" \
      --output text | tr '\t' '\n' | while IFS= read -r old_key; do
        if [[ -n "$old_key" && "$old_key" != "None" ]]; then
          echo "[$(date -u +%FT%TZ)] Pruning expired backup: ${old_key}"
          aws "${AWS_ARGS[@]}" s3 rm "s3://${S3_BUCKET}/${old_key}" --only-show-errors
        fi
      done
    ;;
  rclone)
    : "${RCLONE_REMOTE:?RCLONE_REMOTE is required when BACKUP_UPLOAD_TOOL=rclone}"
    rclone copyto "$ENC_FILE" "${RCLONE_REMOTE}:${S3_BUCKET}/${REMOTE_BASE}"
    rclone copyto "$CHECKSUM_FILE" "${RCLONE_REMOTE}:${S3_BUCKET}/${REMOTE_BASE}.sha256"
    rclone delete --min-age "${BACKUP_RETENTION_DAYS}d" "${RCLONE_REMOTE}:${S3_BUCKET}/${BACKUP_PREFIX}/"
    ;;
  *)
    echo "ERROR: unsupported BACKUP_UPLOAD_TOOL '${BACKUP_UPLOAD_TOOL}' (use 'aws' or 'rclone')" >&2
    exit 1
    ;;
esac

echo "[$(date -u +%FT%TZ)] Backup completed and verified: ${REMOTE_BASE}"
