# Milestone & Sprint Backlog — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q1`, `Q2`, `Q14` · 29 November 2026)

> **Single Source of Truth Status**: Kolom `Status` sengaja **tidak diduplikasi** di file ini agar tidak terjadi drift. Seluruh status aktual (`DONE`, `IN REVIEW`, `IN PROGRESS`, `READY`, `BLOCKED`, `BACKLOG`) merujuk langsung ke **`../08-development-tracking/task-status.md`**.
> **Model Eksekusi (`Q2`)**: Dijalankan oleh **1 developer + AI-assisted + human reviewer** berdasarkan urutan prioritas & quality gate (kolom simulasi jam fiktif dihapus).

## Kelompok S1 (`M0`) — Fondasi, Config & Skema R1

Goal: "Aplikasi dapat dibangun, diuji, dan dijalankan dengan konfigurasi aman serta desain skema R1 yang disetujui DBA manusia."

| Task | Nama | Type | Prio | Pelaksana / Gate | SP |
|---|---|---|---|---|---:|
| TASK-001 | Skeleton clean architecture | ARCHITECTURE | P0 | Developer + AI | 8 |
| TASK-002 | Config, logging, `/healthz`, graceful shutdown | DEVOPS/BACKEND | P0 | Developer + AI | 8 |
| TASK-003 | Git init & kebijakan branch | DEVOPS | P0 | Developer + AI (Gate: Branch Protection) | 2 |
| TASK-004 | CI pipeline & quality gates | DEVOPS | P0 | Developer + AI (Gate: CI Hard-Gates) | 5 |
| TASK-006 | Review skema R1 (`schema-review-R1.md`) | DISCOVERY | P0 | Human DBA Reviewer | 5 |
| TASK-007 | DB tooling (`pgx/v5`), pool & transaksi | DATABASE | P0 | Developer + AI | 5 |
| TASK-010 | Secret management | SECURITY | P0 | Developer + AI | 3 |
| TASK-032 | Test strategy (`test-strategy.md`) | QA | P0 | Developer + AI (Gate: QA Reviewer) | 3 |
| TASK-035 | Data test & fixtures dua tenant | QA | P0 | Developer + AI | 3 |
| **Subtotal S1** | **9 task** | | | | **42** |

## Kelompok S2 (`M1`) — Tenant, Akses & Fondasi API

Goal: "Satu yayasan dengan banyak lembaga dapat diakses aman oleh pengguna yang haknya mengikuti peran & `position_permission`."

| Task | Nama | Type | Prio | Pelaksana / Gate | SP |
|---|---|---|---|---|---:|
| TASK-008 | Tenant resolver (`app.foundation_id`) & RLS | SECURITY/DATABASE | P0 | Developer + AI (Gate: DBA) | 8 |
| TASK-011 | Auth/session web + CSRF + hardening | BACKEND/SECURITY | P0 | Developer + AI (Gate: Security) | 8 |
| TASK-013 | `PermissionEvaluator` (5 base role + `position_permission`) | BACKEND | P0 | Developer + AI | 8 |
| TASK-014 | Yayasan & multi-lembaga | BACKEND | P0 | Developer + AI | 8 |
| TASK-018 | Fondasi REST `/api/v1`, error contract, idempotency | API | P0 | Developer + AI | 8 |
| TASK-025 | API client & auth state | FRONTEND | P0 | Developer + AI | 8 |
| TASK-026 | App shell & `AppSidebar`/`Sheet` role-aware | FRONTEND | P0 | Developer + AI | 5 |
| **Subtotal S2** | **7 task** | | | | **53** |

## Kelompok S3 (`M2`) — Data Inti, Klaim, PDP & Akademik

Goal: "Data orang, NIY, klaim akun, relasi keluarga, kepatuhan UU PDP, dan struktur akademik inti berjalan nyata terhadap Postgres."

