# Software Architecture Document

- **Produk**: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
- **Versi**: 1.1
- **Tanggal**: 29 November 2026
- **Status**: In Review — v1.1 (Sinkronisasi Remediasi & Keputusan Q1–Q14)
- **Document ID**: ARC-001
- **Owner**: Software Architect
- **Last Updated**: 29 November 2026
- **Objective**: Menetapkan struktur layer, komponen, aliran data, subsistem produksi, inventaris lisensi, dan keputusan arsitektur.
- **Assumptions**: Clean architecture penuh; manual DI; Go `1.27.4`; Fiber v3 (`v3.7.0`); PostgreSQL `17.x` (`pgx/v5` + `golang-migrate`); Caddy reverse proxy wajib; MinIO/S3-R2 file storage; satu binary web + API.
- **Open Questions**: Provider payment/WhatsApp gateway & Dapodik/EMIS (R7), kalibrasi scaling multi-host pasca pilot.
- **Dependencies**: [SRS](SRS.md), PRD, [ADR](adr.md), [ERD](ERD.md), [openapi.yaml](openapi.yaml), DESIGN.md
- **Change History**:
  - `v1.0`, 28 November 2026: Arsitektur awal.
  - `v1.1`, 29 November 2026: Pin PostgreSQL `17.x`, inventaris lisensi dependency, penggantian `swaggo/swag` → OpenAPI 3.0.3 SSOT (`openapi.yaml`), dokumentasi 5 subsistem wajib (S3/MinIO File Storage, In-Process Scheduler + advisory lock, Super Admin `postren_platform_admin` `BYPASSRLS`, Caddy Reverse Proxy wajib + VPS sizing + staging, `/healthz` vs `/readyz` + `pool.Close()`), serta catatan defer `samber/hot`, Google OAuth, dan PWA offline sync ke R2.

---

## 1. Arsitektur Umum

Dependency rule: `domain` tidak bergantung pada layer luar. `application` bergantung pada `domain`. `infrastructure` dan `adapter` bergantung ke dalam (diverifikasi otomatis oleh `packages/archcheck`). Seluruh trafik publik wajib masuk melalui **Caddy Reverse Proxy** (terminasi TLS 1.2+ dan wildcard subdomain) menuju satu binary **Fiber v3** yang melayani Web UI (`templ` + self-hosted HTMX v2) dan REST API (`/api/v1`, kontrak OpenAPI 3.0.3 SSOT).

```mermaid
flowchart TD
  Client["Browser / API Client"] --> Caddy["Caddy Reverse Proxy (TLS 1.2+, *.domain)"]
  Caddy --> Adapter["Adapter Layer: Fiber v3 (Middleware -> Templ Web UI & REST API /api/v1)"]
  Adapter --> App["Application Layer: Use Cases, Ports In/Out, DTO (validator/v10), Tx Boundary"]
  App --> Domain["Domain Layer: Entities, Value Objects, Events, Repository Ports"]
  Infra["Infrastructure Layer: pgx/v5 + RLS, S3/MinIO Storage, Outbox Worker, Scheduler, SMTP"] --> App
  Infra --> DB[("PostgreSQL 17.x + RLS")]
  Infra --> Storage[("MinIO / S3-R2 Object Storage")]
  Infra --> Ext["External: SMTP, Webhook Consumers (Anti-SSRF), Turnstile, Gateways R7"]
```

---

## 2. Struktur Package Target

