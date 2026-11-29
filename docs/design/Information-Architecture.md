Information Architecture
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.1
Tanggal: 29 November 2026
Status: Approved — 29 Nov 2026 (remediasi Q5 & Q13; dasar Phase 3 di phase-3-approval.md)
Document ID: IA-001
Owner: UX/UI Designer
Last Updated: 29 November 2026
Objective: Memetakan struktur navigasi global dan visibilitas berdasarkan 5 peran dasar kanonik dan jabatan operasional (`position_permission`) untuk seluruh modul 5.1–5.31.
Assumptions: Web responsif saja; satu IA global dengan aturan visibilitas terpadu; halaman publik memakai shell standalone tanpa sidebar administrasi.
Open Questions: Detail sub-menu rilis R4–R7 akan dirinci menjelang implementasi masing-masing rilis.
Dependencies: PRD, User Persona, User Stories, DESIGN.md v1.2, Security & RBAC Specification (Q5).
Change History: v1.1, 29 November 2026, remediasi Q5 & Q13 — penyelarasan §4 dengan 5 peran dasar kanonik (`platform_admin`, `staff`, `teacher`, `guardian`, `student`) + jabatan operasional (`position_permission`), kewajiban `IA-01` untuk seluruh peran terautentikasi, pemisahan Bendahara vs Tata Usaha dan Kepala Lembaga vs Admin Lembaga, penegasan Pimpinan Yayasan, serta shell standalone publik; v1.0, 28 November 2026, IA global pertama.

1. Prinsip
• Satu struktur global; visibilitas mengikuti kombinasi **peran dasar kanonik** dan **jabatan operasional (`position_permission`)** (F-13.2, F-2.9, Q5).
• Entry point: halaman publik memakai **shell standalone bersih** (Login/Klaim `SCR-01`, Reset/Aktivasi `SCR-13`, Form PPDB `SCR-04`, Cek Status PPDB `SCR-19`) tanpa sidebar administrasi. Setelah autentikasi, pengguna diarahkan ke dashboard sesuai peran/jabatan (F-18).
• Route akar `/` di lingkungan produksi tidak menampilkan showcase komponen — wajib melakukan redirect ke `/dashboard` bila sesi aktif atau ke `/login` bila belum masuk.
• Modul yang belum aktif pada rilis tertentu atau tidak memiliki izin tetap tersembunyi, bukan ditampilkan sebagai tautan mati atau disabled (R-24).
• Navigasi dikelompokkan menurut pekerjaan pengguna, bukan menurut nomor modul PRD.

2. Peta Situs Global
```mermaid
flowchart TD
  PUB["Shell Publik Standalone (Login/Klaim, Form PPDB, Cek Status)"] --> AUTH{"Terautentikasi?"}
  AUTH -->|Tidak| PUB
  AUTH -->|Ya| DASH["Dashboard berdasarkan 5 peran dasar + jabatan operasional"]
  DASH --> A1["IA-01 Identitas, Keamanan & UU PDP"]
  DASH --> A2["IA-02 Dashboard, Lembaga & Konsol"]
  DASH --> A3["IA-03 Akademik & Penilaian"]
  DASH --> A4["IA-04 Siswa, Wali & PPDB"]
  DASH --> A5["IA-05 Keuangan & Donasi ZIS"]
  DASH --> A6["IA-06 Asrama & Kesehatan"]
  DASH --> A7["IA-07 Dompet, Toko & Aset"]
  DASH --> A8["IA-08 Komunikasi & Website"]
  DASH --> A9["IA-09 Tata Usaha & Surat"]
  DASH --> A10["IA-10 SDM, Jabatan & RBAC"]
  DASH --> A11["IA-11 Laporan, KPI & Integrasi"]
  A1 --> S1["Profil, NIY, 2FA, perangkat, hak subjek data & consent"]
  A2 --> S2["Konsolidasi yayasan, CRUD lembaga, konsol tenant"]
  A3 --> S3["Rombel, presensi, nilai, rapor, ujian, RPP"]
  A4 --> S4["Data siswa, relasi wali, seleksi PPDB, alumni"]
  A5 --> S5["Tagihan, verifikasi bayar, refund, beasiswa, donasi ZIS, kasbon"]
  A6 --> S6["Kamar, izin keluar, kunjungan, tahfidz, UKS, gizi"]
  A7 --> S7["Uang saku, kartu anggota, toko, inventaris, perpustakaan"]
  A8 --> S8["Portal wali, pengumuman, blog, agenda, humas"]
  A9 --> S9["Surat masuk/keluar, disposisi jabatan, arsip"]
  A10 --> S10["SDM, jabatan operasional, matriks position_permission, penugasan, gaji"]
  A11 --> S11["KPI pimpinan, laporan ekspor, poin prestasi, API/integrasi"]
```

