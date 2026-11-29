User Persona
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.1
Tanggal: 29 November 2026
Status: Approved — 28 Nov 2026 (revisi v1.1 — 29 Nov 2026, konsolidasi keputusan Q1–Q14)
Referensi: [PRD bagian 4](../requirement-analysis/1%20PRD.md), [BRD](1%20BRD.md), [User Stories](../requirement-analysis/2%20User%20Stories.md)
Document ID: PER-001
Owner: Product Owner
Last Updated: 29 November 2026
Objective: Memetakan hipotesis pengguna, kebutuhan, base role kanonik, KPI BRD, dan actor story ke dalam model persona yang dapat diuji saat pilot
Assumptions: SEMUA PERSONA BERSIFAT HIPOTETIS. Tidak ada riset, wawancara, atau validasi pengguna yang dilakukan. Nama, kutipan, angka, dan detail bersifat ilustratif untuk diskusi desain, bukan temuan lapangan.
Open Questions: Validasi persona melalui pilot R1 belum dijadwalkan
Dependencies: BRD, PRD, User Stories
Change History:
- v1.0, 28 November 2026, persona disusun dari peran PRD; status hipotetis ditambahkan setelah audit
- v1.1, 29 November 2026, perbaikan seluruh referensi KPI ID (selaras 1 BRD.md) dan Story ID (selaras 2 User Stories.md), penghapusan kuis online PPDB pada Persona 9, serta penyelarasan pemetaan 5 base role kanonik + jabatan operasional (Q5)

Catatan status: seluruh persona di bawah adalah **Hypothetical Persona**, bukan research-informed atau validated persona. Jangan menggunakannya sebagai bukti kebutuhan pengguna tanpa validasi.

1. Super Admin Platform — "Raka, Operator Platform"
• Base Role Kanonik: `platform_admin`
• Tanggung jawab: mengelola tenant yayasan, paket langganan, tagihan, dukungan, pemulihan backup (R1/R3), dan pengawasan integrasi API.
• Tujuan: menjaga tenant aktif, tagihan lancar, dan isolasi data lintas yayasan.
• Masalah: belum ada satu tempat untuk melihat penggunaan tenant dan dukungan.
• Konteks: desktop, koneksi stabil, literasi teknis tinggi.
• Kebutuhan: portal Super Admin, impersonasi terbatas tercatat, prosedur restore teraudit, dukungan token API.
• Referensi F-code: F-17.1–F-17.4 (primary), F-13.4 & F-17.6 (primary operasional platform), F-25.1–F-25.4 (dukungan platform).
• Indikator: KPI-11 kesiapan integrasi dan KPI-12 isolasi tenant.
• Story terkait: US-01-02 (primary), US-01-03 (restore/isolasi platform), US-09-03 (dukungan platform).

2. Admin/Pengurus Yayasan — "Ibu Nur, Pengurus Yayasan"
• Base Role Kanonik: `staff` + jabatan lingkup Yayasan
• Tanggung jawab: mengawasi lembaga, kebijakan, jabatan berhierarki, tarif, branding, persetujuan privasi/retensi UU PDP, dan tata kelola API yayasan.
• Tujuan: melihat konsolidasi lintas lembaga dan mengambil keputusan cepat.
• Masalah: data tiap lembaga berbeda dan diminta manual.
• Konteks: laptop dan HP, koneksi menengah, literasi teknis menengah.
• Kebutuhan: dashboard konsolidasi, master jabatan, alur approval, KPI 5 metrik, pengelolaan UU PDP & retensi.
• Referensi F-code: F-1.1–F-1.6, F-2.7–F-2.9 (primary), F-13.6–F-13.10 (primary), F-12.4–F-12.5 (consumer), F-17.5, F-17.10–F-17.11 (primary), F-25.1–F-25.4 (primary).
• Indikator: KPI-01 lembaga pilot terdaftar, KPI-08 kepatuhan UU PDP, KPI-09 KPI pimpinan, KPI-10 identitas digital yayasan, KPI-11 kesiapan integrasi, KPI-12 isolasi tenant.
• Story terkait: US-01-01, US-01-03, US-06-03, US-09-01, US-09-02, US-09-03, US-10-03.

