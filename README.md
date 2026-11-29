# Postren

## Local development

```sh
cp .env.example .env
task dev          # web + hot reload di http://127.0.0.1:8090, proxy templ di 7331
task build        # build produksi
go test ./...
```

Butuh Go `1.27.4`, `task` (`v3.52.0`), `templ`, `tailwindcss` (`v4.3.3`), dan Docker. Untuk pengecekan lokal setara CI, pasang juga `golangci-lint` (`v2.15+`) dan `gitleaks`.

## Development vs Production Compose

### 1. Development (`compose.yml`)

Stack lokal menjalankan `APP_ENV=development` dan mengikat seluruh port host ke `127.0.0.1` agar tidak terekspos ke jaringan LAN:

| Service | Host Port (`127.0.0.1`) | Fungsi |
| --- | --- | --- |
| `app` | `127.0.0.1:8090` | Web & API Postren (`healthcheck` `/readyz`) |
| `db` | `127.0.0.1:5434` | PostgreSQL 17 (`postgres:17-alpine`, volume `db-data`) |
| `mailpit` | `127.0.0.1:1026` (SMTP), `127.0.0.1:8026` (Web UI) | Relay email OTP lokal (PL-045) |
| `minio` | `127.0.0.1:9000` (S3 API), `127.0.0.1:9001` (Console) | Object storage S3-compatible lokal (Q10) |

Port host disesuaikan agar tidak bentrok dengan proyek lain (`.env.example` mengarah ke Postgres port `5434`, Mailpit `1026`, dan MinIO `9000`).

### 2. Production Pilot (`compose.prod.yml`)

Stack produksi pilot (Q11, target VPS 4 vCPU / 8 GB RAM) dipisah dari dev:

