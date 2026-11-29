Use Case
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.1
Tanggal: 29 November 2026
Status: Approved — 28 Nov 2026 (revisi v1.1 — 29 Nov 2026, konsolidasi keputusan Q1–Q14)
Referensi: [PRD](../requirement-analysis/1%20PRD.md), [User Stories](../requirement-analysis/2%20User%20Stories.md)
Document ID: UC-001
Owner: System Analyst
Last Updated: 29 November 2026
Objective: Memetakan seluruh aktor (base role + jabatan), diagram global lengkap UC-01..UC-14, alur utama, alternatif, dan exception setiap use case
Assumptions: Persona hipotetis; selaras roadmap tunggal R1–R7
Open Questions: Render Mermaid perlu diverifikasi visual pada review dokumentasi
Dependencies: PRD, User Stories, User Persona
Change History:
- v1.0, 28 November 2026, dokumen awal dari PRD v1.0
- v1.1, 29 November 2026, perbaikan Diagram Use Case Global (mencakup penuh UC-01..UC-14, koreksi pemetaan UC-D1/UC-D5/UC-D8), pembaruan UC-01 (PPDB 2 tahap bayar, impor skor eksternal, token ≥128-bit + DOB, check-in opsional) dan UC-06 (2 dasar hukum UU PDP, kode aktivasi sekali pakai + lockout 15 menit), serta sinkronisasi seluruh referensi Story

1. Diagram Use Case Global (Lengkap `UC-01`–`UC-14`)
```mermaid
flowchart LR
  SA["Super Admin Platform"] --> UCD1(("UC-D1 Kelola Tenant, Restore & Langganan"))
  AY["Admin/Pimpinan Yayasan"] --> UCD2(("UC-D2 Atur Jabatan, UU PDP & Kebijakan"))
  AY --> UCD3(("UC-D3 Lihat KPI, Laporan & Kelola API"))
  KL["Kepala/Admin Lembaga"] --> UCD4(("UC-D4 Kelola Akademik, Surat & Website"))
  GR["Guru/Wali Kelas"] --> UCD5(("UC-D5 Absensi, Nilai & Sinkron Offline"))
  BN["Bendahara/Tata Usaha"] --> UCD6(("UC-D6 Tagihan, Donasi & Surat"))
  MU["Musyrif/Petugas UKS"] --> UCD7(("UC-D7 Izin, Kunjungan & Kesehatan Asrama"))
  WD["Wali Siswa"] --> UCD8(("UC-D8 Portal Wali, Pantau Anak & Bayar"))
  PD["Pendaftar PPDB"] --> UCD9(("UC-D9 Daftar PPDB Publik"))
  SW["Siswa/Santri"] --> UCD10(("UC-D10 Kartu Anggota & Dompet"))
  KS["Kasir/Gudang/Pustakawan"] --> UCD11(("UC-D11 Toko POS Offline, Aset & Perpus"))
  SD["Admin SDM/Atasan"] --> UCD12(("UC-D12 Rekrutmen, Penugasan & Gaji"))
  PB["Pembina Organisasi"] --> UCD13(("UC-D13 Ekstrakurikuler & Organisasi"))
  DN["Donatur"] --> UCD14(("UC-D14 Penyaluran Donasi ZIS"))
```

