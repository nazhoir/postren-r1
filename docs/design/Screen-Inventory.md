Screen Inventory
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.1
Tanggal: 29 November 2026
Status: Approved — 29 Nov 2026 (remediasi Q5, Q6, Q13; dasar Phase 3 di phase-3-approval.md)
Document ID: SI-001
Owner: UX/UI Designer
Last Updated: 29 November 2026
Objective: Menghubungkan seluruh layar R1–R3 (dan R5 terpilih) ke IA, shell, requirement, story, use case, AC, dan target implementasi `apps/web`.
Assumptions: Web responsif saja; 12 prototype HTML lama di `docs/design/prototype/` berstatus Arsip Historis (Q13); target implementasi aktif adalah layar `templ` di `apps/web`.
Open Questions: Detail layar modul R4–R7 akan ditambahkan sebelum pengembangan rilis masing-masing.
Dependencies: IA v1.1, User Flow v1.2, Wireframe Specification v1.1, DESIGN.md v1.2, state-patterns.md v1.1, User Stories, Acceptance Criteria.
Change History: v1.1, 29 November 2026, remediasi Q13 — konfirmasi rilis SCR-03 = R1 dan SCR-10 = R3, penambahan 5 layar R1 wajib yang sebelumnya hilang (`SCR-13`..`SCR-17`), penambahan layar R2/R5 (`SCR-18` untuk `UF-05` dan `SCR-19` untuk cek status PPDB via `X-Link-Token`), spesifikasi tipe shell, dan catatan redirect route `/` produksi; v1.0, 28 November 2026, inventaris 12 layar kunci awal.

## 1. Daftar Inventaris Layar (`SCR-01` – `SCR-19`)

| ID | Layar | Rilis | Area IA | Shell | Actor utama | F-code | Story | UC | AC | Prioritas |
|---|---|---|---|---|---|---|---|---|---|---|
| SCR-01 | Login dan Klaim Akun | R1 | IA-01 | Standalone Publik | Warga yayasan, Wali | F-18.1–F-18.24, F-13.9, F-13.10 | US-11-04 | UC-06 | AC-11-04-01/02, AC-01-03-04/05 | Tinggi |
| SCR-02 | Dashboard Yayasan / Lembaga | R1/R3 | IA-02 | AppSidebar Kiri | Admin/Pengurus Yayasan, Pimpinan Yayasan, Kepala/Admin Lembaga | F-1.4, F-12.4 | US-01-01, US-09-01 | UC-06 / UC-09 | AC-01-01-01/02, AC-09-01-01/02 | Tinggi |
| SCR-03 | Data Siswa dan Wali (Daftar Aktif & Relasi) | **R1** | IA-04 | AppSidebar Kiri | Admin Lembaga, Admin Yayasan | F-4.6–F-4.12 (R1 scope; F-4.1–F-4.5 Deferred) | US-11-06 / TASK-047 | UC-06 (ekstensi R1) | AC-11-06-01/02 (sebagian) | Tinggi |
| SCR-04 | Form PPDB Publik | R2 | IA-04 | Standalone Publik | Pendaftar (publik tanpa akun) | F-23.1, F-23.2 | US-03-01 | UC-01 | AC-03-01-01/02 | Tinggi |
| SCR-05 | Seleksi dan Verifikasi PPDB (Admin) | R2 | IA-04 | AppSidebar Kiri | Admin Lembaga, Kepala Lembaga, Bendahara | F-23.3–F-23.8 | US-03-02 | UC-01 | AC-03-02-01/02/03/04 | Tinggi |
| SCR-06 | Absensi Harian & Sinkronisasi Offline | R2 | IA-03 | AppSidebar Kiri | Guru, Wali Kelas | F-8.1–F-8.7 | US-11-06 | UC-02 | AC-11-06-01/02 | Tinggi |
| SCR-07 | Input Nilai dan Lampiran RPP | R2 | IA-03 | AppSidebar Kiri | Guru | F-5.3, F-8.8, F-8.9 | US-02-01 | UC-07 | AC-02-01-01/02 | Tinggi |
| SCR-08 | Daftar Tagihan dan Faktur Gabungan | R3 | IA-05 | AppSidebar Kiri | Bendahara, Wali Siswa | F-9.1–F-9.3, F-9.11 | US-04-01, US-04-02 | UC-03 | AC-04-01-01/02, AC-04-02-01/02 | Tinggi |
| SCR-09 | Verifikasi Pembayaran, Refund & Donasi ZIS | R3 | IA-05 | AppSidebar Kiri | Bendahara | F-9.4, F-9.5, F-9.12, F-24.1–F-24.6 | US-04-01 | UC-03 | AC-04-01-01/02, AC-04-02-03/04 | Tinggi |
| SCR-10 | Portal Wali (Ringkasan Semua Anak) | **R3** | IA-08 | AppSidebar Kiri | Wali Siswa (`guardian`) | F-10.1–F-10.6 | US-11-01 | UC-13 | AC-11-01-01/02 | Tinggi |
| SCR-11 | Surat Masuk, Keluar dan Disposisi | R3 | IA-09 | AppSidebar Kiri | Tata Usaha, Kepala Lembaga | F-29.1–F-29.5 | US-07-02, US-07-03 | UC-05 | AC-07-02-01/02/03, AC-07-03-01/02/03 | Sedang |
| SCR-12 | KPI Pimpinan dan Ekspor Laporan | R3 | IA-11 | AppSidebar Kiri | Pimpinan Yayasan, Admin Yayasan | F-12.4, F-12.5 | US-09-01 | UC-09 | AC-09-01-01/02 | Sedang |
| **SCR-13** | **Sub-alur Autentikasi (Lupa Password, Reset OTP, Ganti Password Pertama, 2FA & Perangkat)** | **R1** | IA-01 | Standalone Publik / IA-01 | Seluruh pengguna terautentikasi & pemohon reset | F-18.6–F-18.18, Q6 | US-11-04 | UC-06 | AC-11-04-01/02 | **Tinggi (Wajib R1)** |
| **SCR-14** | **Hak Subjek Data & Pencabutan Consent UU PDP** | **R1** | IA-01 | AppSidebar Kiri | Seluruh pengguna terautentikasi, Wali Siswa | F-13.9, F-13.10, Q4 | US-01-03 | UC-06 | AC-01-03-04/05 | **Tinggi (Wajib R1)** |
| **SCR-15** | **Manajemen Lembaga (CRUD & Konfigurasi Dasar)** | **R1** | IA-02 | AppSidebar Kiri | Admin/Pengurus Yayasan | F-1.1–F-1.5 | US-01-01 | UC-06 | AC-01-01-01/02 | **Tinggi (Wajib R1)** |
| **SCR-16** | **SDM, Jabatan & Matriks RBAC (`position_permission`)** | **R1** | IA-10 | AppSidebar Kiri | Admin Yayasan, Admin SDM | F-2.1–F-2.9, F-13.2, F-13.8, Q5 | US-01-02 | UC-06 | AC-01-02-01/02 | **Tinggi (Wajib R1)** |
| **SCR-17** | **Konsol Tenant Super Admin Platform** | **R1** | IA-02 / IA-11 | AppSidebar Kiri | Super Admin Platform (`platform_admin`) | F-17.1–F-17.4 | US-01-04 | UC-06 | AC-01-04-01/02 | **Tinggi (Wajib R1)** |
| **SCR-18** | **Izin Keluar & Buku Kunjungan Asrama** | **R2/R5** | IA-06 | AppSidebar Kiri | Musyrif, Admin Asrama, Satpam, Wali (pengajuan) | F-14.4–F-14.13 | US-05-01, US-05-02 | UC-04 | AC-05-01-01/02, AC-05-02-01/02, AC-05-03-03 | Tinggi (R2/R5) |
| **SCR-19** | **Cek Status & Daftar Ulang PPDB Publik (`X-Link-Token` + DOB)** | **R2** | IA-04 | Standalone Publik | Pendaftar (publik tanpa akun) | F-23.6–F-23.12, Q6, Q7 | US-03-02, US-03-03 | UC-01 | AC-03-02-01/04, AC-03-03-01/02/03 | Tinggi (R2) |

