User Flow
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.2
Tanggal: 29 November 2026
Status: Approved — 29 Nov 2026 (remediasi Q4, Q6, Q7, Q13; dasar Phase 3 di phase-3-approval.md)
Document ID: UF-001
Owner: UX/UI Designer
Last Updated: 29 November 2026
Objective: Memetakan lima alur kunci dengan cabang keputusan eksplisit, kepatuhan UU PDP, keamanan autentikasi/PPDB publik, dan akurasi alur keuangan (state sukses, alternatif, dan error).
Assumptions: Web responsif saja; halaman publik (`SCR-01`, `SCR-04`, `SCR-13`, `SCR-19`) memakai shell standalone tanpa sidebar administrasi; prototype di `docs/design/prototype/` berstatus Arsip Historis (Q13).
Open Questions: F-4.1–F-4.5 berstatus Deferred (`PL-028`, `BL-005` resolved); SCR-03 R1 dibatasi ke daftar siswa aktif & relasi wali (`TASK-047`).
Dependencies: IA v1.1, Screen Inventory v1.1, Use Case, Acceptance Criteria, DESIGN.md v1.2, state-patterns.md v1.1.
Change History: v1.2, 29 November 2026, remediasi Q4/Q6/Q7 — pemisahan pemberitahuan privasi wajib vs consent opsional granular pada UF-01 (tolak memblokir ketat pemrosesan opsional), kode aktivasi/OTP + NIK/DOB + Turnstile CAPTCHA + Lupa password + ganti password login pertama; perbaikan UF-02 (E2 kembali ke cek tarif E, kelebihan bayar RK hanya dari transfer terverifikasi GV, 2 tahap bayar Pendaftaran vs Daftar Ulang, check-in asrama opsional R5, X-Link-Token + DOB, consent + captcha_token); perbaikan UF-04 (akruasi denda DX pada cabang jatuh tempo sebelum lunas, Donasi ZIS sebagai alur terpisah); v1.1, 29 November 2026, cabang keputusan eksplisit di semua diagram (R-15); v1.0, 28 November 2026, lima alur awal.

Format tiap alur: diagram Mermaid, tabel state, dan referensi ke UC/AC/SCR. Setiap error state menyebut penyebab dan tindakan berikutnya (R-27) dengan teks + ikon Lucide (R-25).

---

## UF-01: Autentikasi, Klaim Akun, dan Persetujuan Data (UU PDP)
Ref: UC-06, F-13.9, F-13.10, F-18.1–F-18.24, AC-01-03-04/05, Q4, Q6 · Layar: `SCR-01`, `SCR-13`, `SCR-14` (Shell publik standalone tanpa sidebar admin).

```mermaid
flowchart TD
  START["Buka halaman Masuk / Klaim Akun (Shell Standalone)"] --> MODE{"Pilih alur"}
  MODE -->|Masuk| L1["Input NIY/Email + Password"]
  MODE -->|Lupa Password| FP["Buka Lupa Password SCR-13, kirim OTP/tautan reset"]
  FP --> FP2{"OTP/tautan valid?"}
  FP2 -->|Ya| FP3["Tetapkan password baru, sesi lama dicabut"]
  FP2 -->|Tidak| FP4["Token kedaluwarsa/salah, minta kirim ulang"]
  FP4 --> FP
  FP3 --> L1

  L1 --> L2{"Kredensial valid?"}
  L2 -->|Tidak| L3{"Gagal >= 5 kali?"}
  L3 -->|Ya| LOCK["Akun terkunci 15 menit + pesan umum"]
  L3 -->|Tidak| LERR["Pesan umum tanpa bocorkan field salah"]
  LERR --> L1
  L2 -->|Ya| FIRST{"Login pertama atau wajib ganti password?"}
  FIRST -->|Ya| CHG["Wajib ganti password di SCR-13"]
  CHG --> DASH["Masuk Dashboard sesuai peran + jabatan"]
  FIRST -->|Tidak| DASH

  MODE -->|Klaim Akun| PN{"Pemberitahuan Privasi Pendidikan Wajib dicentang?"}
  PN -->|Belum| PNLOCK["Form klaim terkunci, wajib baca & setujui pemberitahuan privasi"]
  PNLOCK --> PN
  PN -->|Ya| OPT{"Persetujuan Opsional Granular: foto/publikasi/integrasi?"}
  OPT -->|Setuju| OPTY["Catat opt-in granular + retensi UU PDP"]
  OPT -->|Tolak| OPTN["Catat penolakan; BLOKIR KETAT pemrosesan opsional sensitif anak"]
  OPTY --> VFY["Input Kode Aktivasi/OTP + NIK + Tanggal Lahir + Turnstile CAPTCHA"]
  OPTN --> VFY
  VFY --> CAP{"Turnstile CAPTCHA & Kode Aktivasi/OTP valid?"}
  CAP -->|Tidak| CERR["Verifikasi gagal, muat ulang CAPTCHA atau minta kode baru"]
  CERR --> VFY
  CAP -->|Ya| MATCH{"NIK & Tanggal Lahir cocok dengan data yayasan?"}
  MATCH -->|Tidak| MERR["Pesan umum tanpa detail data yang salah"]
  MERR -->|Ulangi| VFY
  MERR -->|Hubungi admin| TICKET["Buat permintaan bantuan ke admin lembaga"]
  MATCH -->|Ya| ISSUED["NIY ditampilkan sekali + password sementara; wajib ganti password saat login pertama"]
  ISSUED --> CHG
```

