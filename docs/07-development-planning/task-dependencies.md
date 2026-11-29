# Task Dependency Mapping — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q1–Q14` · 29 November 2026)

Relasi: `FS` (*Finish → Start*) kecuali ditandai `SS` (*Start → Start*). Seluruh dependency pada tabel ini diselaraskan **100%** dengan `task-breakdown.md` (53 task: `TASK-001` s.d. `TASK-053`).

| Task | Depends on | Relationship | Impact |
|---|---|---|---|
| TASK-001 | — | — | Fondasi layout Clean Architecture (paralel) |
| TASK-002 | TASK-001 | FS | Config, logging, `/healthz`, graceful shutdown butuh composition root |
| TASK-003 | — | — | Git init & kebijakan branch (paralel) |
| TASK-004 | TASK-003, TASK-032 | FS | CI butuh repo git & test strategy |
| TASK-005 | TASK-002, TASK-006 | FS | Compose butuh config; migrasi butuh review skema R1 |
| TASK-006 | — | — | Review skema R1 DBA manusia (DONE 29 Nov 2026) |
| TASK-007 | TASK-006 | FS | Tooling `pgx/v5`, pool & transaksi menunggu skema reviewed |
| TASK-008 | TASK-006, TASK-007, TASK-001 | FS | Tenant resolver (`app.foundation_id`) & RLS butuh skema, pool & layout |
| TASK-009 | TASK-002, TASK-005 | FS | Dokumentasi workflow lokal butuh env & Compose |
| TASK-010 | TASK-002 | FS | Secret management butuh `.env.example` & config |
| TASK-011 | TASK-001, TASK-008 | FS | Auth/session & CSRF butuh layout & tenant resolver |
| TASK-012 | TASK-011, TASK-008 | FS | API token butuh auth & tenant resolver |
| TASK-013 | TASK-011 | FS | RBAC `PermissionEvaluator` butuh identitas akun |
| TASK-014 | TASK-008, TASK-013 | FS | Yayasan & multi-lembaga butuh tenant & RBAC |
| TASK-015 | TASK-011, TASK-013, TASK-008 | FS | Data orang & NIY butuh auth, RBAC & tenant |
| TASK-016 | TASK-015, TASK-046, TASK-006 | FS | UU PDP butuh data orang, klaim & skema |
| TASK-017 | TASK-014, TASK-008 | FS | Struktur akademik butuh lembaga & tenant |
| TASK-018 | TASK-002, TASK-008 | FS | Fondasi REST `/api/v1` butuh config/logging & tenant |
| TASK-019 | TASK-018, TASK-014 | FS | Handler R1 & pemetaan kontrak butuh fondasi API & organisasi |
| TASK-020 | TASK-006, TASK-018, TASK-050 | FS | Outbox worker & webhook butuh skema (perbaikan trigger `000010+`) & API |
| TASK-021 | — | — | Design handoff & spek layar R1 (dokumen Phase 3 sudah approved) |
| TASK-022 | — | — | Pola state loading/empty/error (paralel) |
| TASK-023 | TASK-022 | FS | Accessibility WCAG 2.1 AA butuh pola state |
| TASK-024 | TASK-021, TASK-022 | FS | Reuse komponen `packages/ui` butuh handoff & pola state |
| TASK-025 | TASK-018 | SS | Klien API dibuat paralel setelah kontrak `/api/v1` disepakati |
| TASK-026 | TASK-025 | FS | App shell & `AppSidebar`/`Sheet` butuh auth state |
| TASK-027 | TASK-025, TASK-022, TASK-046 | FS | Form login & klaim (`SCR-01`) butuh auth client, pola state & endpoint klaim |
| TASK-028 | TASK-022 | FS | Validasi form bersama butuh pola pesan state |
| TASK-029 | TASK-026, TASK-027, TASK-028, TASK-021, TASK-047, TASK-053 | FS | Layar R1 `SCR-01–03` butuh shell, login/klaim, validasi, relasi keluarga & WCAG OKLCH |
| TASK-030 | TASK-025, TASK-026 | FS | `TeamSwitcher` butuh auth client & shell |
| TASK-031 | TASK-026, TASK-027, TASK-029, TASK-023, TASK-053 | FS | QA breakpoint 4 browser berjalan setelah layar R1 live & WCAG fix |
| TASK-032 | — | — | Test strategy (paralel) |
| TASK-033 | TASK-013, TASK-015, TASK-046, TASK-047, TASK-016 | SS | Unit test domain/app (≥80%) ditulis bersama layanan inti R1 |
| TASK-034 | TASK-005, TASK-007, TASK-035 | FS | Integration test Postgres butuh Compose/migrasi, pool & fixture |
| TASK-035 | TASK-006 | FS | Fixtures 2 tenant butuh skema R1 reviewed |
| TASK-036 | TASK-019 | FS | Contract check `openapi.yaml` berjalan setelah handler/router |
| TASK-037 | TASK-034, TASK-008, TASK-035 | FS | Isolasi tenant 100× butuh integration DB, RLS & fixtures 2 tenant |
| TASK-038 | TASK-035, TASK-027, TASK-029, TASK-030, TASK-053 | FS | Playwright E2E live `templ` butuh fixture & seluruh layar R1 live + WCAG fix |
| TASK-039 | TASK-027, TASK-029, TASK-030, TASK-053 | FS | Audit a11y AA penuh berjalan pada layar R1 live `templ` |
| TASK-040 | TASK-038, TASK-037, TASK-052 | FS | UAT pilot nyata butuh E2E 4 browser, bukti isolasi tenant & staging/CI siap (`BL-006`) |
| TASK-041 | TASK-007, TASK-034 | FS | Audit logging butuh DB & integration harness |
| TASK-042 | TASK-004 | FS | Vulnerability scan terintegrasi ke pipeline CI |
| TASK-043 | TASK-008, TASK-011 | FS | Threat model review butuh isolasi tenant & auth |
| TASK-044 | TASK-011, TASK-002 | FS | Rate limiting butuh auth & konfigurasi env |
| TASK-045 | TASK-009 | FS | Smoke check memverifikasi urutan perintah `README.md` |
| TASK-046 | TASK-015, TASK-011, TASK-051 | FS | Klaim akun (kode aktivasi/OTP + NIK/DOB + Turnstile) butuh data orang, auth & hardening Tahap 2B |
| TASK-047 | TASK-015, TASK-017, TASK-050 | FS | Relasi keluarga & riwayat pendidikan butuh data orang, akademik & tabel `000010+` |
| TASK-048 | — | — | Deferred pasca-R1 (`PL-040`): integrasi Dapodik/EMIS, tidak memblokir R1 |
| TASK-049 | TASK-006, TASK-007, TASK-008 | FS | Ledger pembayaran append-only (DONE; audit DBA beta di `TASK-050`) |
| TASK-050 | TASK-005, TASK-006 | FS | **Tahap 2A**: Audit `schema-review-R1.1.md` + migrasi forward-only `000010+` + `postren_platform_admin` |
| TASK-051 | TASK-050 | FS | **Tahap 2B**: Hardening keamanan, 18 ops SSOT, outbox worker, 2 dasar hukum UU PDP, `validator/v10`, HTMX v2 |
| TASK-052 | TASK-004, TASK-050 | FS | **Tahap 2C**: Repo bersih + branch protection (`BL-003`), CI hard-gates Q12, `compose.prod.yml` + `staging` + `k6` |
| TASK-053 | TASK-022, TASK-023 | FS | **Tahap 2D**: Perbaikan kontras OKLCH WCAG 2.1 AA, spek/state R1, arsip 12 prototype statis |