3. Kepala Lembaga & Admin Lembaga — "Pak Slamet, Kepala Madrasah"
• Base Role Kanonik: `staff` atau `teacher` + jabatan Kepala Lembaga / Admin Lembaga / Wakil Kepala Bidang
• Sub-peran Kepala Lembaga: menyetujui rapor, surat, dan laporan, serta menandatangani dokumen.
• Sub-peran Admin Lembaga: mengelola data induk pegawai/siswa, struktur akademik, rombel, jurusan, seleksi PPDB, website lembaga, dan surat keterangan.
• Tujuan: operasional lembaga berjalan sesuai kebijakan yayasan tanpa duplikasi data.
• Masalah: input dan approval terpisah sehingga jejaknya sulit dilacak.
• Konteks: HP dan laptop, koneksi tidak selalu stabil, literasi teknis menengah.
• Kebutuhan: alur persetujuan, struktur akademik & penempatan rombel, seleksi & daftar ulang PPDB, penerbitan surat keterangan/ijazah, laporan lembaga.
• Referensi F-code: F-2.1–F-2.4, F-3.1–F-3.10, F-4.1–F-4.13, F-6.4 (Kepala, primary), F-19.1–F-19.15, F-23.3–F-23.12, F-27.1–F-27.4, F-29.4 (Kepala sebagai penyetuju/penandatangan; Tata Usaha pengelola registri), F-12.1 (primary).
• Indikator: KPI-01 lembaga pilot terdaftar, KPI-02 waktu pembuatan rapor, KPI-05 penyelesaian PPDB (kelengkapan), KPI-06 kecepatan PPDB, KPI-09 KPI pimpinan.
• Story terkait: US-02-02, US-03-02, US-03-03, US-06-01, US-07-03, US-11-06, US-11-07, US-11-08 (primary); US-07-02 (penerima disposisi/penyetuju surat).

4. Guru & Wali Kelas — "Ibu Sari, Guru Matematika"
• Base Role Kanonik: `teacher` (+ jabatan Wali Kelas lingkup Rombel / Konselor BK bila ditugaskan)
• Tanggung jawab: mengajar, mengabsen siswa, menginput nilai mapel yang diampu, mengisi jurnal & RPP, merekap rapor kelas (Wali Kelas), serta menyesuaikan jadwal bila ada penugasan/pengganti.
• Tujuan: menyelesaikan administrasi kelas tanpa kerja ganda, tetap berjalan saat sinyal lemah.
• Masalah: input nilai dan absensi berulang; jadwal berubah karena tugas mendadak.
• Konteks: HP utama (web responsif/PWA), koneksi sering tidak stabil, literasi teknis menengah.
• Kebutuhan: input nilai & absensi offline (R2), jurnal/RPP, penjadwalan ujian, sinkronisasi aman tanpa menimpa nilai, jadwal guru pengganti (R4).
• Referensi F-code: F-5.3, F-8.1, F-8.3, F-8.8, F-8.9 (primary), F-21.1–F-21.4, F-21.7–F-21.9 (primary R2), F-20.18, F-20.19, F-28.1–F-28.3 (terlibat R4).
• Indikator: KPI-02 waktu pembuatan rapor (primary); kontribusi langsung ke KPI-09 KPI pimpinan (metrik kehadiran dan tren nilai).
• Story terkait: US-02-01, US-11-05 (primary); US-08-01, US-11-06 (terlibat).

