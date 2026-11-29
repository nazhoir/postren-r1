# Persona dan Peserta Pilot R1

Status: **TEMPLATE**. Nama peserta, NIY, dan kontak tidak boleh ditaruh di repositori sebelum ada persetujuan tertulis dan kanal aman.

## 1. Definisi persona

| Persona | Minimum peserta | Tanggung jawab dalam UAT | Skenario yang dijalankan | Akses yang diuji |
|---|---:|---|---|---|
| Admin Yayasan | 1 | Mengelola lembaga, struktur akademik, hak akses, dan data orang | `UAT-ADM-01` s.d. `UAT-ADM-04` | Seluruh cakupan yayasan, `position_permission`, audit log |
| Staf / TU | 1 | Mengelola siswa, relasi wali, PPDB, dan pembayaran manual | `UAT-STF-01` s.d. `UAT-STF-03` | Yayasan dan lembaga, tanpa hak konfigurasi hak akses |
| Guru | 2, lintas lembaga bila tersedia | Mencatat absensi dan memakai navigasi mobile | `UAT-GRU-01`, `UAT-GRU-02` | Rombel yang diampu saja |
| Wali Siswa | 2 | Mengakses data anak lintas lembaga dan preferensi privasi | `UAT-WLI-01`, `UAT-WLI-02` | Self scope, anak sendiri saja |

Jumlah di atas adalah minimum menurut `uat-plan.md` §2.1. Kekurangan peserta membuat skenario terkait tidak sah untuk dilaporkan PASS.

## 2. Register peserta, isi dari komitmen tertulis

| ID | Nama | Persona | Lembaga | Peran di lembaga | NIY | Kontak aman | Tanggal hadir | Tanda tangan |
|---|---|---|---|---|---|---|---|---|
| P-01 | `[TBD]` | Admin Yayasan | `[TBD]` | `[TBD]` | `[TBD]` | `[TBD, di luar repo]` | `[TBD]` | `[TBD]` |
| P-02 | `[TBD]` | Staf / TU | `[TBD]` | `[TBD]` | `[TBD]` | `[TBD, di luar repo]` | `[TBD]` | `[TBD]` |
| P-03 | `[TBD]` | Guru | `[TBD]` | `[TBD]` | `[TBD]` | `[TBD, di luar repo]` | `[TBD]` | `[TBD]` |
| P-04 | `[TBD]` | Guru | `[TBD]` | `[TBD]` | `[TBD]` | `[TBD, di luar repo]` | `[TBD]` | `[TBD]` |
| P-05 | `[TBD]` | Wali | `[TBD]` | `[TBD]` | `[TBD]` | `[TBD, di luar repo]` | `[TBD]` | `[TBD]` |
| P-06 | `[TBD]` | Wali | `[TBD]` | `[TBD]` | `[TBD]` | `[TBD, di luar repo]` | `[TBD]` | `[TBD]` |

Tambah baris bila yayasan menyediakan lebih banyak peserta. Kolom NIY boleh diisi hanya bila sudah dibagikan lewat kanal aman dan peserta menyetujui pencatatannya.

## 3. Pembagian skenario ke peserta

| Peserta | Skenario | Urutan disarankan |
|---|---|---|
| P-01 Admin Yayasan | `UAT-ADM-01`, `UAT-ADM-02`, `UAT-ADM-03`, `UAT-ADM-04` | 1, 2, 3, 4 |
| P-02 Staf / TU | `UAT-STF-01`, `UAT-STF-02`, `UAT-STF-03` | 5, 6, 7 |
| P-03 Guru | `UAT-GRU-01`, `UAT-GRU-02` | 8, 9 |
| P-04 Guru | `UAT-GRU-01`, `UAT-GRU-02` pada lembaga kedua | 10, 11 |
| P-05 Wali | `UAT-WLI-01`, `UAT-WLI-02` | 12, 13 |
| P-06 Wali | `UAT-WLI-01`, `UAT-WLI-02` dengan lebih dari 1 anak | 14, 15 |

Urutan di atas memastikan alur klaim dan ganti password diuji sebelum peserta lain mulai, sesuai `UAT-STF-01`.

## 4. Onboarding peserta, checklist per akun

| Langkah | Owner | Bukti | Status |
|---|---|---|---|
| Buat data orang dan NIY otomatis di staging | `[TBD, Admin Yayasan]` | `[TBD, screenshot daftar orang]` | `[TBD]` |
| Terbitkan kode aktivasi sekali pakai | `[TBD, Admin Yayasan]` | `[TBD, log audit account.claim]` | `[TBD]` |
| Serahkan NIY dan kode lewat kanal aman, bukan Git | `[TBD, PO]` | `[TBD, bukti pengiriman]` | `[TBD]` |
| Peserta melakukan klaim di `/claim` | `[TBD, peserta]` | `[TBD, screenshot sukses]` | `[TBD]` |
| Peserta login di `/login` dan ganti password di `/change-password` | `[TBD, peserta]` | `[TBD, screenshot sukses]` | `[TBD]` |
| Peserta mengisi privacy notice dan memilih consent opsional | `[TBD, peserta]` | `[TBD, record consent]` | `[TBD]` |
| Briefing cara lapor temuan dan `request_id` | `[TBD, QA Lead]` | `[TBD, notulen orientasi]` | `[TBD]` |

## 5. Kebijakan privasi peserta

1. Peserta adalah pengguna nyata. Nama dan kontaknya disimpan di luar repositori atau dalam file terenkripsi yang tidak di-commit.
2. NIK, KK, dan kata sandi tidak pernah ditulis di dokumen UAT, termasuk di screenshot yang dibagikan.
3. Screenshot wajib menyembunyikan data sensitif bila tampilan memperlihatkannya.
4. Persetujuan penggunaan data uji dan bukti harus tercatat di `pilot-profile.md` §4 sebelum UAT dimulai.
5. Setelah UAT selesai, akun uji dicabut atau Dinonaktifkan sesuai kesepakatan PIC yayasan.

## 6. Kesiapan persona, ringkasan

| Persona | Minimum | Terdaftar | Status |
|---|---:|---:|---|
| Admin Yayasan | 1 | `[TBD]` | `[TBD]` |
| Staf / TU | 1 | `[TBD]` | `[TBD]` |
| Guru | 2 | `[TBD]` | `[TBD]` |
| Wali | 2 | `[TBD]` | `[TBD]` |
