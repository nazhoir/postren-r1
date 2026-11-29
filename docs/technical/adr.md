# Architecture Decision Records (ADR)

- **Produk**: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
- **Versi**: 1.1
- **Tanggal**: 29 November 2026
- **Status**: In Review — v1.1 (Sinkronisasi Remediasi & Keputusan Q1–Q14)
- **Document ID**: ADR-COLLECTION-001
- **Owner**: Software Architect
- **Last Updated**: 29 November 2026
- **Objective**: Mencatat keputusan teknis beserta alasan, alternatif, trade-off, status siklus hidup, dan konsekuensi.
- **Assumptions**: Satu pengembang, satu binary Fiber v3, PostgreSQL `17.x`, Caddy reverse proxy wajib, target skala pilot 200 CCU / 50 RPS.
- **Open Questions**: Provider payment/WhatsApp gateway & Dapodik/EMIS (R7), strategi horizontal scaling pasca pilot.
- **Dependencies**: [SRS](SRS.md), [Software Architecture](Software-Architecture.md), [openapi.yaml](openapi.yaml)
- **Change History**:
  - `v1.0`, 28 November 2026: ADR awal (`ADR-001`–`ADR-012`).
  - `v1.0.1`, 29 November 2026: Penambahan `ADR-013`–`ADR-015` (Fiber v3, library inti, PWA offline).
  - `v1.1`, 29 November 2026: Supersede `ADR-004` (`swaggo/swag` → `ADR-016` OpenAPI 3.0.3 SSOT) dan `ADR-007` (AI-no-DDL → `PL-037`), pembaruan `ADR-005`/`006`/`009`/`010`/`013`/`014`/`015`, pin PostgreSQL `17.x`, serta penambahan `ADR-016`–`ADR-020` (OpenAPI SSOT, S3/MinIO Storage, In-Process Scheduler, Super Admin `BYPASSRLS`, Caddy + VPS Sizing + Staging).

Format: Status, Context, Decision, Alternatives, Rationale, Trade-offs, Consequences.

---

### ADR-001: Clean architecture penuh
- **Status**: Accepted
- **Context**: Sistem memiliki banyak domain dengan aturan bisnis kompleks (poin, tarif berlapis, izin, keuangan) dan harus diuji tanpa framework.
- **Decision**: Empat layer (`domain`, `application`, `infrastructure`, `adapter`) dengan dependency rule ke dalam.
- **Alternatives**: Modular monolith tipis, hexagonal, flat package.
- **Rationale**: Aturan bisnis harus terpisah dari handler HTTP/SQL agar mudah diuji dan diaudit.
- **Trade-offs**: Lebih banyak file dan mapper saat awal; butuh disiplin dependency.
- **Consequences**: Batas import dijaga otomatis oleh `packages/archcheck` (`task check:imports`).

### ADR-002: Manual constructor injection
- **Status**: Accepted
- **Context**: Satu binary, jumlah dependency menengah, satu pengembang.
- **Decision**: Dependency disuntik lewat constructor function eksplisit, tanpa library DI.
- **Alternatives**: `google/wire`, `uber/dig`, `uber/fx`, `samber/do`.
- **Rationale**: Menghindari dependency tambahan dan magic runtime/codegen.
- **Trade-offs**: Wiring manual di `apps/web/main.go` lebih verbose; perlu penamaan `New...` yang konsisten.
- **Consequences**: Setiap service memiliki constructor eksplisit yang mudah diuji dengan fake/stub.

### ADR-003: PostgreSQL 17.x dengan pgx/v5 native (`pgxpool`) dan `golang-migrate`, bukan ORM
- **Status**: Accepted (Updated v1.1 — PostgreSQL `17.x` pinned)
- **Context**: Data relasional multi-tenant dengan transaksi uang, poin, dan PostgreSQL RLS (`SET LOCAL app.foundation_id`).
- **Decision**: Mengunci **PostgreSQL `17.x`**, driver `github.com/jackc/pgx/v5` (`pgxpool` + `pgx.RowToStructByName`), query SQL eksplisit parameterized, dan `golang-migrate` untuk migrasi eksternal.
- **Alternatives**: GORM, ent, `database/sql` + `sqlx`, `sqlc`, `goose`.
- **Rationale**: SQL eksplisit mudah diaudit; `pgx/v5` native lebih cepat dan mendukung fitur Postgres native; versi major PostgreSQL `17.x` dikunci agar lokal, CI, staging, dan produksi identik.
- **Trade-offs**: Mapping struct eksplisit; terikat ke PostgreSQL.
- **Consequences**: Sesuai `PL-037`, DDL diturunkan dari keputusan Q1–Q7 dengan **review DBA manusia wajib sebelum `migrate up`**.