| Task | Nama | Type | Prio | Pelaksana / Gate | SP |
|---|---|---|---|---|---:|
| TASK-005 | Docker Compose + migration runner | DEVOPS/DB | P0 | Developer + AI (Gate: DBA) | 5 |
| TASK-015 | Data orang, NIY & proteksi PII | BACKEND | P0 | Developer + AI | 5 |
| TASK-046 | Klaim akun (kode aktivasi/OTP + NIK/DOB + Turnstile) & ganti password | BACKEND/SECURITY | P0 | Developer + AI (Gate: Security) | 5 |
| TASK-047 | Relasi keluarga many-to-many & riwayat pendidikan append-only | BACKEND | P0 | Developer + AI | 3 |
| TASK-016 | UU PDP: 2 dasar hukum, hak subjek, `Anonymize` & retensi | BACKEND/SECURITY | P0 | Developer + AI (Gate: Security) | 8 |
| TASK-017 | Struktur akademik inti (TA, rombel, mapel, jurusan) | BACKEND | P0 | Developer + AI | 8 |
| TASK-019 | Handler R1 & pemetaan kontrak OpenAPI SSOT | API | P1 | Developer + AI | 5 |
| TASK-021 | Design handoff & kelengkapan spek layar R1 live | DESIGN | P1 | Developer + AI (Gate: Human Reviewer) | 3 |
| TASK-027 | Form login & klaim akun (`SCR-01`) pada `templ` live | FRONTEND | P0 | Developer + AI | 5 |
| TASK-028 | Validasi form bersama (`validator/v10`) | FRONTEND | P0 | Developer + AI | 3 |
| **Subtotal S3** | **10 task** | | | | **50** |

## Kelompok S4 (`M3–M4`) — UI Live R1 & Verifikasi Mutu

Goal: "Layar R1 (`SCR-01–03`) berjalan di `templ` live lintas 4 browser sesuai WCAG 2.1 AA, dengan coverage ≥80% domain/app dan 0 kebocoran tenant."

| Task | Nama | Type | Prio | Pelaksana / Gate | SP |
|---|---|---|---|---|---:|
| TASK-022 | Pola state loading/empty/error (live `templ`) | DESIGN | P1 | Developer + AI | 3 |
| TASK-023 | Accessibility WCAG 2.1 AA & target ≥44 px | DESIGN/QA | P1 | Developer + AI (Gate: QA Reviewer) | 3 |
| TASK-029 | Layar R1 `SCR-01–03` (`pages/students.templ` + dashboard nyata) | FRONTEND | P0 | Developer + AI | 5 |
| TASK-030 | Tenant switching context (`TeamSwitcher`) | FRONTEND | P0 | Developer + AI | 5 |
| TASK-031 | QA responsive breakpoints (4 browser live `templ`) | QA | P1 | Developer + AI (Gate: QA Reviewer) | 3 |
| TASK-033 | Unit test domain & application R1 (target ≥80%) | QA | P0 | Developer + AI | 5 |
| TASK-034 | Integration test Postgres (`testcontainers-go`) | QA | P0 | Developer + AI | 8 |
| TASK-036 | Contract check `openapi.yaml` SSOT (18 operasi) | QA | P1 | Developer + AI | 5 |
| TASK-037 | Isolasi tenant otomatis 100× percobaan | QA/SECURITY | P0 | Developer + AI (Gate: Security) | 8 |
| TASK-039 | Accessibility AA audit & regression check (live `templ`) | QA | P1 | Developer + AI | 3 |
| TASK-041 | Audit logging append-only | SECURITY | P1 | Developer + AI | 5 |
| TASK-042 | Dependency & image vulnerability scan | SECURITY | P1 | Developer + AI (Gate: Security) | 3 |
| **Subtotal S4** | **12 task** | | | | **56** |

## Kelompok S5 (`M5`) — Regression, Keamanan & Pilot UAT

Goal: "Alur kritis R1 lulus Playwright E2E di 4 browser, seluruh risiko keamanan HIGH tertutup, dan pilot UAT nyata selesai ditandatangani."