5. Bendahara & Petugas Tata Usaha — "Bu Rina, Bendahara"
• Base Role Kanonik: `staff` + jabatan Bendahara / Petugas Tata Usaha
• Bendahara: tagihan, verifikasi pembayaran (termasuk PPDB), cicilan, denda, refund, beasiswa, donasi, kasbon, rekonsiliasi dompet, dan penggajian.
• Tata Usaha: buku surat masuk/keluar, disposisi berjenjang ke jabatan, penerbitan surat resmi, dan arsip berkas.
• Tujuan: pembukuan dan administrasi surat rapi serta dapat dipertanggungjawabkan.
• Masalah: kwitansi dan surat masih manual dengan penomoran tidak konsisten.
• Konteks: desktop di kantor, koneksi stabil, literasi teknis menengah.
• Kebutuhan: faktur gabungan lintas lembaga, alokasi pembayaran parsial deterministik, registri surat & disposisi, kwitansi otomatis, pengelolaan kasbon & gaji.
• Referensi F-code: F-9.1–F-9.14, F-22.1–F-22.11 (Bendahara primary), F-24.1–F-24.6 (Bendahara pencatat/rekonsiliator, Donatur primary), F-29.1–F-29.5 (Tata Usaha primary).
• Indikator: KPI-03 pembayaran tepat waktu, KPI-07 tunggakan dan denda, KPI-09 KPI pimpinan (metrik tunggakan dan denda).
• Story terkait: US-04-01, US-07-02, US-10-02 (primary); US-04-02, US-04-03 (verifikator/pencatat).

6. Musyrif/Admin Asrama — "Ustadz Fajar, Pengasuh Asrama"
• Base Role Kanonik: `staff` atau `teacher` + jabatan Musyrif / Admin Asrama (termasuk Petugas Pencatat Kedatangan & Satpam/Pengelola Dapur sebagai peran pendukung asrama)
• Tanggung jawab: perizinan santri tiga alur, kunjungan, tahfidz, kedatangan/check-in asrama, pembinaan ta'zir, dan koordinasi kesehatan/gizi.
• Tujuan: memantau santri tanpa bertanya ke banyak pihak.
• Masalah: izin dan kembali tidak rapi, wali sering tidak mendapat kabar.
• Konteks: HP di asrama, koneksi menengah, literasi teknis menengah.
• Kebutuhan: tiga alur izin, buku kunjungan, pencatatan setoran hafalan, catatan tindak lanjut kesehatan/gizi, check-in kamar santri baru (R5).
• Referensi F-code: F-14.1–F-14.6, F-14.8–F-14.13, F-14.15, F-23.12 (primary R5), F-14.7 & F-14.14 (Petugas UKS/Pengelola Dapur primary; Musyrif consumer).
• Indikator: KPI-05 penyelesaian PPDB (kelengkapan, termasuk check-in asrama opsional R5), KPI-08 kepatuhan UU PDP (privasi pembinaan/kesehatan santri).
• Story terkait: US-05-02 (primary); US-05-01 (penyetuju/pencatat), US-05-03 (consumer), US-03-03 (check-in kamar R5).

7. Wali Siswa — "Pak Andi, Wali Santri"
• Base Role Kanonik: `guardian`
• Tanggung jawab: memantau perkembangan semua anak lintas lembaga, membayar tagihan, memilih iuran sukarela, memberikan/mencabut consent granular UU PDP, dan mengajukan izin.
• Tujuan: memperoleh informasi akademik, kehadiran, dan keuangan secara jelas dan cepat.
• Masalah: harus bertanya ke guru atau bendahara untuk nilai dan tagihan.
• Konteks: HP (web responsif; Android/iOS deferred — lihat phase-3 approval), koneksi tidak stabil, literasi teknis rendah hingga menengah.
• Kebutuhan: satu akun untuk semua anak, rapor & prestasi (PDF/email di R2; Portal Wali di R3), pembayaran faktur gabungan, pengajuan izin, kontrol persetujuan privasi anak.
• Referensi F-code: F-10.1–F-10.6 (primary R3), F-9.11–F-9.12, F-13.9 (pemberi/pencabut consent), F-19.1–F-19.6, F-23.7 (consumer: hasil PPDB dari link unik/email).
• Indikator: KPI-04 wali aktif, KPI-03 pembayaran tepat waktu, KPI-08 kepatuhan UU PDP.
• Story terkait: US-02-03, US-04-02, US-05-01, US-11-01 (primary); US-11-04 (klaim akun).