| State | Kondisi | Hasil | Tindakan berikutnya |
|---|---|---|---|
| Sukses (Login) | Kredensial valid & password aktif | Masuk ke dashboard sesuai peran/jabatan | Mulai bekerja atau kelola 2FA di `SCR-13` |
| Sukses (Klaim + Opt-in) | Pemberitahuan privasi dicentang, opt-in disetujui, CAPTCHA/OTP/NIK/DOB cocok | NIY tampil sekali, consent tercatat | Wajib ganti password saat login pertama (`SCR-13`) |
| Alternatif (Klaim + Tolak Opsional) | Pemberitahuan privasi wajib dicentang, persetujuan opsional **Ditolak** | Penolakan tercatat; seluruh publikasi foto/integrasi opsional anak **diblokir ketat**; layanan pendidikan inti tetap berjalan | Lanjut verifikasi klaim & ganti password pertama; preferensi bisa diubah kapan saja di `SCR-14` |
| Alternatif (Lupa Password) | Pengguna klik `Lupa password?` | OTP/tautan reset berbatas waktu dikirim | Tetapkan password baru di `SCR-13` |
| Error (Privasi Wajib Kosong) | Kotak pemberitahuan privasi pendidikan belum dicentang | Form klaim terkunci, data tidak dikirim | Baca dan centang pemberitahuan privasi |
| Error (CAPTCHA / Kode Aktivasi) | Token Turnstile gagal atau kode aktivasi/OTP salah/kedaluwarsa | Permintaan ditolak sebelum pencocokan data | Muat ulang CAPTCHA atau minta kode aktivasi baru |
| Error (Data Tidak Cocok) | NIK/DOB tidak cocok | Pesan umum tanpa membocorkan field yang salah | Ulangi input atau hubungi admin lembaga |
| Error (Lockout) | 5× percobaan login gagal berturut-turut | Akun terkunci sementara selama 15 menit | Tunggu 15 menit atau gunakan alur `Lupa password?` |

---

## UF-02: Pendaftaran PPDB/PSB (2 Tahap Pembayaran & Cek Status Publik)
Ref: UC-01, F-23.1–F-23.12, F-9.12, AC-03-01-01/02, AC-03-02-01/02/03/04, AC-03-03-01/02/03, Q6, Q7 · Layar: `SCR-04`, `SCR-05`, `SCR-19` (`SCR-04` & `SCR-19` memakai shell publik standalone tanpa sidebar admin).

