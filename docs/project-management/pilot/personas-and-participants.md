# Persona dan Peserta Pilot R1

Status: **DATA FAKER UNTUK LATIHAN LOKAL — BUKAN PESERTA NYATA**. Nama, NIY, dan kontak di bawah adalah sintetis. Tidak ada akun, kode aktivasi, atau tanda tangan yang dibuat atas nama orang nyata. `BL-006` tetap **REOPENED**; skenario apa pun yang dijalankan dengan peserta faker tidak boleh dilaporkan `PASS` sebagai UAT sah.

## 1. Definisi persona

| Persona | Minimum peserta | Tanggung jawab dalam UAT | Skenario yang dijalankan | Akses yang diuji |
|---|---:|---|---|---|
| Admin Yayasan | 1 | Mengelola lembaga, struktur akademik, hak akses, dan data orang | `UAT-ADM-01` s.d. `UAT-ADM-04` | Seluruh cakupan yayasan, `position_permission`, audit log |
| Staf / TU | 1 | Mengelola siswa, relasi wali, PPDB, dan pembayaran manual | `UAT-STF-01` s.d. `UAT-STF-03` | Yayasan dan lembaga, tanpa hak konfigurasi hak akses |
| Guru | 2, lintas lembaga bila tersedia | Mencatat absensi dan memakai navigasi mobile | `UAT-GRU-01`, `UAT-GRU-02` | Rombel yang diampu saja |
| Wali Siswa | 2 | Mengakses data anak lintas lembaga dan preferensi privasi | `UAT-WLI-01`, `UAT-WLI-02` | Self scope, anak sendiri saja |

Jumlah di atas adalah minimum menurut `uat-plan.md` §2.1. Kekurangan peserta membuat skenario terkait tidak sah untuk dilaporkan PASS.

## 2. Register peserta (faker, bukan dari komitmen tertulis)

| ID | Nama | Persona | Lembaga | Peran di lembaga | NIY | Kontak aman | Tanggal hadir | Tanda tangan |
|---|---|---|---|---|---|---|---|---|
| P-01 | `Satria Prakoso-Faker` | Admin Yayasan | `Yayasan Faker Cahaya Nusantara (pusat)` | `Administrator Yayasan (faker)` | `FAKER-NIY-0001` | Di luar repo (faker) | Tidak hadir — faker | Tidak ada — faker |
| P-02 | `RinaHandayani-Faker` | Staf / TU | `SD Faker Melati` | `Staf TU (faker)` | `FAKER-NIY-0002` | Di luar repo (faker) | Tidak hadir — faker | Tidak ada — faker |
| P-03 | `Budi Santoso-Faker` | Guru | `SD Faker Melati` | `Guru Kelas 4 (faker)` | `FAKER-NIY-0003` | Di luar repo (faker) | Tidak hadir — faker | Tidak ada — faker |
| P-04 | `Sari Wulandari-Faker` | Guru | `SMP Faker Kenanga` | `Guru Matematika (faker)` | `FAKER-NIY-0004` | Di luar repo (faker) | Tidak hadir — faker | Tidak ada — faker |
| P-05 | `Andi Kurniawan-Faker` | Wali | `SD Faker Melati` | `Wali 1 siswa (faker)` | `FAKER-NIY-0005` | Di luar repo (faker) | Tidak hadir — faker | Tidak ada — faker |
| P-06 | `Maya Larasati-Faker` | Wali | `SMP Faker Kenanga` | `Wali 2 siswa (faker)` | `FAKER-NIY-0006` | Di luar repo (faker) | Tidak hadir — faker | Tidak ada — faker |

Register ini hanya untuk latihan alur dan pengisian dokumen. Kolom NIY sengaja memakai awalan `FAKER-` agar tidak tertukar dengan NIY asli. Kolom kontak, tanggal hadir, dan tanda tangan tidak diisi dengan data nyata.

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

Checklist ini sengaja dibiarkan kosong: peserta faker tidak memiliki akun staging dan tidak dapat memberikan bukti.

## 5. Kebijakan privasi peserta

1. Data faker di §2 bukan data pribadi dan tidak boleh dipakai untuk klaim Go-Live.
2. Peserta nyata kelak: nama dan kontaknya disimpan di luar repositori atau dalam file terenkripsi yang tidak di-commit.
3. NIK, KK, dan kata sandi tidak pernah ditulis di dokumen UAT, termasuk di screenshot yang dibagikan.
4. Screenshot wajib menyembunyikan data sensitif bila tampilan memperlihatkannya.
5. Persetujuan penggunaan data uji dan bukti harus tercatat di `pilot-profile.md` §4 sebelum UAT dimulai.
6. Setelah UAT selesai, akun uji dicabut atau Dinonaktifkan sesuai kesepakatan PIC yayasan.

## 6. Kesiapan persona, ringkasan

| Persona | Minimum | Terdaftar (faker) | Status |
|---|---:|---:|---|
| Admin Yayasan | 1 | 1 | FAKER — tidak sah untuk Go-Live |
| Staf / TU | 1 | 1 | FAKER — tidak sah untuk Go-Live |
| Guru | 2 | 2 | FAKER — tidak sah untuk Go-Live |
| Wali | 2 | 2 | FAKER — tidak sah untuk Go-Live |
