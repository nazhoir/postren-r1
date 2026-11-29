# Work Breakdown Structure — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q1`, `Q3`, `Q10`, `Q14` · 29 November 2026)

- **Level 1**: `PRJ-001` Postren — SaaS multi-tenant, web responsif saja (Chrome, Firefox, Safari iOS/macOS, Edge).
- **Level 2 (Roadmap Tunggal `R1–R7` — `Q3`)**: `WS-00` Cross-cutting & Hardening · `WS-01` R1 Fondasi & Pilot · `WS-02` R2 Akademik & PPDB · `WS-03` R3 Keuangan & Administrasi · `WS-04` R4 Kepegawaian · `WS-05` R5 Pesantren & Aset · `WS-06` R6 SaaS & Alumni · `WS-07` R7 Integrasi & API.

```text
PRJ-001 Postren
├── WS-00 Cross-cutting & Remediasi Tahap 2
│   ├── EPIC-00 Keamanan, Kualitas, UI Live & Hardening
│   │   ├── FEAT-004 Isolasi tenant (app.foundation_id), lockout, backup S3/R2, CI hard-gates (TASK-001..010, 050..052)
│   │   ├── FEAT-010 UI web live templ OKLCH AA, AppSidebar/Sheet tanpa bottom nav (TASK-021..031, 039, 053)
│   │   └── FEAT-029 QA otomatis domain/integrasi/kontrak 18 ops/isolasi/E2E/k6/UAT (TASK-032..045)
├── WS-01 R1 Fondasi & Pilot (Komitmen Aktif)
│   ├── EPIC-01 Fondasi & Tata Kelola
│   │   ├── FEAT-001 Tenant yayasan & multi-lembaga (TASK-014)
│   │   ├── FEAT-002 5 base role + jabatan hierarki + position_permission deny-overrides (TASK-013)
│   │   └── FEAT-003 UU PDP 2 dasar hukum, hak subjek, Anonymize & retensi (TASK-016)
│   ├── EPIC-11 Fondasi Operasional (Bagian R1)
│   │   ├── FEAT-005 NIY otomatis + klaim akun kode aktivasi/OTP + NIK/DOB + Turnstile (TASK-015, 046, 027)
│   │   ├── FEAT-006 Data orang + relasi keluarga many-to-many + riwayat pendidikan (TASK-015, 047, 029)
│   │   └── FEAT-008 Absensi multi-lembaga R1 (TASK-019, 038) — catatan: antrean offline US-11-05 di R2
│   └── EPIC-02 Akademik & Penilaian (Bagian R1)
│       └── FEAT-007 Master jenjang/rombel/mapel/jurusan/TA (TASK-017)
├── WS-02 R2 Akademik, PPDB & Offline (Dibekukan Selama R1 — Q1)
│   ├── EPIC-02 → FEAT-011 Input nilai/rapor & baseline KPI, FEAT-014 RPP/jurnal + CP/TP
│   ├── EPIC-03 → FEAT-013 PPDB 2 tahap bayar, F-23.3 impor nilai eksternal, seleksi→daftar ulang
│   ├── EPIC-11 → FEAT-008 (lanjutan R2: PWA absensi offline + sinkron US-11-05)
│   ├── EPIC-05 → FEAT-017 Asrama/UKS dasar
│   ├── EPIC-06 → FEAT-018 Website/blog/agenda + F-11.6 push/email, FEAT-019 Ekstrakurikuler
│   └── EPIC-07 → FEAT-020 Kartu QR dasar, FEAT-021 Surat/dokumen bernomor dasar
├── WS-03 R3 Keuangan & Administrasi (Dibekukan Selama R1 — Q1)
│   ├── EPIC-04 → FEAT-012 Tagihan & kuitansi manual (ledger beta TASK-049 diaudit di TASK-050), FEAT-015 Cicilan/waterfall/denda/refund/donasi
│   ├── EPIC-11 → FEAT-016 Portal Wali
│   └── EPIC-07 → FEAT-021 (lanjutan)
├── WS-04 R4 Kepegawaian (Dibekukan Selama R1 — Q1)
│   ├── EPIC-08 → FEAT-009 Penempatan tugas pegawai dasar (F-20.1), FEAT-022 Penugasan/guru pengganti
│   └── EPIC-10 → FEAT-027 Rekrutmen/kontrak/kinerja
├── WS-05 R5 Pesantren & Aset (Dibekukan Selama R1 — Q1)
│   └── EPIC-05/06/08/11 → FEAT-017 (kamar asrama & check-in), FEAT-023 Inventaris/perpustakaan/toko/dompet offline over-limit
├── WS-06 R6 SaaS, Penggajian & Alumni (Dibekukan Selama R1 — Q1)
│   └── EPIC-10/01 → FEAT-027 (penggajian F-22), FEAT-028 Super Admin tenant/langganan & alumni
└── WS-07 R7 Integrasi, SMS & API Penuh (Dibekukan Selama R1 — Q1)
    ├── EPIC-09 → FEAT-024 KPI dashboard & report builder, FEAT-025 Prestasi, FEAT-026 API/webhook penuh + TASK-048 Dapodik/EMIS
    └── EPIC-06 → FEAT-018 (lanjutan R7: kanal SMS F-11.6)
```

## Level 5 (Task Breakdown — 53 Task)

Level 5 terdiri atas **53 task** pada `task-breakdown.md`:
- `TASK-001` s.d. `TASK-047`: 47 task baseline R1 (243 SP), termasuk `TASK-005` (Compose & migrasi), `TASK-024` (reuse komponen UI), dan pecahan `TASK-015/046/047` (5/5/3 SP).
- `TASK-048`: Integrasi Dapodik/EMIS (**BACKLOG / Deferred pasca-R1**, `PL-040`).
- `TASK-049`: Ledger pembayaran manual/tunai append-only (`5 SP`, DONE; masuk audit formal `schema-review-R1.1.md` pada `TASK-050`).
- `TASK-050` s.d. `TASK-053`: 4 task Remediasi Tahap 2A–2D (`26 SP` total) untuk menuntaskan audit DB `000010+`, security hardening & 18 ops SSOT, repo bersih/CI hard-gate/staging-prod, serta WCAG 2.1 AA live `templ`.

## Catatan Cakupan

- Roadmap memakai satu skala tunggal **`R1–R7`** (`Q3`); tidak ada lagi sebutan `Fase 1–3`.
- Komitmen aktif hanya **R1 (`WS-01`) + fondasi & hardening (`WS-00`)**. Fitur `WS-02` s.d. `WS-07` berstatus *planned & frozen* hingga R1 P0 lulus UAT pilot nyata (`Q1`).
