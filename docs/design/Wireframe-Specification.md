Wireframe Specification
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.1
Tanggal: 29 November 2026
Status: Approved — 29 Nov 2026 (remediasi Q4, Q5, Q6, Q7, Q13; dasar Phase 3 di phase-3-approval.md)
Document ID: WF-001
Owner: UX/UI Designer
Last Updated: 29 November 2026
Objective: Menyediakan struktur layout ASCII, aturan state (empty/loading/error), dan catatan penerimaan untuk seluruh layar R1–R3 (dan R5 terpilih), termasuk 5 layar R1 wajib tambahan (`SCR-13`–`SCR-17`) serta `SCR-18`–`SCR-19`.
Assumptions: Web responsif (Chrome, Firefox, Safari iOS/macOS, Edge); wireframe ASCII sebagai acuan implementasi `templ` di `apps/web`; prototype HTML di `docs/design/prototype/` berstatus Arsip Historis (Q13).
Open Questions: Verifikasi runtime browser (keyboard, focus trap, zoom 200%, kontras aktual) dieksekusi langsung pada `apps/web` di Tahap 4.
Dependencies: Screen Inventory v1.1, IA v1.1, User Flow v1.2, DESIGN.md v1.2, UI Design Specification v1.2, state-patterns.md v1.1.
Change History: v1.1, 29 November 2026, remediasi Q4/Q6/Q7/Q13 — penghapusan aturan aksen emas v1.0, perbaikan posisi sidebar SCR-02 ke sisi KIRI, shell standalone tanpa sidebar pada SCR-01/SCR-04/SCR-13/SCR-19, pemisahan privasi wajib vs consent opsional + kode aktivasi/OTP + Turnstile CAPTCHA + Lupa password pada SCR-01, penambahan wireframe lengkap untuk SCR-13..17 (wajib R1) dan SCR-18..19 (R2/R5); v1.0, 28 November 2026, wireframe awal 12 layar R1–R3.

Aturan bersama:
• **Shell Terautentikasi**: sidebar di **sisi kiri** dari komponen shadcn-templ (`sidebar.Provider` + `AppSidebar`), header atas, konten utama di `sidebar.Inset`, dan `<footer>` ditempatkan **di luar** `<main>`. Desktop (`> 1024 px`): sidebar penuh; Tablet (`641–1024 px`): rail collapsible; Mobile (`≤ 640 px`): konten sidebar pindah ke Sheet (`aria-modal="true"` + focus trap) yang dibuka lewat tombol `"Menu"` terlihat minimal 44×44 px, bukan bottom navigation.
• **Shell Publik Standalone**: layar publik (`SCR-01`, `SCR-04`, sub-alur publik `SCR-13`, `SCR-19`) **tidak** menampilkan sidebar administrasi.
• **Warna & Fokus**: mengikuti token WCAG 2.1 AA di `DESIGN.md` v1.2 (`--ring` 100% opacity tanpa `/50` atau `/30`, `--input` ≥ 3.8:1, `--muted-foreground` ≥ 5.5:1, tombol destruktif solid `oklch(0.577 0.245 27.325)` + teks `oklch(0.985 0 0)`). Tidak ada aksen emas dekoratif; seluruh status/error wajib teks + ikon Lucide (R-25).
• **Data Nyata**: tidak ada angka, testimoni, atau data palsu; data R1 berasal dari basis data / seed deterministik `tests/fixtures/seed.sql` (`PL-038`).
• **State Lengkap**: setiap layar mendukung empty, loading, error, success, 403/401, validasi inline, dan `alertdialog.AlertDialog` untuk aksi destruktif (`state-patterns.md` v1.1).

---

## SCR-01 Login dan Klaim Akun (R1 — Shell Standalone Publik)
Tujuan: masuk dengan NIY/email + password (disertai `Lupa password?` & proteksi lockout 5×/15m) atau mengaktifkan akun baru dengan pemisahan Pemberitahuan Privasi Wajib vs Persetujuan Opsional Granular (UU PDP, Q4) serta verifikasi kode aktivasi/OTP + NIK + DOB + Cloudflare Turnstile CAPTCHA (Q6). **Tanpa sidebar administrasi.**