8. Siswa/Santri — "Dewi, Santri"
• Base Role Kanonik: `student` (+ jabatan Pengurus Siswa untuk kegiatan organisasi di R5)
• Tanggung jawab: mengikuti pembelajaran, kegiatan asrama/organisasi, memakai kartu anggota, dan mengelola transaksi uang saku dalam batas wali.
• Tujuan: administrasi harian (absensi, jajan kantin, kegiatan) tidak membingungkan.
• Masalah: harus menunjukkan berkas berulang dan tidak mengetahui status kegiatan/poin.
• Konteks: HP bersama/orang tua (web responsif), koneksi tidak stabil, literasi teknis rendah.
• Kebutuhan: kartu anggota digital QR (R2), dompet uang saku satu saldo lintas toko (R5), jadwal, dan transparansi poin prestasi.
• Referensi F-code: F-26.1–F-26.5 (primary; kartu R2, transaksi uang saku/akses asrama R5), F-15.1–F-15.9 (primary R5), F-5.8–F-5.12 (consumer: poin diberikan Admin), F-7.5 (Pengurus Siswa R5).
• Indikator: KPI-08 kepatuhan UU PDP (subjek perlindungan data anak), kontribusi tidak langsung pada KPI-02 waktu pembuatan rapor dan KPI-09 KPI pimpinan (kehadiran & poin).
• Story terkait: US-05-01, US-07-01, US-11-02, US-11-04 (primary); US-09-02 (penerima prestasi/poin).

9. Pendaftar — "Rani, Calon Siswa (Tanpa Akun)"
• Base Role Kanonik: Publik / Tanpa Akun (akses khusus link unik PPDB ber-token ≥128-bit + verifikasi tanggal lahir)
• Tanggung jawab: mengisi form PPDB dengan consent & CAPTCHA, mengunggah berkas dan bukti bayar dua tahap, mengecek hasil seleksi, dan melakukan daftar ulang.
• Tujuan: pendaftaran jelas dan transparan tanpa perlu membuat akun terlebih dahulu.
• Masalah: tidak tahu apakah berkas sudah diterima, status pembayaran, dan kapan hasil diumumkan.
• Konteks: HP (web responsif; Android/iOS deferred — lihat phase-3 approval), koneksi tidak stabil, literasi teknis rendah.
• Kebutuhan: form publik, link unik aman (token + tanggal lahir), informasi hasil seleksi/tes eksternal yang diinput admin, dan alur daftar ulang jelas.
• Referensi F-code: F-23.1, F-23.2, F-23.4, F-23.7, F-23.8 (primary); F-23.3 (admin input/impor skor tes eksternal, Pendaftar sebagai peserta).
• Indikator: KPI-05 penyelesaian PPDB (kelengkapan) dan KPI-06 kecepatan PPDB.
• Story terkait: US-03-01 (primary); US-03-02, US-03-03 (subjek seleksi, penempatan, dan daftar ulang).

10. Kasir & Petugas Gudang — "Mas Budi, Kasir"
• Base Role Kanonik: `staff` + jabatan Kasir Toko / Petugas Gudang / Manajer Toko & Cabang
• Tanggung jawab: transaksi penjualan toko/kantin (tunai, uang saku, beban tagihan), penerimaan barang, mutasi stok antar cabang, opname, dan tutup shift.
• Tujuan: penjualan tidak berhenti saat internet mati dan selisih stok cepat terdeteksi.
• Masalah: stok toko dan catatan kasir offline sering berbeda saat listrik/internet putus.
• Konteks: tablet/desktop kasir di toko (PWA offline R5), koneksi tidak stabil, literasi teknis menengah.
• Kebutuhan: POS offline dengan alert stok negatif pasca-sinkronisasi (F-21.5), dompet uang saku dengan batas aman (F-21.6), stok per cabang.
• Referensi F-code: F-16.1–F-16.19 (primary R5), F-21.5–F-21.6 (primary R5), F-15.4 (consumer R5).
• Indikator: Tidak terikat langsung KPI R1–R3; kontribusi ke operasional rekonsiliasi stok, penjualan, dan dana amanah uang saku di R5 (F-15.7, F-16.8, F-21.5–F-21.6).
• Story terkait: US-11-03 (primary); US-11-05 (sinkronisasi offline R5).