## 2. Catatan Penting & Aturan Rilis
• **Layar Wajib R1 (8 layar)**: `SCR-01`, `SCR-02`, `SCR-03`, `SCR-13`, `SCR-14`, `SCR-15`, `SCR-16`, dan `SCR-17`. Seluruh 8 layar ini wajib masuk handoff `apps/web` untuk rilis R1.
• **Koreksi Rilis**: `SCR-03` berstatus **R1** (cakupan R1 dibatasi ke daftar/filter siswa aktif & relasi wali sesuai `TASK-047`, F-4.1–F-4.5 Deferred via `PL-028`); `SCR-10` (Portal Wali) berstatus **R3** sesuai penjadwalan modul 5.10 & Keuangan.
• **Shell Publik Standalone**: `SCR-01`, `SCR-04`, sub-alur publik `SCR-13` (lupa/reset password), dan `SCR-19` **dilarang** menampilkan sidebar administrasi.
• **Route Akar `/` Produksi**: route `/` showcase komponen `packages/ui` hanya untuk lingkungan pengembangan; di produksi `/` wajib melakukan redirect ke `/dashboard` (jika sesi aktif) atau `/login` (jika belum masuk).
• **Standar State & Aksesibilitas**: setiap layar wajib menerapkan seluruh pola relevan pada `state-patterns.md` v1.1 (empty, loading, error, success, 403, 401/lockout, inline validation, konfirmasi destruktif, paginasi/bulk action, serta offline/sync untuk layar lapangan) dan token WCAG 2.1 AA pada `DESIGN.md` v1.2.
• **Status Prototype Statis**: 12 berkas HTML di `docs/design/prototype/` adalah **Arsip Historis (Phase 3 Baseline)** sesuai Q13 (lihat `docs/design/prototype/README.md`). Acuan implementasi aktif berada di `design-handoff.md` v1.1 dan layar `templ` `apps/web`.