3. Area Navigasi dan Modul
| IA ID | Area | Modul PRD | F-code utama | Rilis | Visibilitas utama |
|---|---|---|---|---|---|
| IA-01 | Identitas, Keamanan & Pengaturan (UU PDP) | 5.13, 5.17, 5.18 | F-13.x, F-17.x, F-18.x | R1/R6/R7 | **Seluruh peran terautentikasi** (profil, ganti password, 2FA, pencabutan consent) + Super Admin |
| IA-02 | Dashboard, Lembaga & Konsol Yayasan/Tenant | 5.1, 5.17 | F-1.x, F-12.4, F-17.x | R1/R3/R6 | `platform_admin`, `staff` (Admin Yayasan, Pimpinan Yayasan, Kepala/Admin Lembaga) |
| IA-03 | Akademik & Penilaian | 5.3, 5.5, 5.6, 5.8, 5.20 | F-3.x, F-5.x, F-6.x, F-8.x, F-20.x | R2/R4 | `teacher`, `staff` (Kepala Lembaga, Admin Lembaga, Musyrif terkait), `student` (jadwal/nilai sendiri) |
| IA-04 | Siswa, Wali & PPDB | 5.4, 5.19, 5.23 | F-4.x, F-19.x, F-23.x | R1/R2/R5/R6 | `staff` (Admin Lembaga, Admin Yayasan), Pendaftar (form & cek status publik standalone) |
| IA-05 | Keuangan & Donasi (ZIS) | 5.9, 5.24 | F-9.x, F-24.x | R3 | `staff` (Bendahara, Admin Yayasan, Pimpinan Yayasan baca-saja), `guardian` (lihat/bayar) |
| IA-06 | Asrama & Kesehatan | 5.14 | F-14.x | R2/R5 | `staff` (Musyrif, Admin Asrama, Petugas UKS), `guardian` (pengajuan izin & notifikasi) |
| IA-07 | Dompet, Toko & Aset | 5.15, 5.16, 5.26, 5.30, 5.31 | F-15.x, F-16.x, F-26.x, F-30.x, F-31.x | R2/R5 | `staff` (Kasir, Pustakawan, Petugas Inventaris), `student` (kartu & uang saku) |
| IA-08 | Komunikasi & Website | 5.7, 5.10, 5.11, 5.27 | F-7.x, F-10.x, F-11.x, F-27.x | R2/R3 | `staff` (Admin Lembaga, Admin Yayasan), `teacher` (Pembina Organisasi), `guardian` (Portal Wali R3), Publik |
| IA-09 | Tata Usaha & Surat | 5.29 | F-29.x, F-4.13, F-19.15 | R3 | `staff` (Tata Usaha, Kepala Lembaga, Admin Lembaga) |
| IA-10 | SDM, Jabatan & RBAC (`position_permission`) | 5.2, 5.22, 5.28 | F-2.x, F-22.x, F-28.x | R1/R4/R6 | `staff` (Admin Yayasan, Admin SDM, Kepala Lembaga, Bendahara payroll), `teacher` (penugasan sendiri) |
| IA-11 | Laporan, KPI & Integrasi | 5.12, 5.21, 5.25 | F-12.x, F-5.8–5.12, F-21.x, F-25.x | R1/R3/R7 | `platform_admin`, `staff` (Pimpinan Yayasan, Admin Yayasan) |

4. Dashboard dan Visibilitas per Peran (Model RBAC 5 Peran Dasar + Jabatan Operasional)
Selaras dengan keputusan **Q5**, sistem memiliki tepat **5 peran dasar kanonik** (`platform_admin`, `staff`, `teacher`, `guardian`, `student`). Hak operasional spesifik ditambahkan melalui jabatan (`position_permission`). **Semua pengguna terautentikasi wajib memiliki akses ke `IA-01`** untuk mengelola profil, keamanan/2FA, dan hak subjek data UU PDP.