Pemetaan node diagram ke narasi (`UC-01`–`UC-14` seluruhnya tercakup):
| Node Diagram | Use Case Narasi | Keterangan |
|---|---|---|
| `UC-D1` | **UC-06** (primary), **UC-09** (dukungan platform) | Onboarding tenant, isolasi, restore backup, dan dukungan platform |
| `UC-D2` | **UC-06** | Master jabatan (`position_permission`), 2 dasar hukum UU PDP, retensi |
| `UC-D3` | **UC-09** | Dashboard KPI 5 metrik, report builder, token API & webhook (R7) |
| `UC-D4` | **UC-05**, **UC-07**, **UC-11** | Akademik/rapor, surat keterangan/ijazah, serta website/konten |
| `UC-D5` | **UC-02**, **UC-07**, **UC-14** | Absensi siswa, input nilai/rapor, dan antrean sinkronisasi offline (R2) |
| `UC-D6` | **UC-03**, **UC-05** | Tagihan/pembayaran/donasi (Bendahara) dan tata usaha/surat (TU) |
| `UC-D7` | **UC-04** | Izin 3 alur, kunjungan, tahfidz, dan UKS/gizi asrama |
| `UC-D8` | **UC-03**, **UC-13** | Pembayaran faktur gabungan dan pemantauan anak via Portal Wali (R3) |
| `UC-D9` | **UC-01** | Pendaftaran PPDB publik tanpa akun sampai daftar ulang |
| `UC-D10` | **UC-02**, **UC-08** | Penggunaan kartu anggota QR/UID dan dompet uang saku |
| `UC-D11` | **UC-08**, **UC-14** | Toko/POS offline (R5), inventaris aset, dan perpustakaan |
| `UC-D12` | **UC-10** | Rekrutmen, kontrak, kinerja, penugasan/pengganti, dan penggajian |
| `UC-D13` | **UC-11**, **UC-12** | Publikasi konten organisasi serta anggota, kegiatan, dan program kerja |
| `UC-D14` | **UC-03** | Penyaluran zakat, infaq, sedekah, dan donasi beasiswa |

2. Daftar Aktor (Selaras Model 5 Base Role Kanonik + Jabatan PRD §4)
| Aktor / Jabatan Operasional | Base Role Kanonik | Deskripsi |
|---|---|---|
| Super Admin Platform | `platform_admin` | Mengelola tenant, langganan, backup/restore, dukungan, dan impersonasi terbatas tercatat |
| Admin/Pengurus/Pimpinan Yayasan | `staff` + jabatan Yayasan | Menetapkan kebijakan, jabatan, tarif, UU PDP, branding, KPI, dan persetujuan token API |
| Kepala Lembaga | `staff` / `teacher` + jabatan Lembaga | Menyetujui rapor, surat, override PPDB, dan laporan lembaga |
| Admin Lembaga | `staff` + jabatan Lembaga | Mengelola data induk pegawai/siswa, struktur akademik, PPDB, website, dan surat keterangan |
| Guru/Wali Kelas | `teacher` (+ jabatan Rombel) | Menginput nilai mapel diampu, absensi, jurnal, RPP, dan catatan rapor rombel |
| Konselor/BK | `teacher` / `staff` + jabatan BK | Mengelola Data Pribadi Spesifik kasus konseling & well-being (`F-4.5`) dengan log baca |
| Bendahara | `staff` + jabatan Bendahara | Mengelola tagihan, verifikasi pembayaran, cicilan, denda, refund, donasi, kasbon, dan penggajian |
| Petugas Tata Usaha | `staff` + jabatan TU | Mencatat surat masuk/keluar, disposisi ke jabatan, penerbitan surat, dan arsip |
| Musyrif/Admin Asrama | `staff` / `teacher` + jabatan Asrama | Mengelola kamar, izin 3 alur, kunjungan, tahfidz, ta'zir, dan check-in asrama (R5) |
| Petugas UKS | `staff` + jabatan UKS | Mengelola Data Pribadi Spesifik kesehatan anak (`F-14.7`) dengan akses ketat & log baca |
| Satpam/Resepsionis & Pengelola Dapur | `staff` + jabatan khusus terbatas | Satpam mencatat buku tamu/kunjungan (`F-14.6`); Pengelola Dapur mengelola menu & diet (`F-14.14`) |
| Wali Siswa | `guardian` | Memantau anak, membayar faktur gabungan, memilih iuran, mengelola consent UU PDP, mengajukan izin |
| Siswa/Santri (& Pengurus Siswa) | `student` (+ jabatan Organisasi) | Mengikuti pembelajaran, memakai kartu anggota/dompet, dan menyusun draft kegiatan organisasi |
| Pendaftar PPDB/PSB | Publik (Tanpa Akun) | Mengisi form PPDB (consent + CAPTCHA), cek status (token ≥128-bit + DOB), dan daftar ulang |
| Donatur & Alumni | Publik / `student` (Alumni R6) | Menyalurkan zakat/infaq/sedekah (`F-24`); alumni ikut direktori, mentoring, dan donasi (`F-19.17`) |
| Admin SDM/Atasan | `staff` + jabatan SDM/Atasan | Mengelola rekrutmen, kontrak, penilaian kinerja (`F-2.11`), penugasan, dan guru pengganti |
| Pembina Organisasi | `teacher` / `staff` + jabatan Pembina | Mengelola anggota, kehadiran, penilaian, dan program kerja Kelompok/Organisasi (`F-7`) |
| Kasir/Petugas Gudang/Manajer Toko/Pustakawan/Petugas Inventaris | `staff` + jabatan Toko/Aset | Mengelola POS online/offline, stok cabang, inventaris aset, dan peminjaman buku perpustakaan |