| Task | Nama | Type | Prio | Pelaksana / Gate | SP |
|---|---|---|---|---|---:|
| TASK-009 | Dokumentasi workflow lokal (`README.md`) | DOCUMENTATION | P1 | Developer + AI | 2 |
| TASK-012 | API token issue/rotate/revoke | API | P1 | Developer + AI | 5 |
| TASK-020 | Outbox worker & webhook HMAC/nonce/anti-SSRF | BACKEND/SECURITY | P1 | Developer + AI (Gate: Security) | 8 |
| TASK-024 | Reuse komponen `packages/ui` | FRONTEND | P2 | Developer + AI | 2 |
| TASK-038 | Playwright E2E alur kritis R1 (4 browser live `templ`) | QA | P0 | Developer + AI (Gate: QA Reviewer) | 8 |
| TASK-040 | UAT berbasis persona (`uat-plan.md`) & bug loop (`BL-006`) | QA | P0 | Human Reviewer + Yayasan Pilot | 5 |
| TASK-043 | Threat model review (`threat-model.md`) | SECURITY | P1 | Developer + AI (Gate: Security) | 5 |
| TASK-044 | Rate limiting API & PPDB + login/klaim | SECURITY | P1 | Developer + AI | 5 |
| TASK-045 | Local & staging smoke check | DEVOPS/QA | P2 | Developer + AI | 2 |
| **Subtotal S5** | **9 task** | | | | **42** |

## Tambahan Beta, Remediasi Tahap 2 (`Q1–Q14`) & Deferred

| Task | Nama | Kategori | Prio | Pelaksana / Gate | SP |
|---|---|---|---|---|---:|
| TASK-049 | Ledger pembayaran manual/tunai (`payment_ledger` append-only) | Beta R1.1 | P1 | Developer + AI (Audit DBA di `TASK-050`) | 5 |
| TASK-050 | **Tahap 2A**: Audit `schema-review-R1.1.md` + migrasi `000010+` + `postren_platform_admin` | Remediasi `Q1/Q9` | P0 | Developer + AI (**Gate: DBA Manusia**) | 8 |
| TASK-051 | **Tahap 2B**: Security hardening (`fail-fast`, SHA-256 session, anti-SSRF, PII per-tenant), 18 ops SSOT, outbox worker, 2 dasar hukum UU PDP, `validator/v10`, HTMX v2 self-host | Remediasi `Q4/Q6/Q8/Q10` | P0 | Developer + AI (**Gate: Security Reviewer**) | 8 |
| TASK-052 | **Tahap 2C**: Clean repo + branch protection (`BL-003`), CI hard-gate Q12 (Trivy, `golangci-lint`, `gosec`, `gitleaks`, coverage, `migrate up/down/up`), `compose.prod.yml` + Caddy + `staging` + `pg_dump` S3/R2 + `k6` | Remediasi `Q11/Q12` | P0 | Developer + AI (**Gate: Human Reviewer**) | 5 |
| TASK-053 | **Tahap 2D**: WCAG 2.1 AA OKLCH fix, kelengkapan spek/state pattern R1, arsip 12 prototype statis | Remediasi `Q13` | P0 | Developer + AI (**Gate: QA Reviewer**) | 5 |
| TASK-048 | Integrasi Dapodik/EMIS (`PL-040`) | Deferred Pasca-R1 | P3 | — (Tidak dijadwalkan di R1) | — |
| **Total Keseluruhan** | **53 task** *(47 baseline R1 = 243 SP · 1 ledger = 5 SP · 4 Tahap 2 = 26 SP · 1 deferred)* | | | | **274** |

## Kriteria Penerimaan Milestone (Umum)

Quality gate milestone tercapai · AC task terpenuhi tanpa `TODO` tersembunyi · QA & security verification selesai · 0 defect CRITICAL/HIGH terbuka · CI hard-gate hijau (`-race`, coverage ≥60%/≥80%, Trivy/`gosec`/`gitleaks`) · dokumentasi & `task-status.md` diperbarui · review manusia dicatat.