```
+----------------------------------------------------------+
| [LOGO] Postren                           [ Mode gelap ]  |
+----------------------------------------------------------+
|  [ Tab: Masuk ]  [ Tab: Klaim Akun Baru ]                |
|                                                          |
|  --- Tab Masuk ---                                       |
|  NIY / Email       [__________________________________]  |
|  Password          [__________________________________]  |
|  [ Masuk ]                              Lupa password?   |
|  (5x gagal -> akun terkunci 15 menit; login pertama      |
|   otomatis diarahkan ke SCR-13 ganti password wajib)     |
|                                                          |
|  --- Tab Klaim Akun Baru ---                             |
|  1. Pemberitahuan Privasi Pendidikan (Wajib — UU PDP)    |
|     [x] Saya telah membaca & memahami dasar pemrosesan   |
|         data layanan pendidikan inti.                    |
|  2. Persetujuan Opsional Granular (Opt-in terpisah)      |
|     Publikasi foto/media & integrasi pihak ketiga:       |
|     ( ) Setuju   ( ) Tolak (memblokir ketat pemrosesan   |
|         opsional sensitif anak; layanan inti tetap aktif)|
|  3. Verifikasi Identitas                                 |
|     Kode Aktivasi / OTP Email  [______________________]  |
|     NIK                        [______________________]  |
|     Tanggal Lahir              [YYYY-MM-DD____________]  |
|     [ Cloudflare Turnstile CAPTCHA widget ]              |
|  [ Klaim Akun ]                                          |
+----------------------------------------------------------+
| Footer (di luar <main>): Bantuan · Kebijakan Privasi     |
+----------------------------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | Kolom kosong dengan label terlihat; tidak ada error sebelum submit | Isi kredensial masuk atau lengkapi form klaim |
| Loading | "Memverifikasi akun, mohon tunggu..." | Tunggu (`spinner.Spinner`, tombol disabled) |
| Error | "Data tidak cocok. Periksa kembali masukan Anda atau hubungi admin lembaga." | Ulangi, gunakan `Lupa password?`, atau hubungi admin |
| Acceptance Notes | Memilih `Tolak` pada consent opsional wajib memblokir ketat pemrosesan foto/publikasi/integrasi opsional tanpa menghentikan aktivasi pendidikan inti; tanpa centang privasi wajib, tombol `Klaim Akun` terkunci; setelah klaim berhasil, pengguna wajib mengganti password di `SCR-13`. |

---

## SCR-02 Dashboard Yayasan / Lembaga (R1/R3 — AppSidebar Kiri)
Tujuan: menampilkan ringkasan konsolidasi yayasan/lembaga dan daftar lembaga aktif dengan **sidebar di sisi kiri** (`sidebar.Provider` + `AppSidebar`).

```
+----------------+-----------------------------------------+
| [LOGO] Postren | [Menu <=640px]  Breadcrumb  | Tema | Akun|
+----------------+-----------------------------------------+
| Sidebar Kiri   | Ringkasan Yayasan                       |
| > Dashboard    | +------------+ +------------+ +-------+ |
|   Lembaga      | | Lembaga    | | Siswa unik | | Staf  | |
|   Siswa & Wali | | Aktif: (DB)| | Aktif: (DB)| | (DB)  | |
|   SDM & RBAC   | +------------+ +------------+ +-------+ |
|   Keuangan*    |                                         |
|   Laporan*     | Daftar Lembaga       [ Kelola SCR-15 ]  |
|   Pengaturan   | Nama | Jenjang | Siswa | Status         |
|   (IA-01)      | (Data dari DB/seed)                     |
+----------------+-----------------------------------------+
| Footer (di luar <main>): Postren · Hak Subjek Data       |
+----------------------------------------------------------+
(*Menu R3 hanya dirender bila rilis & izin aktif)
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada lembaga terdaftar untuk yayasan ini. Tambah lembaga untuk mulai." | Buka `SCR-15` Tambah Lembaga |
| Loading | "Memuat ringkasan yayasan..." | Tunggu (skeleton metrik & tabel) |
| Error | "Ringkasan gagal dimuat. Periksa koneksi lalu coba muat ulang." | Muat ulang |