```text
apps/web/main.go                entry point aplikasi web + API (Fiber v3 — migrasi selesai)
apps/web/pages/                 halaman templ SSR
apps/web/components/            blok UI spesifik app
apps/web/assets/                aset statis, CSS Tailwind v4.3.3, HTMX v2 self-hosted, SW (R2/R5)
packages/
  domain/
    tenant/                     entity, value object, repository port
    academic/
    student/
    finance/
    dormitory/
    identity/
    shared/                     errors, events, ids (UUIDv7)
  application/
    port/in/                    use case interfaces per fitur
    port/out/                   repository, storage & gateway interfaces
    service/                    application services, transaction boundary
    dto/                        request/response DTO (validasi validator/v10)
  infrastructure/
    persistence/postgres/       pgx/v5 (pgxpool + RowToStructByName) adapters, RLS SetTenant, advisory lock
    storage/s3/                 adapter berkas objek MinIO / S3-R2 (validasi MIME + magic bytes)
    scheduler/                  in-process scheduler berkoordinasi PostgreSQL advisory lock
    worker/                     OutboxWorker + webhook HTTP client dengan custom DialContext anti-SSRF
    security/                   AES-256-GCM + tenant-scoped blind index HMAC (pii_key_version)
    external/                   smtp, turnstile, payment/whatsapp/dapodik (port + fake R1)
  config/                       env config + fail-fast startup validation (SRS-NFR-016)
  observability/                Fiber v3 middleware: X-Request-ID, slog JSON, /healthz, /readyz
  adapter/
    api/                        REST /api/v1 (kontrak 18 operasi openapi.yaml + contract_test.go)
    webauth/                    session cookie, CSRF double-submit, POST /app/api-tokens
    ratelimit/                  Fiber limiter per IP dan per token
    tenant/                     subdomain resolver -> foundation_id
    captcha/                    Cloudflare Turnstile verifier
  archcheck/                    stdlib import-boundary checker + tests
  ui/                           component library shadcn-templ v2
migrations/                     DDL PostgreSQL 17.x (golang-migrate; PL-037 + review DBA manusia)
```

Catatan:
- Keputusan user: aplikasi tetap berada di `apps/*` (tanpa `cmd/`) dan layer bersama di `packages/` (tanpa `internal/`).
- `samber/hot` (in-memory cache), Google OAuth, dan PWA offline sync (Service Worker + IndexedDB + Web Crypto) **ditunda ke R2/R5** agar R1 tetap ramping dan stabil.

---

## 3. Tanggung Jawab Layer

| Layer | Tanggung jawab | Dilarang |
|---|---|---|
| Domain | Entity, value object, aturan bisnis, domain event, repository port | Import framework, HTTP, SQL, struct DB |
| Application | Orkestrasi use case, transaksi, DTO (`validator/v10`), port in/out | Business rule substantif di service, detail HTTP/Fiber |
| Infrastructure | Adapter `pgx/v5`, S3/MinIO, SMTP, Turnstile, OutboxWorker, Scheduler, PII crypto | Business rule domain, DTO API di repository |
| Adapter | HTTP handler Fiber v3, `templ`, REST `/api/v1`, middleware auth/CSRF/RBAC/rate-limit | Query SQL langsung, aturan domain |

---

## 4. Komponen Utama

| Komponen | Layer | Fungsi |
|---|---|---|
| IdentityModule | domain + application | NIY, klaim akun, consent UU PDP, session hash SHA-256, hak peran+jabatan |
| TenantResolver | adapter | Ekstrak subdomain dari host HTTP → `foundation_id` (tidak pernah dari body klien) |
| PermissionEvaluator | domain | Evaluasi peran + `position_permission`: deny-overrides lalu cakupan paling sempit |
| TransactionManager | application | Boundary transaksi atomik (`pgx.Tx`) untuk keuangan, mutasi, dan penulisan `outbox_event` |
| PostgresRepository | infrastructure | Query parameterized `pgx/v5` (`pgxpool` + `RowToStructByName`), `SetTenant` (`app.foundation_id`) |
| ObjectStorageAdapter | infrastructure | Simpan/ambil berkas pada MinIO/S3-R2 dengan prefix `{foundation_id}/{category}/{uuid}` |
| TemplRenderer | adapter | Render `templ` ke `c.Response().BodyWriter()` Fiber v3 + HTMX v2 self-hosted |
| APIHandler | adapter | 18 operasi kontrak OpenAPI 3.0.3 (`openapi.yaml`), `validator/v10`, idempotency PostgreSQL |
| OutboxWorker | infrastructure | Poll `outbox_event`, kirim email SMTP & webhook (HMAC + anti-SSRF `DialContext`), retry backoff |
| InProcessScheduler | infrastructure | Eksekusi job berkala dengan `pg_try_advisory_lock` (cleanup retensi, pengingat jatuh tempo) |