## Critical Path Terverifikasi (Tanpa Ghost Edge)

Setiap panah `A → B` di bawah terverifikasi langsung pada kolom `Depends on` tabel di atas:

1. **End-to-End Critical Path (Baseline → Go-Live R1)**:
   `TASK-006` → `TASK-007` → `TASK-008` → `TASK-011` → `TASK-015` → `TASK-046` → `TASK-027` → `TASK-029` → `TASK-038` → `TASK-040`
2. **Active Remaining Critical Path (Pasca-Tahap 1 per `Q14`)**:
   `TASK-050` (Tahap 2A DB `000010+`) → `TASK-051` (Tahap 2B Security & 18 Ops) → `TASK-046` (Klaim Akun) → `TASK-027` (Form `SCR-01`) → `TASK-029` (Layar `SCR-01–03`) → `TASK-038` (Playwright E2E 4 Browser) → `TASK-040` (UAT Pilot Nyata `BL-006`)

*Catatan*: Ghost edge lama `TASK-037 → TASK-040` (di mana `TASK-040` sebelumnya tidak mencantumkan `TASK-037` sebagai dependency) telah dibersihkan; `TASK-037` (DONE) kini tercatat eksplisit sebagai salah satu prasyarat `TASK-040` di samping `TASK-038` dan `TASK-052`, tetapi bukan bagian dari jalur terpanjang yang masih tersisa.

## Jalur Paralel (Non-Blocking)

- `TASK-053` (WCAG 2.1 AA OKLCH & arsip prototype) dapat dijalankan paralel terhadap `TASK-050`/`TASK-051` selama keduanya tuntas sebelum `TASK-029`/`TASK-038`.
- `TASK-052` (Repo bersih, branch protection, CI hard-gate, `staging`) dapat berjalan paralel setelah `TASK-050` (`000010+` untuk uji migrasi CI) dan harus selesai sebelum `TASK-040`.
- `TASK-047` (relasi keluarga) dapat dijalankan segera setelah `TASK-050` paralel terhadap `TASK-051`/`TASK-046`.

## Circular Dependency

**0 circular dependency.** Seluruh graf 53 task berbentuk DAG (*Directed Acyclic Graph*) murni. Potensi loop `TASK-025 ↔ TASK-018` dipecah dengan relasi `SS` berdasarkan kontrak `openapi.yaml` SSOT.

## Ketergantungan Eksternal & Long-Lead Items

- **Akuisisi Yayasan Pilot Nyata (`BL-006` REOPENED — Q3)**: Long-lead item non-teknis terbesar sebelum `TASK-040` dapat dimulai.
- **Branch Protection & Repo Bersih (`BL-003` OPEN — Q12)**: Memerlukan pembersihan repo / penyesuaian plan GitHub pada `TASK-052`.
- **Kredensial Vendor R1 Staging/Prod (`BL-004` OPEN — PL-039/Q10)**: SMTP relay internal, Cloudflare Turnstile, dan bucket S3/MinIO (pembayaran R1 transfer manual + tunai; Dapodik/EMIS deferred di `TASK-048`).