---

## SCR-03 Data Siswa dan Wali (R1 — AppSidebar Kiri)
Tujuan: mengelola daftar siswa aktif (hasil PPDB/impor internal) dan relasi wali pada cakupan R1 (`TASK-047`; F-4.1–F-4.5 Deferred). Tidak mengarahkan tombol aksi ke form PPDB publik `SCR-04`.

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | Data Siswa & Wali  [ Impor / Hubungkan ]|
|                | Cari [________] Lembaga [v] Status [v]  |
|                | [ ] | Nama | NIK | Lembaga | Wali | Aksi|
|                | [ ] | (Data DB/seed)       | Detail     |
|                | Menampilkan 1-20 dari N  [< 1 2 3 >]    |
|                | Catatan: status per lembaga terpisah    |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada siswa yang cocok dengan filter ini. Ubah filter atau impor data internal." | Atur ulang filter atau impor data |
| Loading | "Memuat daftar siswa..." | Tunggu (skeleton tabel) |
| Error | "Daftar siswa gagal dimuat. Coba muat ulang atau hubungi admin lembaga." | Muat ulang |

---

## SCR-04 Form PPDB Publik (R2 — Shell Standalone Publik)
Tujuan: calon pendaftar mengisi formulir tanpa akun pada **shell standalone bersih tanpa sidebar admin**, wajib melengkapi berkas, consent UU PDP terpisah, dan Turnstile `captcha_token` (Q6).