11. Pustakawan & Petugas Inventaris — "Ibu Maya, Pustakawan"
• Base Role Kanonik: `staff` + jabatan Pustakawan / Petugas Inventaris
• Tanggung jawab: katalog buku, peminjaman dan denda buku, pencatatan aset tetap & habis pakai, mutasi lokasi, peminjaman aset berpersetujuan, dan opname.
• Tujuan: buku dan barang aset yayasan dapat dipertanggungjawabkan lokasinya.
• Masalah: buku dan aset inventaris tercatat terpisah dan sulit diaudit.
• Konteks: desktop di perpustakaan/kantor, koneksi stabil, literasi teknis menengah.
• Kebutuhan: katalog buku sebagai kategori inventaris, peminjaman, denda masuk tagihan gabungan, mutasi aset, dan penandaan aset.
• Referensi F-code: F-31.1–F-31.4 (primary R5), F-30.1–F-30.5 (primary R5).
• Indikator: Kontribusi tidak langsung pada KPI-03 pembayaran tepat waktu (melalui tagihan denda perpustakaan F-31.3) dan akuntabilitas opname aset R5 (F-30.4).
• Story terkait: US-08-02, US-08-03 (primary).

12. Petugas UKS & Admin SDM — "Mbak Dina, Petugas UKS dan SDM"
• Base Role Kanonik: `staff` + jabatan Petugas UKS / Admin SDM & Atasan
• Tanggung jawab: pencatatan Data Pribadi Spesifik kesehatan UKS (imunisasi, alergi, insiden, obat, tumbuh kembang) dan gizi, serta administrasi SDM (rekrutmen, kontrak, penilaian kinerja F-2.11, penugasan & guru pengganti).
• Tujuan: data kesehatan anak terlindungi ketat dan riwayat kontrak/kinerja pegawai lengkap serta tepat waktu.
• Masalah: catatan kesehatan rawan diakses pihak tidak berwenang; data kontrak pegawai tersebar.
• Konteks: HP dan desktop, koneksi menengah, literasi teknis menengah.
• Kebutuhan: modul UKS berhak akses terbatas + audit baca (R2), peringatan diet/gizi (R5), rekrutmen, kontrak, penilaian kinerja (R4), dan penugasan dengan deteksi bentrok jadwal (R4).
• Referensi F-code: F-14.7 (Petugas UKS primary R2), F-14.14 (terkait gizi R5), F-2.10–F-2.11 (Admin SDM primary R4), F-28.1–F-28.4 & F-20.19 (Atasan/SDM primary R4).
• Indikator: KPI-08 kepatuhan UU PDP (perlindungan Data Pribadi Spesifik kesehatan UKS F-14.7) dan KPI-12 isolasi tenant.
• Story terkait: US-05-03, US-08-01, US-10-01 (primary).

13. Donatur & Alumni — "Pak Hadi, Donatur dan Alumni"
• Base Role Kanonik: Publik/Tanpa Akun (Donatur langsung) atau `student` berstatus Alumni / akun portal alumni (R6)
• Tanggung jawab: menyalurkan zakat/infaq/sedekah/donasi beasiswa, mengikuti direktori/kegiatan alumni, mentoring, dan tracer study.
• Tujuan: yakin dana amanah tersalurkan transparan dengan bukti resmi dan tetap terhubung dengan almamater.
• Masalah: tidak ada bukti donasi dan laporan penyaluran terpisah dari kas operasional; hubungan alumni terputus setelah lulus.
• Konteks: HP (web responsif), koneksi menengah, literasi teknis menengah.
• Kebutuhan: kwitansi donasi, laporan penyaluran dana amanah, direktori alumni, mentoring, dan kanal donasi alumni.
• Referensi F-code: F-24.1–F-24.6 (primary R3), F-19.14 & F-19.17 (R5/R6), F-9.13 (donor beasiswa R3).
• Indikator: KPI-08 kepatuhan UU PDP (privasi data pribadi donatur/alumni) dan KPI-10 identitas digital yayasan (kanal informasi & publikasi yayasan).
• Story terkait: US-04-03 (primary Donatur); US-10-03 (target Alumni, Admin Yayasan primary).