```mermaid
flowchart TD
  A["Form PPDB Publik SCR-04 (Shell Standalone)"] --> B["Isi data calon, wali, berkas, lembaga/jurusan, consent UU PDP + Turnstile captcha_token"]
  B --> BCHK{"Berkas, consent wajib & captcha_token valid?"}
  BCHK -->|Tidak| BERR["Tampilkan validasi inline, pendaftaran belum terkirim"]
  BERR --> B
  BCHK -->|Ya| C["Simpan pendaftaran, terbitkan X-Link-Token unik"]
  C --> D["Admin verifikasi berkas + kuis/wawancara SCR-05"]
  D --> D2{"Berkas + seleksi awal lolos?"}
  D2 -->|Tidak| DR["Status Ditolak + alasan umum via SCR-19"]
  D2 -->|Ya| E{"Tahap 1: Cek tarif Biaya Pendaftaran"}
  E -->|Tarif lembaga kosong| E2["Warisi tarif yayasan"]
  E2 --> E
  E -->|Tarif = Rp 0| F["Kwitansi Biaya Pendaftaran Rp 0, lunas otomatis"]
  E -->|Tarif > 0| G["Pendaftar buka SCR-19 (X-Link-Token + DOB), unggah bukti Biaya Pendaftaran"]
  G --> GV{"Bendahara verifikasi bukti Pendaftaran?"}
  GV -->|Tidak| GX["Status belum lunas, minta unggah ulang"]
  GX --> G
  GV -->|Ya| RK{"Kelebihan bayar pada transfer?"}
  RK -->|Ya| RFR["Catat kelebihan bayar / proses refund F-9.12"]
  RK -->|Tidak| H{"Keputusan seleksi Diterima/Ditolak (bisa di-override)"}
  RFR --> H
  F --> H
  H -->|Ditolak| RF["Status Ditolak + refund F-9.12 bila ada setoran + kuitansi pembatalan"]
  H -->|Diterima| I["Tahap 2: Akses Daftar Ulang SCR-19 dengan X-Link-Token + DOB"]
  I --> L{"Token berlaku & DOB cocok?"}
  L -->|Tidak| LE["Akses ditolak (token kedaluwarsa/DOB salah), admin terbitkan ulang token"]
  L -->|Ya| DU{"Tahap 2: Cek tarif Biaya Daftar Ulang"}
  DU -->|Tarif lembaga kosong| DU2["Warisi tarif daftar ulang yayasan"]
  DU2 --> DU
  DU -->|Tarif = Rp 0| DUF["Kwitansi Daftar Ulang Rp 0, lunas otomatis"]
  DU -->|Tarif > 0| DUG["Unggah bukti Biaya Daftar Ulang, bendahara verifikasi"]
  DUG --> DUV{"Bukti Daftar Ulang diterima?"}
  DUV -->|Tidak| DUX["Daftar ulang belum lunas, unggah ulang"]
  DUX --> DUG
  DUV -->|Ya| DURK{"Kelebihan bayar Daftar Ulang?"}
  DURK -->|Ya| DURF["Catat kelebihan bayar / proses refund F-9.12"]
  DURK -->|Tidak| J["Penempatan rombel sementara (R2)"]
  DURF --> J
  DUF --> J
  J --> AS{"Calon memilih asrama & modul kamar R5 aktif?"}
  AS -->|Ya| K["Check-in kamar asrama (integrasi R5)"]
  AS -->|Tidak| DONE["Selesai — siswa aktif non-asrama / menunggu integrasi kamar"]
  K --> DONE
```

| State | Kondisi | Hasil | Tindakan berikutnya |
|---|---|---|---|
| Sukses (Lunas 2 Tahap) | Berkas valid, Biaya Pendaftaran lunas, Diterima, dan Biaya Daftar Ulang lunas | Kwitansi tiap tahap terbit, siswa ditempatkan di rombel | Check-in asrama bila memilih asrama (R5) atau selesai |
| Alternatif (Tarif Kosong / Warisi Yayasan) | Lembaga tidak menetapkan tarif khusus | Sistem mewarisi tarif yayasan lalu **kembali mengevaluasi tarif (`E` / `DU`)** — tidak pernah melewati pembayaran | Ikuti jalur Rp 0 atau jalur transfer sesuai tarif warisan |
| Alternatif (Tarif Rp 0) | Tarif pendaftaran atau daftar ulang bernilai Rp 0 | Kwitansi Rp 0 terbit otomatis tanpa unggah bukti dan tanpa cabang kelebihan bayar | Lanjut ke keputusan seleksi / penempatan rombel |
| Alternatif (Kelebihan Bayar Transfer) | Nominal transfer terverifikasi melebihi tagihan | Status tahap lunas; selisih masuk antrean refund F-9.12 | Bendahara menerbitkan kuitansi selisih/pengembalian |
| Alternatif (Non-Asrama) | Siswa tidak memilih asrama atau modul kamar R5 belum aktif | Penempatan rombel selesai tanpa blokir kamar | Lanjut ke orientasi kelas / klaim akun |
| Error (Consent / CAPTCHA) | Consent wajib kosong atau `captcha_token` invalid | Form `SCR-04` menolak pengiriman dengan pesan inline | Lengkapi consent wajib & verifikasi Turnstile |
| Error (Token / DOB Salah) | `X-Link-Token` kedaluwarsa atau Tanggal Lahir tidak cocok di `SCR-19` | Status dan unggah bukti diblokir | Hubungi admin untuk penerbitan ulang token atau periksa DOB |
| Error (Bukti Ditolak) | Bendahara menolak bukti transfer | Status tahap tetap belum lunas + alasan penolakan | Unggah ulang bukti pembayaran melalui `SCR-19` |
| Error (Ditolak Seleksi) | Pendaftar dinyatakan ditolak | Alasan umum tampil di `SCR-19`; refund F-9.12 diproses bila sudah menyetor | Unduh kuitansi pembatalan bila berlaku |