```
+----------------------------------------------------------+
| [LOGO] Postren — Pendaftaran PPDB        [ Mode gelap ]  |
+----------------------------------------------------------+
| Data Calon Peserta Didik                                 |
| Nama Lengkap [__________________] NIK [________________] |
| Tempat Lahir [__________________] Tgl Lahir [YYYY-MM-DD] |
| Pilihan Lembaga [ dropdown ]      Jurusan  [ dropdown ]  |
| Asrama          [ ] Daftar asrama (opsional)             |
|                                                          |
| Data Wali                                                |
| Nama Wali [_____________________] HP/WA [______________] |
| Email Wali [____________________] (wajib untuk token)    |
|                                                          |
| Berkas Persyaratan                                       |
| Akta Kelahiran [ Pilih berkas ]  KK [ Pilih berkas ]     |
|                                                          |
| Persetujuan Data (UU PDP) & Keamanan                     |
| [x] Pemberitahuan Privasi Pendidikan PPDB (wajib)        |
| [ ] Persetujuan opsional publikasi/dokumentasi (opt-in)  |
| [ Cloudflare Turnstile CAPTCHA widget (captcha_token) ]  |
| [ Kirim Pendaftaran ]                                    |
+----------------------------------------------------------+
| Footer (di luar <main>): Cek Status PPDB (SCR-19)        |
+----------------------------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | Form kosong dengan label terlihat di atas input | Lengkapi data, berkas, consent, dan CAPTCHA |
| Loading | "Mengirim pendaftaran dan memverifikasi keamanan..." | Tunggu |
| Error | "Berkas belum lengkap atau verifikasi keamanan gagal. Periksa kolom bertanda." | Lengkapi field bertanda `aria-invalid` |

---

## SCR-05 Seleksi dan Verifikasi PPDB — Admin (R2 — AppSidebar Kiri)
Tujuan: admin/kepala lembaga memverifikasi berkas & seleksi, memantau 2 tahap pembayaran (**Biaya Pendaftaran** vs **Biaya Daftar Ulang**), dan menerbitkan ulang `X-Link-Token` untuk akses publik `SCR-19` (Q7).

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | Seleksi PPDB           Filter tahap [v] |
|                | Nama | Berkas | Tahap 1 | Seleksi | Tahap 2 |
|                | (DB) | Valid  | Lunas   | Diterima| Menunggu|
|                | [ Verifikasi ] [ Input Nilai ] [ Putuskan ] |
|                | [ Terbitkan Ulang X-Link-Token ]        |
|                | Tarif: kosong -> warisi yayasan lalu    |
|                | cek ulang Rp 0 vs wajib bayar (UF-02)   |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada pendaftar masuk untuk periode ini." | Periksa jadwal buka PPDB |
| Loading | "Memuat daftar pendaftar..." | Tunggu |
| Error | "Perubahan status seleksi gagal disimpan. Coba lagi." | Ulangi |

---

## SCR-06 Absensi Harian & Sinkronisasi Offline (R2 — AppSidebar Kiri)
Tujuan: guru mencatat kehadiran harian dengan dukungan mode Offline / Queued / Syncing / Sync Conflict (`state-patterns.md` §3).

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | Absensi Kelas   Tanggal [YYYY-MM-DD]    |
|                | Rombel [v]  Status: [Ikon] Online / Queued(0) |
|                | Nama | Hadir | Sakit | Izin | Alpa | Telat |
|                | (DB) |  (o)  |  ( )  | ( )  | ( )  | ( )   |
|                | [ Simpan Absensi ]  [ Sinkronkan ]      |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada siswa terdaftar di rombel ini." | Hubungi admin untuk penempatan rombel |
| Loading | "Menyinkronkan catatan absensi..." | Tunggu |
| Error | "Terdapat konflik sinkronisasi atau koneksi terputus." | Selesaikan dialog Sync Conflict atau simpan ke antrean |

---

## SCR-07 Input Nilai dan Lampiran RPP (R2 — AppSidebar Kiri)
Tujuan: guru menginput nilai sesuai rentang validasi dan melampirkan RPP.

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | Input Nilai   Mapel [v]   Kelas [v]     |
|                | Nama | Nilai (0-100) | Keterangan         |
|                | (DB) | [____]        | [______________] |
|                | Lampiran RPP: [ Pilih berkas ]          |
|                | [ Simpan Nilai ]                        |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada nilai tercatat untuk mata pelajaran ini." | Mulai isi nilai |
| Loading | "Menyimpan nilai..." | Tunggu |
| Error | "Nilai harus di antara 0 dan 100. Periksa kolom bertanda." | Perbaiki nilai inline |

---

## SCR-08 Daftar Tagihan dan Faktur Gabungan (R3 — AppSidebar Kiri)
Tujuan: bendahara dan wali melihat tagihan, jadwal cicilan, rincian denda keterlambatan (berhenti pada batas maksimal sebelum lunas, tidak pernah berjalan setelah lunas — Q7), dan faktur gabungan.

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | Tagihan & Faktur   Periode [v] Status [v]|
|                | Nama | Jenis | Jatuh Tempo | Denda | Status |
|                | (DB) | SPP   | 10 Nov      | Batas | Belum  |
|                | Faktur Gabungan: rincian per lembaga    |
|                | [ Unduh Faktur ]  [ Unggah Bukti ]      |
|                | (Donasi ZIS tersedia di menu terpisah)  |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada tagihan untuk periode yang dipilih." | Pilih periode lain |
| Loading | "Memuat daftar tagihan..." | Tunggu |
| Error | "Tagihan gagal dimuat. Coba muat ulang." | Muat ulang |

---

## SCR-09 Verifikasi Pembayaran, Refund & Donasi ZIS (R3 — AppSidebar Kiri)
Tujuan: bendahara memverifikasi bukti transfer tagihan (termasuk penanganan kelebihan bayar/refund F-9.12) serta memverifikasi **Donasi ZIS pada tab/pembukuan terpisah** (Q7).

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | [ Tab: Pembayaran Tagihan ] [ Tab: Donasi ZIS ] |
|                | Pendaftar/Siswa: (DB)  Tagihan: (DB)    |
|                | Nominal Transfer: (DB) Selisih: (DB)    |
|                | Pratinjau Bukti: [ Lihat / Unduh Berkas]|
|                | [ Setujui Pembayaran ] [ Tolak (Dialog) ]|
|                | [ Proses Refund Kelebihan Bayar F-9.12 ]|
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada bukti transfer yang menunggu verifikasi." | Periksa riwayat terverifikasi |
| Loading | "Memverifikasi pembayaran..." | Tunggu |
| Error | "Bukti ditolak. Status tetap belum lunas dan notifikasi dikirim." | Tunggu unggah ulang wali |

---

## SCR-10 Portal Wali (R3 — AppSidebar Kiri)
Tujuan: wali siswa (`guardian`) melihat ringkasan semua anak terhubung (nilai, absensi, tagihan, izin asrama, dan tautan donasi ZIS).

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | Portal Wali — Anak Saya                 |
|                | +-------------------------------------+ |
|                | | Nama Anak | Lembaga | Rombel        | |
|                | | Absensi: (DB) | Tagihan: (DB)       | |
|                | | [ Bayar Tagihan ] [ Ajukan Izin ]   | |
|                | | [ Lihat Rapor ]                     | |
|                | +-------------------------------------+ |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada data anak terhubung ke akun wali ini." | Hubungi admin lembaga |
| Loading | "Memuat ringkasan anak..." | Tunggu |
| Error | "Data anak gagal dimuat. Coba muat ulang." | Muat ulang |

---

## SCR-11 Surat Masuk, Keluar dan Disposisi (R3 — AppSidebar Kiri)
Tujuan: Tata Usaha mencatat surat dan Kepala Lembaga menerbitkan disposisi ke jabatan operasional.

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | Tata Usaha & Persuratan [ Catat Surat ] |
|                | Nomor [________] Jenis [v] Tanggal [__] |
|                | Perihal [_____________________________] |
|                | Disposisi ke Jabatan [ dropdown ] [ + ] |
|                | Riwayat Tindak Lanjut: (DB)             |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada surat masuk atau keluar pada periode ini." | Catat surat baru |
| Loading | "Memuat daftar surat..." | Tunggu |
| Error | "Nomor surat sudah digunakan. Masukkan nomor unik lain." | Perbaiki nomor inline |

---

## SCR-12 KPI Pimpinan dan Ekspor Laporan (R3 — AppSidebar Kiri)
Tujuan: Pimpinan Yayasan memantau KPI konsolidasi dan mengekspor laporan resmi.

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | KPI Pimpinan   Periode [v]   [ Ekspor ] |
|                | Kehadiran Rata-rata  : (DB)             |
|                | Rasio Tunggakan      : (DB)             |
|                | Penerimaan PPDB      : (DB)             |
|                | Tren Capaian Nilai   : (DB)             |
|                | Daftar Laporan Tersimpan: (DB)          |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada data KPI untuk periode yang dipilih." | Pilih periode lain |
| Loading | "Menghitung ringkasan KPI..." | Tunggu |
| Error | "KPI gagal dimuat. Coba muat ulang." | Muat ulang |

---

## SCR-13 Sub-alur Autentikasi: Lupa Password, Reset OTP, Ganti Password Pertama, 2FA & Perangkat (Wajib R1)
Tujuan: menyediakan alur pemulihan password (shell standalone), kewajiban ganti password saat login pertama pasca-klaim, pengaturan 2FA TOTP, dan manajemen sesi perangkat aktif pada `IA-01` (Q6, Q13).

```
+----------------------------------------------------------+
| [LOGO] Postren (Standalone untuk Reset; IA-01 utk 2FA)   |
+----------------------------------------------------------+
| A. Lupa Password & Reset OTP (Shell Standalone)          |
|    Email / NIY     [__________________________________]  |
|    [ Cloudflare Turnstile CAPTCHA ]                      |
|    [ Kirim Kode OTP Reset ]                              |
|    Kode OTP 6 Digit  [ _ ][ _ ][ _ ][ _ ][ _ ][ _ ]      |
|    Password Baru     [________________________________]  |
|    Konfirmasi        [________________________________]  |
|    [ Simpan Password Baru ]                              |
|                                                          |
| B. Wajib Ganti Password Login Pertama (Shell Standalone) |
|    Banner Info: Anda masuk dengan password sementara.    |
|    Password Sementara [_______________________________]  |
|    Password Baru      [_______________________________]  |
|    Konfirmasi         [_______________________________]  |
|    [ Aktifkan Password & Lanjut ke Dashboard ]           |
|                                                          |
| C. Keamanan Akun: 2FA & Sesi Perangkat (AppSidebar IA-01)|
|    Status 2FA (TOTP): [ Badge + Ikon ] [ Aktifkan 2FA ]  |
|    Perangkat Aktif                                       |
|    Perangkat | IP / Lokasi | Terakhir Aktif | Aksi       |
|    Chrome Win| (DB)        | Saat ini       | Aktif      |
|    Safari iOS| (DB)        | 2 jam lalu     | [ Cabut ]* |
+----------------------------------------------------------+
(*Tombol Cabut membuka alertdialog.AlertDialog konfirmasi)
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Tidak ada sesi perangkat lain yang aktif selain perangkat ini." | Lanjutkan aktivitas normal |
| Loading | "Memverifikasi kode OTP / menyimpan pengaturan keamanan..." | Tunggu |
| Error | "Kode OTP salah atau sudah kedaluwarsa. Minta kode baru." | Minta kirim ulang OTP (rate-limited) |
| Acceptance Notes | Password baru wajib memenuhi kebijakan panjang minimum; reset password dan ganti password pertama wajib mencabut semua sesi lama; pencabutan sesi perangkat lain wajib memakai `alertdialog.AlertDialog`. |