3. UC-01 — Pendaftaran dan Seleksi PPDB/PSB
• Ref PRD: F-23.1–F-23.12; Story: US-03-01, US-03-02, US-03-03.
• Aktor utama: Pendaftar (Publik), Admin Lembaga, Bendahara, Musyrif (opsional R5).
• Prasyarat: lembaga mengaktifkan PPDB dan tarif 2 tahap telah ditetapkan (masing-masing boleh 0).
• Alur utama:
  1. Pendaftar membuka form publik lembaga, mencentang persetujuan pemrosesan data PPDB (`consent`), menyelesaikan Turnstile CAPTCHA (`captcha_token`), lalu mengisi data diri, wali, alamat, berkas, serta pilihan lembaga/jurusan.
  2. Sistem menerbitkan link unik dengan **token kriptografis ≥128-bit** (`X-Link-Token` / `Referrer-Policy: no-referrer`); pengecekan status/hasil wajib memasukkan **tanggal lahir pendaftar**.
  3. **Tahap Pembayaran 1 (Biaya Pendaftaran — pra-seleksi)**: bila tarif > 0, pendaftar mengunggah bukti transfer dan Bendahara memverifikasi secara idempoten hingga kuitansi F-23.5 terbit; bila tarif 0, kuitansi terbit & lunas otomatis.
  4. Admin memverifikasi berkas; untuk gelombang bertes, admin menginput atau mengimpor skor tes eksternal dan catatan wawancara (`F-23.3`, bukan kuis online).
  5. Sistem menetapkan status `Diterima` otomatis **hanya** bila gelombang non-tes (berkas valid + Biaya Pendaftaran lunas/0) ATAU pendaftar lulus ambang batas tes/wawancara, serta kuota jurusan/lembaga masih tersedia (transaksi atomik ber-lock); admin tetap dapat meng-override `Diterima`/`Ditolak` dengan alasan wajib tercatat.
  6. **Tahap Pembayaran 2 (Daftar Ulang — pasca-`Diterima`)**: pendaftar mengonfirmasi daftar ulang lewat link unik dan melunasi Biaya Daftar Ulang (bila > 0).
  7. Admin menempatkan siswa ke lembaga dan rombel; sistem membuat akun siswa dan wali (NIY + kode aktivasi sekali pakai). Untuk lembaga berasrama, petugas mencatat **Check-in Asrama** (opsional bagi non-asrama; penautan kamar/hunian penuh aktif di R5).
• Alternatif: tarif tahap 1 atau 2 bernilai 0 → tanpa unggah bukti, kuitansi F-23.5 langsung terbit dan lunas otomatis; bukti transfer ditolak → pendaftar mengunggah ulang; kuota penuh → status diterima otomatis ditahan dengan peringatan ke admin; pendaftar ditolak/mundur → pencatatan pengembalian manual di R2 (dengan status & bukti transfer), terintegrasi penuh ke alur refund F-9.12 mulai R3; link kedaluwarsa (> 60 hari) → admin memperpanjang atau menerbitkan ulang token.
• Pasca-kondisi: status akhir `Ditempatkan` (atau `Check-in Asrama` untuk lembaga berasrama), akun santri dan wali dibuat via NIY + kode aktivasi.

4. UC-02 — Absensi dan Kartu Anggota
• Ref PRD: F-8.1–F-8.7, F-26.1–F-26.5, F-15.4; Story: US-07-01, US-11-06.
• Aktor utama: Siswa/Santri, Guru, Musyrif, Petugas.
• Prasyarat: kartu digital aktif berisi NIY (R2); UID chip tercatat bila kartu fisik dipakai.
• Alur utama:
  1. Warga yayasan menampilkan kartu digital QR atau menempelkan kartu fisik.
  2. Petugas memindai QR/UID; sistem mencocokkan dengan NIY dan hak jabatan petugas (`position_permission`).
  3. Sistem mencatat absensi dengan status hadir, sakit, izin, alpa, atau terlambat beserta waktu (UTC) dan lokasi bila tersedia (R2 untuk siswa; R4 pegawai; R5 kegiatan asrama/organisasi).
  4. Mulai R5, bila dipakai di toko/kantin, transaksi uang saku diproses dengan PIN dan saldo tidak boleh minus (batas aman offline F-21.6); bila di area asrama, pemindaian akses dicatat.
  5. Rekap kehadiran masuk F-8.7 dan KPI F-12.4.
