# Retrospective — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Terakhir diperbarui: 29 November 2026 (Model Eksekusi 1 Developer + AI-Assisted + Human Reviewer — `Q2`)

Dokumen ini mencatat pembelajaran objektif pada setiap akhir milestone / fase audit agar cacat proses tidak terulang.

## 1. Catatan Retrospektif per Milestone

| Milestone / Fase | Tanggal | Yang Berjalan Baik | Yang Gagal / Temuan Audit | Tindakan Perbaikan | Owner | Status |
|---|---|---|---|---|---|---|
| **M0–M2 & Audit Menyeluruh (Pra-Remediasi)** | 29 Nov 2026 | Fondasi Fiber v3 + `pgx/v5`, isolasi RLS 100× (`TASK-037`), 19 test integrasi testcontainers, dan `schema-review-R1.md` berhasil dibangun dengan cepat. | (1) 14 task ditandai `DONE` terlalu cepat padahal masih ada `TODO`/FS gap; (2) 6 tabel beta (`000002–000009`) dibuat tanpa audit DBA formal; (3) dokumen planning masih memakai simulasi fiktif 3,0 FTE (180 jam) & `sprint-progress.md` tertinggal di 37 SP; (4) `BL-006` ditutup hanya dengan kriteria tanpa yayasan pilot nyata; (5) mojibake UTF-8 muncul di `task-status.md` dan urutan kronologis `change-log.md` terbalik di tengah tabel. | Seluruh temuan dikunci dalam keputusan **`Q1–Q14`** (`phase-5-approval.md`): Tahap 1 sinkronisasi dokumen nol kontradiksi, downgrade jujur 14 task, hapus simulasi FTE, buka kembali `BL-006`, selesaikan `BL-003` sampai repo bersih + branch protection aktif, dan jalankan Tahap 2 (`TASK-050..053`) sebelum menuntaskan P0 R1 (`TASK-027/029/030/038/046/047`). | Developer + Human Reviewer | **COMPLETED (ACTIONS ACTIVE)** |
| **Tahap 1 — Sinkronisasi Dokumen & Kontrak** | `[TBD]` | — | — | — | Developer + Human Reviewer | IN PROGRESS |
| **Tahap 2 — Hardening DB/Sec/CI/WCAG & P0 R1** | `[TBD]` | — | — | — | Developer + Human Reviewer | PLANNED |
| **Tahap 3 — Pilot UAT Go-Live R1** | `[TBD]` | — | — | — | Product Owner + QA Lead | PLANNED |

## 2. Pertanyaan Wajib Setiap Akhir Milestone

1. Apakah seluruh quality gate milestone tercapai dengan bukti nyata (log CI, coverage, test integrasi/E2E), bukan klaim manual?
2. Apakah ada task yang ditandai `DONE` saat masih menyisakan `TODO`, pelanggaran FS, atau blocker `OPEN`?
3. Apakah `task-status.md`, `sprint-progress.md`, `blocker-log.md`, dan `change-log.md` 100% sinkron pada akhir milestone?
4. Apakah ada migrasi atau perubahan kontrak API yang lolos tanpa audit DBA (`schema-review`) atau pembaruan `openapi.yaml` SSOT?
5. Apakah QA, keamanan (`gosec`, Trivy, `gitleaks`), dan aksesibilitas WCAG 2.1 AA berjalan di dalam milestone, bukan ditunda?
6. Apakah pembekuan fitur R2/R3/R7 (`Q1`) dipatuhi sepenuhnya hingga P0 R1 selesai?

## 3. Prinsip Evaluasi (`Q2`)

Kecepatan eksekusi dievaluasi dari **penyelesaian milestone dan kelulusan quality gate** (0 defect CRITICAL/HIGH, coverage ≥60% total / ≥80% domain+app, 0 kontradiksi dokumen), bukan dari konversi jam kerja FTE simulasi.
