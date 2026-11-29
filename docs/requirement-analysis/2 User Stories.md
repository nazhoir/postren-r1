User Stories
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.1
Tanggal: 29 November 2026
Status: Approved — 28 Nov 2026 (revisi v1.1 — 29 Nov 2026, konsolidasi keputusan Q1–Q14)
Referensi: [PRD](1%20PRD.md), [Use Case](3%20Use%20Case.md), [Acceptance Criteria](4%20Acceptance%20Criteria.md)
Document ID: US-001
Owner: Product Analyst
Last Updated: 29 November 2026
Objective: Menjabarkan kebutuhan pengguna menjadi story yang dapat ditelusuri ke PRD, selaras roadmap tunggal R1–R7, dan dapat diuji 100% untuk cakupan R1
Assumptions: Story R2–R7 bersifat representatif per epic; seluruh cakupan R1 memiliki story dan AC terukur; persona bersifat hipotetis
Open Questions: Cakupan F-code R2–R7 tanpa story ditandai deferred di Lampiran B matriks AC
Dependencies: PRD, User Persona
Change History:
- v1.0, 28 November 2026, dokumen awal dari PRD v1.0
- v1.1, 29 November 2026, penyelarasan tag rilis tunggal R1–R7 (`US-11-05` R2/R5, `US-11-01` R3, `US-02-03` R2/R3, `US-07-03` R3/R5, pemisahan bersih `US-11-06` vs `US-11-07`/`US-11-08`), pembaruan PPDB & siaran darurat (Q3/Q7), serta penuntasan cakupan 100% F-code R1

Format: "Sebagai <peran>, saya ingin <tujuan>, agar <manfaat>". Setiap story memiliki ID, kode requirement PRD, dan rilis (mengikuti roadmap tunggal R1–R7 di [PRD §9](1%20PRD.md)). Detail aturan ada di PRD dan Acceptance Criteria.

Epic 1 — Fondasi & Tata Kelola (R1/R6)
• US-01-01 — Sebagai Admin/Pengurus Yayasan, saya ingin membuat lembaga (profil, pengaturan mandiri, dashboard konsolidasi, berbagi data guru lintas lembaga) dan struktur jabatan berhierarki (`position_permission`), agar hak setiap pejabat mengikuti tanggung jawabnya. Ref: F-1.1–F-1.6, F-2.7–F-2.9. Rilis: R1.
• US-01-02 — Sebagai Super Admin Platform, saya ingin mengelola yayasan, langganan, dan dukungan, agar tenant dapat diawasi tanpa mengubah data mereka langsung. Ref: F-17.1–F-17.4. Rilis: R6.
• US-01-03 — Sebagai Admin Yayasan, saya ingin mengatur autentikasi, RBAC gabungan jabatan, audit trail, backup/restore platform, impor/ekspor, isolasi tenant, subdomain dasar, 2 dasar hukum UU PDP, dan retensi data, agar akses aman dan patuh UU PDP sejak R1. Ref: F-13.1–F-13.5, F-13.8–F-13.10, F-17.5–F-17.6. Rilis: R1 (custom domain F-17.5 di R7).

Epic 2 — Akademik & Penilaian (R2/R3)
• US-02-01 — Sebagai Guru, saya ingin menginput nilai, jurnal, dan RPP dalam satu alur, agar administrasi kelas tidak dobel dan input nilai tetap bisa offline. Ref: F-5.3, F-8.8, F-8.9. Rilis: R2.
• US-02-02 — Sebagai Kepala Lembaga, saya ingin memetakan CP/TP ke mapel dan penilaian, agar capaian kurikulum terpantau. Ref: F-3.10. Rilis: R2.
• US-02-03 — Sebagai Wali Siswa, saya ingin menerima rapor dan ringkasan prestasi/poin anak (melalui pengiriman PDF/email di R2 dan melalui Portal Wali di R3), agar saya mengetahui perkembangannya. Ref: F-6.5, F-5.12. Rilis: R2/R3.

Epic 3 — Siswa, Wali & PPDB/PSB (R2/R5)
• US-03-01 — Sebagai Pendaftar, saya ingin mengisi formulir PPDB tanpa akun (dengan consent dan CAPTCHA) dan mendapat link unik aman (token ≥128-bit + verifikasi tanggal lahir), agar saya dapat memantau status secara mandiri dan aman. Ref: F-23.1, F-23.2. Rilis: R2.
• US-03-02 — Sebagai Admin Lembaga, saya ingin menginput/mengimpor skor tes eksternal dan catatan wawancara, memverifikasi Biaya Pendaftaran (tahap 1), lalu menetapkan status diterima atau ditolak sesuai kuota, agar seleksi memiliki jejak yang jelas. Ref: F-23.3–F-23.6. Rilis: R2.
• US-03-03 — Sebagai Admin Lembaga, saya ingin memproses daftar ulang (termasuk Biaya Daftar Ulang tahap 2), menempatkan siswa ke rombel, dan mencatat check-in asrama (opsional untuk non-asrama; terhubung kamar di R5), agar status pendaftar selesai sampai tuntas. Ref: F-23.8, F-23.10, F-23.11, F-23.12. Rilis: R2/R5.