• Alternatif: kartu hilang → petugas memblokir UID, warga mengajukan cetak ulang, dan notifikasi dikirim ke pemilik atau wali.
• Pasca-kondisi: kehadiran dan transaksi tercatat; log pemindaian tersedia.

5. UC-03 — Tagihan, Pembayaran, dan Donasi
• Ref PRD: F-9.1–F-9.14, F-24.1–F-24.6, F-19.17; Story: US-04-01, US-04-02, US-04-03, US-10-03.
• Aktor utama: Bendahara, Wali Siswa, Donatur.
• Prasyarat: jenis biaya, skema tarif, aturan denda/grace period, dan diskon/beasiswa (cap 100%) ditetapkan yayasan/lembaga.
• Alur utama:
  1. Bendahara membuat tagihan sesuai jadwal dan memilih jumlah termin cicilan bila tersedia; sistem membuat jadwalnya tanpa bunga.
  2. Wali melihat faktur gabungan lintas lembaga (F-9.11), memilih alokasi (atau mengikuti default *waterfall* untuk pembayaran parsial), lalu mengunggah bukti transfer.
  3. Bendahara memverifikasi secara idempoten; sistem menerbitkan kuitansi bernomor sekuens atomik dan memperbarui status tagihan.
  4. Bila ada kelebihan bayar, pembatalan, atau pencabutan beasiswa, bendahara memproses refund lewat F-9.12.
  5. Donatur menyalurkan nominal zakat/infaq/sedekah; sistem menerbitkan kuitansi dan membukukan dana terpisah dari kas lembaga (dana amanah).
  6. Admin menyalurkan dana ke mustahik/beasiswa dan mengunggah bukti penyaluran.
• Alternatif: bukti ditolak → wali mengunggah ulang; pembayaran terlambat melewati jatuh tempo + grace period → denda nominal tetap per hari kalender berakruasi hanya sebelum `Lunas` dan berhenti pada batas maksimal yayasan (tanggal potong mengikuti tanggal transaksi terverifikasi).
• Pasca-kondisi: laporan kas, tunggakan, denda, dan penyaluran dana amanah tersedia.

6. UC-04 — Izin dan Kunjungan Asrama
• Ref PRD: F-14.4, F-14.6, F-14.7, F-14.9–F-14.14; Story: US-05-01, US-05-02, US-05-03.
• Aktor utama: Santri, Wali, Musyrif, Petugas UKS, Satpam/Petugas, Pengelola Dapur.
• Prasyarat: santri memiliki data asrama dan jabatan petugas pencatat ditentukan.
• Alur utama:
  1. Santri atau wali mengajukan izin bermalam, tidak bermalam, atau liburan (R5).
  2. Sistem mengirim ke penyetuju sesuai alur F-13.6.
  3. Setelah disetujui, petugas mencatat waktu keluar; saat kembali, petugas mencatat waktu masuk dan kondisi.
  4. Wali menerima notifikasi.
  5. Tamu atau wali yang berkunjung dicatat satpam: nama, keperluan, yang dikunjungi, waktu masuk-keluar tanpa perlu persetujuan admin.
  6. Musyrif mencatat setoran hafalan (R5); Petugas UKS mencatat kesehatan/alergi sebagai Data Pribadi Spesifik (R2) yang memicu peringatan diet kepada Pengelola Dapur (R5).
• Alternatif: izin ditolak → pemohon menerima alasan; kunjungan wali tanpa jadwal tetap dicatat sebagai realisasi.
• Pasca-kondisi: rekap perizinan F-14.9 dan buku kunjungan F-14.6 diperbarui. Check-in santri baru F-14.11/F-23.12 terjadi di UC-01, bukan di alur izin ini.