---

## 5. Subsistem Produksi Kunci (R1.1)

### 5.1 Penyimpanan Berkas Objek (MinIO / S3-R2) — ADR-017
- Seluruh unggahan berkas (foto siswa, berkas PPDB akta/KK/rapor, bukti transfer pembayaran, arsip surat) disimpan di object storage S3-compatible (**MinIO** untuk self-hosted/staging atau **Cloudflare R2** untuk produksi).
- **Skema Path**: `{foundation_id}/{category}/{uuid}` (mis. `0195c8b7-.../ppdb/0195c8b9-...`). Nama file asli user tidak pernah dipakai sebagai path storage.
- **Validasi Keamanan**: pemeriksaan ekstensi + `Content-Type` **dan** inspeksi **magic bytes** (`http.DetectContentType` / signature header PDF/JPEG/PNG/WEBP) pada sisi server; menolak executable/HTML/SVG.
- **Batas Ukuran**: foto/avatar ≤ 2 MB, bukti bayar & berkas PPDB ≤ 5 MB, impor CSV/Excel ≤ 10 MB.
- **Akses Unduhan**: bucket bersifat **private** 100%; klien mengunduh melalui endpoint terautentikasi aplikasi yang memverifikasi `foundation_id` + RBAC sebelum melakukan streaming atau menerbitkan presigned URL berumur singkat (≤ 5 menit).

### 5.2 In-Process Scheduler & PostgreSQL Advisory Lock — ADR-018
- Pekerjaan terjadwal R1 berjalan di dalam binary utama (goroutine terkendali `context.Context`) tanpa daemon cron eksternal terpisah:
  - Pembersihan `idempotency_key` kedaluwarsa (> 24 jam) dan `session`/`verification` kedaluwarsa.
  - Pembersihan `outbox_event` sesuai retensi Q3 (30 hari sukses, 90 hari dead-letter) via penghapusan partisi / prosedur retensi.
  - Penandaan `invoice.status = 'overdue'` harian dan pengingat jatuh tempo.
- Setiap job mengakuisisi **`pg_try_advisory_lock(<job_key>)`** di PostgreSQL sebelum berjalan, sehingga aman terhadap tumpang-tindih saat rolling restart atau ekspansi multi-replica.

### 5.3 Akses Super Admin Platform & Isolasi RLS — ADR-019
- Aplikasi standar berjalan menggunakan PostgreSQL role non-superuser **`postren_app`** (tanpa `BYPASSRLS`), sehingga seluruh 20+ tabel tenant-scoped tunduk pada `FORCE ROW LEVEL SECURITY` dengan GUC `app.foundation_id`.
- Operasi lintas-yayasan milik Super Admin Platform (registrasi `foundation`, manajemen langganan SaaS, dukungan operasional terotorisasi) menggunakan koneksi pool terpisah (`PLATFORM_DATABASE_URL`) dengan role khusus **`postren_platform_admin`** yang memiliki hak `BYPASSRLS` terbatas hanya pada tabel yang diperlukan.
- Setiap aksi Super Admin Platform (termasuk `impersonated_by` pada `session`) **wajib** memiliki MFA/izin platform eksplisit dan mencatat entri permanen ke `audit_log` dengan `actor_id` dan `reason`.