### ADR-004: REST JSON dan code-first `swaggo/swag` di Fiber v3
- **Status**: **Superseded by ADR-016** (29 November 2026)
- **Context**: Awalnya direncanakan memakai `swaggo/swag` (Swagger 2.0) untuk menghasilkan spesifikasi dari anotasi handler.
- **Decision (historis)**: Code-first `swaggo/swag` + Swagger UI internal.
- **Superseded Rationale**: Memelihara dua kontrak (Swagger 2.0 dari `swaggo/swag` dan OpenAPI 3.0.3 di `openapi.yaml`) memicu drift (13 vs 14 vs 18 operasi, ketidaksesuaian enum/envelope). Keputusan Q1–Q14 menetapkan **`docs/technical/openapi.yaml` (OpenAPI 3.0.3)** sebagai Single Source of Truth tunggal; lihat **ADR-016**.

### ADR-005: Session cookie (hash SHA-256) untuk web, opaque Bearer token DB untuk API, dan Argon2id
- **Status**: Accepted (Updated v1.1)
- **Context**: Dua entry point dengan kebutuhan berbeda, ditambah kebutuhan pencabutan instan, rotasi, dan proteksi kebocoran DB.
- **Decision**:
  - Web: session cookie `HttpOnly`/`Secure`/`SameSite=Strict` + CSRF double-submit token; kolom `session.token` disimpan sebagai **SHA-256 hash** di DB (bukan plaintext).
  - API: opaque random Bearer token per `foundation_id` disimpan sebagai SHA-256 hash di `api_token`; prefix `/api/v1/*` **menolak cookie 100%**. Admin Yayasan menerbitkan token dari browser melalui rute web berproteksi CSRF **`POST /app/api-tokens`**, sedangkan `POST /api/v1/auth/token` khusus kredensial mesin/API (tanpa `session_exchange`).
  - Password: `Argon2id` (`golang.org/x/crypto/argon2`) di `account.password`; verifikasi/OTP di `verification` (PL-044); rate limit via Fiber `limiter`.
- **Alternatives**: JWT stateless, `bcrypt`, mengizinkan `session_exchange` di `/api/v1`.
- **Rationale**: Hash SHA-256 pada `session.token` dan `api_token.hash` mencegah pembajakan sesi bila dump DB bocor; pemisahan `/app/api-tokens` menjaga batas CSRF/cookie tetap bersih.
- **Trade-offs**: Lookup DB per request API (optimasi cache `samber/hot` ditunda ke R2).
- **Consequences**: Middleware `RejectCookie` wajib aktif pada seluruh `/api/v1/*`.

### ADR-006: Docker Compose satu host + Caddy wajib untuk Pilot R1
- **Status**: Accepted (Updated v1.1 — lihat juga ADR-020)
- **Context**: Pilot satu hingga lima yayasan (< 5.000 siswa, 200 CCU / 50 RPS) dengan satu pengembang.
- **Decision**: Docker Compose satu host pada VPS minimal **4 vCPU / 8 GB RAM / 100 GB NVMe SSD**, terdiri atas **Caddy 2.x (wajib)** + Postren App + PostgreSQL `17.x` + volume persisten (serta MinIO lokal bila tidak memakai Cloudflare R2), disertai environment **`staging`** terpisah.
- **Alternatives**: Kubernetes, tanpa reverse proxy, serverless.
- **Rationale**: Sederhana secara operasional namun tetap menegakkan TLS 1.2+ otomatis, isolasi jaringan internal, dan alur uji staging sebelum produksi.
- **Trade-offs**: Tidak ada auto-scaling otomatis; rilis memerlukan downtime singkat (rolling restart).
- **Consequences**: `compose.prod.yml`, Caddyfile, backup S3/R2, dan SOP rollback wajib terdokumentasi di [runbook.md](runbook.md).

### ADR-007: ERD logis tanpa DDL buatan AI
- **Status**: **Superseded by PL-037** (29 November 2026)
- **Context**: Awalnya AI dilarang membuat DDL/migration SQL hingga DBA menyusun skema mentah.
- **Decision (historis)**: Hanya ERD logis tanpa migration SQL.
- **Superseded Rationale**: Melalui keputusan `PL-037` dan penandatanganan `schema-review-R1.md` (Q1–Q7), AI menurunkan DDL `golang-migrate` secara ketat dari keputusan arsitektur & DBA (`schema-review-R1.1.md`), dengan **review dan persetujuan DBA manusia tetap wajib sebelum `migrate up`**.