7. UC-05 — Tata Usaha dan Penerbitan Surat
• Ref PRD: F-29.1–F-29.5, F-4.13, F-19.15; Story: US-07-02, US-07-03.
• Aktor utama: Petugas Tata Usaha, Kepala Lembaga, Admin Lembaga.
• Prasyarat: kop lembaga, template surat, dan sekuens nomor atomik tersedia (R3; ijazah R5).
• Alur utama:
  1. Petugas mencatat surat masuk dengan nomor seri atomik per jenis, lembaga, dan tahun.
  2. Petugas mendisposisikan surat ke satu atau beberapa jabatan.
  3. Setiap jabatan menindaklanjuti dan menandai status; petugas memantau progres sampai selesai.
  4. Untuk surat keluar, surat keterangan aktif/pindah (F-4.13, R3), atau ijazah (F-19.15, R5), admin memilih template, sistem mengisi data otomatis, menghasilkan nomor dari registri yang sama, dan menambahkan QR verifikasi.
  5. Kepala menandatangani secara digital bila diaktifkan; dokumen diarsipkan dengan log F-29.5.
• Alternatif: disposisi ditolak → surat dikembalikan dengan alasan tercatat; template tidak ada → admin mengunggah berkas manual.
• Pasca-kondisi: arsip surat dapat dicari dan nomor bebas duplikasi.

8. UC-06 — Onboarding, Akun, RBAC, dan Kepatuhan UU PDP
• Ref PRD: F-1.1–F-1.6, F-2.1–F-2.4, F-2.6–F-2.9, F-3.1–F-3.7, F-3.9, F-4.1–F-4.4, F-4.6–F-4.12, F-13.1–F-13.5, F-13.8–F-13.10, F-17.1–F-17.6, F-18.1–F-18.24, F-19.1–F-19.13; Story: US-01-01, US-01-02, US-01-03, US-11-04, US-11-07, US-11-08.
• Aktor: Super Admin Platform, Admin Yayasan, Admin Lembaga, Warga Yayasan.
• Prasyarat: tenant aktif dengan isolasi RLS; kebijakan 2 dasar hukum UU PDP dan jadwal retensi ditetapkan.
• Alur utama:
  1. Super Admin Platform (atau onboarding pilot) membuat tenant yayasan dengan subdomain unik dan isolasi RLS (`F-17.5`, `F-17.6`).
  2. Admin Yayasan membuat lembaga, master jabatan berhierarki (`position_permission`), serta menetapkan kebijakan UU PDP dan retensi (`F-13.9`, `F-13.10`).
  3. Admin Lembaga mengisi struktur akademik dasar, data induk pegawai/guru, serta data siswa/wali & relasi keluarga (wajib mencatat *acknowledgment* pemberitahuan privasi untuk dasar hukum kontrak pendidikan, dan status consent granular opt-in untuk foto/publikasi/integrasi).
  4. Sistem membuat NIY otomatis dan **kode aktivasi sekali pakai** (atau mengirim OTP ke email terdaftar).
  5. Pengguna mengklaim akun dengan **kode aktivasi sekali pakai (atau OTP email terdaftar) + NIK + tanggal lahir + Turnstile CAPTCHA**, lalu **wajib mengganti password saat login pertama** (login Google opsional aktif di R2).
• Exception:
  - Jika *acknowledgment* pemberitahuan privasi belum tercatat, penyimpanan data wajib anak ditolak.
  - Jika wali memilih `Tolak` atau `Dicabut` pada consent granular opt-in, pemrosesan opsional (foto/publikasi/integrasi) **diblokir mutlak**.
  - Gagal klaim/login **5× berturut-turut** memicu **lockout 15 menit** dengan pesan umum tanpa membocorkan field mana yang salah.
  - Permintaan hak subjek data atau insiden kebocoran data mengikuti SLA maksimal **3×24 jam** (UU PDP Pasal 46).
• Pasca-kondisi: akun aktif aman, hak gabungan 5 base role + `position_permission` (scoped deny-overrides) berlaku, dan audit log lengkap tersedia.

