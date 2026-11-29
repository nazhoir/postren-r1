# Resource & Responsibility Assignment — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q2` / `PL-051`)
Tanggal: 29 November 2026

> **Koreksi Model Sumber Daya (`Q2`)**: Dokumen sebelumnya menyebut "13 peran" (dengan tabel berisi 12 baris) serta menyimulasikan 3,0–3,5 FTE fiktif. Struktur resmi proyek Postren menggunakan **3 aktor eksekusi nyata** (**1 Developer + AI-Assisted + Human Reviewer**) yang menjalankan **6 fungsi/topi tanggung jawab** di bawah ini secara terukur.

## 1. Aktor Eksekusi Nyata (3 Aktor)

| Aktor | Sifat | Tanggung Jawab Utama | Otoritas Gate |
|---|---|---|---|
| **Developer (1 orang)** | Eksekutor utama (manusia) | Implementasi backend Go, frontend `templ`/Tailwind, migrasi SQL, konfigurasi Docker/CI, review hasil AI, eksekusi test lokal/staging | Merakit PR & memastikan seluruh test otomatis hijau |
| **AI Coding Assistants** | Akselerator teknis (sub-agent) | Penulisan draft kode/test/migrasi/dokumen, audit konsistensi silang, analisis keamanan/arsitektur | **Tidak memiliki otoritas sign-off**; seluruh keluaran wajib diverifikasi developer & CI |
| **Human Reviewer (Product Owner / Sponsor / DBA)** | Penjamin mutu & pemilik keputusan (manusia) | Keputusan scope/bisnis (`Q1–Q14`), sign-off DBA (`schema-review-R1.md` & `R1.1.md`), review PR kritikal, akuisisi yayasan pilot (`BL-006`), persetujuan Go/No-Go R1 | Otoritas tunggal untuk approval gate & rilis produksi |

## 2. Matriks Fungsi & Tanggung Jawab (6 Fungsi)

| # | Fungsi / Topi | Aktor Pelaksana | Aktor Peninjau (Gate) | Cakupan Task Utama |
|---:|---|---|---|---|
| 1 | **Product & Governance** | Human Reviewer (PO) + AI | Product Owner / Sponsor | Scope `R1–R7` (`Q1`, `Q3`), `BL-006` pilot nyata, `decision-log`, `change-log`, `phase-*-approval.md` |
| 2 | **Architecture & Backend Go** | Developer + AI | Human Reviewer | `TASK-001, 002, 011–020, 046, 047, 049, 051` |
| 3 | **Database & RLS Governance** | Developer + AI | **Human DBA Reviewer (wajib)** | `TASK-005, 006, 007, 008, 050` (`schema-review-R1.1.md`, migrasi `000010+`, `postren_platform_admin`) |
| 4 | **Frontend `templ` & WCAG 2.1 AA** | Developer + AI | Human Reviewer / QA | `TASK-021–031, 039, 053` (OKLCH AA, `AppSidebar`/`Sheet`, live `templ`) |
| 5 | **DevOps, CI/CD & Infrastruktur** | Developer + AI | Human Reviewer | `TASK-003, 004, 009, 010, 045, 052` (clean repo, branch protection, Trivy/`gosec`/`gitleaks`, `compose.prod.yml`, Caddy, backup S3/R2) |
| 6 | **QA, Security & UAT** | Developer + AI + Peserta Pilot | Human Reviewer / QA Lead | `TASK-032–038, 040–044` (coverage ≥60%/≥80%, 18 ops contract, 100× RLS, Playwright 4 browser, `k6`, DAST, UAT persona) |

## 3. Aturan Assignment & Pemisahan Tugas

1. Setiap task pada `task-breakdown.md` memiliki satu fungsi penanggung jawab yang jelas (`Developer + AI` sebagai pelaksana, disertai gate peninjau manusia bila menyentuh DB/Keamanan/Rilis).
2. **Wajib Sign-Off Manusia**: perubahan skema migrasi (`000010+`), kebijakan RLS/role DB (`postren_app` & `postren_platform_admin`), keputusan scope/waiver CVE, dan keputusan Go/No-Go UAT tidak boleh disetujui secara otomatis oleh AI.
3. QA dan keamanan melekat pada setiap milestone (`TASK-032..044`, `TASK-051/052`), bukan ditunda hingga akhir proyek.