### ADR-008: Context propagation dan transaksi eksplisit
- **Status**: Accepted
- **Context**: Operasi DB dan HTTP harus dapat dibatalkan dan atomik.
- **Decision**: `context.Context` sebagai parameter pertama di semua boundary, transaksi eksplisit `pgx.Tx` untuk multi-write, dan `SELECT ... FOR UPDATE` pada mutasi saldo/kuota.
- **Alternatives**: Tanpa context, transaksi implisit per handler.
- **Rationale**: Mencegah query yatim setelah klien terputus dan mencegah race condition keuangan.
- **Trade-offs**: Service harus mengelola boundary transaksi secara sadar.
- **Consequences**: Timeout menghasilkan `408 TIMEOUT` dan transaksi dibatalkan otomatis.

### ADR-009: Idempotency key persisten di PostgreSQL untuk mutasi uang
- **Status**: Accepted (Updated v1.1)
- **Context**: Request `POST /api/v1/payments` dan `POST /api/v1/payments/{id}/refund` dapat dikirim ulang akibat retry jaringan maupun saat container restart.
- **Decision**: Header `Idempotency-Key` wajib dan disimpan pada tabel PostgreSQL **`idempotency_key`** (tenant-scoped `foundation_id`, menyimpan `request_hash`, `status_code`, `response_body`, TTL 24 jam), menggantikan store in-memory proses lokal.
- **Alternatives**: In-memory map (hilang saat restart), Redis sejak R1.
- **Rationale**: Memastikan mutasi uang tidak pernah terduplikasi melintasi restart proses tanpa menambah dependency Redis di R1.
- **Trade-offs**: Tambahan satu tabel + job cleanup TTL 24 jam di `InProcessScheduler`.
- **Consequences**: Key sama + payload sama memutar ulang respons awal; key sama + payload berbeda → `409 CONFLICT`.

### ADR-010: Observability minimal, pemisahan `/healthz` vs `/readyz`, dan graceful shutdown
- **Status**: Accepted (Updated v1.1)
- **Context**: Pilot membutuhkan sinyal ketersediaan yang jujur (membedakan proses hidup vs DB siap) dan penutupan koneksi DB yang bersih tanpa stack monitoring berat.
- **Decision**:
  - `GET /healthz`: liveness probe publik tanpa cek DB.
  - `GET /readyz`: readiness probe publik menjalankan `pgxpool.Ping` (timeout 2 detik) + mengekspos statistik pool `{ open, idle, in_use }`; mengembalikan `200` atau `503 SERVICE_UNAVAILABLE` (indikator SLA `SRS-NFR-002`).
  - Log terstruktur `log/slog` JSON ke stdout dengan `X-Request-ID` (hanya `method`, `c.Path()` tanpa query, `status`, `duration_ms`, `request_id`).
  - Graceful shutdown wajib menjalankan: stop listener → drain HTTP (≤ 10s) → drain `OutboxWorker` & `InProcessScheduler` → **`pool.Close()`**.
  - Alerting dasar pada kegagalan `/readyz`, 5xx rate tinggi, dan kapasitas disk/DB.
- **Alternatives**: Satu endpoint `/healthz` saja, Prometheus+Grafana+OTel penuh sejak R1.
- **Rationale**: Memenuhi `SRS-NFR-002` dan `SRS-NFR-010` secara akurat dan ringan.
- **Trade-offs**: Distributed tracing penuh ditunda hingga skala menuntutnya.
- **Consequences**: Healthcheck monitoring eksternal dan SLA diarahkan ke `/readyz`, sementara Docker liveness tetap ke `/healthz`.

### ADR-011: Isolasi tenant shared schema dengan PostgreSQL RLS `FORCE`
- **Status**: Accepted
- **Context**: `SRS-NFR-008` menuntut 0 kebocoran lintas yayasan.
- **Decision**: Satu schema bersama dengan kolom `foundation_id` pada semua tabel tenant-scoped, composite FK `(foundation_id, id)` untuk mencegah referensi lintas-tenant di level schema, `ENABLE` + `FORCE ROW LEVEL SECURITY` dengan GUC `app.foundation_id`, serta role aplikasi non-superuser `postren_app`.
- **Alternatives**: Schema per tenant, database per tenant, filter manual tanpa RLS.
- **Rationale**: Memberikan pertahanan berlapis (aplikasi + RLS + composite FK) tanpa kompleksitas migrasi per-tenant.
- **Trade-offs**: Membutuhkan role terpisah (`postren_platform_admin`, lihat ADR-019) untuk operasi lintas-yayasan.
- **Consequences**: Uji isolasi 100 percobaan (`TASK-037`) wajib hijau pada setiap perubahan schema.