Pemetaan Actor Coverage & Base Role Kanonik (Selaras PRD §4 / Q5)
| Peran/Jabatan Operasional PRD | Base Role Kanonik | Memerlukan Akun? | Persona | Story Actor / Status |
|---|---|---|---|---|
| Super Admin Platform | `platform_admin` | Ya | 1 | Covered (`US-01-02`) |
| Admin/Pengurus Yayasan / Pimpinan Yayasan | `staff` + jabatan Yayasan | Ya | 2 | Covered (`US-01-01`, `US-01-03`, `US-06-03`, `US-09-01..03`, `US-10-03`) |
| Kepala Lembaga | `staff` / `teacher` + jabatan Lembaga | Ya | 3 | Covered (`US-02-02`) |
| Admin Lembaga | `staff` + jabatan Lembaga | Ya | 3 | Covered (`US-03-02..03`, `US-06-01`, `US-07-03`, `US-11-06..08`) |
| Wakil Kepala Bidang (Kurikulum/Kesiswaan) | `teacher` / `staff` + jabatan turunan | Ya | 3 | Covered via `position_permission` R1 (`US-01-01`) |
| Guru / Wali Kelas | `teacher` (+ jabatan Rombel) | Ya | 4 | Covered (`US-02-01`, `US-11-05`) |
| Konselor / BK | `teacher` / `staff` + jabatan BK | Ya | 4 / 12 | Covered via jabatan khusus Data Spesifik R2 (`F-4.5`) |
| Bendahara / Keuangan | `staff` + jabatan Bendahara | Ya | 5 | Covered (`US-04-01`, `US-10-02`) |
| Petugas Tata Usaha | `staff` + jabatan TU | Ya | 5 | Covered (`US-07-02`) |
| Musyrif / Admin Asrama | `staff` / `teacher` + jabatan Asrama | Ya | 6 | Covered (`US-05-02`) |
| Petugas Pencatat Kedatangan | `staff` + jabatan khusus Asrama | Ya | 6 | Covered via konfigurasi `F-14.4` R5 |
| Satpam / Resepsionis | `staff` + jabatan Keamanan | Ya (terbatas buku tamu) | 6 | Covered via `F-14.6` R5 (`AC-05-02-01`) |
| Pengelola Dapur | `staff` + jabatan Dapur/Gizi | Ya (terbatas menu/diet) | 6 / 12 | Covered via `F-14.14` R5 (`AC-05-03-02`) |
| Wali Siswa | `guardian` | Ya | 7 | Covered (`US-02-03`, `US-04-02`, `US-05-01`, `US-11-01`) |
| Siswa / Santri | `student` | Ya (diklaim wali bila di bawah umur) | 8 | Covered (`US-05-01`, `US-07-01`, `US-11-02`, `US-11-04`) |
| Pengurus Siswa (OSIS/Organisasi) | `student` + jabatan Organisasi | Ya (akun siswa) | 8 | Covered via `F-7.5` R5 |
| Pendaftar PPDB/PSB | Tanpa Akun (Publik) | Tidak (link token ≥128-bit + DOB) | 9 | Covered (`US-03-01`) |
| Kasir Toko / Petugas Gudang / Manajer Toko | `staff` + jabatan Toko/Cabang | Ya | 10 | Covered (`US-11-03`; hak rinci `F-16.14`) |
| Pustakawan / Petugas Inventaris | `staff` + jabatan Perpustakaan/Aset | Ya | 11 | Covered (`US-08-02`, `US-08-03`) |
| Petugas UKS | `staff` + jabatan UKS | Ya (akses Data Spesifik terbatas) | 12 | Covered (`US-05-03`) |
| Admin SDM / Atasan | `staff` + jabatan SDM/Atasan | Ya | 12 | Covered (`US-08-01`, `US-10-01`) |
| Pembina Organisasi | `teacher` / `staff` + jabatan Pembina | Ya | 3 / 6 | Covered (`US-06-02`) |
| Donatur | Tanpa Akun (Publik) / opsional akun | Tidak wajib | 13 | Covered (`US-04-03`) |
| Alumni | `student` (status alumni) / akun R6 | Opsional (R6) | 13 | Covered (`US-10-03`) |
| Pihak eksternal (Dapodik/EMIS, gateway, regulator) | Integration Partner (API Token R7) | Tidak (token mesin R7) | Bukan persona | Di BRD sebagai pihak eksternal, bukan pengguna UI |