---

## UF-03: Presensi dan Kartu Anggota
Ref: UC-02, F-8.1–F-8.7, F-26.1–F-26.5, F-15.4, F-21.x, AC-07-01-01/02, AC-11-05-01/02, AC-11-06-01/02 · Layar: `SCR-06`.

```mermaid
flowchart TD
  A["Tampilkan kartu digital / tempel kartu fisik"] --> B{"UID/QR valid dan hak petugas ada?"}
  B -->|Ya| C["Catat status hadir/sakit/izin/alpa/terlambat"]
  B -->|Tidak| BX["Akses ditolak, kartu diblokir bila hilang"]
  B -->|Offline| Q["Masuk antrean lokal (Queued)"]
  Q --> S1{"Koneksi pulih & sinkronisasi berjalan?"}
  S1 -->|Sukses| I["Data tersinkron ke server"]
  S1 -->|Konflik| CF["Tampilkan dialog Sync Conflict, petugas pilih resolusi"]
  CF --> I
  C --> E{"Konteks pemindaian?"}
  E -->|Kelas| F["Absensi masuk rekap F-8.7"]
  E -->|Toko| G{"Saldo cukup?"}
  G -->|Ya| GS["Saldo terpotong, tanpa minus"]
  G -->|Tidak| GU["Transaksi ditolak, top up dulu"]
  E -->|Asrama| H["Akses area tercatat"]
  E -->|Lainnya| E0["Aksi tidak tersedia"]
  F --> I
  GS --> I
  H --> I
```

| State | Kondisi | Hasil | Tindakan berikutnya |
|---|---|---|---|
| Sukses | QR/UID valid & online | Kehadiran/transaksi/akses tercatat langsung | Lihat rekap di portal |
| Alternatif (Offline / Queued) | Perangkat terputus dari jaringan | Catatan tersimpan di antrean lokal dengan indikator status | Sinkron otomatis saat online (lihat `state-patterns.md` §3) |
| Alternatif (Sync Conflict) | Data lokal bentrok dengan perubahan server | Dialog konflik menampilkan kedua versi beserta waktu | Petugas memilih versi final untuk disinkronkan |
| Error (Kartu Hilang / Tidak Sah) | UID diblokir atau hak petugas tidak ada | Pemindaian ditolak | Cetak ulang kartu / minta penugasan hak ke admin |
| Error (Saldo Kurang) | Saldo uang saku lebih kecil dari nominal belanja | Transaksi ditolak tanpa saldo minus | Wali melakukan top up terlebih dahulu |

---

## UF-04: Tagihan, Pembayaran, dan Donasi (ZIS)
Ref: UC-03, F-9.1–F-9.14, F-24.1–F-24.6, AC-04-01-01/02, AC-04-02-01/02/03/04, Q7 · Layar: `SCR-08`, `SCR-09`, `SCR-10`.

```mermaid
flowchart TD
  subgraph TAGIHAN["Alur 1: Tagihan & Pembayaran Pendidikan (F-9.x)"]
    A["Tagihan dibuat sesuai jadwal"] --> B2{"Cicilan dipilih?"}
    B2 -->|Ya| BT["Jadwal termin tanpa bunga"]
    B2 -->|Tidak| C["Wali lihat faktur gabungan SCR-08 / SCR-10"]
    BT --> C
    C --> OD{"Belum bayar & melewati jatuh tempo?"}
    OD -->|Ya| DX{"Denda capai batas maksimal?"}
    DX -->|Ya| DS["Akruasi denda berhenti; rincian denda tampil di faktur"]
    DX -->|Tidak| DN2["Akruasi denda berjalan sesuai aturan"]
    DS --> D["Wali unggah bukti transfer"]
    DN2 --> D
    OD -->|Tidak| D
    D --> E{"Bendahara verifikasi bukti SCR-09?"}
    E -->|Tolak| G["Bukti ditolak + alasan; status tetap belum lunas"]
    G --> D
    E -->|Setuju| F["Status Lunas, kuitansi resmi terbit"]
    F --> RF{"Kelebihan bayar?"}
    RF -->|Ya| RK["Kuitansi pembatalan/selisih, refund F-9.12 diproses"]
    RF -->|Tidak| FIN["Selesai — piutang faktur tertutup"]
  end

  subgraph DONASI["Alur 2: Donasi & ZIS Terpisah (F-24.x)"]
    Z1["Donatur/wali pilih program Donasi ZIS"] --> Z2["Input nominal & unggah bukti transfer ZIS"]
    Z2 --> Z3{"Bendahara verifikasi donasi ZIS?"}
    Z3 -->|Setuju| Z4["Kuitansi ZIS terbit, masuk pembukuan donasi terpisah"]
    Z3 -->|Tolak| Z5["Bukti donasi ditolak + alasan, unggah ulang"]
    Z5 --> Z2
  end
```

