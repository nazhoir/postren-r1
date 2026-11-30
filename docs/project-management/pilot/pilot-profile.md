# Profil Yayasan Pilot, BL-006

Status: **DATA FAKER UNTUK LATIHAN LOKAL — BUKAN BUKTI KOMITMEN**. Semua identitas di bawah dihasilkan sebagai data uji sintetis atas instruksi PO. Tidak ada email terkirim, surat tertandatangani, atau peserta nyata. `BL-006` tetap **REOPENED** sampai yayasan nyata dikonfirmasi tertulis.

## 1. Identitas yayasan (faker)

| Field | Nilai | Bukti pendukung |
|---|---|---|
| Nama yayasan | `Yayasan Faker Cahaya Nusantara` | Tidak ada — data faker |
| singkatan atau nama pendek | `YFCN` | Tidak ada — data faker |
| Alamat kantor | `Jl. Faker No. 17, Kelurahan Contoh, Kota Faker, Jawa Barat` | Tidak ada — data faker |
| Nomor induk yayasan | `FAKER-YAY-2026-001` | Tidak ada — data faker |
| PIC yayasan | `Dewi Anggraini-Faker` | Tidak ada — data faker |
| Jabatan PIC | `Kepala Yayasan (faker)` | Tidak ada — data faker |
| Kontak PIC | `Tidak disimpan di repositori (faker)` | Tidak ada — data faker |
| Tanggal komitmen tertulis | Tidak ada — data faker | Tidak ada |
| Tanggal mulai UAT | `H-3 (label faker, bukan tanggal nyata)` | Tidak ada — data faker |
| Tanggal berakhir UAT | `H+6 (label faker, bukan tanggal nyata)` | Tidak ada — data faker |

## 2. Skala sesuai PL-036 (faker)

| Kriteria | Target | Nilai aktual | Lulus? |
|---|---|---|---|
| Jumlah yayasan | 1 | 1 (faker) | Ya, secara struktural |
| Jumlah lembaga | 1 sampai 2 | 2 (faker) | Ya, secara struktural |
| Jumlah siswa aktif | kurang dari 500 | 348 (faker) | Ya, secara struktural |
| Jumlah staf dan guru | `[TBD, sesuai data yayasan]` | 27 (faker) | Ya, secara struktural |
| Jumlah wali | `[TBD, sesuai data yayasan]` | 96 (faker) | Ya, secara struktural |
| Tahun ajaran yang dipakai UAT | `[TBD]` | `2026/2027 (faker)` | Ya, secara struktural |

"Lulus" di sini hanya berarti angka faker memenuhi rentang `PL-036`, bukan validasi terhadap yayasan nyata. Jika jumlah lembaga lebih dari 2 atau jumlah siswa 500 atau lebih, keputusan perlu kembali ke PO karena menyimpang dari `PL-036`.

## 3. Daftar lembaga (faker)

| ID lembaga | Nama | Jenjang | Tahun ajaran aktif | PIC lembaga | Catatan |
|---|---|---|---|---|---|
| `FAKER-INS-01` | `SD Faker Melati` | SD | `2026/2027 (faker)` | `Budi Santoso-Faker` | Data faker |
| `FAKER-INS-02` | `SMP Faker Kenanga` | SMP | `2026/2027 (faker)` | `Sari Wulandari-Faker` | Data faker |

## 4. Bukti komitmen tertulis, checklist

| Item | Sudah ada? | Lokasi bukti |
|---|---|---|
| Nama yayasan tertulis | TIDAK (faker) | Tidak ada |
| Nama dan jabatan PIC tertulis | TIDAK (faker) | Tidak ada |
| Daftar peserta per persona tertulis | TIDAK (faker) | Tidak ada |
| Tanggal pelaksanaan UAT disepakati | TIDAK (faker) | Tidak ada |
| Persetujuan penggunaan data uji dan screenshot | TIDAK (faker) | Tidak ada |
| Persetujuan akses ke staging | TIDAK (faker) | Tidak ada |

BL-006 belum boleh ditutup bila ada satu baris berstatus `tidak`. Data faker tidak mengubah status ini.

## 5. Template email akuisisi, BUKAN email terkirim

```text
Subjek: Undangan pilot UAT Postren R1

Yth. [TBD, nama PIC],

Kami mengundang [TBD, nama yayasan] menjadi yayasan pilot untuk UAT aplikasi Postren R1. Lingkupnya: 1 yayasan, 1 sampai 2 lembaga, kurang dari 500 siswa, dan 4 persona pengguna, yaitu Admin Yayasan, Staf / TU, Guru, dan Wali.

Komitmen yang kami butuhkan:
1. Konfirmasi tertulis nama yayasan dan PIC.
2. Daftar peserta minimal: 1 Admin Yayasan, 1 Staf / TU, 2 Guru, 2 Wali.
3. Jadwal UAT selama 3 hari kerja ditambah 2 hari triage dan 1 hari rapat Go / No-Go.
4. Persetujuan penggunaan data uji dan bukti screenshot dengan kerahasiaan dijaga.

Kontak untuk konfirmasi: [TBD, email PO].

Hormat kami,
[TBD, nama PO / Sponsor]
```

## 6. Template surat konfirmasi pilot, BUKAN surat tertandatangani

```text
Surat Konfirmasi Pilot UAT Postren R1

Nomor: [TBD]
Tanggal: [TBD]

Yang bertanda tangan di bawah ini:
Nama: [TBD]
Jabatan: [TBD]
Nama yayasan: [TBD]

Dengan ini menyatakan bahwa [TBD, nama yayasan] bersedia menjadi yayasan pilot UAT Postren R1 dengan ketentuan:
1. Lingkup 1 yayasan, [TBD] lembaga, dan [TBD] siswa aktif.
2. Peserta per persona: Admin Yayasan [TBD], Staf / TU [TBD], Guru [TBD], Wali [TBD].
3. Jadwal UAT: [TBD] sampai [TBD].
4. Data peserta dan bukti UAT digunakan hanya untuk validasi produk dan dijaga kerahasiaannya.

[TBD, tempat], [TBD, tanggal]

[TBD, tanda tangan PIC]
[TBD, nama terang PIC]
```

Kedua template di atas adalah **format kosong**. Jangan menganggapnya sebagai bukti komitmen sebelum diisi dan ditandatangani oleh yayasan bersangkutan. Data faker di §1–§3 tidak boleh disalin ke dalam template sebagai pengganti tanda tangan.

## 7. Kriteria penerimaan BL-006

| # | Kriteria | Status |
|---|---|---|
| 1 | Nama yayasan dan PIC terisi dari bukti tertulis | BELUM — hanya faker |
| 2 | Skala memenuhi `PL-036` | BELUM — hanya angka faker |
| 3 | Peserta 4 persona tersedia dan terdaftar | BELUM — hanya faker |
| 4 | Jadwal UAT disepakati | BELUM — hanya label faker |
| 5 | `uat-plan.md` §2 tidak lagi berisi data faker untuk identitas yayasan | BELUM |
| 6 | `blocker-log.md` BL-006 diubah menjadi RESOLVED dengan tautan bukti | BELUM |
