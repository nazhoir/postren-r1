# Release & Milestone Plan — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q1`, `Q2`, `Q3`, `Q8`, `Q11`, `Q12`, `Q13`, `Q14` · 29 November 2026)

Target rilis pertama: **R1 MVP ("Fondasi & Pilot")** dalam **roadmap tunggal `R1–R7`** (`Q3`, sebutan `Fase 1–3` dihapus). Tidak ada tanggal kalender absolut (`R-11`, `PL-007`); kemajuan dikendalikan berdasarkan urutan **milestone prioritas dan quality gate** pada model eksekusi **1 developer + AI-assisted + human reviewer** (`Q2`).

## 1. Milestone Menuju Go-Live R1

| Milestone | Objective | Deliverables | Related Tasks | Dependencies | Acceptance Gate | Risiko / Blocker Utama |
|---|---|---|---|---|---|---|
| **M0 — Readiness** | Repo, config, Compose, skema R1 & fixture 2 tenant siap | Layout Clean Architecture, `/healthz`, Git/CI awal, Compose + migrasi, `schema-review-R1.md` SIGNED, test strategy, fixtures A/B | `001, 002, 003, 004, 005, 006, 007, 010, 032, 035` | `BL-001` RESOLVED | Build/test/healthz hijau; skema R1 ditandatangani DBA | `BL-003` (branch protection dituntaskan di `TASK-052`) |
| **M1 — Tenant & Akses** | Multi-tenant aman dengan RBAC deterministik | Tenant resolver (`app.foundation_id`) + RLS, auth/session + CSRF, `PermissionEvaluator`, organisasi, fondasi REST `/api/v1`, API client, `AppSidebar` | `008, 011, 013, 014, 018, 025, 026` | M0 | Isolasi A/B 0 kebocoran; RBAC `deny-overrides` teruji; CSRF aktif | `position_permission` & `idempotency_key` dituntaskan via `000010+` |
| **M2 — Data Inti, Klaim & PDP** | Data orang/NIY, klaim, keluarga, UU PDP & kontrak API aktif | `UserService` + AES-256-GCM, klaim akun (`046`), relasi keluarga (`047`), UU PDP (`016`), akademik (`017`), handler R1 (`019`), ledger append-only (`049`), form `SCR-01` (`027`), validasi (`028`), handoff (`021`) | `015, 016, 017, 019, 021, 027, 028, 046, 047, 049` | M1 + `TASK-050/051` | Klaim sekali + Turnstile; 2 dasar hukum UU PDP; 2 TA aktif ditolak | `TASK-027` menunggu `TASK-046` (FS) |
| **M3 — UI Live R1** | Layar R1 pada aplikasi `templ` live sesuai WCAG 2.1 AA | Pola state (`022`), a11y AA (`023`), reuse `packages/ui` (`024`), layar `SCR-01–03` (`029`), `TeamSwitcher` (`030`), QA breakpoint 4 browser (`031`) | `022, 023, 024, 029, 030, 031` | M1/M2 + `TASK-053` | 375/768/1440 px lolos di Chrome/Firefox/Safari (iOS+macOS)/Edge; 0 temuan a11y HIGH; tanpa bottom nav | Perbaikan kontras OKLCH & arsip 12 prototype statis (`TASK-053`) |
| **M4 — Quality & Isolasi** | Bukti mutu otomatis, coverage ≥80% domain/app & 0 kebocoran | Unit domain/app (`033`), integration DB (`034`), contract 18 ops (`036`), isolasi 100× (`037`), a11y live (`039`), audit logging (`041`), vuln scan (`042`) | `033, 034, 036, 037, 039, 041, 042` | M2/M3 | **18 operasi** `openapi.yaml` SSOT cocok; coverage ≥80% domain/app & ≥60% total; 0 kebocoran; 0 HIGH CVE | Coverage `TASK-033` (61,8% / 20,0%) harus naik ke ≥80% |
| **M4.5 — Hardening Remediasi (Tahap 2)** | Menutup seluruh temuan audit `Q1–Q13` sebelum UAT | Audit `schema-review-R1.1.md` + `000010+` (`050`); hardening keamanan, 18 ops & outbox (`051`); repo bersih, branch protection, CI Trivy/`gosec`/`gitleaks`, `compose.prod.yml` + `staging` + `k6` + backup (`052`); WCAG 2.1 AA OKLCH & arsip prototype (`053`) | `050, 051, 052, 053` | M0 + Tahap 1 docs | DBA sign-off `000010+`; branch protection aktif; CI hard-gate hijau; backup/restore drill RPO ≤24 jam lulus | `BL-003` (branch protection) & `BL-004` (kredensial staging/prod) |
| **M5 — Pilot UAT & Go-Live R1 (Tahap 3)** | Validasi pengguna nyata & kesiapan operasional produksi | README (`009`), API token (`012`), outbox/webhook (`020`), Playwright E2E 4 browser (`038`), UAT persona pilot (`040`), threat model (`043`), rate limit (`044`), smoke check (`045`) | `009, 012, 020, 038, 040, 043, 044, 045` | M3 + M4 + M4.5 | E2E Chrome/Firefox/Safari/Edge hijau; `k6` 200 CCU/50 RPS/p95<300ms; UAT persona 100% PASS; Go/No-Go ditandatangani | **`BL-006` REOPENED** — akuisisi yayasan pilot nyata (`Q3`) |