Epic 4 — Keuangan & Donasi (R3)
• US-04-01 — Sebagai Bendahara, saya ingin membuat tagihan dengan jadwal, cicilan tanpa bunga, pembayaran parsial waterfall, dan denda hari kalender + grace period, agar pembayaran siswa terpantau adil dan akurat. Ref: F-9.3, F-9.4. Rilis: R3.
• US-04-02 — Sebagai Wali Siswa, saya ingin membayar satu faktur gabungan lintas lembaga dan mengajukan refund bila perlu, agar pembayaran lebih sederhana dan adil. Ref: F-9.11, F-9.12. Rilis: R3.
• US-04-03 — Sebagai Donatur, saya ingin menyalurkan zakat, infaq, dan sedekah yang tercatat terpisah sebagai dana amanah, agar yayasan dapat mempertanggungjawabkan dana. Ref: F-24.1–F-24.5. Rilis: R3.

Epic 5 — Asrama & Kesehatan (R2/R5)
• US-05-01 — Sebagai Santri atau Wali, saya ingin mengajukan izin bermalam, tidak bermalam, atau liburan, agar petugas mencatat keluar-kembali dan wali mendapat notifikasi. Ref: F-14.4, F-14.10. Rilis: R5.
• US-05-02 — Sebagai Musyrif, saya ingin mencatat kunjungan tamu/wali dan setoran hafalan, agar aktivitas asrama terdokumentasi. Ref: F-14.6, F-14.12. Rilis: R5.
• US-05-03 — Sebagai Petugas UKS, saya ingin mencatat imunisasi, alergi, insiden (sebagai Data Pribadi Spesifik di R2), dan gizi santri (R5), agar kebutuhan kesehatan dapat ditindaklanjuti dengan tetap menjaga privasi. Ref: F-14.7, F-14.14. Rilis: R2/R5.

Epic 6 — Komunikasi & Organisasi (R2/R5/R7)
• US-06-01 — Sebagai Admin Lembaga, saya ingin mengelola halaman website, berita, blog, dan agenda, agar lembaga memiliki kanal resmi. Ref: F-27.1–F-27.4. Rilis: R2.
• US-06-02 — Sebagai Pembina Organisasi, saya ingin mengelola anggota, kehadiran, penilaian (R2), dan pengurus serta program kerja (R5), agar kegiatan ekstrakurikuler rapi. Ref: F-7.1–F-7.6. Rilis: R2/R5.
• US-06-03 — Sebagai Admin Yayasan, saya ingin mengirim pengumuman dan siaran darurat (push & email darurat di R2; SMS blast di R7), agar informasi penting sampai ke wali dan santri. Ref: F-11.1, F-11.6. Rilis: R2 (SMS blast R7).

Epic 7 — Identitas & Dokumen (R2/R3/R5)
• US-07-01 — Sebagai Warga Yayasan, saya ingin memakai kartu digital QR untuk absensi (R2), uang saku dan akses asrama (R5), agar satu kartu cukup untuk banyak kebutuhan. Ref: F-26.1–F-26.5. Rilis: R2/R5.
• US-07-02 — Sebagai Petugas Tata Usaha, saya ingin mencatat surat masuk/keluar, mendisposisikannya ke jabatan terkait, dan mengarsipkannya, agar tindak lanjut tidak hilang. Ref: F-29.1–F-29.5. Rilis: R3.
• US-07-03 — Sebagai Admin Lembaga, saya ingin menerbitkan surat, surat keterangan aktif/pindah (R3), dan ijazah (R5) dari satu registri nomor serta QR, agar dokumen dapat diverifikasi. Ref: F-29.4, F-4.13, F-19.15. Rilis: R3/R5.

Epic 8 — Operasional & Aset (R4/R5)
• US-08-01 — Sebagai Atasan, saya ingin memberi penugasan dan mendapat usulan pengganti bila jadwal bentrok, agar kelas tetap terlayani. Ref: F-28.1–F-28.3, F-20.19. Rilis: R4.
• US-08-02 — Sebagai Petugas Inventaris, saya ingin mencatat barang, mutasi, dan peminjaman dengan persetujuan, agar aset yayasan dapat dipertanggungjawabkan. Ref: F-30.1–F-30.4. Rilis: R5.
• US-08-03 — Sebagai Pustakawan, saya ingin meminjamkan buku dan menagih denda keterlambatan lewat tagihan, agar koleksi perpustakaan terjaga. Ref: F-31.1–F-31.3. Rilis: R5.