---

## SCR-14 Hak Subjek Data & Pencabutan Consent UU PDP (Wajib R1 — AppSidebar Kiri, IA-01)
Tujuan: memungkinkan seluruh pengguna terautentikasi dan wali siswa meninjau pemberitahuan privasi pendidikan, mengubah atau mencabut persetujuan opsional granular kapan saja, serta mengajukan permintaan ekspor/koreksi/hapus data pribadi sesuai UU PDP (Q4, Q13).

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | Privasi & Hak Subjek Data (UU PDP)      |
|                |                                         |
|                | 1. Dasar Pemrosesan Pendidikan (Wajib)  |
|                |    Status: [Ikon] Tercatat (Tgl/Versi)  |
|                |    [ Baca Pemberitahuan Privasi ]       |
|                |                                         |
|                | 2. Persetujuan Opsional (Dapat Dicabut) |
|                |    [Switch] Publikasi Foto & Media      |
|                |    [Switch] Integrasi Layanan Opsional  |
|                |    Catatan: mematikan toggle langsung   |
|                |    memblokir pemrosesan opsional baru.|
|                |    [ Simpan Preferensi ]                |
|                |                                         |
|                | 3. Permintaan Hak Subjek Data           |
|                |    [ Ekspor Data ] [ Ajukan Koreksi ]   |
|                |    Riwayat: Tanggal | Jenis | Status    |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada permintaan ekspor atau koreksi data pribadi." | Ajukan permintaan bila diperlukan |
| Loading | "Memuat status persetujuan dan riwayat permintaan..." | Tunggu |
| Error | "Preferensi persetujuan gagal disimpan. Coba lagi." | Muat ulang dan simpan kembali |
| Acceptance Notes | Pencabutan persetujuan opsional wajib melewati `alertdialog.AlertDialog`, langsung tercatat di audit log beserta timestamp/aktor, dan segera memblokir fitur publikasi/integrasi opsional terkait. |