9. UC-07 — Penilaian, Rapor, Prestasi, dan Penghargaan
• Ref PRD: F-3.10, F-5.3, F-5.8–F-5.12, F-6.1–F-6.6, F-8.8–F-8.9; Story: US-02-01, US-02-02, US-02-03, US-09-02.
• Aktor: Guru, Wali Kelas, Kepala Lembaga, Admin Yayasan, Wali Siswa.
• Alur: kepala memetakan CP/TP (`F-3.10`) → guru input nilai mapel diampu, jurnal, dan lampiran RPP (`F-5.3`, `F-8.8–8.9`) → wali kelas melengkapi catatan rapor rombel → kepala menyetujui → rapor terbit (PDF/email di R2; tampil di Portal Wali di R3) → prestasi dicatat → poin otomatis setelah disetujui → sertifikat digital bernomor otomatis & ber-QR diterbitkan.
• Alternatif: rapor belum disetujui tidak didistribusikan dan tidak tampil di portal wali; koreksi poin wajib beralasan dan tercatat; leaderboard dapat dimatikan demi privasi.
• Pasca-kondisi: rapor, poin, dan sertifikat dapat diverifikasi lewat QR; KPI diperbarui.

10. UC-08 — Toko, Kasir, Dompet, Inventaris, dan Perpustakaan
• Ref PRD: F-15.1–F-15.9, F-16.1–F-16.19, F-21.5–F-21.6, F-30.1–F-30.5, F-31.1–F-31.4; Story: US-08-02, US-08-03, US-11-02, US-11-03.
• Aktor: Kasir, Petugas Gudang, Manajer Toko, Pustakawan, Petugas Inventaris, Bendahara, Siswa/Santri.
• Alur: barang diterima dan dicatat → stok toko atau inventaris bertambah → kasir menjual (tunai, dompet santri lintas toko, atau beban tagihan) atau barang/buku dipinjam → transaksi/peminjaman & denda buku (`F-31.3`) dicatat → opname dan laporan dibuat.
• Alternatif: saldo dompet kurang saat online → transaksi ditolak; transaksi offline mengakibatkan stok `< 0` → dicatat utuh dengan `Alert Stok Negatif` (`F-21.5`); transaksi dompet offline *over-limit* → dicatat sebagai piutang sementara + alert rekonsiliasi (`F-21.6`, never silent drop); peminjaman aset tanpa persetujuan atasan ditolak.
• Pasca-kondisi: stok, kas, dana amanah dompet, dan riwayat peminjaman sesuai; stok jualan tetap terpisah dari aset inventaris.

11. UC-09 — KPI, Laporan, dan API/Webhook
• Ref PRD: F-12.1–F-12.5, F-25.1–F-25.4; Story: US-09-01, US-09-03.
• Aktor: Pimpinan Yayasan, Admin Yayasan, Super Admin Platform (dukungan), Pihak Ketiga.
• Alur: data operasional terkumpul → KPI 5 metrik dihitung real-time (R3) → pimpinan menyusun laporan di report builder dan menjadwalkan pengiriman email → (mulai R7) admin yayasan menyetujui & menerbitkan token API melalui konsol web terproteksi CSRF → pihak ketiga mengambil data sesuai hak jabatan → webhook mengirim event kanonik dengan proteksi anti-SSRF.
• Alternatif: token dicabut, rate limit terlampaui, atau target webhook menuju IP privat/loopback/metadata → permintaan ditolak dan dicatat; webhook gagal → retry tercatat.
• Pasca-kondisi: laporan, log akses API, dan status pengiriman webhook tersedia; 0 kebocoran data lintas yayasan.

12. UC-10 — SDM, Penugasan, Guru Pengganti, dan Penggajian
• Ref PRD: F-2.10–F-2.11, F-20.19, F-28.1–F-28.4, F-22.1–F-22.11, F-9.14; Story: US-08-01, US-10-01, US-10-02.
• Aktor: Admin SDM, Atasan, Guru, Bendahara.
• Alur: calon pegawai direkrut → kontrak, masa percobaan, dan penilaian kinerja (`F-2.11`, R4) dicatat → penugasan dibuat → sistem mendeteksi bentrok jadwal mengajar dan mengusulkan guru pengganti (`F-20.19`, R4) → atasan menunjuk pengganti → (R6) penggajian dihitung otomatis/manual/gabungan termasuk potongan kasbon mematuhi batas maksimum potongan (*net pay floor*, Lampiran 16.6).
• Alternatif: tidak ada pengganti tersedia → admin menerima peringatan dan memutuskan manual; cicilan kasbon melebihi plafon potongan → dipotong sebesar plafon dan sisa digeser ke periode berikutnya.
• Pasca-kondisi: jadwal, honor, saldo kasbon, dan riwayat SDM diperbarui.

