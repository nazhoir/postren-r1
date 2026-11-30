# Paket Pilot R1, BL-006

Status: **DATA FAKER UNTUK LATIHAN LOKAL**. Identitas yayasan, PIC, dan 6 peserta di `pilot-profile.md` dan `personas-and-participants.md` diisi dengan faker berlabel atas instruksi PO. Field yang tetap `[TBD]` adalah bukti, akun staging, tanda tangan, dan jadwal nyata — tidak boleh diisi dari faker. Sesuai `uat-plan.md` §2 dan keputusan `Q3`, `BL-006` tetap **REOPENED** sampai yayasan nyata dikonfirmasi tertulis.

## Isi paket

| File | Fungsi |
|---|---|
| `pilot-profile.md` | Profil yayasan pilot, kriteria `PL-036`, bukti komitmen tertulis, serta template email dan surat konfirmasi |
| `personas-and-participants.md` | Empat persona R1, jumlah peserta minimum, register peserta, dan alur pemberian akun |
| `coverage-matrix.md` | Seluruh 11 skenario UAT manual, 8 area uji teknis otomatis, dan pemetaan fitur R1 ke kasus uji |
| `preflight-checklist.md` | Checklist kesiapan staging, database, akun, browser, aksesibilitas, privasi, dan operasi sebelum UAT |
| `acquisition-and-signoff.md` | Tracker akuisisi, risiko, form lapor temuan, dan tabel Go / No-Go |

Dokumen induknya tetap `docs/project-management/uat-plan.md`. Paket ini **melengkapi**, bukan menggantikan. Jika ada kontradiksi, `uat-plan.md` yang menjadi acuan sampai Master Decision Log memutuskan sebaliknya.

## Aturan pengisian

1. Isi hanya dari bukti yang bisa ditunjukkan, misalnya email konfirmasi, surat bermeterai, atau notulen rapat.
2. Jangan memasukkan NIK, KK, kata sandi, atau data PII asli ke dalam repositori. Akun dibagikan lewat kanal aman di luar Git.
3. Tandai field yang belum tersedia dengan `[TBD]`, bukan dengan perkiraan.
4. Setiap skenario yang lulus wajib memiliki bukti: `request_id`, URL halaman, browser dan viewport, serta screenshot atau rekaman singkat.
5. Status `PASS` hanya boleh dicatat setelah pelapor peserta mengonfirmasi, bukan setelah kode berhasil dijalankan.
6. Data faker hanya untuk latihan pengisian dokumen dan alur lokal. Tidak boleh dipakai sebagai bukti komitmen, peserta hadir, atau tanda tangan, dan tidak menutup `BL-006`.

## Syarat BL-006 dinyatakan CLOSED

1. Satu yayasan nyata terkonfirmasi tertulis, dengan PIC dan jabatan yang jelas.
2. Minimal peserta per persona terpenuhi: 1 Admin Yayasan, 1 Staf / TU, 2 Guru, 2 Wali.
3. Skala sesuai `PL-036`: 1 yayasan, 1 sampai 2 lembaga, kurang dari 500 siswa.
4. Daftar peserta dan jadwal UAT terisi di `personas-and-participants.md` dan `uat-plan.md` §2.
5. Blok Go / No-Go di `acquisition-and-signoff.md` masih diisi sampai rapat akhir, tidak diisi lebih awal.

## Ketergantungan

| Item | Status | Dampak |
|---|---|---|
| `TASK-038` E2E Playwright | IN REVIEW | UAT belum bisa dijalankan sebelum E2E live lulus |
| `BL-004` kredensial staging | OPEN | SMTP, Turnstile, dan S3 / MinIO belum siap |
| Branch protection | AKTIF | Perbaikan temuan UAT wajib lewat PR |
| Pilot nyata | REOPENED | Blocker utama paket ini |

## Cara pakai

Isi `pilot-profile.md` dan `personas-and-participants.md` lebih dulu. Setelah itu jalankan `preflight-checklist.md`. Saat eksekusi, pakai `coverage-matrix.md` sebagai lembar kendali dan `acquisition-and-signoff.md` untuk mencatat temuan serta keputusan akhir.
