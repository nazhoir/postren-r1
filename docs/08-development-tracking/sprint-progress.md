# Milestone & Sprint Progress — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Terakhir diperbarui: 29 November 2026 (Sinkronisasi Penuh dengan `task-status.md` · `Q2`, `Q14`)

> **Model Eksekusi Nyata (`Q2` / `PL-051`)**: Eksekusi dijalankan oleh **1 developer + AI-assisted + human reviewer** berdasarkan urutan **milestone prioritas & quality gate**, bukan simulasi kapasitas 3,0 FTE (180 jam/sprint). Pengelompokan S1–S5 di bawah dipertahankan sebagai referensi struktural backlog agar seluruh angka SP tetap dapat ditelusuri 100% terhadap `task-status.md`.

## 1. Ringkasan Progres Tersinkronisasi (100% Sesuai `task-status.md`)

| Kelompok Backlog | Fokus Milestone | Total Task | Planned SP | DONE (Task / SP) | IN REVIEW (Task / SP) | IN PROGRESS (Task / SP) | READY / BLOCKED (Task / SP) | Status |
|---|---|---:|---:|---:|---:|---:|---:|---|
| **S1** (`M0`) | Fondasi, config, skema R1, fixture | 9 | 42 | 5 / **27** | 4 / 15 | 0 / 0 | 0 / 0 | IN REVIEW (tunggu Q12 & 007/032) |
| **S2** (`M1`) | Tenant, auth/CSRF, RBAC, fondasi API, shell | 7 | 53 | 2 / **16** | 5 / 37 | 0 / 0 | 0 / 0 | IN REVIEW (tunggu 008/013/018/025/026) |
| **S3** (`M2`) | Data inti, NIY, klaim, PDP, akademik, `SCR-01` | 10 | 50 | 4 / **23** | 3 / 14 | 0 / 0 | 3 / 13 (`046,047` READY; `027` BLOCKED) | IN PROGRESS (fokus P0 R1) |
| **S4** (`M3–M4`) | UI `SCR-01–03`, switcher, integrasi, isolasi, a11y, audit | 12 | 56 | 4 / **24** | 6 / 22 | 0 / 0 | 2 / 10 (`029,030` READY) | IN PROGRESS (fokus P0 R1 & coverage ≥80%) |
| **S5** (`M5`) | Outbox/webhook, E2E live, UAT pilot, threat model, smoke | 9 | 42 | 4 / **14** | 3 / 15 | 1 / 5 (`040`) | 1 / 8 (`038` READY) | IN PROGRESS (menunggu Tahap 2 & `BL-006`) |
| **Subtotal Baseline R1** | **47 task R1 awal** | **47** | **243** | **19 / 104** | **21 / 103** | **1 / 5** | **6 / 31** | **42,8% SP DONE** |
| **Tambahan Beta** | `TASK-049` (`payment_ledger` append-only) | 1 | 5 | 1 / **5** | 0 / 0 | 0 / 0 | 0 / 0 | DONE (masuk audit `TASK-050`) |
| **Remediasi Tahap 2** | `TASK-050`–`TASK-053` (DB `000010+`, Sec/18 Ops, CI/Prod, WCAG) | 4 | 26 | 0 / **0** | 0 / 0 | 0 / 0 | 4 / 26 | READY (sesuai urutan `Q14`) |
| **Deferred** | `TASK-048` (Dapodik/EMIS pasca-R1) | 1 | — | 0 / 0 | 0 / 0 | 0 / 0 | 1 / — (`BACKLOG`) | DEFERRED (`PL-040`) |
| **Grand Total** | **`TASK-001` s.d. `TASK-053`** | **53** | **274** | **20 / 109** | **21 / 103** | **1 / 5** | **11 / 57** *(+1 deferred)* | **39,8% SP DONE** |

## 2. Progres Tahapan Remediasi (`Q14`)