| State | Kondisi | Hasil | Tindakan berikutnya |
|---|---|---|---|
| Sukses (Tagihan Lunas) | Bukti transfer disetujui bendahara | Faktur berstatus Lunas, kuitansi resmi terbit, akruasi denda berhenti permanen | Unduh kuitansi di `SCR-08` / `SCR-10` |
| Alternatif (Cicilan) | Skema cicilan diaktifkan | Jadwal termin tanpa bunga terbentuk | Bayar sesuai tanggal jatuh tempo tiap termin |
| Alternatif (Denda Berjalan / Batas Maksimal) | Tagihan melewati jatuh tempo sebelum lunas | Denda terakruasi otomatis dan **berhenti begitu batas maksimal tercapai** (tidak pernah berjalan setelah Lunas) | Lihat rincian denda di faktur dan selesaikan pembayaran |
| Alternatif (Kelebihan Bayar / Refund) | Pembayaran terverifikasi melebihi total faktur | Kuitansi selisih/pembatalan diterbitkan; dana dikembalikan via F-9.12 | Wali menerima konfirmasi pengembalian |
| Sukses (Donasi ZIS — Alur Terpisah) | Donatur/wali berdonasi pada program ZIS dan bukti diverifikasi | Kuitansi ZIS terbit dan dicatat pada buku kas donasi terpisah (independen dari tagihan SPP) | Lihat laporan penyaluran donasi |
| Error (Bukti Ditolak) | Bukti transfer tagihan atau donasi tidak sesuai | Status tetap belum lunas / belum terverifikasi dengan alasan jelas | Unggah ulang bukti transfer yang valid |

---

## UF-05: Izin dan Kunjungan Asrama
Ref: UC-04, F-14.4–F-14.13, AC-05-01-01/02, AC-05-02-01/02, AC-05-03-03 · Layar: `SCR-18`, `SCR-10`.

```mermaid
flowchart TD
  A["Santri/wali ajukan izin keluar SCR-18 / SCR-10"] --> B{"Penyetuju F-13.6 tersedia?"}
  B -->|Tidak ada| BD["Eskalasi otomatis ke atasan/musyrif pengganti"]
  BD --> B
  B -->|Setuju| C["Petugas catat jam keluar + penjemput"]
  B -->|Tolak| F["Pemohon menerima alasan penolakan"]
  C --> D{"Santri kembali tercatat tepat waktu?"}
  D -->|Ya| E["Wali menerima notifikasi kepulangan"]
  D -->|Tidak| DN["Catatan petugas keterlambatan, tindak lanjut musyrif"]
  G["Tamu/wali datang ke asrama"] --> H["Satpam catat identitas + waktu di SCR-18"]
  H --> H2{"Kunjungan terjadwal?"}
  H2 -->|Ya| E
  H2 -->|Tidak| HR["Tetap dicatat sebagai realisasi kunjungan non-jadwal"]
```

| State | Kondisi | Hasil | Tindakan berikutnya |
|---|---|---|---|
| Sukses | Izin disetujui dan kepulangan santri tercatat | Rekap perizinan diperbarui, notifikasi terkirim | Wali melihat status di `SCR-10` |
| Alternatif (Eskalasi) | Penyetuju utama tidak tersedia | Permintaan dialihkan ke atasan sesuai F-13.6 | Penyetuju pengganti memproses izin |
| Alternatif (Kunjungan Non-Jadwal) | Tamu datang di luar jadwal registrasi | Tetap dicatat sebagai realisasi pada buku kunjungan | Musyrif meninjau rekap buku kunjungan |
| Error (Izin Ditolak) | Pengajuan tidak memenuhi ketentuan asrama | Status ditolak disertai alasan | Ajukan ulang setelah syarat terpenuhi |
| Error (Belum Kembali / Penjemput Tidak Hadir) | Santri melewati batas jam kembali atau penjemput batal | Petugas mencatat catatan kejadian | Tindak lanjut aktif oleh musyrif dan hubungi wali |

Catatan umum: seluruh diagram di atas mengikuti `DESIGN.md` v1.2 (tanpa emoji, tanpa gradient, tanpa animasi berulang) dan mencakup cabang keputusan eksplisit (R-15). Target implementasi dan verifikasi runtime aktif adalah layar `templ` di `apps/web` (prototype HTML di `docs/design/prototype/` berstatus Arsip Historis per Q13).