---

## SCR-15 Manajemen Lembaga — CRUD & Konfigurasi Dasar (Wajib R1 — AppSidebar Kiri, IA-02)
Tujuan: Admin Yayasan membuat, mengubah, mengonfigurasi profil dasar, dan mengarsipkan lembaga pendidikan di bawah yayasan (F-1.1–F-1.5, Q13).

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | Manajemen Lembaga     [ + Tambah Lembaga]|
|                | Cari [________] Jenjang [v] Status [v]  |
|                | Kode | Nama Lembaga | Jenjang | Status | Aksi |
|                | (DB) | (DB)         | SMP/MA  | Aktif  | Ubah |
|                |                                         |
|                | --- Dialog / Sheet Tambah & Ubah ---    |
|                | Kode Lembaga   [_____________________]  |
|                | Nama Lembaga   [_____________________]  |
|                | Jenjang        [ dropdown ]             |
|                | Alamat & Kontak[_____________________]  |
|                | [ Batal ]          [ Simpan Lembaga ]   |
|                | (Arsipkan lembaga memakai AlertDialog)  |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada lembaga terdaftar. Tambah lembaga pertama untuk memulai operasional." | Klik `Tambah Lembaga` |
| Loading | "Memuat daftar lembaga..." | Tunggu |
| Error | "Kode lembaga sudah digunakan pada yayasan ini. Gunakan kode unik lain." | Perbaiki field kode inline |
| Acceptance Notes | Validasi keunikan kode per tenant/yayasan; aksi menonaktifkan/mengarsipkan lembaga wajib memakai `alertdialog.AlertDialog` dengan penjelasan dampak ke data operasional. |