### ADR-012: Outbox pattern untuk notifikasi dan webhook + anti-SSRF
- **Status**: Accepted (Updated v1.1)
- **Context**: Email dan pengiriman webhook eksternal dapat gagal atau lambat; selain itu URL webhook yang diinput tenant berisiko SSRF ke jaringan internal/metadata VPS.
- **Decision**:
  - Transaksi bisnis menulis event ke `outbox_event` dalam transaksi yang sama; trigger append-only pada `outbox_event` diperbaiki agar mengizinkan pembaruan kolom status pengiriman (`status`, `attempts`, `last_error`, `next_attempt_at`, `processed_at`) oleh `OutboxWorker` sementara payload/event tetap immutable.
  - `OutboxWorker` mengirim webhook dengan HMAC-SHA256 + timestamp ±5 menit + nonce + rotasi `key_version` (grace window 24 jam) dan menegakkan **anti-SSRF** (HTTPS-only + custom `DialContext` memblokir IP privat/loopback/link-local/metadata).
- **Alternatives**: Kirim sinkron di handler HTTP, message broker eksternal sejak R1.
- **Rationale**: Menjamin keandalan pengiriman tanpa memblokir transaksi utama maupun membuka celah SSRF.
- **Trade-offs**: Memerlukan pengelolaan retensi partisi/cleanup `outbox_event` (30 hari sukses / 90 hari DLQ).
- **Consequences**: Setiap event kanonik (`student.created`, `ppdb.decided`, `payment.recorded`, `attendance.recorded`) dikirim secara idempoten.

### ADR-013: Fiber v3 sebagai web framework tunggal (Migrasi Selesai)
- **Status**: Accepted — **Implemented** (migrasi selesai di `apps/web/main.go` & `packages/observability`)
- **Context**: Sistem memakai satu binary untuk Web UI (`templ` + HTMX) dan REST API (`/api/v1`).
- **Decision**: Menggunakan `github.com/gofiber/fiber/v3` (`v3.7.0`). Komponen `templ` dirender langsung ke `c.Response().BodyWriter()` dengan `Content-Type: text/html; charset=utf-8`, dan `packages/observability` menyediakan middleware Fiber v3 (`c.Path()`, `X-Request-ID`, `Healthz`, `Readyz`).
- **Alternatives**: `net/http` `ServeMux`, Fiber v2, Chi/Echo.
- **Rationale**: Routing, middleware, dan kontrak error seragam dalam satu server.
- **Trade-offs**: Berbasis `fasthttp`, sehingga adapter HTTP mengikuti signature `fiber.Ctx`.
- **Consequences**: Migrasi baseline dari `net/http` ke Fiber v3 telah tuntas pada `apps/web/main.go` dan `packages/observability`.

### ADR-014: Pemilihan library inti, aset self-hosted, dan defer R2
- **Status**: Accepted (Updated v1.1)
- **Context**: Mengunci paket standar R1 serta menunda dependency non-kritis agar permukaan serangan dan beban pemeliharaan minimal.
- **Decision**:
  - **Aktif di R1**: `github.com/go-playground/validator/v10` (validasi DTO API), `github.com/stretchr/testify`, `github.com/testcontainers/testcontainers-go`, Playwright E2E, `packages/config` (stdlib env + fail-fast `SRS-NFR-016`), `log/slog` JSON, `net/http` + `crypto/hmac`, **HTMX v2 stable self-hosted** di `apps/web/assets/` (tanpa CDN publik), Tailwind CSS `v4.3.3`, `shadcn-templ v2`, serta **Trivy** (menggantikan Docker Scout yang butuh lisensi/kredensial) + `govulncheck` di CI.
  - **Ditunda ke R2+**: `github.com/samber/hot` (in-memory cache), **Google OAuth**, PWA offline sync (R2/R5), `github.com/xuri/excelize/v2` & generator PDF (R2/R3).