Epic 9 — Pelaporan, Prestasi & Integrasi (R2/R3/R7)
• US-09-01 — Sebagai Pimpinan Yayasan, saya ingin melihat KPI real-time (5 metrik) dan membuat laporan sendiri, agar keputusan berdasarkan data terkini. Ref: F-12.4, F-12.5. Rilis: R3.
• US-09-02 — Sebagai Admin Yayasan, saya ingin memberikan poin prestasi dan sertifikat digital, agar penghargaan diberikan secara konsisten. Ref: F-5.8–F-5.11. Rilis: R2.
• US-09-03 — Sebagai Admin Yayasan, saya ingin mengaktifkan API publik dan webhook dengan token berizin jabatan dan proteksi anti-SSRF, agar sistem pihak ketiga bisa terhubung aman. Ref: F-25.1–F-25.4. Rilis: R7.

Epic 10 — SDM & Penggajian (R4/R6)
• US-10-01 — Sebagai Admin SDM, saya ingin mengelola rekrutmen, kontrak, dan penilaian kinerja guru/pegawai, agar riwayat pegawai lengkap. Ref: F-2.10, F-2.11. Rilis: R4.
• US-10-02 — Sebagai Bendahara, saya ingin menghitung gaji dan memotong kasbon otomatis sesuai plafon potongan (*net pay floor*), agar penggajian akurat dan sesuai data kehadiran serta pinjaman. Ref: F-22.1–F-22.11, F-9.14. Rilis: R6 (kasbon F-9.14 mulai R4).
• US-10-03 — Sebagai Admin Yayasan, saya ingin mengelola direktori alumni, mentoring, dan donasi alumni, agar hubungan dengan alumni tetap terjaga. Ref: F-19.17, F-24.6. Rilis: R6 (pelaporan donasi F-24.6 mulai R3).

Epic 11 — Fondasi Data Induk, Portal & Operasional Inti (R1/R2/R3/R4/R5)
• US-11-01 — Sebagai Wali Siswa, saya ingin melihat nilai, absensi, tagihan, dan hasil PPDB semua anak dalam satu akun Portal Wali, agar saya tidak perlu bertanya ke banyak pihak. Ref: F-10.1–F-10.6. Rilis: R3.
• US-11-02 — Sebagai Siswa/Santri, saya ingin memiliki satu dompet uang saku untuk seluruh toko dan kantin yayasan, agar saldo tidak terpisah per lembaga. Ref: F-15.1–F-15.9. Rilis: R5.
• US-11-03 — Sebagai Kasir, saya ingin menjual barang secara tunai, dengan uang saku, atau dibebankan ke tagihan, termasuk saat offline dengan alert stok negatif pasca-sinkronisasi, agar penjualan tidak berhenti saat internet mati. Ref: F-16.1–F-16.19, F-21.5. Rilis: R5.
• US-11-04 — Sebagai Warga Yayasan, saya ingin mendapat NIY otomatis dan mengaktifkan akun secara aman lewat kode aktivasi sekali pakai/OTP + NIK + tanggal lahir + CAPTCHA (R1) atau login Google opsional (R2), agar saya dapat mengakses data saya sendiri dengan aman. Ref: F-18.1–F-18.10 (R1), F-18.11–F-18.24 (R2). Rilis: R1/R2.
• US-11-05 — Sebagai Guru dan Kasir, saya ingin absensi siswa & input nilai (R2) serta kasir POS & dompet batas aman (R5) tetap berjalan saat offline lalu tersinkron aman tanpa menimpa data, agar pekerjaan tidak terhambat koneksi. Ref: F-21.1–F-21.4, F-21.7–F-21.9 (R2), F-21.5–F-21.6 (R5). Rilis: R2/R5.
• US-11-06 — Sebagai Admin Lembaga dan Guru, saya ingin mencatat absensi siswa (R2), absensi pegawai & izin/cuti (R4; mesin sidik jari R7), dan absensi kegiatan asrama/organisasi (R5) dengan status lengkap dan rekap ekspor, agar kehadiran terpantau akurat. Ref: F-8.1, F-8.3, F-8.6, F-8.7 (R2), F-8.2, F-8.4 (R4), F-8.5 (R5). Rilis: R2/R4/R5.
• US-11-07 — Sebagai Admin Lembaga, saya ingin mengelola data induk siswa/santri, data wali, impor Excel/CSV, pendaftaran ganda lintas lembaga, relasi keluarga, dan riwayat pendidikan dasar dalam satu identitas (NIY), agar data orang tidak terduplikasi sejak R1. Ref: F-4.1–F-4.4, F-4.6–F-4.12, F-19.1–F-19.13. Rilis: R1.
• US-11-08 — Sebagai Admin Lembaga, saya ingin mengelola data induk pegawai/guru, penempatan lembaga, beban mengajar, serta struktur akademik dasar (jenjang, tingkat kelas, rombel, mapel, kurikulum, tahun ajaran, penempatan siswa, jurusan/peminatan), agar fondasi akademik pilot siap beroperasi di R1. Ref: F-2.1–F-2.4, F-2.6, F-3.1–F-3.7, F-3.9. Rilis: R1.
