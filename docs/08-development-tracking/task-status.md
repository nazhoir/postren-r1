# Task Status — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Terakhir diperbarui: 29 November 2026 (Audit Remediasi `Q1–Q14` · `CH-EXEC-066`)
Status yang berlaku: `BACKLOG` · `READY` · `IN PROGRESS` · `IN REVIEW` · `BLOCKED` · `IN TESTING` · `DONE` · `CANCELLED`

> **Single Source of Truth (SSOT)**: File ini adalah satu-satunya rujukan status eksekusi task. Dokumen `sprint-backlog.md` dan `sprint-progress.md` merujuk langsung pada angka di bawah.

## Ringkasan Status (53 Task: 47 Baseline R1 + 1 Deferred + 1 Ledger + 4 Remediasi Tahap 2)

| Status | Jumlah Task | Baseline R1 (47 Task) | Total SP | Daftar Task |
|---|---:|---:|---:|---|
| **DONE** | **20** | 19 (104 SP) | **109** | `001, 002, 005, 006, 010, 011, 012, 014, 015, 016, 019, 024, 034, 035, 036, 037, 042, 044, 045, 049` |
| **IN REVIEW** | **21** | 21 (103 SP) | **103** | `003, 004, 007, 008, 009, 013, 017, 018, 020, 021, 022, 023, 025, 026, 028, 031, 032, 033, 039, 041, 043` |
| **IN PROGRESS** | **1** | 1 (5 SP) | **5** | `040` |
| **READY** | **9** | 5 (26 SP) | **52** | `029, 030, 038, 046, 047` (P0 R1) · `050, 051, 052, 053` (Tahap 2) |
| **BLOCKED** | **1** | 1 (5 SP) | **5** | `027` |
| **BACKLOG** | **1** | 0 (— SP) | **—** | `048` (Deferred pasca-R1) |
| **Total** | **53** | **47 (243 SP)** | **274** | `TASK-001` s.d. `TASK-053` |

> **Catatan Audit Jujur (29 Nov 2026)**: Sebanyak **14 task** diturunkan dari `DONE` menjadi `IN REVIEW` / `IN PROGRESS` karena masih memiliki `TODO` nyata, pelanggaran urutan FS, atau ketergantungan gate Q1–Q14: `TASK-003, 004` (branch protection `BL-003`), `TASK-007, 008, 009, 013, 017, 018, 021, 022, 023, 031, 032` (`IN REVIEW`), dan `TASK-040` (`IN PROGRESS`, menunggu E2E `TASK-038` & yayasan pilot nyata `BL-006`).

## Daftar Status per Task