13. UC-11 — Komunikasi, Website, dan Konten
• Ref PRD: F-11.1–F-11.6, F-27.1–F-27.7; Story: US-06-01, US-06-03.
• Aktor: Admin Lembaga, Pembina Organisasi, Admin Yayasan.
• Prasyarat: lembaga memiliki subpath di bawah subdomain yayasan (custom domain di R7) dan admin memiliki hak konten.
• Alur: admin menyusun pengumuman, artikel blog, atau agenda → yayasan meninjau → konten dipublish ke website dan portal → notifikasi dikirim lewat saluran aktif; untuk siaran darurat (`F-11.6`), pesan dieskalasi melalui push & email darurat menggunakan kontak darurat `F-19.2` (SMS blast ditambahkan di R7).
• Alternatif: tinjauan ditolak → konten kembali ke draft dengan catatan.
• Pasca-kondisi: satu sumber konten tampil di portal, website, dan kanal notifikasi.

14. UC-12 — Organisasi dan Ekstrakurikuler
• Ref PRD: F-7.1–F-7.10; Story: US-06-02.
• Aktor: Pembina Organisasi, Wali Siswa, Pengurus Siswa.
• Prasyarat: kelompok/unit aktif dengan kuota dan pembina ditentukan.
• Alur: wali atau admin mendaftarkan siswa (R2) → pembina menyetujui → kehadiran kegiatan dicatat (R5) → penilaian diinput → program kerja dan realisasi disetujui pembina/kepala (R5) → prestasi kelompok masuk poin.
• Alternatif: kuota penuh → pendaftaran ditolak; program kerja ditolak → dikembalikan dengan catatan.
• Pasca-kondisi: keanggotaan, kehadiran, penilaian, dan laporan program kerja tersedia.

15. UC-13 — Portal Wali (R3)
• Ref PRD: F-10.1–F-10.6, F-6.5, F-5.12, F-23.7; Story: US-02-03, US-11-01.
• Aktor: Wali Siswa (`guardian`).
• Prasyarat: wali memiliki akun aktif hasil klaim aman dan relasi wali-anak valid (Portal Wali aktif di R3; pada R2 wali menerima rapor via PDF/email dan hasil PPDB via link unik/email).
• Alur: wali login → melihat semua anak lintas lembaga dalam satu akun → melihat nilai, rapor terbit, absensi, tagihan/faktur gabungan, status PPDB, agenda, serta mengelola consent granular UU PDP → membayar tagihan, memilih iuran sukarela, atau mengajukan izin anak.
• Alternatif: akun belum diklaim → wali diarahkan ke alur klaim akun aman (UC-06); rapor belum disetujui kepala → tidak ditampilkan.
• Pasca-kondisi: seluruh informasi anak lintas lembaga terpantau dari satu akun.

16. UC-14 — Offline dan Sinkronisasi (R2/R5 — Bukan R1)
• Ref PRD: F-21.1–F-21.9; Story: US-11-05.
• Aktor: Guru (R2: absensi siswa & nilai), Kasir (R5: POS & dompet batas aman).
• Prasyarat: perangkat terdaftar dan penyimpanan lokal PWA terenkripsi.
• Alur: pengguna bekerja tanpa internet → data masuk antrean lokal dengan indikator `menunggu` → saat online data disinkronkan otomatis → selisih waktu perangkat vs server (UTC) dicatat → konflik nilai ditandai untuk tinjauan (tidak ditimpa diam-diam), stok negatif memicu alert (`F-21.5`), dan dompet over-limit dicatat sebagai piutang + alert rekonsiliasi (`F-21.6`) → status berubah `tersinkron`.
• Alternatif: masa offline melewati batas yang ditetapkan yayasan → perangkat wajib sinkron sebelum transaksi berikutnya; perangkat hilang → admin menghapus data lokal jarak jauh (`F-21.7`).
• Pasca-kondisi: tidak ada data yang ditimpa atau dibuang diam-diam (*never silent drop*).