---

## SCR-16 SDM, Jabatan & Matriks RBAC `position_permission` (Wajib R1 — AppSidebar Kiri, IA-10)
Tujuan: Admin Yayasan / Admin SDM mengelola daftar staf/guru, peran dasar kanonik (5 peran), penugasan jabatan operasional (memisahkan Bendahara vs Tata Usaha dan Kepala vs Admin Lembaga), serta matriks izin `position_permission` dengan visibilitas aturan `deny-overrides` (Q5, Q13).

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | SDM, Jabatan & Matriks RBAC             |
|                | [ Tab: Daftar SDM ] [ Tab: Jabatan & Izin ] |
|                |                                         |
|                | --- Tab Daftar SDM ---                  |
|                | Cari [____] Peran Dasar [v] Lembaga [v] |
|                | [ ] | Nama | NIY | Peran | Jabatan | Aksi|
|                | (Toolbar bulk action muncul saat dipilih)|
|                |                                         |
|                | --- Tab Matriks position_permission --- |
|                | Pilih Jabatan: [ Bendahara v ]          |
|                | Modul/Aksi | Izinkan | Tolak (Deny) | Cakupan |
|                | Tagihan    |   [x]   |     [ ]      | Yayasan |
|                | Persuratan |   [ ]   |     [x]      | Lembaga |
|                | [Ikon] Info: Deny-overrides menang bila |
|                | ada konflik lintas jabatan.             |
|                | [ Simpan Matriks (Konfirmasi Dialog) ]  |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada jabatan operasional tambahan. Buat jabatan untuk mengatur izin spesifik." | Klik `Tambah Jabatan` |
| Loading | "Memuat daftar SDM dan matriks izin..." | Tunggu |
| Error | "Perubahan izin gagal disimpan atau Anda tidak berhak mengubah peran lebih tinggi." | Periksa hak akses dan coba ulang |
| Acceptance Notes | Menampilkan jelas pemisahan 5 peran dasar kanonik vs jabatan operasional; menandai izin yang diblokir `deny-overrides` dengan ikon + teks (`ShieldAlert`); pencabutan jabatan atau perubahan izin kritis wajib konfirmasi `alertdialog.AlertDialog`. |

---

## SCR-17 Konsol Tenant Super Admin Platform (Wajib R1 — AppSidebar Kiri, IA-02/IA-11)
Tujuan: Super Admin Platform (`platform_admin`) memprovisi yayasan (tenant baru), memantau status isolasi & kapasitas, serta mengaktifkan atau menangguhkan tenant (F-17.1–F-17.4, Q13).

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | Konsol Tenant Platform [ + Provisi Tenant ] |
|                | Ringkasan: Total Tenant (DB) | Aktif (DB) |
|                | Cari [________] Status [ Aktif/Suspensi v]|
|                | Slug | Nama Yayasan | Domain | Status | Aksi|
|                | (DB) | (DB)         | (DB)   | Aktif  | Kelola|
|                |                                         |
|                | --- Dialog Provisi Tenant ---           |
|                | Nama Yayasan   [_____________________]  |
|                | Slug / Subdomain [__________________]   |
|                | Email Admin Awal [___________________]  |
|                | [ Batal ]          [ Buat Tenant ]      |
|                | (Suspensi tenant wajib AlertDialog)     |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada tenant yayasan terdaftar pada platform." | Klik `Provisi Tenant` |
| Loading | "Memuat daftar tenant platform..." | Tunggu |
| Error | "Slug tenant sudah dipakai atau gagal membuat tenant. Coba lagi." | Gunakan slug unik lain |
| Acceptance Notes | Hanya dapat diakses oleh `platform_admin` (peran lain menerima `403 Permission Denied`); penangguhan (suspend) tenant wajib melalui `alertdialog.AlertDialog` dengan konfirmasi ketik ulang slug tenant. |