- **Alternatives**: Mengaktifkan `samber/hot` & Google OAuth di R1, memuat HTMX dari CDN unpkg, tetap memakai Docker Scout advisory.
- **Rationale**: Mengurangi risiko supply-chain CDN, menjaga R1 fokus pada fitur inti, dan menjadikan image scan CI dapat berjalan bebas autentikasi dengan Trivy.
- **Trade-offs**: Lookup API token langsung ke PostgreSQL pada R1 (sangat memadai pada target 50 RPS).
- **Consequences**: Seluruh dependency Go diaudit lisensi (lihat `Software-Architecture.md` §8) dan wajib lolos `govulncheck` di CI.

### ADR-015: PWA offline-first ditunda ke R2/R5 dan kebijakan retensi/enkripsi PII R1
- **Status**: Accepted (Updated v1.1)
- **Context**: `SRS-NFR-007` membutuhkan mode offline untuk lapangan, sementara R1 memprioritaskan stabilitas SSR & kepatuhan UU PDP.
- **Decision**:
  - PWA offline-first (Service Worker + IndexedDB + Web Crypto + sync queue ke `/api/v1`) **ditunda ke R2/R5** khusus modul absensi/nilai/kasir; R1 sepenuhnya SSR `templ` + HTMX v2 self-hosted.
  - PK seluruh entity memakai UUIDv7; master entity memakai soft-delete (`deleted_at`) + partial unique index `WHERE deleted_at IS NULL` + prosedur anonymize/hapus UU PDP.
  - NIK/KK dienkripsi di aplikasi memakai AES-256-GCM + **tenant-scoped blind index HMAC** (`HMAC(key, foundation_id || ":" || normalized_value)`) + kolom `pii_key_version` untuk rotasi kunci tanpa downtime.
  - Retensi: `audit_log` 5 tahun, `outbox_event` 30 hari (sukses) / 90 hari (dead-letter), `consent` akun aktif + 5 tahun, `idempotency_key` 24 jam.
- **Alternatives**: Membangun PWA offline di R1; blind index global lintas-tenant tanpa `foundation_id`.
- **Rationale**: Tenant-scoped blind index mencegah korelasi identitas lintas-yayasan (menutup temuan threat model); menunda PWA menurunkan kompleksitas R1.
- **Trade-offs**: Rotasi kunci PII memerlukan re-hash/re-encrypt bertahap berbasis `pii_key_version`.
- **Consequences**: Prosedur rotasi kunci PII didokumentasikan di [runbook.md](runbook.md).

### ADR-016: OpenAPI 3.0.3 (`openapi.yaml`) sebagai Single Source of Truth API
- **Status**: Accepted (Supersedes ADR-004 — 29 November 2026)
- **Context**: Dualisme `swaggo/swag` (Swagger 2.0) dan `openapi.yaml` (OpenAPI 3.0.3) menyebabkan ketidaksinkronan jumlah operasi, nama `operationId`, dan schema respons.
- **Decision**: Menetapkan `docs/technical/openapi.yaml` (OpenAPI `3.0.3`, `version: 1.1.0`, **18 operasi**) sebagai Single Source of Truth tunggal. Keselarasan rute aplikasi diverifikasi otomatis pada CI melalui `packages/adapter/api/contract_test.go`. Anotasi `swaggo/swag` dan Swagger UI runtime tidak digunakan.
- **Alternatives**: Mempertahankan `swaggo/swag` v1, bermigrasi ke `swag` v2 beta, atau OpenAPI codegen penuh (`oapi-codegen`).
- **Rationale**: Satu kontrak OpenAPI 3.0.3 standar industri tanpa drift dan tanpa ketergantungan codegen berat.
- **Trade-offs**: Perubahan endpoint harus memperbarui `openapi.yaml` dan daftar `Operations` secara bersamaan.
- **Consequences**: `contract_test.go` gagal bila terjadi selisih path, method, atau `operationId`.

### ADR-017: Object Storage S3-Compatible (MinIO / Cloudflare R2) untuk Berkas Aplikasi
- **Status**: Accepted (29 November 2026)
- **Context**: Modul PPDB, siswa, pembayaran manual, dan surat memerlukan penyimpanan berkas yang terisolasi per yayasan, aman terhadap path traversal/XSS, dan persisten melintasi container rebuild.
- **Decision**: Menyimpan seluruh berkas pada object storage S3-compatible (**MinIO** untuk dev/staging atau **Cloudflare R2 / S3** untuk produksi) di balik port `application/port/out.ObjectStorage`, dengan kunci objek `{foundation_id}/{category}/{uuid}`, validasi MIME + magic bytes, batas ukuran eksplisit, dan bucket 100% private (unduhan lewat endpoint terautentikasi).
- **Alternatives**: Local disk bind-mount pada container web, menyimpan binary `bytea` di PostgreSQL.
- **Rationale**: Memisahkan beban I/O berkas dari database PostgreSQL dan siap skala tanpa shared filesystem.
- **Trade-offs**: Membutuhkan variabel env `S3_*` dan container MinIO tambahan pada lingkungan lokal/staging.
- **Consequences**: Berkas tidak pernah diakses langsung lewat URL publik statis; backup berkas mengikuti lifecycle bucket S3/R2.

