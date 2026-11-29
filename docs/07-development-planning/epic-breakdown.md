# Epic Breakdown — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q1`, `Q3`, `Q4`, `Q5`, `Q7`, `Q8`, `Q13` · 29 November 2026)

| ID | Epic | Tujuan | Nilai Bisnis | Parent Requirement | Scope | AC Tingkat Epic | Dependencies |
|---|---|---|---|---|---|---|---|
| EPIC-00 | Cross-cutting & Hardening | Amankan tenant (`app.foundation_id`), sediakan UI `templ` live WCAG 2.1 AA, CI hard-gate Q12 & QA otomatis | KPI-12, kepercayaan pilot | BR-1/11, PRD §9, `Q8–Q13` | F-17.6, UI live `SCR-01–12`, CI/staging/backup | `AC-01-03-03/06/07`, WCAG 2.1 AA, 18 ops SSOT | None (prasyarat epic lain) |
| EPIC-01 | Fondasi & Tata Kelola | Tenant, multi-lembaga, 5 base role + `position_permission`, UU PDP 2 dasar hukum | Hak mengikuti jabatan; patuh UU PDP | BR-1/2/11/12, PRD R1/R6/R7, `Q4–Q5` | F-1.1, F-2.7–2.9, F-13.8–13.10, F-17.x, F-25.x | `AC-01-01-01/02`; `AC-01-02-01/02`; `AC-01-03-01…09` | EPIC-00 |
| EPIC-02 | Akademik & Penilaian | Master akademik (R1); nilai, rapor, RPP/jurnal (R2) | Proses akademik auditable | BR-3, PRD R1/R2 | F-3.x (R1 inti), F-5.x, F-6.x, F-8.8/8.9 (R2) | `AC-02-01/02/03-*` | EPIC-01 (`F-3.2–3.9` Deferred `PL-028`) |
| EPIC-03 | Siswa, Wali & PPDB | Form PPDB + 2 tahap bayar (`Biaya Pendaftaran` vs `Biaya Daftar Ulang`), `F-23.3` impor nilai eksternal, seleksi→daftar ulang | KPI-05/06 | BR-4, PRD R2, `Q3`, `Q6`, `Q7` | F-23.1–23.12 | `AC-03-01/02/03-*` | EPIC-01/02 |
| EPIC-04 | Keuangan & Donasi | Tagihan, waterfall parsial, denda sebelum lunas, diskon maks 100%, refund, donasi | Transparansi dana | BR-5, PRD R3, `Q7` | F-9.x, F-24.x | `AC-04-01/02/03-*` | EPIC-03, EPIC-01 |
| EPIC-05 | Asrama & Kesehatan | Izin, kunjungan, tahfidz, UKS, gizi (R2); kamar asrama & check-in (R5) | BR-6 | BR-6, PRD R2/R5, `Q7` | F-14.4/6/7/10/12/14 | `AC-05-01/02/03-*` | EPIC-02/03 |
| EPIC-06 | Komunikasi & Organisasi | Website/blog/agenda, siaran (`F-11.6` push+email R2; SMS R7), ekstrakurikuler | Identitas digital | BR-7, PRD R2/R5/R7, `Q3` | F-27.x, F-11.x, F-7.x | `AC-06-01/02/03-*` | EPIC-01, EPIC-07 |
| EPIC-07 | Identitas & Dokumen | Kartu QR (R2/R5), surat bernomor, ijazah | BR-7/8 | BR-7/8, PRD R2/R3/R5 | F-26.x, F-29.x, F-4.13, F-19.15 | `AC-07-01/02/03-*` | EPIC-01 (NIY), EPIC-02 |
| EPIC-08 | Operasional & Aset | Penempatan tugas (`FEAT-009`, R4), penugasan/guru pengganti (R4), inventaris, perpustakaan, toko (R5) | BR-9 | BR-9, PRD R4/R5 | F-20.1, F-28.x, F-20.19, F-30.x, F-31.x | `AC-08-01/02/03-*` | EPIC-01/02, EPIC-04 |
| EPIC-09 | Pelaporan & Integrasi | Fondasi API 18 ops SSOT & outbox/webhook (R1); KPI dashboard, report builder, Dapodik/EMIS & API penuh (R2/R3/R7) | BR-10/12, KPI-09/11 | BR-10/12, PRD R1/R2/R3/R7, `Q8` | F-12.4/12.5, F-25.1–25.4, `TASK-048` | `AC-09-01/02/03-*` | EPIC-02/03/04 |
| EPIC-10 | SDM & Penggajian | Rekrutmen/kontrak/kinerja (R4), penggajian `F-22` & alumni (R6) | SDM terkendali | BR-1/5, PRD R4/R6 | F-2.10/2.11, F-22.x, F-9.14 | `AC-10-01/02/03-*`, `AC-01-02-*` | EPIC-01/04/08 |
| EPIC-11 | Fondasi Operasional | NIY/klaim akun, data orang/relasi keluarga, absensi multi-lembaga (R1); PWA absensi offline `US-11-05` (R2); Portal Wali (R3); uang saku/dompet offline over-limit (R5) | BR-1/3/5, KPI-04 | BR-1/3/5, PRD R1/R2/R3/R5, `Q3`, `Q6`, `Q7`, `Q10` | F-18.x, F-4.6–4.12, F-8.1–8.7 (R1); F-21.x (R2/R5); F-10.x (R3); F-15.x/16.x (R5) | `AC-11-04/06` (R1); `AC-11-01/02/03/05` (R2–R5) | EPIC-01 |

## Prioritas Epic (Komitmen R1 MVP — Pembekuan R2–R7 per `Q1`)

- **P0 (Komitmen R1 Aktif)**: `EPIC-00` (keamanan, UI live `templ`, QA/CI/hardening Tahap 2), `EPIC-01` (tenant, RBAC `position_permission`, UU PDP 2 dasar hukum), `EPIC-11` bagian R1 (`FEAT-005/006/008` tanpa offline `US-11-05`), `EPIC-02` bagian R1 (`FEAT-007` master akademik dasar), dan fondasi kontrak API `EPIC-09` (`TASK-012/018/019/020`).
- **P2/P3 (Dibekukan — R2 s.d. R7)**: `EPIC-02` (`FEAT-011/014` di R2), `EPIC-03` s.d. `EPIC-08` (termasuk `FEAT-009` penempatan tugas di `EPIC-08` R4), `EPIC-10`, dan sisa `EPIC-09/11` (termasuk `US-11-05` offline di R2).

Justifikasi: KPI gate R1 adalah `KPI-01` (lembaga pilot aktif), `KPI-08` (kepatuhan UU PDP), dan `KPI-12` (isolasi tenant 0 kebocoran). Seluruh epic pasca-R1 bergantung pada kokohnya fondasi R1.
