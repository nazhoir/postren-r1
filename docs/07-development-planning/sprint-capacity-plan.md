# Execution Capacity & Quality Gate Plan — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q2` / `PL-051`)
Tanggal: 29 November 2026

> **Penggantian Model Kapasitas (`Q2`)**: Rumus simulasi lama `10 hari × 6 jam × 3.0 FTE = 180 jam/sprint` **resmi dihapus**. Proyek Postren dieksekusi oleh **1 developer + AI-assisted + human reviewer** dengan kendali **Work-In-Progress (WIP) limit**, **urutan prioritas milestone**, dan **quality gate wajib**.

## 1. Struktur Kapasitas Eksekusi Nyata

| Pelaku Eksekusi | Kapasitas Nyata | Tanggung Jawab Inti | Batas WIP / Ritme |
|---|---|---|---|
| **1 Developer (Primary Builder)** | 1 orang penuh pada alur prioritas | Keputusan arsitektur, review kode AI, integrasi sistem, verifikasi lokal/CI, deploy staging | Maks **1–2 task aktif bersamaan** agar konteks tidak terpecah |
| **AI Coding Assistants** | On-demand accelerator | Drafting kode/test/migrasi/dokumentasi, refaktor terarah, verifikasi silang antar-dokumen | Tidak boleh menandai `DONE` atau bypass gate tanpa verifikasi manusia |
| **Human Reviewer (PO / DBA / Security / QA)** | Gatekeeper per milestone | Sign-off DBA (`schema-review-R1.1.md`), review PR kritis, keputusan scope/bisnis, akuisisi pilot (`BL-006`), sign-off Go/No-Go UAT | Review wajib pada setiap gerbang milestone & perubahan skema/keamanan |

## 2. Rencana Urutan Milestone & Beban Sisa (Sinkron `task-status.md`)

| Urutan Prioritas | Milestone / Tahap | Task Kunci | Total SP | Sisa SP Belum DONE | Quality Gate Keluar |
|---|---|---|---:|---:|---|
| **1 (Aktif)** | **Tahap 1 — Zero-Contradiction Docs** | Sinkronisasi seluruh `docs/` (`Q1–Q14`) | — | — | 0 kontradiksi antar-dokumen, 0 mojibake UTF-8, angka tracking 100% sinkron |
| **2** | **Tahap 2A — Audit Beta & DB `000010+`** | `TASK-050`, penutupan `007, 008, 017` | 29 | 29 | `schema-review-R1.1.md` SIGNED DBA; `migrate up/down/up` + `seed.sql` hijau |
| **3** | **Tahap 2B — Security, 18 Ops & Worker** | `TASK-051`, penutupan `013, 018, 020, 041, 043` | 42 | 42 | `check:contract` 18/18 hijau; 0 HIGH open pada `threat-model.md`; outbox & 2 dasar hukum UU PDP aktif |
| **4** | **Tahap 2C — Repo Bersih, CI & Prod** | `TASK-052`, penutupan `003, 004, 009, 032, 033` | 22 | 22 | Branch protection aktif (`BL-003`); Trivy/`golangci-lint`/`gosec`/`gitleaks` hard gate; coverage ≥60% total & ≥80% domain/app; `compose.prod.yml` + `staging` + backup drill |
| **5** | **Tahap 2D — WCAG 2.1 AA & Live UI** | `TASK-053`, penutupan `021, 022, 023, 025, 026, 028, 031, 039` | 36 | 36 | Kontras OKLCH AA lulus; 12 prototype statis diarsipkan; shell/auth state siap di `templ` live |
| **6** | **Tahap 2E — Penuntasan P0 R1** | `TASK-046, 047, 027, 029, 030, 038` | 31 | 31 | Semua alur inti R1 live di `templ`; Playwright E2E lulus di Chrome, Firefox, Safari (iOS/macOS), Edge |
| **7** | **Tahap 3 — Pilot UAT Go-Live R1** | `TASK-040` (+ `BL-006` yayasan pilot) | 5 | 5 | Yayasan pilot nyata terkonfirmasi; UAT persona 100% PASS; `k6` (200 CCU/50 RPS/p95<300ms) & Go/No-Go ditandatangani |
| **Total Sisa Aktif** | **Seluruh pekerjaan belum `DONE`** | **32 task aktif** *(21 IN REVIEW + 1 IN PROGRESS + 9 READY + 1 BLOCKED)* | **165** | **165** | **+ 20 task DONE (109 SP) + 1 deferred (`048`) = 53 task / 274 SP** |

## 3. Aturan Pengendalian Beban

1. **Pembekuan Ekspansi (`Q1`)**: Fitur R2/R3/R7 dibekukan sepenuhnya sampai seluruh P0 R1 dan Tahap 2 tuntas.
2. **Quality Gate di Atas Kecepatan**: Tidak ada task yang boleh dipromosikan ke `DONE` bila masih menyimpan `TODO`, pelanggaran FS, atau coverage di bawah ambang.
3. **Pengelolaan Hambatan**: Jika terdapat jeda jadwal developer atau human reviewer, sesuaikan urutan milestone — jangan melewati review atau menurunkan standar pengujian.