### ADR-018: In-Process Scheduler dengan PostgreSQL Advisory Lock
- **Status**: Accepted (29 November 2026)
- **Context**: Sistem memerlukan eksekusi tugas berkala (cleanup `idempotency_key`, retensi `outbox_event`, deteksi `invoice` overdue) pada arsitektur satu binary.
- **Decision**: Menjalankan scheduler di dalam proses aplikasi (`packages/infrastructure/scheduler`) yang mengoordinasikan eksekusi tunggal menggunakan **`pg_try_advisory_lock`** pada PostgreSQL.
- **Alternatives**: Cron host OS, Redis/Asynq worker terpisah, Temporal.
- **Rationale**: Zero infrastruktur tambahan di R1 dan aman bila dua instance hidup bersamaan saat rolling update.
- **Trade-offs**: Bergantung pada koneksi DB yang stabil; tidak cocok untuk ribuan job berdurasi sangat panjang.
- **Consequences**: Scheduler wajib berhenti bersih saat graceful shutdown (`ADR-010`).

### ADR-019: Role PostgreSQL Khusus `postren_platform_admin` (`BYPASSRLS`) untuk Super Admin
- **Status**: Accepted (29 November 2026)
- **Context**: Dengan `FORCE ROW LEVEL SECURITY` pada semua tabel tenant-scoped, operasi lintas-yayasan milik Super Admin Platform (onboarding `foundation`, dukungan SaaS) tidak dapat dijalankan melalui role aplikasi normal `postren_app`.
- **Decision**: Memisahkan koneksi DB menjadi dua role: `postren_app` (tanpa `BYPASSRLS`, default seluruh trafik tenant) dan **`postren_platform_admin`** (memiliki `BYPASSRLS`, dikonfigurasi terpisah lewat `PLATFORM_DATABASE_URL`, hanya disuntikkan ke service platform terotorisasi dengan kewajiban audit log pada setiap aksi).
- **Alternatives**: Memberi `BYPASSRLS` ke `postren_app` (berbahaya), kebijakan RLS dengan klausa `OR current_setting('app.is_platform_admin') = 'true'` di setiap tabel.
- **Rationale**: Prinsip least privilege: bug pada handler tenant tidak pernah memiliki kapabilitas DB untuk melewati RLS.
- **Trade-offs**: Dua DSN/pool koneksi (`DATABASE_URL` dan `PLATFORM_DATABASE_URL`) untuk dikelola di secret manager.
- **Consequences**: Akses `PLATFORM_DATABASE_URL` diaudit ketat dan tidak pernah diekspos ke modul tenant biasa.

### ADR-020: Caddy Reverse Proxy Wajib, Baseline VPS, dan Lingkungan Staging
- **Status**: Accepted (29 November 2026)
- **Context**: Dokumentasi v1.0 menyebut `"reverse proxy opsional"`, sehingga terminasi TLS 1.2+, wildcard subdomain, dan security headers belum terkunci, serta belum ada lingkungan staging sebelum produksi.
- **Decision**: Menjadikan **Caddy 2.x** komponen wajib di depan Postren pada staging dan produksi (TLS 1.2+, wildcard `*.{domain}`, security headers), menetapkan baseline VPS pilot **4 vCPU / 8 GB RAM / 100 GB NVMe SSD**, serta mewajibkan lingkungan **`staging`** terpisah untuk verifikasi migrasi dan rilis sebelum produksi.
- **Alternatives**: Nginx + certbot manual, ekspos port Fiber langsung ke internet, hanya lokal → produksi tanpa staging.
- **Rationale**: Caddy menyediakan TLS otomatis termasuk wildcard ACME dengan konfigurasi minimal; lingkungan staging mencegah migrasi/config rusak langsung menghantam yayasan pilot.
- **Trade-offs**: Biaya satu instance staging kecil tambahan.
- **Consequences**: Semua SOP deploy, backup/restore drill, dan rollback di [runbook.md](runbook.md) mengacu pada topologi Caddy + staging/produksi ini.
