# Definition of Ready (DoR) — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q1–Q14` · 29 November 2026)

Sebuah task boleh mulai dieksekusi hanya jika **seluruh** kriteria relevan di bawah terpenuhi.

| # | Kriteria | Cara Cek |
|---:|---|---|
| 1 | Deskripsi & objective jelas | Task ID, judul, objective, dan ruang lingkup ada di `task-breakdown.md` |
| 2 | Acceptance criteria testable | Kolom AC memuat kondisi biner yang dapat diuji otomatis/terukur, bukan kalimat normatif umum |
| 3 | Traceability requirement tersedia | Kolom `Ref` merujuk F-code, AC, ADR, SRS, `openapi.yaml`, atau keputusan `Q1–Q14` yang nyata |
| 4 | Dependencies diketahui & valid | Tercatat di `task-dependencies.md` dan `task-breakdown.md` tanpa konflik atau siklus |
| 5 | Desain UI tersedia (untuk task FE) | `DESIGN.md` v1.1 (OKLCH, `AppSidebar`/`Sheet` tanpa bottom nav), `design-handoff.md`, dan state pattern R1 |
| 6 | Kontrak API tersedia (untuk task API/FE) | `docs/technical/openapi.yaml` (OpenAPI 3.0.3 — **18 operasi SSOT**, `Q8`) |
| 7 | Spesifikasi DB tersedia (untuk task DB) | `schema-review-R1.md` SIGNED; migrasi baru `000010+` & audit beta merujuk `schema-review-R1.1.md` (`Q1`, `Q9`) |
| 8 | Estimasi SP tersedia | Story Points Fibonacci (≤8 SP) tercantum di `task-breakdown.md` & `effort-estimation.md` |
| 9 | Pelaksana & gate review jelas | Fungsi pelaksana (`Developer + AI`) dan human gate (`DBA`/`Security`/`QA`/`PO`) jelas di `resource-allocation.md` |
| 10 | Tidak ada blocker DoR kritis | Tidak berstatus `NEEDS CLARIFICATION` pada keputusan inti |

Status DoR: **`READY`**, **`NOT READY`**, **`BLOCKED`**, **`NEEDS CLARIFICATION`**.

## Audit DoR Backlog Sisa Aktif (Snapshot 29 November 2026)

Status eksekusi lengkap seluruh 53 task dipelihara di **`../08-development-tracking/task-status.md` (SSOT)**. Tabel ini merangkum kesiapan task yang **belum mulai diimplementasi (`READY` / `BLOCKED` / `BACKLOG`)**:

| Task | Status DoR | Prasyarat & Catatan Kesiapan |
|---|---|---|
| `TASK-050` (Tahap 2A DB `000010+`) | **READY** | Prasyarat `TASK-005`/`006` sudah `DONE`; cakupan `schema-review-R1.1.md` & `000010+` terkunci di `Q1` & `Q9`. Wajib sign-off DBA manusia sebelum `migrate up` produksi. |
| `TASK-051` (Tahap 2B Security & 18 Ops) | **READY** *(FS `TASK-050`)* | Kontrak `openapi.yaml` 18 operasi & spesifikasi hardening terkunci di `Q4`, `Q6`, `Q8`, `Q9`, `Q10`. Mulai segera setelah `TASK-050` selesai. |
| `TASK-052` (Tahap 2C CI/Repo/Prod) | **READY** *(FS `TASK-050`)* | Target repo bersih, branch protection (`BL-003`), Trivy/`gosec`/`gitleaks`, coverage gate, dan `compose.prod.yml` terkunci di `Q11` & `Q12`. |
| `TASK-053` (Tahap 2D WCAG & Live UI) | **READY** | Arah OKLCH WCAG 2.1 AA, arsip 12 prototype statis, dan target 4 browser terkunci di `Q13`. Dapat dijalankan paralel dengan `TASK-050/051`. |
| `TASK-046` (Klaim Akun) | **READY** *(FS `TASK-051`)* | Alur kode aktivasi sekali pakai/OTP + NIK/DOB + Turnstile terkunci di `Q6`. |
| `TASK-047` (Relasi Keluarga) | **READY** *(FS `TASK-050`)* | Skema tabel keluarga & riwayat pendidikan disiapkan pada migrasi `000010+` (`Q9`). |
| `TASK-027` (Form `SCR-01`) | **BLOCKED** | Desain `SCR-01` siap, tetapi endpoint klaim menunggu selesainya `TASK-046` (FS). |
| `TASK-029` (Layar `SCR-01–03`) | **READY** *(FS `027/047/053`)* | `BL-005` RESOLVED (`SCR-03` = daftar siswa aktif & relasi wali); eksekusi penuh mengikuti selesainya prasyarat. |
| `TASK-030` (`TeamSwitcher`) | **READY** | Logo SVG final (`PL-030`) tersedia; integrasi dengan sesi & `AppSidebar` (`TASK-025/026`). |
| `TASK-038` (Playwright E2E 4 Browser) | **READY** *(FS `027/029/030/053`)* | Cakupan E2E R1 terkunci (`PL-032`, `Q13`: `US-11-05` offline dipindah ke R2). |
| `TASK-040` (UAT Pilot) | **IN PROGRESS (Blocked Eksekusi)** | `uat-plan.md` v2.0 siap, tetapi eksekusi UAT terblokir oleh `TASK-038` (FS) dan **`BL-006` REOPENED** (akuisisi yayasan pilot nyata, `Q3`). |
| `TASK-048` (Dapodik/EMIS) | **BACKLOG (Deferred)** | Ditunda ke pasca-R1 (`PL-040`); tidak masuk komitmen R1. |

> *Catatan*: Sebanyak 20 task sudah berstatus `DONE` dan 21 task berstatus `IN REVIEW` (sedang menuntaskan gap spesifik yang tercatat pada `task-status.md`).