| Task | Milestone / Sprint | SP | Status | Catatan Verifikasi & Gap Nyata |
|---|---|---:|---|---|
| TASK-001 | M0 / S1 | 8 | DONE | Baseline `apps/web` Fiber v3, `newApp()` terpisah dari `main()`, `packages/archcheck`, `go build`/`go test` hijau (`CH-EXEC-015/057`). |
| TASK-002 | M0 / S1 | 8 | DONE | `packages/config` & `packages/observability` (`slog` JSON, `request_id`, `/healthz`, graceful shutdown) pada Fiber v3 hijau (`CH-EXEC-015/057`). Endpoint `/readyz` ditambahkan via `TASK-051` (`Q11`). |
| TASK-003 | M0 / S1 | 2 | IN REVIEW | **Downgrade (Q12)**: `git init`, remote `postren-2026`, dan hook pre-push lokal ada, namun AC branch protection server-side belum aktif (`BL-003` OPEN) & repo bersih/hapus Vercel dituntaskan di `TASK-052`. |
| TASK-004 | M0 / S1 | 5 | IN REVIEW | **Downgrade (Q12)**: `.github/workflows/ci.yml` berjalan hijau, namun merge-gate branch protection belum aktif (`BL-003` OPEN) & upgrade hard-gate (Trivy, `golangci-lint`, `gosec`, `gitleaks`, coverage, migration test, SHA-pinned Actions) dituntaskan di `TASK-052`. |
| TASK-005 | M0 / S3 | 5 | DONE | `compose.yml`, migrasi `000001–000009` ter-apply, `postren_app` non-superuser, seed persisten lintas restart (`CH-EXEC-039/057`). Migrasi `000010+` & `compose.prod.yml` dilanjutkan di `TASK-050/052`. |
| TASK-006 | M0 / S1 | 5 | DONE | `schema-review-R1.md` Q1–Q7 terkunci & SIGNED/APPROVED DBA manusia 29 Nov 2026; `BL-001` RESOLVED (`CH-EXEC-057`). Audit formal 6 tabel beta (`schema-review-R1.1.md`) dilacak di `TASK-050` (`Q1`). |
| TASK-007 | M0 / S1 | 5 | IN REVIEW | **Downgrade**: Pool/`WithinTx`/`Normalize` ada, tetapi test integrasi penuh pada pool/timeout dan penyesuaian skema `000010+` (`timestamptz`, composite FK) masih TODO (`TASK-050`). |
| TASK-008 | M1 / S2 | 8 | IN REVIEW | **Downgrade**: RLS via `postren_app` & GUC `app.foundation_id` terbukti efektif, tetapi middleware resolver HTTP penuh & role DB `postren_platform_admin` (`BYPASSRLS`, teraudit) sesuai `Q9` masih TODO (`TASK-050`). |
| TASK-009 | M5 / S5 | 2 | IN REVIEW | **Downgrade**: README local dev tersedia, namun smoke check ulang pada mesin bersih setelah migrasi `000010+` & HTMX v2 self-host (`Q10`) masih TODO. |
| TASK-010 | M0 / S1 | 3 | DONE | `.env.example`, `.dockerignore` `.env*`, `task check:secrets` bersih, `TestTokenIsNotLogged` lolos (`CH-EXEC-057/058`). Penambahan `gitleaks` CI dilacak di `TASK-052`. |
| TASK-011 | M1 / S2 | 8 | DONE | `NoopNotifier` dihapus; SMTP email OTP nyata (Mailpit dev), `postgres.AccountRepository`/`SessionRepository`, Argon2id + lockout 5×/15m + CSRF teruji (`CH-EXEC-058`). Hardening SHA-256 `session.token` (`Q9`) ditangani di `TASK-050/051`. |
| TASK-012 | M5 / S5 | 5 | DONE | `postgres.TokenRepository` & `POST /api/v1/auth/token` teruji (`CH-EXEC-058`). Penambahan `DELETE /api/v1/auth/tokens/{id}` & pemindahan sesi→token ke `POST /app/api-tokens` CSRF (`Q8`) ditangani di `TASK-051`. |
| TASK-013 | M1 / S2 | 8 | IN REVIEW | **Downgrade**: `PermissionEvaluator` lolos unit test, namun tabel `position_permission` (`000010+`), 5 base role kanonik (`Q5`), audit perubahan hak, dan integrasi handler masih TODO. |
| TASK-014 | M1 / S2 | 8 | DONE | `domain.Foundation/Institution`, `OrganizationService`, repo `pgx` parameterized, dan test integrasi testcontainers 2 tenant + subdomain unik hijau (`CH-EXEC-059`). |
| TASK-015 | M2 / S3 | 5 | DONE | `domain.User/UserView/Assignment`, `UserService` NIY otomatis, duplikat NIK via blind index, `PIIProtector` AES-256-GCM; test integrasi hijau (`CH-EXEC-059`). Hardening HMAC per-tenant + `pii_key_version` (`Q9`) di `TASK-050/051`. |
| TASK-016 | M2 / S3 | 8 | DONE | `ConsentService` append-only, expiry 5 thn, `Export`/`Anonymize` + audit teruji integrasi (`CH-EXEC-059`). Penyelarasan 2 dasar hukum UU PDP (`Q4`) & worker retensi ditangani di `TASK-051`. |
| TASK-017 | M2 / S3 | 8 | IN REVIEW | **Downgrade**: `AcademicService` (1 TA aktif/lembaga, kapasitas, KKM, kuota) hijau, tetapi aturan "1 siswa 1 jurusan per lembaga" belum memiliki tabel pendaftaran kelas/jurusan (`000010+`, `Q9`). |
| TASK-018 | M1 / S2 | 8 | IN REVIEW | **Downgrade**: Error contract, `RejectCookie`, pagination allowlist, dan rate limit teruji, namun `Idempotency-Key` masih in-memory (wajib persisten di tabel `idempotency_key` via `000010+` `Q9`) & middleware tenant/RLS API penuh masih TODO. |
| TASK-019 | M2 / S3 | 5 | DONE | 14 operationId eksisting berjalan tanpa 501 & lolos `check:contract` (`CH-EXEC-060`). Ekspansi ke 18 operasi SSOT (`Q8`), 4 event kanonik, dan pembekuan fitur beta (`Q1`) dilanjutkan di `TASK-051`. |
| TASK-020 | M5 / S5 | 8 | IN REVIEW | Verifier HMAC per tenant + rotasi + grace 5 menit PASS. **Gap AC**: outbox worker/retry belum ada (butuh fix trigger `outbox_event` di `000010+` `Q9`), nonce replay belum ditolak, anti-SSRF & 4 event kanonik belum terpasang (`TASK-050/051`). |
| TASK-021 | M2 / S3 | 3 | IN REVIEW | **Downgrade**: `User-Flow.md` v1.1 & `design-handoff.md` ada, tetapi 12 prototype HTML statis kini diarsipkan sebagai referensi historis (`Q13`) dan spesifikasi layar R1 + state untuk aplikasi `templ` live masih TODO (`TASK-053`). |
| TASK-022 | M3 / S4 | 3 | IN REVIEW | **Downgrade**: State pattern sheet dibuat, tetapi kontras OKLCH 3:1 & verifikasi `prefers-reduced-motion` pada aplikasi `templ` live masih TODO (`Q13`, `TASK-053`). |
| TASK-023 | M3 / S4 | 3 | IN REVIEW | **Downgrade**: Tab/Escape & target ≥44 px dasar teruji, tetapi zoom 200% asli & audit kontras OKLCH WCAG 2.1 AA pada `templ` live masih TODO (`Q13`, `TASK-053`). |
| TASK-024 | M3 / S5 | 2 | DONE | Reuse komponen `packages/ui` (`alert.Alert`, `card.Card`, target ≥44 px via token CSS) terverifikasi (`CH-EXEC-060`). Self-host HTMX v2 stabil (`Q10`) dilanjutkan di `TASK-051`. |
| TASK-025 | M1 / S2 | 8 | IN REVIEW | `adapter/apiclient` Bearer dengan timeout, error contract, 401 generik, dan `HasRole` lulus test. Integrasi sesi web nyata & seluruh halaman R1 masih TODO. |
| TASK-026 | M1 / S2 | 5 | IN REVIEW | `AppSidebar(role)` + `NavForRole` hijau. Sesi nyata & uji `Sheet` mobile (`< md`, tanpa bottom nav) pada `templ` live masih TODO. |
| TASK-027 | M2 / S3 | 5 | IN REVIEW | **P0 R1**: `pages.Claim`, `pages.ChangePassword`, dan form login kini tersambung ke `ClaimService`/`AuthService` di `apps/web/main.go`. Belum ada click-through browser; password sementara = kode aktivasi dan wajib diganti saat login pertama. |
| TASK-028 | M2 / S3 | 3 | IN REVIEW | Helper validasi + error per field di login ada; validasi terpadu `validator/v10` (`Q10`) pada form klaim & layar R1 live masih TODO. |
| TASK-029 | M3 / S4 | 5 | IN REVIEW | **P0 R1**: `pages.Siswa` dan dashboard kini memakai data Postgres nyata (`Users.List`, `Organizations.ListInstitutions`), tabel→kartu ≤640 px, tanpa angka placeholder. Belum diverifikasi di browser. |
| TASK-030 | M3 / S4 | 5 | IN REVIEW | **P0 R1**: `TeamSwitcher` menerima daftar lembaga nyata lewat `AppSidebarWithTeams`; endpoint `POST /app/tenant-switch` tersedia. Hitung ulang hak per konteks belum terpasang (`position_permission` belum dipakai web). |
| TASK-031 | M3 / S4 | 3 | IN REVIEW | **Downgrade (FS & Q13)**: Uji breakpoint awal ada, tetapi screenshot bukti, zoom 200% asli, dan uji lintas 4 browser (Chrome/Firefox/Safari iOS+macOS/Edge) wajib diulang setelah `TASK-027/029` live. |
| TASK-032 | M0 / S1 | 3 | IN REVIEW | **Downgrade**: `test-strategy.md` v2.0 sudah diperbarui sesuai `Q1–Q14`, namun AC "tiap story R1 memiliki ≥1 test lulus" masih PARTIAL hingga `TASK-033/038/046/047` selesai. |
| TASK-033 | M4 / S4 | 5 | IN REVIEW | Unit test domain/app lulus, tetapi coverage `domain` 61,8% & `application` 20,0% masih di bawah target hard-gate **≥80%** (`PL-035`, `Q12`). |
| TASK-034 | M4 / S4 | 8 | DONE | 19 test integrasi Postgres nyata via `testcontainers-go` hijau (paralel-aman + `TRUNCATE`) (`CH-EXEC-062`). Uji CI `migrate up/down/up` + `seed.sql` ditambahkan di `TASK-052`. |
| TASK-035 | M0 / S1 | 3 | DONE | `tests/fixtures/seed.sql` + `seed_tenant_b.sql` deterministik & terverifikasi untuk isolasi 2 tenant (`CH-EXEC-062`). |
| TASK-036 | M4 / S4 | 5 | DONE | `TestContractMatchesOpenAPI` (`task check:contract`) hijau untuk 14 operasi eksisting (`CH-EXEC-062`). Pembaruan kontrak ke 18 operasi SSOT (`Q8`) ditangani di `TASK-051`. |
| TASK-037 | M4 / S4 | 8 | DONE | `TestTenantIsolation100Attempts` PASS di Postgres testcontainer via `postren_app` (0 kebocoran / 100 percobaan, 100 entri audit; `R-08` tertutup) (`CH-EXEC-063`). |
| TASK-038 | M5 / S5 | 8 | IN REVIEW | **P0 R1**: 40 instance di 4 project. Tanpa `E2E_CLAIM_*`: 36 PASS, 4 SKIP credential-gated, 0 FAIL. Dengan kredensial klaim: alur klaim dan responsive juga PASS di 4 browser. Empat rute `/institutions`, `/staff`, `/settings/privacy`, `/attendance` kini diuji nyata: 12 instance PASS stabil di Chromium, Firefox, WebKit, Edge. Belum DONE karena Safari/iOS nyata masih manual dan UAT pilot `BL-006` belum dijalankan. |
| TASK-039 | M4 / S4 | 3 | IN REVIEW | `go test ./tests/a11y` hijau, tetapi audit WCAG 2.1 AA penuh (kontras OKLCH, zoom 200%, focus-trap) pada aplikasi `templ` live masih TODO (`Q13`, `TASK-053`). |
| TASK-040 | M5 / S5 | 5 | IN PROGRESS | **Downgrade (FS & `BL-006` REOPENED)**: `uat-plan.md` v2.0 (persona live `templ`) siap, namun eksekusi UAT & bug verification loop belum dapat dimulai sebelum `TASK-038` (E2E) selesai dan yayasan pilot nyata terakuisisi (`Q3`). |
| TASK-041 | M4 / S4 | 5 | IN REVIEW | `AuditService` + `AuditRepository` append-only terverifikasi (3/3 test hijau). Hook audit pada seluruh mutasi sensitif (termasuk perubahan hak `TASK-013` & `postren_platform_admin` `Q9`) masih TODO. |
| TASK-042 | M4 / S4 | 3 | DONE | `govulncheck` hard-gate di CI, Dependabot, dan `vulnerability-log.md` aktif (0 CVE HIGH/CRITICAL) (`CH-EXEC-063`). Penggantian Docker Scout ke **Trivy** hard-gate (`Q12`) dilanjutkan di `TASK-052`. |
| TASK-043 | M5 / S5 | 5 | IN REVIEW | `threat-model.md` lengkap & `R-08` tertutup; `R-07` (PII per-tenant HMAC + `pii_key_version`), SHA-256 `session.token`, anti-SSRF, dan outbox/nonce masih menunggu `TASK-050/051`. |
| TASK-044 | M5 / S5 | 5 | DONE | `ratelimit.API()` (60/min) & `ratelimit.PPDB()` (10/min/IP) terpasang dan teruji `429 RATE_LIMITED` + `request_id` (`CH-EXEC-065`). Rate limit login/klaim ikut dipasang saat `TASK-046`. |
| TASK-045 | M5 / S5 | 2 | DONE | Smoke check lokal `task build`, `docker compose up`, `/healthz`, `/api/v1/students`, `go test` hijau (`CH-EXEC-048/064`). Smoke check `compose.prod.yml` + `/readyz` ditangani di `TASK-052`. |
| TASK-046 | M2 / S3 | 5 | IN REVIEW | **P0 R1**: `ClaimService` + `VerificationRepository` + `CredentialRepository` + forced password change hijau (unit & integrasi). Kode aktivasi dipakai sebagai password sementara; failed claim belum diaudit dan rate limit ada di layer web. |
| TASK-047 | M2 / S3 | 3 | IN REVIEW | **P0 R1**: `FamilyService` + `FamilyRepository` untuk `guardian_student` dan riwayat `classroom_enrollment` append-only hijau unit test. Relasi `emergency_contact`/`cost_bearer` masih gap R1. |
| TASK-048 | Pasca-R1 | — | BACKLOG | Deferred (`PL-040`): integrasi Dapodik/EMIS, tidak dijadwalkan di R1. |
| TASK-049 | Beta / M2 | 5 | DONE | `migrations/000002_payment_ledger.*.sql`, `PaymentService` append-only + audit, test integrasi hijau (`CH-EXEC-046/064`). Masuk audit formal `schema-review-R1.1.md` (`TASK-050`). |
| TASK-050 | Tahap 2A | 8 | READY | **Remediasi Q1/Q9**: Audit DBA formal `schema-review-R1.1.md` (6 tabel beta `000002–000009`) + migrasi forward-only `000010+` (`timestamptz`, trigger `outbox_event` + partisi retensi, index `blind_index` + HMAC per-tenant + `pii_key_version`, composite FK, SHA-256 `session.token`, `position_permission`, `idempotency_key`, relasi keluarga/kelas, role DB `postren_platform_admin`). |
| TASK-051 | Tahap 2B | 8 | READY | **Remediasi Q4/Q6/Q8/Q10**: Hardening keamanan & 18 operasi SSOT (`fail-fast`, SHA-256 session, anti-SSRF, PII per-tenant, `/readyz`, `DELETE /api/v1/auth/tokens/{id}`, `POST /app/api-tokens` CSRF, webhooks `GET/DELETE` + 4 event kanonik + outbox worker/nonce, 2 dasar hukum UU PDP + `Anonymize`, `validator/v10`, HTMX v2 self-host, S3/MinIO, in-process scheduler + advisory lock). |
| TASK-052 | Tahap 2C | 5 | READY | **Remediasi Q11/Q12**: Repo bersih / hapus Vercel + branch protection aktif (`BL-003`), CI hard-gate (Trivy ganti Scout, `golangci-lint`, `gosec`, `gitleaks`, coverage gate ≥60%/≥80%, `migrate up/down/up` + `seed.sql`, SHA-pinned Actions), `compose.prod.yml` + Caddy TLS 1.2+ + `staging` + encrypted `pg_dump` S3/R2 + alerting + `k6` + tagged CD/rollback SOP. |
| TASK-053 | Tahap 2D | 5 | READY | **Remediasi Q13**: Perbaikan kontras OKLCH WCAG 2.1 AA, kelengkapan spek/state pattern R1, pengarsipan 12 prototype HTML statis, dan kesiapan verifikasi live `templ` di Chrome/Firefox/Safari (iOS/macOS)/Edge. |

Status `NEEDS CLARIFICATION` dan `NOT READY` mengikuti aturan `../07-development-planning/definition-of-ready.md`.