---

## SCR-18 Izin Keluar & Buku Kunjungan Asrama (R2/R5 — AppSidebar Kiri, IA-06)
Tujuan: mendukung `UF-05` — musyrif/admin asrama menyetujui izin keluar santri (dengan eskalasi otomatis bila penyetuju F-13.6 tidak tersedia) serta satpam/petugas mencatat kedatangan tamu terjadwal maupun non-jadwal.

```
+----------------+-----------------------------------------+
| Sidebar Kiri   | Asrama: Izin & Kunjungan                |
|                | [ Tab: Izin Keluar ] [ Tab: Kunjungan ] |
|                | Santri | Tujuan | Jadwal | Status | Aksi|
|                | (DB)   | Pulang | 29 Nov | Eskalasi| Proses|
|                | [ Catat Keluar ] [ Catat Kembali ]      |
|                | [ Catat Tamu Datang (Terjadwal/Non) ]   |
+----------------+-----------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Belum ada pengajuan izin atau kunjungan hari ini." | Catat izin atau kunjungan baru |
| Loading | "Memuat data izin dan buku kunjungan..." | Tunggu |
| Error | "Catatan keluar/kembali gagal disimpan. Coba lagi." | Ulangi atau simpan ke antrean offline |

---

## SCR-19 Cek Status & Daftar Ulang PPDB Publik (R2 — Shell Standalone Publik)
Tujuan: pendaftar publik memeriksa status seleksi, mengunggah bukti **Biaya Pendaftaran (Tahap 1)** dan **Biaya Daftar Ulang (Tahap 2)**, serta mengunduh kwitansi secara aman menggunakan **`X-Link-Token` + Tanggal Lahir (`DOB`)** pada shell standalone tanpa sidebar admin (Q6, Q7).

```
+----------------------------------------------------------+
| [LOGO] Postren — Status Pendaftaran PPDB [ Mode gelap ]  |
+----------------------------------------------------------+
| Verifikasi Akses Pendaftar                               |
| Kode Tautan (X-Link-Token) [___________________________] |
| Tanggal Lahir Calon        [YYYY-MM-DD_________________] |
| [ Lihat Status Pendaftaran ]                             |
|                                                          |
| --- Panel Status (tampil setelah Token + DOB cocok) ---  |
| Calon: (Nama) · Lembaga: (Nama) · Status: [Badge + Ikon] |
| Tahap 1 — Biaya Pendaftaran: [ Lunas / Unggah Bukti ]    |
| Keputusan Seleksi          : [ Diterima / Ditolak ]      |
| Tahap 2 — Daftar Ulang     : [ Unggah Bukti / Kwitansi ] |
| [ Unduh Kwitansi ]                                       |
+----------------------------------------------------------+
| Footer (di luar <main>): Hubungi Panitia PPDB            |
+----------------------------------------------------------+
```

| State | Pesan | Tindakan |
|---|---|---|
| Empty | "Masukkan kode tautan pendaftaran dan tanggal lahir untuk melihat status." | Isi token dan tanggal lahir |
| Loading | "Memverifikasi tautan pendaftaran..." | Tunggu |
| Error | "Tautan tidak valid, sudah kedaluwarsa, atau tanggal lahir tidak cocok." | Periksa kembali atau minta admin menerbitkan ulang token |
| Acceptance Notes | Tidak pernah membuka data pendaftar hanya dari URL tanpa verifikasi DOB; token kedaluwarsa mengembalikan error jelas tanpa membocorkan status berkas; menampilkan 2 tahap pembayaran secara terpisah. |

Catatan visual: seluruh wireframe memakai satu kolom di mobile (`≤ 640 px`), tidak memakai card identik, tidak menampilkan angka palsu, tidak memakai aksen emas dekoratif, dan selalu menyertai status/error dengan ikon Lucide + teks.