| Peran Dasar Kanonik | Jabatan / Peran Operasional (`position_permission`) | Landing setelah login | Menu utama yang terlihat |
|---|---|---|---|
| `platform_admin` | Super Admin Platform | Konsol tenant (`SCR-17`) | **IA-01**, IA-02 (konsol tenant), IA-11 (integrasi & audit platform) |
| `staff` | Pimpinan Yayasan | Dashboard KPI & konsolidasi (`SCR-02` / `SCR-12`) | **IA-01**, IA-02, IA-05 (ringkasan baca-saja), IA-11 (KPI & laporan) |
| `staff` | Admin / Pengurus Yayasan | Dashboard konsolidasi yayasan (`SCR-02`) | **IA-01**, IA-02 (termasuk CRUD lembaga `SCR-15`), IA-04, IA-05 (konfigurasi tarif), IA-08, IA-10 (SDM & matriks RBAC `SCR-16`), IA-11 |
| `staff` | Kepala Lembaga | Dashboard kinerja lembaga (`SCR-02` cakupan lembaga) | **IA-01**, IA-02 (lembaga), IA-03 (monitoring akademik), IA-04 (persetujuan PPDB), IA-09 (disposisi surat), IA-10 (penilaian & penugasan staf) |
| `staff` | Admin Lembaga | Dashboard operasional lembaga (`SCR-02` / `SCR-03`) | **IA-01**, IA-02 (profil lembaga), IA-03 (rombel & jadwal), IA-04 (data siswa, wali, seleksi PPDB), IA-08 (pengumuman lembaga) |
| `staff` | Bendahara | Daftar tagihan & verifikasi pembayaran (`SCR-08` / `SCR-09`) | **IA-01**, IA-05 (tagihan, verifikasi, refund, beasiswa, donasi ZIS), IA-10 (gaji/kasbon sesuai hak) |
| `staff` | Tata Usaha | Surat masuk & disposisi (`SCR-11`) | **IA-01**, IA-09 (surat masuk/keluar, disposisi, arsip), IA-04 (surat keterangan siswa baca-saja) |
| `staff` | Admin SDM | Daftar SDM & matriks jabatan (`SCR-16`) | **IA-01**, IA-10 (SDM, jabatan, rekrutmen, kinerja, penugasan) |
| `staff` | Musyrif / Admin Asrama | Izin keluar & daftar santri hari ini (`SCR-18`) | **IA-01**, IA-06 (kamar, izin keluar, kunjungan, tahfidz), IA-03 (presensi terkait) |
| `staff` | Petugas Operasional Khusus (UKS / Kasir / Pustakawan / Inventaris) | Layar kerja sesuai jabatan aktif | **IA-01**, plus tepat area tugasnya: IA-06 (UKS) atau IA-07 (Kasir/Pustakawan/Inventaris) |
| `teacher` | Guru / Wali Kelas / Pembina Organisasi | Jadwal & kelas hari ini (`SCR-06`) | **IA-01**, IA-03 (presensi, nilai, rapor, RPP), IA-08 (organisasi jika Pembina), IA-10 (penugasan & kinerja sendiri) |
| `guardian` | Wali Siswa | Portal Wali — ringkasan anak (`SCR-10`, R3; pada R1/R2 landing di `IA-01` + ringkasan profil/anak) | **IA-01**, IA-08 (Portal Wali), IA-05 (tagihan & unggah bukti bayar), IA-06 (pengajuan izin & notifikasi asrama) |
| `student` | Siswa / Santri | Kartu anggota & jadwal belajar | **IA-01**, IA-03 (jadwal, presensi & nilai sendiri), IA-07 (kartu digital & uang saku) |
| *(Publik tanpa akun)* | Pendaftar PPDB | Form PPDB publik (`SCR-04`) / Cek status (`SCR-19`) | Shell standalone tanpa sidebar: hanya form pendaftaran & cek status via `X-Link-Token` + DOB |

5. Aturan Visibilitas & Resolusi Hak
• **Model dua lapis**: 5 peran dasar memberi hak minimum; jabatan operasional (`position_permission`) menambahkan izin kontekstual per cakupan (yayasan, lembaga, asrama, rombel) (F-13.8, Q5).
• **Resolusi konflik**: menerapkan **`deny-overrides`**, kemudian **cakupan paling sempit** (F-2.9). Jika suatu jabatan menolak akses modul tertentu, item menu disembunyikan dan permintaan langsung mengembalikan `403 Forbidden` (lihat pola state Permission Denied di `state-patterns.md`).
• **Pemisahan tugas (Separation of Duties)**: hak `Bendahara` (keuangan/verifikasi pembayaran) dipisahkan dari `Tata Usaha` (persuratan), dan hak `Kepala Lembaga` (persetujuan/disposisi) dipisahkan dari `Admin Lembaga` (input operasional). Pengguna dengan rangkap jabatan mendapat gabungan izin efektif sambil tetap tunduk pada `deny-overrides`.
• **Tanpa tautan mati**: menu yang haknya tidak dimiliki atau fitur rilis mendatang **tidak dirender**, bukan dirender dalam keadaan `disabled` (R-24).

6. Navigasi Responsif (Mobile, Tablet, Desktop)
• **Mobile (`≤ 640 px`)**: konten sidebar pindah ke Sheet shadcn-templ (`aria-modal="true"` + focus trap) yang dibuka lewat tombol `"Menu"` terlihat berlabel Bahasa Indonesia (minimal 44×44 px), bukan bottom navigation dan bukan ikon hamburger tanpa teks.
• **Tablet (`641–1024 px`)**: sidebar kiri memakai rail collapsible dengan tooltip/label jelas.
• **Desktop (`> 1024 px`)**: sidebar kiri penuh dengan penanda halaman aktif (`aria-current="page"`).
• Sheet ditutup dengan tombol `"Tutup"` atau tombol `Escape` dan wajib mengembalikan fokus ke tombol pembuka `"Menu"`.

7. Traceability
Setiap area IA di atas terhubung ke F-code PRD, `Screen-Inventory.md` v1.1 (`SCR-01`–`SCR-19`), `Wireframe-Specification.md` v1.1, dan `User-Flow.md` v1.2.
