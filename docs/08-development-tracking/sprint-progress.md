# Milestone & Sprint Progress — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Terakhir diperbarui: 30 November 2026 (Rekonsiliasi dengan `task-status.md` pasca PR #1–#10)

> **Model Eksekusi Nyata (`Q2` / `PL-051`)**: Eksekusi dijalankan oleh **1 developer + AI-assisted + human reviewer** berdasarkan urutan **milestone prioritas & quality gate**, bukan simulasi kapasitas 3,0 FTE (180 jam/sprint). Pengelompokan S1–S5 di bawah dipertahankan sebagai referensi struktural backlog agar seluruh angka SP tetap dapat ditelusuri 100% terhadap `task-status.md`.

## 1. Ringkasan Progres Tersinkronisasi (Sesuai `task-status.md`)

Angka berikut diambil dari tabel ringkasan di `task-status.md` setelah rekonsiliasi 30 November 2026. Rincian per task tetap berada di file tersebut; dokumen ini tidak mempertahankan angka per-milestone lama yang sudah tertinggal.

| Status | Jumlah Task | Total SP | Catatan |
|---|---:|---:|---|
| **DONE** | **19** | **104** | Termasuk `TASK-042` (Trivy hard gate aktif). |
| **IN REVIEW** | **31** | **160** | Termasuk `TASK-027/029/030/038/046/047/050/051/052`. |
| **IN PROGRESS** | **1** | **5** | `TASK-040`, menunggu `BL-006` dan Go/No-Go. |
| **READY** | **1** | **5** | `TASK-053`. |
| **BLOCKED** | **0** | **—** | Tidak ada. |
| **BACKLOG** | **1** | **—** | `TASK-048`, deferred pasca-R1. |
| **Total** | **53** | **274** | `TASK-001` s.d. `TASK-053`. |

## 2. Progres Tahapan Remediasi (`Q14`)

| Tahap | Cakupan | Quality Gate Keluar | Status |
|---|---|---|---|
| **Tahap 1 — Sinkronisasi Dokumen & Kontrak** | Penyelarasan `BRD/PRD/AC/SRS/ADR/OpenAPI/ERD/UI/Planning/Approval/Tracking` terhadap `Q1–Q14` | 0 kontradiksi antar-dokumen, 0 mojibake UTF-8, angka tracking 100% sinkron | **IN PROGRESS** |
| **Tahap 2A — DB & Audit Beta (`TASK-050`)** | `schema-review-R1.1.md` + migrasi forward-only `000010+` + role `postren_platform_admin` | Sign-off DBA manusia; `migrate up/down/up` + `seed.sql` hijau | **IN REVIEW** (signed & terverifikasi lokal, staging belum) |
| **Tahap 2B — Security & 18 Ops SSOT (`TASK-051`)** | `fail-fast`, SHA-256 session, anti-SSRF, PII per-tenant, 18 operasi SSOT, outbox worker, 2 dasar hukum UU PDP, `validator/v10`, HTMX v2 self-host | `check:contract` 18/18 hijau; 0 HIGH open pada `threat-model.md` | **IN REVIEW** (SSOT 18/18 hijau & threat model v1.5 7/9 VERIFIED; adapter S3/MinIO dan MFA enforcement di login terverifikasi; rute enrollment/impersonasi dan wiring HTTP storage masih terbuka) |
| **Tahap 2C — CI/CD Hard-Gates & Prod (`TASK-052`)** | Repo bersih + branch protection (`BL-003`), Trivy, `golangci-lint`, `gosec`, `gitleaks`, coverage ≥60%/≥80%, `compose.prod.yml` + Caddy + `staging` + `pg_dump` S3/R2 + `k6` | Branch protection aktif; CI hard-gate hijau; backup drill & k6 lolos | **IN REVIEW** (protection & CI hijau, Vercel/staging/k6/backup belum) |
| **Tahap 2D — WCAG 2.1 AA & Live UI (`TASK-053`)** | Perbaikan kontras OKLCH, spek/state pattern R1, arsip 12 prototype statis | 0 temuan CRITICAL/HIGH WCAG 2.1 AA pada `templ` live | **READY** |
| **Tahap 2E — Penuntasan P0 R1** | `TASK-046`, `TASK-047`, `TASK-027`, `TASK-029`, `TASK-030`, `TASK-038` | Semua P0 R1 `DONE`; E2E live 4 browser hijau | **IN REVIEW** (E2E live PASS, Safari nyata & UAT pilot belum) |
| **Tahap 3 — Pilot UAT Go-Live R1 (`TASK-040`)** | Akuisisi yayasan pilot nyata (`BL-006`) + eksekusi UAT persona live `templ` | 100% skenario `uat-plan.md` PASS; tabel Go/No-Go ditandatangani | **IN PROGRESS (blocked `BL-006` & `TASK-038`)** |

## 3. Catatan Pelaksanaan (29 November 2026)

- **Re-baseline Jujur (`CH-EXEC-066`, 29 Nov 2026)**: Progres diperbarui dari snapshot lama 37 SP menjadi angka pada saat itu (**109 SP DONE / 20 task**, **103 SP IN REVIEW / 21 task**, **5 SP IN PROGRESS / 1 task**, **52 SP READY / 9 task**, **5 SP BLOCKED / 1 task**). Angka ini adalah catatan historis; angka berlaku ada di bagian 1 dan di `task-status.md`.
- **14 Task Diturunkan Status**: `TASK-003, 004, 007, 008, 009, 013, 017, 018, 021, 022, 023, 031, 032` → `IN REVIEW` dan `TASK-040` → `IN PROGRESS` karena masih memiliki gap nyata / pelanggaran FS / gate Q12/Q13/BL-006.
- **Blocker Aktif**:
  - `BL-003` (**RESOLVED**): repo bersih aktif di `nazhoir/postren-r1` dan branch protection server-side terpasang di `main`/`develop` (bukti PR #1 dan `gh api`). Sisa Q12: penghapusan project Vercel lama `app-postren`, staging, `k6`, dan drill backup.
  - `BL-004` (**OPEN**): kredensial staging/produksi SMTP relay, Turnstile, S3/MinIO.
  - `BL-006` (**REOPENED**): akuisisi yayasan pilot nyata sebelum UAT Go-Live R1 (`Q3`).
- **Keputusan Terkunci**: `D-053`–`D-066` / `PL-050`–`PL-063` (`Q1–Q14`, disetujui di `docs/approval/phase-5-approval.md`).
