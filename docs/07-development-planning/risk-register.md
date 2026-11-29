# Risk Register — Postren Development Planning

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Terakhir diperbarui: 29 November 2026 (Sinkronisasi Remediasi Q1–Q14 & `blocker-log.md`)

| Risk ID | Description | Probability | Impact | Mitigation | Owner | Status |
|---|---|---|---|---|---|---|
| DR-01 | Review skema/DDL R1 oleh DBA manusia terlambat → critical path mandek | LOW | HIGH | `schema-review-R1.md` (Q1–Q7) telah **SIGNED/APPROVED** 29 Nov 2026 (`BL-001` RESOLVED). Audit formal lanjutan atas 6 tabel beta (`000002–000009`) dicatat pada `DR-18` (`schema-review-R1.1.md`, Q1). | DBA / Human Reviewer | **CLOSED** |
| DR-02 | `TASK-015` SP 13 terlalu besar → estimasi tidak andal | LOW | MEDIUM | Dipecah menjadi `TASK-015` (5 SP), `TASK-046` (5 SP), `TASK-047` (3 SP) (`BL-002` RESOLVED). | Project Lead | **CLOSED** |
| DR-03 | Kredensial & kesiapan vendor eksternal (SMTP relay produksi, Cloudflare Turnstile, S3/MinIO, serta payment gateway/SMS pasca-R1) | MEDIUM | MEDIUM | Vendor R1 telah dipilih (`PL-039`, `PL-045`, `Q10`): SMTP Mailpit (dev) / relay internal (staging+prod), Cloudflare Turnstile, transfer manual/tunai, S3/MinIO; Dapodik/EMIS ditunda (`TASK-048`), SMS ke R7 (`Q3`). Sisa risiko: penyediaan kredensial staging/prod pada `.env` (`BL-004` OPEN). | Product Owner / DevOps | **OPEN (R1 VENDOR SELECTED)** |
| DR-04 | 110 F-code Deferred atau ekspansi R2/R3/R7 masuk R1 diam-diam | LOW | HIGH | Reverse matrix AC sebagai otoritas; ekspansi fitur R2/R3/R7 dibekukan total hingga P0 R1 tuntas (`Q1`). | Product Owner | **MITIGATED** |
| DR-05 | Gap story/AC pada `F-4.1`, `F-3.1`, `F-9.1`, `F-20.1`, `SCR-03` | LOW | MEDIUM | Diselesaikan melalui `PL-028` (`BL-005` RESOLVED); `SCR-03` ditetapkan untuk daftar siswa aktif & relasi wali di R1. | Business Analyst | **CLOSED** |
| DR-06 | KPI tertentu (`KPI-02/03/05/07/10`) bergantung F-code Deferred / rilis R2–R3 | MEDIUM | MEDIUM | KPI R1 hanya menampilkan agregat nyata dari Postgres (`CH-EXEC-053`); KPI lintas-rilis diukur setelah rilis induknya aktif. | Product Owner | **OPEN (MONITORED)** |
| DR-07 | Persona hipotetis & yayasan pilot nyata belum terakuisisi | HIGH | HIGH | Kriteria skala pilot terkunci (`PL-036`), tetapi **`BL-006` dibuka kembali (`Q3`)** untuk mengakuisisi yayasan pilot nyata sebelum UAT Go-Live R1 (`uat-plan.md` v2.0). | Product Owner | **OPEN (`BL-006` REOPENED)** |
| DR-08 | Beban R2/R5 terlalu besar untuk 1 developer (`R-02`) | MEDIUM | MEDIUM | Ekspansi R2/R3/R7 dibekukan (`Q1`); roadmap tunggal `R1–R7` (`Q3`); eksekusi 1 dev + AI-assisted + human reviewer per milestone (`Q2`). | Developer / Product Owner | **MITIGATED** |
| DR-09 | Penyesuaian RLS & migrasi forward-only `000010+` memicu regresi isolasi atau gagal migrasi | MEDIUM | HIGH | Audit formal `schema-review-R1.1.md`, test `golang-migrate up/down/up` + `seed.sql` di CI (`Q12`), dan 100× test isolasi tenant via `postren_app` & `postren_platform_admin` (`Q9`). | DBA / Security Reviewer | **OPEN (IN PROGRESS)** |
| DR-10 | Perencanaan kapasitas berbasis simulasi 3,0 FTE (180 jam) tidak realistis & memicu overload semu | LOW | MEDIUM | Simulasi jam FTE dihapus dan diganti model **1 developer + AI-assisted + human reviewer** berbasis milestone prioritas & quality gate (`Q2`). | Developer / Human Reviewer | **CLOSED (SUPERSEDED Q2)** |
| DR-11 | Platform CI & host git belum ditentukan | LOW | LOW | GitHub + GitHub Actions aktif (`PL-019/020`); peningkatan repo bersih & hard gate dilacak pada `DR-16`/`DR-17`. | DevOps | **CLOSED** |
| DR-12 | Tanpa velocity historis → prediksi tanggal rilis tidak akurat | MEDIUM | MEDIUM | Tidak menerbitkan tanggal absolut (`PL-007`); kemajuan dilacak via penyelesaian milestone & quality gate nyata (`Q2`). | Developer / Human Reviewer | **MITIGATED** |
| DR-13 | Drift antara `openapi.yaml` (18 operasi SSOT) dengan router/dokumentasi | LOW | MEDIUM | `openapi.yaml` ditetapkan sebagai SSOT (menggantikan `swaggo/swag`, `Q8`) dan diverifikasi otomatis lewat `task check:contract` di CI. | Developer / QA | **MITIGATED (UPDATE 14→18 OPS)** |
| DR-14 | Logo/brand final belum ada → sign-off UI tertunda | LOW | LOW | Logo glyph SVG Postren + wordmark resmi ditetapkan melalui `PL-030`. | UX/UI | **CLOSED** |
| DR-15 | Scope drift ke aplikasi mobile native Android/iOS | LOW | HIGH | Web responsif saja (`D-042/044`), dengan dukungan browser Safari iOS/macOS, Chrome, Firefox, dan Edge (`Q13`). | Product Owner | **MITIGATED** |
| DR-16 | Branch protection belum aktif (repo private Free 403) & history 2024/Vercel masih menempel | HIGH | HIGH | **`BL-003` OPEN** — rencana wajib Q12: buat repo bersih (atau arsip 2024 + hapus Vercel) dan aktifkan branch protection pada `main` & `develop` dengan required check `ci`. | Developer / DevOps | **OPEN (`BL-003`)** |
| DR-17 | Image CVE gate, SAST, secret scanning & coverage gate belum hard-gate di CI | HIGH | HIGH | Rencana wajib Q12: ganti Docker Scout advisory dengan **Trivy** hard gate, tambahkan `golangci-lint`, `gosec`, `gitleaks`, phased coverage gate (≥60% total / ≥80% domain+app), SHA-pinned Actions, serta `migrate up/down/up`. | Developer / Security Reviewer | **OPEN (IN PROGRESS Q12)** |
| DR-18 | 6 tabel beta (`migrations/000002–000009`) belum memiliki sign-off audit DBA formal & terdapat temuan skema (`timestamptz`, trigger `outbox_event`, `blind_index`, composite FK, SHA-256 `session.token`) | HIGH | HIGH | Audit formal melalui `schema-review-R1.1.md` (`Q1`) dan perbaikan melalui migrasi forward-only `000010+` (`Q9`) pada Tahap 2 sebelum UAT R1. | Developer + DBA Human Reviewer | **OPEN (NEW — Q1/Q9)** |

## Blocker Aktif

Lihat `../08-development-tracking/blocker-log.md` untuk status blocker aktif (`BL-003` OPEN, `BL-004` OPEN, `BL-006` REOPENED) beserta target resolusinya.