- **`caddy`** (`caddy:2.9-alpine` + `docker/caddy/Caddyfile`): reverse proxy wajib dengan TLS 1.2+, dukungan wildcard subdomain `*.{$APP_DOMAIN}` dan `{$APP_DOMAIN}`, serta header keamanan (`Strict-Transport-Security`, `X-Content-Type-Options`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`). Hanya `caddy` yang membuka port `80` dan `443`.
- **`app`**: berjalan non-root (`10001:10001`), `read_only: true`, `tmpfs: [/tmp]`, `cap_drop: [ALL]`, `security_opt: [no-new-privileges:true]`, `APP_ENV=production`, koneksi DB `sslmode=verify-full`, batas resource (`1.5` CPU / `2G` RAM), dan rotasi log `json-file` (`20m` x `5`).
- **`db`** (`postgres:17-alpine`): berada di jaringan Docker `internal: true` tanpa port host terbuka, TLS aktif (`TLSv1.2+`), batas resource (`2.0` CPU / `4G` RAM).
- **Tanpa Mailpit & tanpa MinIO**: produksi wajib memakai relay SMTP nyata (`SMTP_*`) dan object storage eksternal S3/Cloudflare R2 (`S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_REGION`).

## Health Probes: `/healthz` vs `/readyz`

- **`GET /healthz` (Liveness)**: mengecek proses HTTP masih hidup (dipakai `Dockerfile` `HEALTHCHECK`). Tidak memicu ketergantungan eksternal agar container tidak di-restart berantai saat gangguan jaringan singkat.
- **`GET /readyz` (Readiness)**: memverifikasi aplikasi siap menerima trafik termasuk konektivitas database (dipakai `compose.yml`, `compose.prod.yml`, dan upstream healthcheck Caddy).

## Database, Peran & Migrasi

Desain skema R1 disetujui di `docs/technical/schema-review-R1.md`. File DDL/migration ditulis AI **strict** dari Q1–Q7 dan wajib direview manusia sebelum dijalankan (PL-037), diletakkan di `migrations/` sebagai `<versi>_<nama>.up.sql` dan `<versi>_<nama>.down.sql`. Semua data uji berasal dari seed deterministik di `tests/fixtures/seed.sql`.

1. `cp .env.example .env`, lalu isi kredensial database (`POSTGRES_*`, `DATABASE_URL` port `5434`), `SESSION_SECRET`, `ENCRYPTION_KEY`, dan `BLIND_INDEX_KEY`.
2. `docker compose config` untuk memvalidasi konfigurasi.
3. `docker compose up -d db mailpit minio` untuk menyalakan dependensi lokal.
4. `task migrate:up` (atau `docker compose --profile migrate run --rm migrate`) untuk menjalankan `golang-migrate up` setelah DDL direview.
5. `task seed` untuk memuat `tests/fixtures/seed.sql`.
6. `docker compose up -d app` untuk menyalakan aplikasi.
7. `docker compose down` menghentikan service tanpa menghapus data. Gunakan `docker compose down -v` hanya jika volume ingin dihapus.

### Pemisahan Peran Database (`postren_app` vs `postren_platform_admin`)

- **`postren_app`** (`DATABASE_URL`): akun non-superuser untuk seluruh permintaan tenant. Superuser melewati RLS meski `FORCE ROW LEVEL SECURITY` aktif, sehingga aplikasi tidak boleh terhubung sebagai `POSTGRES_USER`.
- **`postren_platform_admin`** (`PLATFORM_DATABASE_URL`): akun terpisah berizin terkontrol untuk operasi lintas-tenant level platform (mis. provisioning yayasan / audit platform), terisolasi dari pool `postren_app`.

Peran awal dibuat otomatis oleh `docker/db/init/` saat volume DB pertama kali diinisialisasi; untuk volume yang sudah ada, jalankan skrip SQL secara manual lewat `psql`.

`ENCRYPTION_KEY` dan `BLIND_INDEX_KEY` adalah base64 dari dua kunci 32-byte berbeda untuk NIK/KK (AES-256-GCM + blind index). Jangan memakai kunci contoh di produksi dan jangan menaruhnya di repo.

## Backup Terenkripsi (`docker/scripts/backup-db.sh`)

Backup harian produksi dijalankan lewat cron host dengan `task backup:db` atau `docker/scripts/backup-db.sh`:

- Menjalankan `pg_dump -Fc`, mengenkripsi arsip dengan kunci publik `age` (`BACKUP_AGE_RECIPIENT`, atau `gpg` opsional), membuat dan memverifikasi checksum `.sha256`, lalu mengunggah ke S3/R2 dengan retensi 30 hari.
- Kunci privat dekripsi **tidak boleh** disimpan di VPS; prosedur pemulihan langkah demi langkah terdokumentasi di header `docker/scripts/backup-db.sh`.

## CI Quality Gates & Release

Workflow `.github/workflows/ci.yml` mem-pin seluruh GitHub Actions ke commit SHA penuh dan menegakkan gate berikut:

- **Build, Lint & SAST**: `go mod verify`, `go mod tidy` diff check, `go build ./...`, `go vet ./...`, dan `golangci-lint` (`.golangci.yml`, mencakup `gosec`, `staticcheck`, `revive`, `errcheck`, `govet`, `ineffassign`, `unused`, `misspell`).
- **Tests & Phased Coverage (Q12)**: `go test -v -race -count=1 -coverprofile=coverage.out ./...` dengan ringkasan cakupan `total`, `packages/domain`, dan `packages/application` yang dapat dikunci via repo variable `MIN_TOTAL_COV` dan `MIN_DOMAIN_COV`.
- **Invariants**: batas impor arsitektur (`packages/archcheck`), aksesibilitas prototipe (`tests/a11y`), dan kesesuaian kontrak OpenAPI (`TestContract`).
- **Security**: `gitleaks` pada riwayat penuh dan `govulncheck@v1.10.0`.
- **Migrations & Seed**: PostgreSQL 17 service container menguji `migrate up -> down -all -> up` serta memuat `tests/fixtures/seed.sql` dua kali untuk membuktikan idempotensi.
- **Container Hard Gate**: satu kali build BuildKit (GHA cache) dilanjutkan pemindaian **Trivy** (`CRITICAL,HIGH`, `ignore-unfixed: true`, `exit-code: 1`).
- **Release (`.github/workflows/release.yml`)**: berjalan pada tag semver `v*.*.*`, menjalankan Trivy hard gate sebelum push ke GHCR, dan menghasilkan artefak SPDX SBOM.

## Tugas Umum (`Taskfile.yml`)

- `task check:lint` — jalankan `golangci-lint`
- `task check:cover` — tes race + ringkasan coverage total/domain/application
- `task check:imports` / `task check:a11y` / `task check:contract` — cek arsitektur, a11y, kontrak OpenAPI
- `task check:secrets` — pindai rahasia dengan `gitleaks` (fallback `git grep`/`git log` bila belum terpasang)
- `task migrate:up` / `task migrate:down` / `task seed` — manajemen skema & seed lokal
- `task backup:db` — jalankan skrip backup terenkripsi

## Smoke check (TASK-045)

Urutan verifikasi lokal:

1. `task build` → sukses (tailwindcss, shadcn-templ bundle, templ generate, `go build -o bin/app .`).
2. `docker compose up -d db mailpit minio && task migrate:up && task seed && docker compose up -d --build app` → seluruh service healthy.
3. `curl http://127.0.0.1:8090/healthz` dan `curl http://127.0.0.1:8090/readyz` → 200 OK.
4. `curl -H 'Host: pilot.postren.example' 'http://127.0.0.1:8090/api/v1/students?page_size=2'` → 200 dengan data seed.
5. `go test ./...` → hijau.

Versi terverifikasi: Go `1.27.4`, Task `3.52.0`, Tailwind CSS `4.3.3`, Alpine `3.21`, Postgres `17-alpine`, Caddy `2.9-alpine`, migrate `4.18.3`, Mailpit `1.27`, MinIO `RELEASE.2025-10-15T17-29-55Z`.
