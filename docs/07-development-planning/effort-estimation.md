# Effort Estimation — Postren (Model 1 Developer + AI-Assisted + Human Reviewer)

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q2` / `PL-051`)
Tanggal: 29 November 2026

> **Perubahan Model Estimasi (`Q2`)**: Simulasi lama berbasis tim fiktif 3,0 FTE (180 jam/sprint dengan konversi O/M/P jam per peran) **dihapus** karena menciptakan ilusi overload semu (367% QA, 211% Backend) dan tidak mencerminkan realitas eksekusi. Estimasi kini memakai **Story Points (SP) Fibonacci sebagai ukuran kompleksitas relatif** yang dipasangkan dengan **urutan milestone prioritas dan quality gate** pada model nyata **1 developer + AI-assisted + human reviewer**.

## 1. Metode

- **Story Points Fibonacci** (`1, 2, 3, 5, 8`) mengukur kompleksitas teknis, risiko integrasi, dan kebutuhan verifikasi (bukan konversi jam kerja tetap).
- Task di atas `8 SP` wajib dipecah sebelum masuk eksekusi (seperti `TASK-015` lama 13 SP → `TASK-015/046/047` sebesar 5/5/3 SP).
- Kemajuan diukur melalui **kelulusan quality gate per milestone** dan rasio SP `DONE` pada `../08-development-tracking/task-status.md` (SSOT), bukan *burn-down* jam fiktif.

## 2. Ringkasan Kompleksitas per Kelompok Milestone (53 Task / 274 SP)

| Kelompok | Fokus Milestone | Daftar Task | Jumlah Task | Total SP | SP DONE | Sisa SP Aktif | Confidence |
|---|---|---|---:|---:|---:|---:|---|
| **S1 (`M0`)** | Fondasi, config, skema R1, fixture | `001, 002, 003, 004, 006, 007, 010, 032, 035` | 9 | 42 | 27 | 15 (`IN REVIEW`) | HIGH |
| **S2 (`M1`)** | Tenant, auth/CSRF, RBAC, fondasi REST, shell | `008, 011, 013, 014, 018, 025, 026` | 7 | 53 | 16 | 37 (`IN REVIEW`) | MEDIUM-HIGH |
| **S3 (`M2`)** | Data inti, NIY, klaim, PDP, akademik, `SCR-01` | `005, 015, 016, 017, 019, 021, 027, 028, 046, 047` | 10 | 50 | 23 | 27 (`14 REV, 8 RDY, 5 BLK`) | MEDIUM |
| **S4 (`M3–M4`)** | UI `SCR-01–03`, switcher, integrasi, isolasi, a11y, audit | `022, 023, 029, 030, 031, 033, 034, 036, 037, 039, 041, 042` | 12 | 56 | 24 | 32 (`22 REV, 10 RDY`) | MEDIUM |
| **S5 (`M5`)** | Outbox/webhook, E2E live, UAT pilot, threat model, smoke | `009, 012, 020, 024, 038, 040, 043, 044, 045` | 9 | 42 | 14 | 28 (`15 REV, 5 PRG, 8 RDY`) | MEDIUM |
| **Subtotal R1 Baseline** | **47 task R1 awal** | `TASK-001` s.d. `TASK-047` | **47** | **243** | **104** | **139** | MEDIUM |
| **Beta Ledger** | Ledger pembayaran append-only (audit via `TASK-050`) | `049` | 1 | 5 | 5 | 0 | HIGH |
| **Remediasi Tahap 2** | DB `000010+`, Security/18 Ops, CI/Prod, WCAG live | `050, 051, 052, 053` | 4 | 26 | 0 | 26 (`READY`) | MEDIUM-HIGH |
| **Deferred** | Dapodik/EMIS pasca-R1 (`PL-040`) | `048` | 1 | — | — | — (`BACKLOG`) | — |
| **Grand Total** | **Seluruh backlog aktif** | **`TASK-001` s.d. `TASK-053`** | **53** | **274** | **109** | **165** *(+1 deferred)* | **MEDIUM** |

## 3. Task Berisiko Tinggi & Titik Perhatian

| Task | SP | Risiko Utama | Pengendalian |
|---|---:|---|---|
| `TASK-050` | 8 | Audit DBA 6 tabel beta (`schema-review-R1.1.md`) & migrasi `000010+` menyentuh banyak tabel | Wajib sign-off DBA manusia & uji `migrate up/down/up` + `seed.sql` |
| `TASK-051` | 8 | Hardening multi-area (SHA-256 session, PII per-tenant, anti-SSRF, 18 ops, outbox worker, 2 dasar hukum UU PDP) | Dipecah per PR terverifikasi; gate `check:contract` 18/18 & security test |
| `TASK-033` | 5 | Coverage `domain` (61,8%) & `application` (20,0%) masih jauh di bawah target ≥80% | Tambahkan table-driven tests secara bertahap sejalan dengan Tahap 2 |
| `TASK-038` | 8 | Playwright E2E baru pada aplikasi `templ` live di 4 browser (Chrome, Firefox, Safari/WebKit, Edge) | Mulai setelah `TASK-027/029/030/053` live; batasi murni pada alur R1 |
| `TASK-040` | 5 | Bergantung akuisisi yayasan pilot nyata (`BL-006` REOPENED) | Jadwal UAT tidak dikunci sebelum yayasan pilot terkonfirmasi tertulis |

## 4. Aturan Kalibrasi

1. Rekam perubahan status dan penyelesaian SP secara sinkron di `../08-development-tracking/task-status.md` dan `sprint-progress.md`.
2. Jangan menaikkan atau menurunkan SP hanya untuk mengejar target kosmetik; revisi kompleksitas hanya dilakukan melalui `../08-development-tracking/change-log.md`.
3. Tidak ada tanggal kalender absolut yang diterbitkan sebelum yayasan pilot (`BL-006`) dan Tahap 2 (`TASK-050..053`) terselesaikan (`PL-007`).