### 5.4 Reverse Proxy Wajib (Caddy), Sizing VPS, dan Lingkungan Staging — ADR-020
- **Caddy Reverse Proxy (Wajib — bukan opsional)**: seluruh deployment staging dan produksi wajib menempatkan Caddy 2.x di depan container aplikasi untuk:
  - Terminasi **TLS 1.2+** otomatis (Let's Encrypt / ACME DNS-01 untuk wildcard `*.{domain}`).
  - Penerusan header terpercaya `X-Forwarded-For`, `X-Forwarded-Proto`, dan `Host` (Fiber v3 dikonfigurasi dengan `TrustProxy: true` hanya dari subnet bridge Docker Caddy).
  - Security headers standar (`Strict-Transport-Security`, `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin`, `Content-Security-Policy`).
- **Baseline Sizing VPS Produksi Pilot** (target `SRS-NFR-001`: 200 CCU / 50 RPS, < 5 yayasan, < 5.000 siswa):
  - **4 vCPU / 8 GB RAM / 100 GB NVMe SSD** (Docker Compose: Caddy + Postren App + PostgreSQL `17.x` + MinIO lokal jika tidak memakai Cloudflare R2).
  - Alokasi awal: PostgreSQL `shared_buffers = 2GB`, `effective_cache_size = 5GB`, `pgxpool` max connections = `25` (app) + `5` (platform).
- **Lingkungan Deployment**:
  1. `development` (lokal, `compose.yml` + PostgreSQL 17.x + MinIO dev).
  2. **`staging`** (VPS/instance terpisah dengan subdomain `*.staging.{domain}`, konfigurasi TLS Caddy & `compose.prod.yml` identik produksi, data sintetis tanpa PII nyata; wajib lolos smoke test & drill migrasi sebelum rilis produksi).
  3. `production` (`compose.prod.yml`, backup harian terenkripsi ke S3/R2).

### 5.5 Probe `/healthz` vs `/readyz` & Graceful Shutdown — ADR-010
- `GET /healthz`: **liveness probe** publik tanpa cek DB (`200 { status: "ok", request_id }`).
- `GET /readyz`: **readiness probe** publik yang menjalankan `pgxpool.Ping` dengan timeout **2 detik** dan melaporkan statistik pool `{ open, idle, in_use }`. Mengembalikan `200` bila DB sehat atau `503 SERVICE_UNAVAILABLE` bila gagal/timeout; menjadi indikator resmi SLA 99,5% (`SRS-NFR-002`).
- **Urutan Graceful Shutdown** saat `SIGTERM` / `SIGINT`:
  1. Tandai readiness tidak siap agar reverse proxy berhenti mengirim trafik baru.
  2. Panggil `app.ShutdownWithTimeout(10 * time.Second)` untuk menyelesaikan request HTTP yang sedang berjalan.
  3. Batalkan konteks `OutboxWorker` dan `InProcessScheduler`, tunggu goroutine selesai (`sync.WaitGroup` dengan batas timeout).
  4. Panggil **`pool.Close()`** (dan `platformPool.Close()` bila aktif) agar seluruh koneksi PostgreSQL tertutup bersih sebelum proses keluar.

---

## 6. Aliran Data Utama

1. Browser/API client mengirim request HTTPS ke **Caddy Reverse Proxy**.
2. Caddy meneruskan request ke Fiber v3 melalui **Middleware**: `X-Request-ID`, `slog` JSON, rate limiter, tenant resolver (`Host` → `foundation_id`), autentikasi (Session Cookie + CSRF untuk web; `RejectCookie` + Bearer token SHA-256 untuk `/api/v1`), dan RBAC.
3. Adapter memvalidasi DTO (`validator/v10` untuk API; form validator untuk web) dan memanggil `port/in`.
4. Application service menjalankan use case dalam boundary transaksi PostgreSQL (`SetTenant` → `SET LOCAL app.foundation_id`).
5. Domain entity menegakkan invariant dan menghasilkan domain event.
6. Infrastructure adapter menulis/membaca data via `pgx/v5` parameterized SQL dan menyisipkan `outbox_event` pada transaksi yang sama.
7. `OutboxWorker` secara asinkron membaca `outbox_event` dari PostgreSQL lalu mengirim email SMTP atau webhook HTTPS (dengan validasi anti-SSRF `DialContext`).
8. Adapter mengembalikan HTML (`templ`) atau JSON (`request_id` wajib) ke klien.

---

## 7. Konkurensi, Konsistensi, dan Error Handling

- `context.Context` wajib diteruskan ke seluruh operasi DB, object storage, dan HTTP keluar.
- Transaksi DB eksplisit untuk multi-write; `SELECT ... FOR UPDATE` pada mutasi saldo/tagihan/kuota.
- Idempotency key persisten di tabel PostgreSQL `idempotency_key` untuk `POST /api/v1/payments` dan `POST /api/v1/payments/{id}/refund`.
- Pemetaan error: `pgx.ErrNoRows` → `404 NOT_FOUND`, unique/check violation → `409 CONFLICT` / `422 UNPROCESSABLE_ENTITY`, context timeout → `408 TIMEOUT`, DB unavailable → `503 SERVICE_UNAVAILABLE`.

---

## 8. Inventaris Lisensi Dependency (Go, Build & Runtime)

Seluruh dependency inti diverifikasi kompatibel secara komersial untuk deployment SaaS tanpa kewajiban copyleft pada kode aplikasi:

| Komponen / Paket | Versi Terkunci | Kategori | Lisensi | Catatan Kepatuhan |
|---|---|---|---|---|
| Go toolchain | `1.27.4` | Runtime | BSD-3-Clause | Aman |
| `github.com/gofiber/fiber/v3` | `v3.7.0` | Direct Go (`go.mod`) | MIT | Aman |
| `github.com/jackc/pgx/v5` | `v5.13.0` | Direct Go (`go.mod`) | MIT | Aman |
| `github.com/a-h/templ` | `v0.3.1118` | Direct Go + Tool | MIT | Aman |
| `github.com/axadrn/shadcn-templ/v2` | `v2.0.1` | Direct Go + Tool | MIT | Aman |
| `github.com/Oudwins/tailwind-merge-go` | `v0.2.2` | Direct Go (`go.mod`) | MIT | Aman |
| `github.com/google/uuid` | `v1.6.0` | Direct Go (`go.mod`) | BSD-3-Clause | Aman |
| `golang.org/x/crypto` | `v0.58.0` | Direct Go (`go.mod`) | BSD-3-Clause | Aman |
| `github.com/go-playground/validator/v10` | `v10.x` (R1) | Planned Direct Go | MIT | Aman |
| `github.com/stretchr/testify` | `v1.12.1` | Test Go (`go.mod`) | MIT | Aman |
| `github.com/testcontainers/testcontainers-go` | `v0.39.0` | Test Go (`go.mod`) | MIT | Aman |
| `golang-migrate` CLI | `v4.x` | Migration CLI | MIT | Aman |
| `tailwindcss` CLI | `v4.3.3` | Build Tool | MIT | Aman |
| `htmx` (self-hosted asset) | `v2.x` stable | Frontend Asset | 0BSD (BSD-0-Clause) | Aman, tanpa CDN |
| `go-task/task` | `v3.52.0` | Dev/CI Task Runner | MIT | Aman |
| PostgreSQL | `17.x` | Database Runtime | PostgreSQL License | Permisif (MIT/BSD-like) |
| Caddy | `2.x` | Reverse Proxy | Apache-2.0 | Aman |
| S3 Client (`minio-go/v7` / `aws-sdk-go-v2`) | latest stable | Storage Client Go | Apache-2.0 | Aman (lihat catatan MinIO server di bawah) |
| Trivy / `govulncheck` | CI latest / `v1.10.0` | Security CI Tools | Apache-2.0 / BSD-3-Clause | Aman |

> **Catatan Lisensi Object Storage**: Client library S3 (`minio-go/v7` / `aws-sdk-go-v2`) berlisensi **Apache-2.0**. Jika menjalankan server MinIO self-hosted (AGPLv3) sebagai container terpisah tanpa modifikasi source MinIO, pastikan evaluasi kepatuhan AGPLv3 atau gunakan layanan terkelola **Cloudflare R2 / AWS S3** pada produksi.

---

## 9. Diagram Fisik & Traceability

- Diagram arsitektur logis dapat diedit di [architecture.drawio](architecture.drawio) (telah diperbarui mencakup Caddy, Fiber v3 middleware, `pgx/v5 + RLS`, S3/MinIO, dan aliran `outbox_event` via PostgreSQL).
- Traceability: [SRS](SRS.md), [ERD](ERD.md), [Schema Review R1.1](schema-review-R1.1.md), [ADR](adr.md), [API Documentation](API-Documentation.md), dan [Runbook](runbook.md).