## 2. Roadmap Tunggal Pasca-R1 (`R2–R7` — Dibekukan Selama R1 per `Q1`, `Q3`)

Seluruh ekspansi fitur `R2–R7` **dibekukan** sampai P0 R1 dan Tahap 2 selesai. Enam tabel beta (`migrations/000002–000009`) dan endpoint beta dalam 18 operasi dipertahankan dalam status *frozen* dengan audit formal `schema-review-R1.1.md` (`Q1`).

- **R2 — Akademik, PPDB & Offline Dasar**: PPDB 2 tahap bayar (`Biaya Pendaftaran` & `Biaya Daftar Ulang`, `Q7`), `F-23.3` impor nilai eksternal (`Q3`), nilai/rapor (`FEAT-011/014`), PWA absensi offline (`US-11-05`, `Q3`/`Q10`), `F-11.6` notifikasi push + email (`Q3`), `samber/hot` & Google OAuth (`Q10`), kartu QR dasar (`FEAT-020`), website/blog/agenda & ekstrakurikuler.
- **R3 — Keuangan, Portal Wali & WAL PITR**: Tagihan, waterfall pembayaran parsial, denda sebelum lunas, diskon maks 100% (`Q7`), cicilan/refund/donasi (`FEAT-012/015`), Portal Wali (`FEAT-016`), surat bernomor, upgrade backup WAL PITR (RPO ≤15 menit, `Q11`).
- **R4 — Kepegawaian**: Penempatan tugas pegawai (`FEAT-009`), penugasan & guru pengganti (`FEAT-022`), kontrak & kinerja pegawai.
- **R5 — Pesantren, Asrama & Aset**: Kamar asrama (`Check-in Asrama`, `Q7`), UKS/gizi (`FEAT-017`), inventaris/perpustakaan/toko & dompet/uang saku offline over-limit piutang (`FEAT-023`, `Q7`).
- **R6 — SaaS, Penggajian & Alumni**: Super Admin tenant/langganan, penggajian (`F-22`), alumni (`FEAT-027/028`).
- **R7 — Integrasi, SMS & Analitik Prediktif**: API/webhook penuh (`FEAT-026`), notifikasi SMS (`F-11.6`, `Q3`), integrasi Dapodik/EMIS (`TASK-048`, `PL-040`), KPI/report builder & analitik prediktif (`FEAT-024/025`).

## 3. Aturan Tanggal

Tidak ada tanggal kalender absolut yang diterbitkan sebelum yayasan pilot nyata (`BL-006`) terkonfirmasi dan Tahap 2 (`TASK-050..053`) selesai.