| Tahap | Cakupan | Quality Gate Keluar | Status |
|---|---|---|---|
| **Tahap 1 — Sinkronisasi Dokumen & Kontrak** | Penyelarasan `BRD/PRD/AC/SRS/ADR/OpenAPI/ERD/UI/Planning/Approval/Tracking` terhadap `Q1–Q14` | 0 kontradiksi antar-dokumen, 0 mojibake UTF-8, angka tracking 100% sinkron | **IN PROGRESS** |
| **Tahap 2A — DB & Audit Beta (`TASK-050`)** | `schema-review-R1.1.md` + migrasi forward-only `000010+` + role `postren_platform_admin` | Sign-off DBA manusia; `migrate up/down/up` + `seed.sql` hijau | **READY** |
| **Tahap 2B — Security & 18 Ops SSOT (`TASK-051`)** | `fail-fast`, SHA-256 session, anti-SSRF, PII per-tenant, 18 operasi SSOT, outbox worker, 2 dasar hukum UU PDP, `validator/v10`, HTMX v2 self-host | `check:contract` 18/18 hijau; 0 HIGH open pada `threat-model.md` | **READY** |
| **Tahap 2C — CI/CD Hard-Gates & Prod (`TASK-052`)** | Repo bersih + branch protection (`BL-003`), Trivy, `golangci-lint`, `gosec`, `gitleaks`, coverage ≥60%/≥80%, `compose.prod.yml` + Caddy + `staging` + `pg_dump` S3/R2 + `k6` | Branch protection aktif; CI hard-gate hijau; backup drill & k6 lolos | **READY** |
| **Tahap 2D — WCAG 2.1 AA & Live UI (`TASK-053`)** | Perbaikan kontras OKLCH, spek/state pattern R1, arsip 12 prototype statis | 0 temuan CRITICAL/HIGH WCAG 2.1 AA pada `templ` live | **READY** |
| **Tahap 2E — Penuntasan P0 R1** | `TASK-046`, `TASK-047`, `TASK-027`, `TASK-029`, `TASK-030`, `TASK-038` + penutupan 21 task `IN REVIEW` | Semua P0 R1 `DONE`; E2E Playwright 4 browser hijau | **READY / BLOCKED (`027`)** |
| **Tahap 3 — Pilot UAT Go-Live R1 (`TASK-040`)** | Akuisisi yayasan pilot nyata (`BL-006`) + eksekusi UAT persona live `templ` | 100% skenario `uat-plan.md` PASS; tabel Go/No-Go ditandatangani | **IN PROGRESS (blocked `BL-006` & `TASK-038`)** |

## 3. Catatan Pelaksanaan (29 November 2026)

- **Re-baseline Jujur (`CH-EXEC-066`)**: Progres diperbarui dari snapshot lama yang tertahan di 37 SP menjadi angka aktual terverifikasi (**109 SP DONE / 20 task**, **103 SP IN REVIEW / 21 task**, **5 SP IN PROGRESS / 1 task**, **52 SP READY / 9 task**, **5 SP BLOCKED / 1 task**).
- **14 Task Diturunkan Status**: `TASK-003, 004, 007, 008, 009, 013, 017, 018, 021, 022, 023, 031, 032` → `IN REVIEW` dan `TASK-040` → `IN PROGRESS` karena masih memiliki gap nyata / pelanggaran FS / gate Q12/Q13/BL-006.
- **Blocker Aktif**:
  - `BL-003` (**OPEN**): branch protection server-side & pembersihan repo (`TASK-052`).
  - `BL-004` (**OPEN**): kredensial staging/produksi SMTP relay, Turnstile, S3/MinIO.
  - `BL-006` (**REOPENED**): akuisisi yayasan pilot nyata sebelum UAT Go-Live R1 (`Q3`).
- **Keputusan Terkunci**: `D-053`–`D-066` / `PL-050`–`PL-063` (`Q1–Q14`, disetujui di `docs/approval/phase-5-approval.md`).
