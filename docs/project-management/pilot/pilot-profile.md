# Profil Yayasan Pilot, BL-006

Status: **TEMPLATE**. Semua nilai di bawah harus berasal dari komitmen tertulis. Field yang belum ada ditulis `[TBD]`.

## 1. Identitas yayasan

| Field | Nilai | Bukti pendukung |
|---|---|---|
| Nama yayasan | `[TBD]` | `[TBD, email / surat konfirmasi]` |
| singkatan atau nama pendek | `[TBD]` | `[TBD]` |
| Alamat kantor | `[TBD]` | `[TBD]` |
| Nomor induk yayasan | `[TBD, bila tersedia]` | `[TBD]` |
| PIC yayasan | `[TBD, nama]` | `[TBD]` |
| Jabatan PIC | `[TBD]` | `[TBD]` |
| Kontak PIC | `[TBD, disimpan di luar repositori]` | `[TBD]` |
| Tanggal komitmen tertulis | `[TBD]` | `[TBD]` |
| Tanggal mulai UAT | `[TBD]` | `[TBD]` |
| Tanggal berakhir UAT | `[TBD]` | `[TBD]` |

## 2. Skala sesuai PL-036

| Kriteria | Target | Nilai aktual | Lulus? |
|---|---|---|---|
| Jumlah yayasan | 1 | `[TBD]` | `[TBD]` |
| Jumlah lembaga | 1 sampai 2 | `[TBD]` | `[TBD]` |
| Jumlah siswa aktif | kurang dari 500 | `[TBD]` | `[TBD]` |
| Jumlah staf dan guru | `[TBD, sesuai data yayasan]` | `[TBD]` | `[TBD]` |
| Jumlah wali | `[TBD, sesuai data yayasan]` | `[TBD]` | `[TBD]` |
| Tahun ajaran yang dipakai UAT | `[TBD]` | `[TBD]` | `[TBD]` |

Jika jumlah lembaga lebih dari 2 atau jumlah siswa 500 atau lebih, keputusan perlu kembali ke PO karena menyimpang dari `PL-036`.

## 3. Daftar lembaga

| ID lembaga | Nama | Jenjang | Tahun ajaran aktif | PIC lembaga | Catatan |
|---|---|---|---|---|---|
| `[TBD]` | `[TBD]` | `[TBD]` | `[TBD]` | `[TBD]` | `[TBD]` |
| `[TBD]` | `[TBD]` | `[TBD]` | `[TBD]` | `[TBD]` | `[TBD, kosongkan bila hanya 1 lembaga]` |

## 4. Bukti komitmen tertulis, checklist

| Item | Sudah ada? | Lokasi bukti |
|---|---|---|
| Nama yayasan tertulis | `[TBD, ya / tidak]` | `[TBD]` |
| Nama dan jabatan PIC tertulis | `[TBD, ya / tidak]` | `[TBD]` |
| Daftar peserta per persona tertulis | `[TBD, ya / tidak]` | `[TBD]` |
| Tanggal pelaksanaan UAT disepakati | `[TBD, ya / tidak]` | `[TBD]` |
| Persetujuan penggunaan data uji dan screenshot | `[TBD, ya / tidak]` | `[TBD]` |
| Persetujuan akses ke staging | `[TBD, ya / tidak]` | `[TBD]` |

BL-006 belum boleh ditutup bila ada satu baris berstatus `tidak`.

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

Kedua template di atas adalah **format kosong**. Jangan menganggapnya sebagai bukti komitmen sebelum diisi dan ditandatangani oleh yayasan bersangkutan.

## 7. Kriteria penerimaan BL-006

| # | Kriteria | Status |
|---|---|---|
| 1 | Nama yayasan dan PIC terisi dari bukti tertulis | `[TBD]` |
| 2 | Skala memenuhi `PL-036` | `[TBD]` |
| 3 | Peserta 4 persona tersedia dan terdaftar | `[TBD]` |
| 4 | Jadwal UAT disepakati | `[TBD]` |
| 5 | `uat-plan.md` §2 tidak lagi berisi `[TBD]` untuk identitas yayasan | `[TBD]` |
| 6 | `blocker-log.md` BL-006 diubah menjadi RESOLVED dengan tautan bukti | `[TBD]` |
