PRD: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.1
Tanggal: 29 November 2026
Status: Approved — 28 Nov 2026 (revisi v1.1 — 29 Nov 2026, konsolidasi keputusan Q1–Q14)
Document ID: PRD-001
Owner: Product Owner
Last Updated: 29 November 2026
Objective: Mendefinisikan kebutuhan fungsional, non-fungsional, keamanan, kepatuhan, dan aturan produk secara lengkap dan dapat ditelusuri
Assumptions: Satu yayasan pilot, satu pengembang dengan bantuan AI dan human reviewer, koneksi tidak selalu stabil, persona bersifat hipotetis
Open Questions: Lihat bagian 14; questions non-kritis tetap terbuka dengan penanggung jawab
Dependencies: BRD, Product Vision, User Persona
Change History:
- v1.0, 28 November 2026, konsolidasi dokumen produk; versi disetel ulang dari revisi sebelumnya sesuai keputusan pemilik produk
- v1.1, 29 November 2026, konsolidasi Q1–Q14: roadmap tunggal R1–R7 (hapus skema Fase 1–3), 5 base role kanonik + position_permission & Matriks RBAC, 2 dasar hukum UU PDP + Pasal 46 3×24 jam, keamanan Klaim Akun & link PPDB, state machine PPDB 2 tahap bayar, perluasan eksplisit F-4.6–F-4.12, NFR §6 terukur, dan Lampiran 16 Spesifikasi Kalkulasi & Rekonsiliasi Keuangan

1. Ringkasan Produk
Aplikasi manajemen terpadu untuk yayasan yang mengelola banyak lembaga pendidikan (pesantren, sekolah formal, madrasah, PAUD, kursus, dan lainnya). Satu yayasan dapat memiliki banyak lembaga, dan setiap lembaga memiliki pengaturan akademik, kepegawaian, absensi, dan keuangan sendiri, namun tetap dapat dipantau secara terpusat oleh yayasan.
Pengguna utama: pengurus yayasan, admin lembaga, kepala sekolah/mudir, pegawai, guru, siswa/santri, wali, dan pendaftar calon siswa. Produk ini dijual/disewakan ke banyak yayasan sebagai layanan berlangganan (SaaS), sehingga setiap yayasan memiliki data, pengaturan, dan identitas (logo, nama, subdomain) sendiri yang terisolasi dari yayasan lain.
Cakupan dokumen ini mencakup penerimaan peserta didik baru (PPDB/PSB), jurusan/peminatan, penagihan lanjutan dan iuran, konfigurasi metode top up uang saku, tahfidz terstruktur, RPP ringan, surat dan alumni, KPI dashboard, pencatatan prestasi, konseling/pembinaan, dan poin penghargaan untuk semua orang, serta dana donasi, API, kartu anggota, website dan blog, penugasan, tata usaha, inventaris, dan perpustakaan. Kedatangan tidak dibuat sebagai modul tersendiri, melainkan melekat pada modul terkait.

2. Tujuan & Indikator Keberhasilan
Tujuan
Indikator
Menyatukan data semua lembaga dalam satu platform
100% lembaga yayasan terdaftar dan aktif
Mengurangi pekerjaan administrasi manual
Waktu pembuatan rapor turun minimal 70%
Transparansi keuangan dan penagihan
Tingkat pembayaran tepat waktu meningkat; tunggakan dan denda terpantau real-time
Komunikasi sekolah dan wali lebih baik
Wali aktif mengakses nilai, absensi, tagihan, dan hasil PPDB
Kontrol terpusat bagi yayasan
Dashboard konsolidasi lintas lembaga dengan KPI tersedia
Penerimaan siswa baru yang rapi
Seluruh pendaftar PPDB/PSB memiliki status, hasil, dan tindak lanjut yang tercatat

3. Ruang Lingkup
Termasuk (In Scope): multi-lembaga, manajemen pegawai & guru, penempatan tugas, jabatan dan hierarki jabatan, struktur akademik termasuk jurusan/peminatan, penilaian & rapor, RPP ringan, ekstrakurikuler dan organisasi, absensi, keuangan & penagihan lanjutan, iuran, refund, beasiswa, dan kasbon, asrama termasuk perizinan, kunjungan, tahfidz, jadwal keberangkatan, UKS, gizi, dan perbaikan fasilitas, uang saku, kartu anggota, toko yayasan dan inventaris, perpustakaan, tata usaha dan surat-menyurat, website, blog, pengumuman, agenda, dan humas, portal wali dan siswa, PPDB/PSB, penugasan, prestasi, konseling, dan poin, laporan, KPI, dan report builder, dana zakat/infaq/sedekah/donasi, serta platform SaaS (registrasi yayasan, paket langganan, API, administrasi platform).
Belum termasuk (Out of Scope, R1–R7): e-learning/LMS penuh, bank soal dan mesin ujian/kuis online (seleksi PPDB F-23.3 di R2 hanya mendukung input/impor skor tes eksternal), penggajian dengan integrasi PPh 21/BPJS, layanan transportasi penuh (yang masuk hanya jadwal keberangkatan santri), aplikasi mobile native Android/iOS (deferred — lihat phase-3 approval; layanan berjalan pada web responsif/PWA), kontrol akses gerbang/hardware fisik, white-label, dan marketplace template rapor (Lanjutan setelah R7). Lihat bagian 9 (Roadmap Tunggal R1–R7).

4. Peran Pengguna (Roles) & Model RBAC Kanonik
Sistem menerapkan model kontrol akses **2 lapis** (`Q5`): (1) **5 Base Role Kanonik** sebagai fondasi autentikasi dan pemisahan identitas dasar, dan (2) **Jabatan/Peran Operasional** melalui tabel `position_permission(action, scope, allow/deny)` yang menentukan hak spesifik pada cakupan terstruktur. Satu orang memiliki satu akun (NIY) dan dapat memegang lebih dari satu jabatan operasional lintas lembaga dalam yayasan yang sama.

4.1 Lima Base Role Kanonik & Aktor Non-Akun
| Base Role Kanonik | Memerlukan Akun? | Cakupan Dasar | Deskripsi Singkat |
|---|---|---|---|
| `platform_admin` | Ya | Seluruh platform (lintas tenant) | Operator/Super Admin Platform; mengelola tenant yayasan, langganan, backup/restore, dukungan, dan impersonasi terbatas tercatat (memakai DB role khusus `postren_platform_admin` yang diaudit penuh) |
| `staff` | Ya | Yayasan / Lembaga / Asrama / Toko (sesuai jabatan) | Pegawai/tenaga kependidikan/pengurus yayasan; hak operasional spesifik diberikan melalui `position_permission` |
| `teacher` | Ya | Mapel / Rombel yang diampu (+ jabatan bila merangkap) | Pendidik/guru; input nilai, absensi siswa, jurnal mengajar, dan RPP pada kelas/mapel yang ditugaskan |
| `guardian` | Ya | Anak-anaknya (lintas lembaga dalam satu yayasan) | Wali siswa/santri; melihat data anak, membayar tagihan, memilih iuran sukarela, mengelola consent granular UU PDP, dan mengajukan izin |
| `student` | Ya (diklaim wali bila di bawah umur) | Data dirinya (`Self`) | Siswa/santri (termasuk status alumni R5/R6); melihat jadwal, nilai, absensi, kartu anggota, dan dompet uang saku |
| *Publik / Tanpa Akun* | Tidak (akses publik/token) | Link unik PPDB / halaman publik | Mencakup **Pendaftar PPDB/PSB** (mengakses form publik & cek status lewat token ≥128-bit + tanggal lahir) dan **Donatur publik** (menyalurkan donasi tanpa wajib membuat akun) |

4.2 Daftar Jabatan & Peran Operasional (`position_permission`)
| Jabatan / Peran Operasional | Base Role Dasar | Memerlukan Akun? | Cakupan Default | Tanggung Jawab Utama |
|---|---|---|---|---|
| Admin / Pengurus / Pimpinan Yayasan | `staff` | Ya | `Yayasan` | Kelola lembaga, kebijakan, jabatan, tarif, UU PDP, branding, KPI konsolidasi, dan persetujuan token API |
| Kepala Lembaga | `staff` / `teacher` | Ya | `Lembaga` | Monitoring lembaga, persetujuan rapor/surat/laporan, penandatanganan dokumen |
| Admin Lembaga | `staff` | Ya | `Lembaga` | Data akademik, siswa, pegawai, jurusan, rombel, seleksi PPDB, website lembaga, surat keterangan |
| Wakil Kepala Bidang (Kurikulum/Kesiswaan/dll.) | `teacher` / `staff` | Ya | `Lembaga` / `Jurusan` | Mewarisi dan mengoverride sebagian hak Kepala Lembaga sesuai bidangnya (`F-2.7`) |
| Wali Kelas | `teacher` | Ya | `Rombel` | Rekap nilai, catatan rapor, absensi rombel yang dibimbing (tanpa hak mengubah nilai mapel guru lain) |
| Bendahara / Keuangan | `staff` | Ya | `Yayasan` / `Lembaga` | Tagihan, verifikasi pembayaran, cicilan, denda, kuitansi, refund, beasiswa, donasi, kasbon, penggajian, rekonsiliasi dompet |
| Petugas Tata Usaha | `staff` | Ya | `Lembaga` | Buku surat masuk/keluar, disposisi ke jabatan, registri penomoran, dan arsip berkas |
| Musyrif / Admin Asrama | `staff` / `teacher` | Ya | `Asrama` | Kamar, perizinan 3 alur, kunjungan, tahfidz, pembinaan/ta'zir, check-in asrama (R5) |
| Petugas Pencatat Kedatangan | `staff` | Ya | `Asrama` | Mencatat waktu keluar/kembali izin santri sesuai penunjukan admin yayasan (`F-14.4`) |
| Petugas UKS | `staff` | Ya | `Lembaga` / `Asrama` | Data Pribadi Spesifik kesehatan: imunisasi, alergi, insiden, obat, KMS (`F-14.7`, akses ketat & log baca) |
| Konselor / BK | `teacher` / `staff` | Ya | `Lembaga` / `Rombel` | Data Pribadi Spesifik konseling kasus & skrining well-being (`F-4.5`, akses ketat & log baca) |
| Admin SDM / Atasan | `staff` | Ya | `Yayasan` / `Lembaga` | Rekrutmen, kontrak, penilaian kinerja (`F-2.11`), penugasan (`F-28`), dan alur guru pengganti (`F-20.19`) |
| Pembina Organisasi | `teacher` / `staff` | Ya | `Lembaga` / `Yayasan` | Anggota, kuota pendaftaran, kehadiran, penilaian, dan program kerja Kelompok/Organisasi (`F-7`) |
| Manajer Toko / Cabang | `staff` | Ya | `Toko` | Master produk, harga cabang, persetujuan transfer stok, laporan toko/cabang, penyelesaian alert stok negatif (`F-16.14`) |
| Kasir Toko | `staff` | Ya | `Toko` | Transaksi POS (online/offline R5), pembayaran tunai/uang saku/tagihan, shift kasir |
| Petugas Gudang | `staff` | Ya | `Toko` | Penerimaan barang, penyesuaian stok, mutasi antar cabang, dan opname stok toko |
| Pustakawan | `staff` | Ya | `Lembaga` | Katalog buku perpustakaan, peminjaman, pengembalian, dan denda keterlambatan (`F-31`) |
| Petugas Inventaris | `staff` | Ya | `Yayasan` / `Lembaga` | Master aset tetap & habis pakai, mutasi lokasi, peminjaman berpersetujuan, opname (`F-30`) |
| Satpam / Resepsionis | `staff` | Ya (terbatas) | `Lembaga` / `Asrama` | Pencatatan buku tamu & realisasi kunjungan wali (`F-14.6`) tanpa akses data akademik/keuangan |
| Pengelola Dapur | `staff` | Ya (terbatas) | `Asrama` | Pengelolaan menu harian, stok dapur, dan penerima peringatan diet/alergi santri (`F-14.14`, tanpa akses rekam medis penuh) |
| Pengurus Siswa (OSIS/Organisasi) | `student` | Ya (akun siswa) | `Self` / `Kelompok` | Membantu pengajuan draft program kerja & kegiatan organisasi di bawah persetujuan Pembina (`F-7.5`) |
| Alumni | `student` (status alumni) | Opsional (R6) | `Self` | Direktori alumni, mentoring, tracer study, dan kanal donasi (`F-19.14`, `F-19.17`) |
| Donatur | Publik / Opsional | Tidak wajib | Publik / `Self` | Penyaluran zakat/infaq/sedekah/donasi beasiswa dan unduh kuitansi (`F-24`) |
| Pendaftar PPDB/PSB | Publik | Tidak | Link Unik PPDB | Mengisi form PPDB, unggah berkas/bukti bayar, cek status via token + tanggal lahir, daftar ulang (`F-23`) |

4.3 Hierarki Cakupan (Scope Hierarchy) & Aturan Resolusi Izin
Urutan cakupan resmi dari terluas hingga tersempit:
`Yayasan > Lembaga > Jurusan > Rombel > Mapel > Asrama > Toko > Self`

Aturan resolusi deterministik (`F-2.9`, `F-13.8`):
1. Evaluasi hak dilakukan **per pasangan `(action, target_scope)`** terhadap data dalam tenant (`foundation_id`) yang sama.
2. **Scoped Deny-Overrides**: aturan `deny` eksplisit pada suatu `(action, scope)` selalu mengalahkan aturan `allow` pada `(action, scope)` yang sama maupun cakupan di bawahnya yang berasal dari rantai warisan jabatan tersebut. Namun, `deny` pada cakupan jabatan lain (misal jabatan Wali Kelas memiliki `deny grade:write` pada `Rombel 7A` untuk mencegah pengubahan nilai lintas mapel) **tidak** membatalkan hak `allow grade:write` yang melekat pada penugasan spesifik Guru pada `Mapel Matematika` miliknya sendiri.
3. **Cakupan Paling Sempit (Narrowest Scope)**: apabila seorang pengguna memegang beberapa jabatan yang semuanya memberikan `allow` untuk `(action)` yang sama tanpa `deny` pada konteks jabatan aktif, sistem membatasi tampilan/aksi pada cakupan paling sempit sesuai hierarki di atas (prinsip *least privilege*), kecuali pengguna secara eksplisit memilih konteks penugasan lain yang sah.

4.4 Matriks Izin & Cakupan RBAC Kanonik (Ringkasan Modul Inti)
| Base Role / Jabatan | Tenant & SaaS (5.17) | Yayasan, Lembaga & Jabatan (5.1–5.2) | Akademik, Nilai & Rapor (5.3, 5.5–5.6) | Siswa, UU PDP & PPDB (5.4, 5.13, 5.23) | Keuangan & Donasi (5.9, 5.24) | Asrama, UKS & Konseling (5.4.5, 5.14) | TU, Toko, Aset & API (5.16, 5.25, 5.29–5.31) |
|---|---|---|---|---|---|---|---|
| `platform_admin` | CRUD Tenant, Langganan, Restore (`Platform`) | Baca metrik agregat; Impersonasi teraudit | Tidak langsung (kecuali impersonasi ber-log) | Tidak langsung; eksekutor restore/DR | Tidak langsung | Tidak langsung | Pengawasan platform & tiket dukungan |
| Admin / Pengurus Yayasan (`staff`) | Profil, Branding, Subdomain (`Yayasan`) | CRUD Lembaga, Master Jabatan, `position_permission` (`Yayasan`) | Baca konsolidasi & kebijakan kurikulum (`Yayasan`) | Kelola UU PDP, Retensi, Override PPDB (`Yayasan`) | Kebijakan tarif, Baca konsolidasi & KPI (`Yayasan`) | Konfigurasi alur izin & poin (`Yayasan`) | Approval token API/Webhook (`Yayasan`), Baca arsip |
| Kepala Lembaga (`staff`/`teacher`) | — | Baca pegawai lembaga (`Lembaga`) | Approve Rapor & CP/TP (`Lembaga`) | Approve PPDB/Override & Surat Keterangan (`Lembaga`) | Baca laporan keuangan lembaga (`Lembaga`) | Baca ringkasan izin/pembinaan (`Lembaga`) | TTD & Approve Surat (`Lembaga`) |
| Admin Lembaga (`staff`) | — | CRUD Pegawai & Penempatan (`Lembaga`) | CRUD Jenjang, Rombel, Mapel, Jurusan, TA (`Lembaga`) | CRUD Siswa/Wali, Impor, Verifikasi & Seleksi PPDB (`Lembaga`) | Lihat status lunas PPDB/siswa (`Lembaga`) | Baca status hunian (`Lembaga`) | Kelola Website/CMS, Terbitkan Surat Keterangan (`Lembaga`) |
| Guru (`teacher`) | — | Baca profil diri (`Self`) | Input/Edit Nilai, Jurnal, RPP (`Mapel` diampu) | Baca profil siswa di kelasnya (tanpa PII penuh) (`Rombel`/`Mapel`) | — | Rujuk kasus konseling (`Mapel`/`Rombel`) | Absensi siswa (`Mapel`/`Rombel`) |
| Wali Kelas (`teacher` + jabatan) | — | — | Baca rekap nilai, Edit catatan rapor (`Rombel`); **`deny` ubah nilai mapel guru lain** | Baca data wali & absensi rombel (`Rombel`) | — | Catat pembinaan kelas (`Rombel`) | Rekap kehadiran rombel (`Rombel`) |
| Bendahara (`staff` + jabatan) | — | — | — | Verifikasi bukti bayar PPDB (`Yayasan`/`Lembaga`) | CRUD Tagihan, Verifikasi Bayar, Cicilan, Denda, Refund, Beasiswa, Donasi, Kasbon, Gaji (`Yayasan`/`Lembaga`) | Biaya asrama & rekonsiliasi dompet (`Yayasan`/`Lembaga`) | Rekonsiliasi kas toko & denda perpustakaan |
| Petugas Tata Usaha (`staff` + jabatan) | — | — | — | Terbitkan Surat Keterangan & Ijazah (`Lembaga`) | — | — | CRUD Surat Masuk/Keluar, Disposisi, Arsip (`Lembaga`) |
| Musyrif / Admin Asrama (`staff`/`teacher`) | — | — | — | Check-in asrama PPDB (`Asrama`) | — | CRUD Kamar, Izin, Kunjungan, Tahfidz, Ta'zir (`Asrama`) | Tiket perbaikan fasilitas (`Asrama`) |
| Petugas UKS / Konselor BK (`staff`/`teacher`) | — | — | — | Akses **Data Pribadi Spesifik** ber-log baca (`Lembaga`/`Asrama`) | — | CRUD UKS (`F-14.7`) oleh UKS; CRUD Konseling (`F-4.5`) oleh BK | — |
| Kasir / Gudang / Manajer Toko (`staff`) | — | — | — | — | Pembebanan tagihan (terbatas) (`Toko`) | Transaksi dompet santri (`Toko`) | POS Online/Offline, Stok & Transfer Cabang (`Toko`) |
| Pustakawan / Petugas Inventaris (`staff`) | — | — | — | — | Kirim denda buku ke tagihan (`Lembaga`) | — | CRUD Inventaris (`F-30`) & Perpustakaan (`F-31`) |
| `guardian` (Wali Siswa) | — | — | Baca Nilai, Rapor terbit, Jadwal (`Self`/Anak) | Kelola Consent Granular & Hak Subjek Data anak; Baca hasil PPDB (`Self`/Anak) | Baca faktur gabungan, Unggah bukti bayar, Pilih iuran, Ajukan refund (`Self`/Anak) | Ajukan izin anak, Atur batas dompet (`Self`/Anak) | Baca pengumuman & agenda (`Self`/Anak) |
| `student` (Siswa/Santri) | — | — | Baca Jadwal, Nilai, Rapor terbit (`Self`) | Baca profil diri (`Self`) | Baca status tagihan/dompet sendiri (`Self`) | Ajukan izin, Lihat kartu & poin (`Self`) | Draft program kerja (khusus Pengurus Siswa, `Kelompok`) |
| Pendaftar (Publik) | — | — | — | Isi form PPDB (consent+CAPTCHA), Cek status (token+DOB), Daftar ulang (`Link Unik`) | Unggah bukti bayar PPDB 2 tahap (`Link Unik`) | — | — |

5. Kebutuhan Fungsional
5.1 Manajemen Yayasan & Multi-Lembaga
• F-1.1 Satu yayasan dapat membuat dan mengelola banyak lembaga.
• F-1.2 Profil lembaga: nama, jenis (pesantren, SD/MI, SMP/MTs, SMA/MA/SMK, PAUD/TK, lainnya), NPSN/NSM, alamat, logo, kop surat, kepala lembaga.
• F-1.3 Pengaturan sendiri per lembaga: jenjang, kurikulum, tahun ajaran, format rapor, skema biaya, aturan absensi, jurusan/peminatan, dan tarif PPDB.
• F-1.4 Dashboard konsolidasi yayasan: jumlah siswa, guru, kehadiran, keuangan, dan hasil PPDB per lembaga.
• F-1.5 Satu lembaga mewakili satu program/jenjang. Pesantren dengan sekolah formal dan diniyah/tahfidz dimodelkan sebagai beberapa lembaga terpisah. Pesantren/asrama dikelola sebagai entitas tersendiri (5.14); santri dari lembaga mana pun dapat ditempatkan di asrama mana pun.
• F-1.6 Data dasar dapat dibagikan lintas lembaga (misal data guru) tanpa duplikasi.
5.2 Manajemen Pegawai & Guru
• F-2.1 Data induk pegawai dan guru: biodata, NIK, NUPTK/NPK/NIP, pendidikan, status kepegawaian (tetap, kontrak, honorer, pengabdian), tanggal masuk, dokumen.
• F-2.2 Penempatan tugas ke satu atau lebih lembaga dengan jabatan dan tugas di tiap lembaga.
• F-2.3 Riwayat penempatan, mutasi, dan perubahan jabatan.
• F-2.4 Penugasan mengajar: guru ke mapel, kelas/rombel, dan tahun ajaran.
• F-2.5 Pengelolaan cuti, izin, dan sakit (lihat 5.20).
• F-2.6 Pencatatan beban mengajar (jam per minggu).
• F-2.7 Master Jabatan per yayasan: kode, nama, ruang lingkup (yayasan/lembaga/organisasi), jabatan induk (reports-to), dan masa jabatan; lembaga dapat mewarisi lalu mengoverride. Contoh: Wakil Kepala Bidang Kurikulum berada di bawah Kepala Lembaga.
• F-2.8 Pejabat ditugaskan ke orang dengan periode masa jabatan dan riwayat; hierarki jabatan dipakai untuk alur persetujuan dan pelaporan.
• F-2.9 Hak per jabatan diwariskan dari jabatan induk dan dapat dioverride melalui tabel `position_permission(action, scope, allow/deny)` dengan hierarki cakupan `Yayasan > Lembaga > Jurusan > Rombel > Mapel > Asrama > Toko > Self`. Konflik hak diselesaikan secara deterministik per pasangan `(action, scope)`: *scoped deny-overrides* berlaku lebih dulu pada cakupan yang sama atau turunannya, lalu cakupan paling sempit dipakai untuk izin `allow` yang tumpang tindih. Contoh: seorang Guru (`teacher`, `allow grade:write` pada `scope: Mapel Matematika`) yang juga menjabat Wali Kelas (`deny grade:write` pada `scope: Rombel 7A` untuk mapel lain) tetap dapat mengedit nilai Mapel Matematika miliknya, namun ditolak saat mencoba mengubah nilai mapel guru lain di Rombel 7A (R1).
• F-2.10 Rekrutmen dan siklus kontrak: calon pegawai, penawaran/offer, masa percobaan, tanggal mulai dan akhir kontrak, pengingat perpanjangan, serta arsip dokumen (R4).
• F-2.11 Penilaian kinerja guru dan pegawai: periode, target, rating, sikap, rencana pengembangan, dan tindak lanjut; terpisah dari poin prestasi F-5.11 dan penggajian F-22 (R4).
5.3 Struktur Akademik per Lembaga
• F-3.1 Jenjang: setiap lembaga mewakili satu program/jenjang (PAUD, MI, MTs, MA, Madrasah Diniyah Ula/Wustha/Ulya, dll); tingkat kelas diatur sendiri.
• F-3.2 Tingkat/Level Kelas: kelas 1-6, 7-9, 10-12, atau marhalah/level kustom.
• F-3.3 Rombel: rombongan belajar per tingkat dan tahun ajaran, kapasitas, wali kelas, ruang.
• F-3.4 Mata Pelajaran: mapel per lembaga/jenjang, kelompok (umum, agama, muatan lokal, kitab), KKM/KKTP, bobot jam.
• F-3.5 Kurikulum: Merdeka, K13, Kemenag/KMA, pesantren/kitab kuning, internal; menentukan mapel, struktur penilaian, dan format rapor.
• F-3.6 Tahun Ajaran & Semester: tahun ajaran, semester/caturwulan, status aktif, penutupan periode, kenaikan kelas.
• F-3.7 Penempatan siswa ke rombel, mutasi masuk/keluar, kenaikan kelas, kelulusan, alumni.
• F-3.8 Jadwal pelajaran dan mengajar (lihat 5.20; manual di awal, otomatis di roadmap).
• F-3.9 Jurusan/Peminatan: field opsional per lembaga berisi kode, nama, kapasitas, dan status aktif; satu siswa memiliki satu jurusan per lembaga. Dipakai pada form PPDB/PSB (hanya lembaga yang mengaktifkan), penempatan rombel, dan tarif PPDB; tidak mengubah format rapor.
• F-3.10 Pemetaan kurikulum: CP/TP (capaian pembelajaran/tujuan pembelajaran) dipetakan ke mapel, materi, dan penilaian, dengan ketercapaian per siswa; berlaku untuk Kurikulum Merdeka dan KMA, serta dapat diwariskan saat siswa pindah lembaga (R2).
5.4 Manajemen Siswa & Wali
• F-4.1 Data induk siswa/santri: biodata, NIK, NISN, NIS/nomor induk santri, riwayat, dokumen, foto, kondisi khusus, jurusan/peminatan per lembaga.
• F-4.2 Data wali: ayah, ibu, wali; satu wali dapat memiliki beberapa anak di lembaga berbeda dalam yayasan yang sama (satu akun, banyak anak).
• F-4.3 Khusus pesantren: data asrama/kamar, musyrif/pengasuh, perizinan keluar/pulang, perkembangan hafalan.
• F-4.4 Impor data massal lewat Excel/CSV.
• F-4.5 Catatan kedisiplinan, konseling (BK), dan prestasi per orang. Konseling dibuat per kasus memuat tanggal, kejadian/kronologi, tingkat keparahan, konselor (BK/guru/musyrif/atasan), tindak lanjut, pendampingan, status, dan pemberitahuan wali; data konseling/well-being diklasifikasikan sebagai **Data Pribadi Spesifik** (UU PDP, lihat F-13.9) dengan akses ketat dan log baca. Selesainya konseling tidak otomatis memulihkan poin; admin dapat menyesuaikan dengan alasan dan log (F-5.11). Ringkasan prestasi dan poin ada di F-5.8–F-5.12. Well-being ditambahkan sebagai check-in berkala, skrining, protokol krisis, dan rujukan lanjutan dalam alur konseling yang sama (R2).
• F-4.6 Pendaftaran ganda identitas tunggal: satu siswa dapat aktif di lebih dari satu lembaga dalam yayasan yang sama dengan satu identitas (NIY, NIK) tanpa duplikasi data orang (R1).
• F-4.7 Pemisahan akademik lintas lembaga: untuk siswa dengan pendaftaran ganda, status keaktifan, nilai, absensi, rapor, kenaikan kelas, dan kelulusan dikelola terpisah per lembaga (R1).
• F-4.8 Tagihan lintas lembaga & diskon ganda: tagihan diterbitkan per lembaga, namun wali dapat membayar dalam satu faktur gabungan (selaras F-9.11) dengan dukungan diskon pendaftaran ganda dan diskon saudara (R1 fondasi relasi; penagihan aktif R3).
• F-4.9 Penggabungan jadwal lintas lembaga: jadwal siswa dengan pendaftaran ganda digabung dalam satu tampilan dengan deteksi dan peringatan bentrok antar lembaga (R1 fondasi relasi; jadwal aktif R2).
• F-4.10 Perbedaan pindah lembaga vs pendaftaran ganda: mutasi pindah lembaga menutup status aktif di lembaga asal, sedangkan pendaftaran ganda membiarkan status aktif di kedua lembaga berjalan bersamaan (R1).
• F-4.11 Dompet uang saku melekat pada orang: untuk siswa dengan pendaftaran ganda, dompet uang saku tetap satu per orang lintas lembaga/asrama (R1 fondasi identitas; transaksi dompet aktif R5).
• F-4.12 Penghitungan siswa unik SaaS: siswa dengan pendaftaran ganda di lebih dari satu lembaga tetap dihitung satu kali sebagai siswa unik untuk penagihan langganan SaaS (R1 fondasi identitas; penagihan SaaS R6).
• F-4.13 Surat keterangan aktif dan pindah: bernomor otomatis per lembaga memakai registri surat F-29.4, dilengkapi QR verifikasi F-6.5, dapat dicetak Admin Lembaga dan Kepala Lembaga, dengan tanda tangan digital opsional sesuai F-6.5 (R3).
5.5 Penilaian & Ujian
• F-5.1 Jenis penilaian dapat diatur per lembaga: tugas harian, UH, PTS/UTS, PAS/UAS, praktik, lisan, kitab, hafalan, sikap/akhlak, keaktifan ekstrakurikuler/organisasi, dll.
• F-5.2 Bobot dan rumus nilai akhir per mapel, kurikulum, atau kelompok/organisasi.
• F-5.3 Input nilai oleh guru per mapel dan rombel (form, grid, atau impor Excel).
• F-5.4 Validasi rentang nilai, kunci nilai setelah periode ditutup, dan log perubahan.
• F-5.5 Skala angka, predikat (A/B/C/D), deskripsi capaian, dan skala pesantren (mumtaz/jayyid).
• F-5.6 Pengaturan KKM dan perhitungan ketuntasan.
• F-5.7 Rekap nilai per siswa, mapel, rombel; ranking opsional per lembaga.
• F-5.8 Catatan prestasi untuk semua orang (siswa, santri, guru, pegawai): jenis, tingkat (kelas, lembaga, yayasan, daerah, nasional, internasional), nama kegiatan, tanggal, penyelenggara, peringkat, bukti/sertifikat, pemberi, dan penyetuju.
• F-5.9 Kategori prestasi dan pelanggaran memakai kategori umum plus kategori khusus per peran (misal prestasi akademik untuk siswa, pengabdian untuk guru, ta'zir untuk santri). Kategori dapat ditambah yayasan/lembaga.
• F-5.10 Skema poin ditetapkan berlapis: yayasan → lembaga → jurusan/peminatan. Nilai kosong berarti mewarisi tingkat atas; 0 berarti tanpa poin. Bobot prestasi (positif) dan pelanggaran (negatif) dapat diatur; batas minimum poin default 0 dan dapat diubah yayasan, termasuk ke nilai negatif. Perubahan aturan tercatat di log.
• F-5.11 Poin bertambah/berkurang otomatis setelah prestasi atau pelanggaran disetujui; setiap perubahan mencatat actor, waktu, dan alasan. Admin dapat mengoreksi poin dengan alasan. Prestasi yang disetujui menghasilkan sertifikat digital bernomor otomatis per lembaga dengan QR verifikasi F-6.5. Poin tidak otomatis memengaruhi gaji/honor (F-22 tetap berlaku).
• F-5.12 Poin ditampilkan di portal wali dan ringkasan rapor. Peringkat/leaderboard bersifat opsional, dipisah per peran serta per lembaga/kelas, dan dapat dimatikan demi privasi.
5.6 Rapor
• F-6.1 Cetak rapor untuk tiap jenis ujian (tengah semester, akhir semester, harian/bulanan, ujian pesantren).
• F-6.2 Template rapor per lembaga dan kurikulum (kop, logo, tata letak, kolom nilai, tanda tangan).
• F-6.3 Rapor memuat nilai, deskripsi capaian, absensi, ekstrakurikuler, catatan wali kelas, prestasi, dan sikap.
• F-6.4 Alur validasi: guru mengisi, wali kelas memeriksa, kepala menyetujui, lalu terbit.
• F-6.5 Cetak massal per rombel (PDF), individual, pengiriman digital, tanda tangan digital, dan QR verifikasi (opsional per lembaga).
• F-6.6 Arsip rapor per semester dan riwayat rapor siswa.
5.7 Ekstrakurikuler & Organisasi
• F-7.1 Entitas 'Kelompok/Kegiatan' menyatukan ekstrakurikuler, organisasi siswa, dan kegiatan asrama dalam satu model data; tiap kelompok memiliki jenis, nama, kode, profil, dan status aktif serta pembina.
• F-7.2 Hierarki: kelompok dapat berada di bawah yayasan (lintas lembaga) atau di bawah satu lembaga, dengan struktur induk → unit (misal Pramuka yayasan → gugus depan lembaga). Data tetap terisolasi per yayasan.
• F-7.3 Kuota ditentukan per unit. Mode pendaftaran diatur admin per kelompok: wali/siswa mendaftar mandiri, admin yang menginput, atau keduanya; pembina menyetujui pendaftar (R2).
• F-7.4 Jadwal, tempat, dan kegiatan kelompok dikelola; absensi mengikuti F-8.5 dan penilaian mengikuti F-5.1/F-5.2.
• F-7.5 Pembina berasal dari guru/pegawai. Pengurus siswa (ketua, sekretaris, bendahara, atau jabatan lain) memiliki masa jabatan dan riwayat; jabatan yang disetujui memberi poin dan sertifikat digital sesuai F-5.11 (R5).
• F-7.6 Program kerja per kelompok/unit memuat nama kegiatan, tujuan, tanggal, penanggung jawab, anggaran, realisasi, laporan, dan dokumen, dengan alur rencana → realisasi → laporan yang disetujui pembina atau kepala lembaga (R5).
• F-7.7 Anggaran dan realisasi program kerja tercatat di kas lembaga/yayasan (F-9.8) dengan rincian per kelompok, bukan pembukuan terpisah.
• F-7.8 Hasil keanggotaan dan penilaian kelompok tampil di rapor; bobotnya diatur per lembaga sebagaimana F-5.2.
• F-7.9 Prestasi dan kompetisi kelompok tercatat sebagai prestasi (F-5.8) dan memberi poin bila disetujui.
• F-7.10 Rekap kehadiran kelompok masuk F-8.7 dan KPI F-12.4.
5.8 Absensi
• F-8.1 Absensi siswa harian dan/atau per jam; status hadir, sakit, izin, alpa, terlambat (R2; mendukung mode offline 5.21).
• F-8.2 Absensi guru dan pegawai: check-in/check-out; metode manual, QR, geolocation, atau selfie (R4); integrasi mesin sidik jari/RFID hardware dijadwalkan di R7.
• F-8.3 Absensi berdasarkan tempat tugas; guru di dua lembaga dicatat per lembaga (R2 untuk absensi kelas siswa; R4 untuk absensi pegawai penuh).
• F-8.4 Pengajuan izin/sakit/cuti dengan alur persetujuan (R4).
• F-8.5 Absensi kegiatan khusus pesantren (jamaah, ngaji, kegiatan malam, apel asrama) serta kegiatan ekstrakurikuler dan organisasi; dicatat pembina lewat HP, termasuk mode offline (R5).
• F-8.6 Notifikasi otomatis ke wali saat anak tidak hadir (push/email di R2; WhatsApp tahap lanjut R7) (R2).
• F-8.7 Rekap dan laporan kehadiran (harian, bulanan, semester) termasuk kegiatan kelompok/organisasi, ekspor Excel/PDF (R2).
• F-8.8 Jurnal mengajar dan kehadiran guru di kelas (R2).
• F-8.9 RPP/modul ajar sebagai lampiran ringan jurnal mengajar: template per mapel/kurikulum, diisi guru, tidak wajib offline, tanpa modul LMS (R2).
5.9 Keuangan & Penagihan
• F-9.1 Master jenis biaya per lembaga: SPP/syahriah, uang pangkal/pendaftaran, uang gedung, seragam, kegiatan, asrama, makan, kitab/buku, iuran wajib, iuran sukarela, iuran organisasi/ekstrakurikuler, dll. Iuran wajib otomatis mengikuti siswa; iuran sukarela dipilih wali di awal periode, dapat diubah, dan tidak ditagih bila tidak dipilih. Tarif iuran organisasi berlapis yayasan → lembaga → organisasi/unit: kosong berarti mewarisi, 0 berarti gratis. Batas waktu pemilihan diatur yayasan.
• F-9.2 Skema tarif berdasarkan jenjang, tingkat, kategori siswa, atau jurusan/peminatan; diskon/beasiswa/keringanan (yatim, saudara, prestasi); keringanan juga berlaku untuk iuran wajib.
• F-9.3 Tagihan otomatis dengan jadwal sekali bayar, bulanan, per semester, tahunan, atau tanggal tertentu. Jumlah termin cicilan dipilih saat tagihan dibuat dan sistem membuat jadwalnya tanpa bunga. Denda keterlambatan berupa nominal tetap per hari dengan batas maksimal yang ditetapkan yayasan; akruasi berhenti saat batas maksimal tercapai atau tagihan lunas, dan keduanya ditampilkan di faktur.
• F-9.4 Pembayaran tahap awal: tunai (kasir) dan transfer bank manual dengan unggah bukti dan verifikasi bendahara. Tahap lanjut: virtual account, QRIS, e-wallet melalui gateway, serta rekonsiliasi otomatis.
• F-9.5 Kuitansi/bukti bayar digital dan cetak, termasuk untuk tarif 0.
• F-9.6 Pengingat tagihan, tunggakan, dan denda ke wali (push; WhatsApp/SMS/email tahap lanjut).
• F-9.7 Uang saku/dompet santri (lihat 5.15).
• F-9.8 Pencatatan kas masuk dan keluar lembaga serta anggaran sederhana, dengan rincian anggaran dan realisasi program kerja per kelompok/organisasi (F-7.7).
• F-9.9 Laporan keuangan: tagihan vs pembayaran, tunggakan, denda, kas harian, per lembaga dan konsolidasi yayasan.
• F-9.10 Honor/gaji pegawai dan guru (lihat 5.22).
• F-9.11 Tagihan lintas lembaga untuk satu wali digabung menjadi satu faktur dengan rincian per lembaga dan per iuran, lalu dibayar sekali (selaras F-4.8 dan F-19.6).
• F-9.12 Refund dan pembatalan: permintaan pengembalian dana atas tagihan, PPDB (pendaftar ditolak/mundur), kelebihan bayar, atau beasiswa yang dicabut, dengan alur permintaan → persetujuan → pengembalian → kuitansi pembatalan dan log (R3).
• F-9.13 Program beasiswa: pengajuan, syarat/kelayakan, seleksi, persetujuan, kuota, masa berlaku per semester, perpanjangan, serta pelaporan; dapat ditanggung yayasan atau donor dari modul 5.24 (R3).
• F-9.14 Kasbon dan jaminan: pengajuan, persetujuan, saldo, jadwal cicilan, dan potongan otomatis ke penggajian F-22; jaminan/uangan titipan tercatat terpisah (R4).
5.10 Portal Wali & Siswa (R3; Web responsif; Android/iOS deferred — lihat phase-3 approval; pada R2 wali menerima rapor via pengiriman PDF/email dan hasil PPDB via link unik/email)
• F-10.1 Satu akun wali menampilkan semua anak (R3).
• F-10.2 Lihat nilai, rapor, jadwal, absensi, ekstrakurikuler, catatan guru, dan status PPDB anak (R3).
• F-10.3 Lihat tagihan (termasuk denda), bayar online, riwayat pembayaran, unduh bukti (R3).
• F-10.4 Pengumuman, agenda, dan pesan dari lembaga (R3).
• F-10.5 Pengajuan izin anak secara online (R3).
• F-10.6 Pemilihan iuran sukarela di awal periode dan notifikasi push (WhatsApp tahap lanjut R7) (R3).
5.11 Komunikasi & Pengumuman
• F-11.1 Pengumuman per yayasan, lembaga, tingkat, atau rombel (R2).
• F-11.2 Broadcast pesan (push; email dipakai untuk hasil PPDB/PSB, WhatsApp tahap lanjut R7) (R2).
• F-11.3 Kalender akademik dan agenda kegiatan (R2).
• F-11.4 Pusat notifikasi di dalam aplikasi agar pesan tetap terbaca bila push terlewat (R2).
• F-11.5 Sistem notifikasi berbasis saluran (channel); email sudah dipakai untuk PPDB/PSB, WhatsApp dan SMS dapat ditambahkan di R7 tanpa mengubah modul lain (R2).
• F-11.6 Siaran darurat: eskalasi berjenjang melalui notifikasi push dan email darurat, penggunaan kontak darurat F-19.2, dan absensi titik kumpul bila evakuasi (R2); SMS blast ditunda ke R7 mengikuti integrasi SMS gateway.
5.12 Laporan & Dashboard
• F-12.1 Dashboard yayasan, lembaga, guru, dan wali sesuai peran.
• F-12.2 Laporan siap ekspor (PDF/Excel): data siswa, guru, kehadiran, nilai, keuangan, tunggakan.
• F-12.3 Grafik tren kehadiran, nilai, dan penerimaan kas.
• F-12.4 KPI pimpinan real-time dan dapat diekspor: kehadiran (termasuk kegiatan ekstrakurikuler/organisasi), tunggakan dan denda, penerimaan siswa (hasil PPDB/PSB), tren nilai, serta ringkasan poin prestasi/pelanggaran (R3). Analitik prediktif siswa berisiko dijadwalkan di R7.
• F-12.5 Report builder: pengguna memilih field dan filter, menyimpan laporan, serta menjadwalkan pengiriman email; melengkapi laporan tetap F-12.2–F-12.4 (R3).
5.13 Pengaturan Sistem & Keamanan
• F-13.1 Autentikasi username/password, opsi tautan Google, pemulihan lewat OTP WhatsApp/email, dan 2FA opsional untuk peran sensitif.
• F-13.2 RBAC dan izin per modul.
• F-13.3 Log aktivitas (audit trail), terutama nilai dan keuangan.
• F-13.4 Backup otomatis dan pemulihan data.
• F-13.5 Impor/ekspor data massal.
• F-13.6 Admin yayasan dapat mengonfigurasi alur persetujuan perizinan santri (penyetuju, urutan, syarat) dengan template default untuk izin bermalam, tidak bermalam, dan liburan. Dipakai oleh 5.14; perizinan umum guru/pegawai tetap mengikuti F-20.12.
• F-13.7 Admin yayasan/lembaga dapat mengonfigurasi alur persetujuan prestasi dan pelanggaran (penyetuju, urutan, syarat) dengan template per peran: wali kelas/BK untuk siswa, musyrif/pengasuh untuk santri, dan atasan/kepala untuk guru/pegawai. Template dapat diubah; perubahan tercatat di log.
• F-13.8 Hak akhir pengguna adalah gabungan 5 base role kanonik F-13.2 dan tabel hak jabatan `position_permission(action, scope, allow/deny)` pada F-2.9 mengikuti hierarki cakupan `Yayasan > Lembaga > Jurusan > Rombel > Mapel > Asrama > Toko > Self`; jabatan menambah hak spesifik atau pembatasan scoped `deny-overrides` tanpa menggantikan base role RBAC (R1).
• F-13.9 Kepatuhan UU PDP (2 Dasar Hukum, Data Spesifik, Hak Subjek, & Insiden 3×24 Jam) (R1):
  (a) **Dasar Hukum Wajib / Kontrak Pendidikan**: pemrosesan data identitas dan akademik wajib siswa/anak dilakukan berdasarkan kewajiban hukum dan pelaksanaan kontrak layanan pendidikan, dengan syarat wajib pencatatan *acknowledgment* pemberitahuan privasi (*privacy notice*) sebelum pemrosesan aktif.
  (b) **Persetujuan Granular Opt-In**: pemrosesan opsional (publikasi foto/video anak di website/humas, direktori publik, dan integrasi pihak ketiga opsional) mewajibkan consent granular eksplisit dari wali. Jika wali memilih `Tolak` atau `Dicabut`, pemrosesan opsional tersebut **diblokir mutlak** (tidak pernah meloloskan pemrosesan) dan setiap perubahan status tercatat di audit log.
  (c) **Klasifikasi Data Pribadi Spesifik**: data kesehatan UKS (`F-14.7`) dan catatan konseling/well-being (`F-4.5`) diklasifikasikan sebagai Data Pribadi Spesifik (UU PDP Pasal 4 ayat 2) dengan pembatasan akses ketat hanya kepada jabatan berwenang (`Petugas UKS`, `Konselor/BK`, serta wali terkait sesuai kebijakan privasi) disertai audit log setiap operasi baca/ubah.
  (d) **Hak Subjek Data**: permintaan akses, koreksi, penghapusan/anonimisasi lintas tabel (termasuk revokasi sesi/akun/token aktif), dan portabilitas data wajib dipenuhi dalam SLA maksimal **3×24 jam** sejak permintaan terverifikasi.
  (e) **Notifikasi Insiden Kebocoran Data**: sesuai UU PDP Pasal 46, kegagalan pelindungan data pribadi wajib diberitahukan secara tertulis maksimal **3×24 jam** sejak insiden diketahui kepada subjek data terdampak dan otoritas pelindungan data pribadi, didukung SOP insiden di runbook operasional.
• F-13.10 Kebijakan retensi dan penghapusan/anonimisasi data inti per kategori (R1): data riwayat pendidikan/ijazah disimpan permanen atau sesuai regulasi pendidikan nasional; log audit append-only dan catatan keuangan disimpan minimal 5–10 tahun sesuai ketentuan pajak/audit; data pendaftar PPDB tidak diterima dihapus/dianonimkan maksimal 1 tahun pasca-penutupan gelombang; token/sesi dan berkas sementara dibersihkan otomatis. Anonimisasi subjek data berlaku konsisten lintas seluruh tabel terkait (termasuk `person`, `student`, `ppdb_application`, masking/pseudonimisasi identitas pada arsip) serta mengikuti jadwal rotasi penghapusan salinan backup terenkripsi dengan log penghapusan tercatat.
5.14 Asrama (Pesantren)
• F-14.1 Yayasan memiliki banyak pesantren/asrama; tiap asrama memiliki gedung, lantai, kamar, kapasitas, jenis (putra/putri), dan musyrif penanggung jawab.
• F-14.2 Penempatan santri ke kamar, pindah kamar, dan riwayat penempatan; isi kamar tampil sebagai denah/daftar.
• F-14.3 Absensi asrama: jamaah, ngaji, kegiatan malam, apel, jam tidur; dicatat musyrif lewat HP.
• F-14.4 Perizinan: santri/wali mengajukan izin pulang atau keluar; keluar dan kembali dicatat setiap kali; wali menerima notifikasi. Pencatatnya petugas yang ditentukan bebas admin yayasan sesuai alur (default musyrif/pengasuh).
• F-14.5 Pelanggaran dan pembinaan (ta'zir): catatan per kasus berisi kejadian/kronologi, tingkat keparahan, sanksi, konselor, tindak lanjut, pendampingan, status, notifikasi wali, dan riwayat pembinaan per santri. Pengurangan poin mengikuti aturan F-5.10/F-5.11; pemulihan poin bukan otomatis saat konseling selesai, melainkan keputusan admin dengan log.
• F-14.6 Kunjungan wali dan tamu: jadwal disatukan dengan pencatatan kedatangan nyata (waktu tiba, yang dikunjungi, waktu pulang). Tamu dicatat satpam/resepsionis dengan nama, keperluan, orang yang dikunjungi, waktu masuk-keluar, tanpa persetujuan admin. Kunjungan wali memuat nama, relasi (ayah/ibu/wali), santri yang dikunjungi, dan waktu; pencatat default satpam, dapat diatur admin.
• F-14.7 Data kesehatan siswa/santri (UKS/klinik): identitas dan riwayat kesehatan, imunisasi, alergi, keluhan, insiden/kecelakaan, obat yang diberikan, tumbuh kembang (KMS), serta ringkasan yang dapat ditampilkan di rapor dengan tetap menjaga privasi; diklasifikasikan sebagai **Data Pribadi Spesifik** (UU PDP, lihat F-13.9) dengan pembatasan akses ketat dan log baca (R2).
• F-14.8 Biaya asrama (syahriah, makan, laundry) terhubung ke tagihan; catatan hafalan dasar per santri.
• F-14.9 Laporan: okupansi kamar, rekap perizinan (keluar dan kembali), kunjungan wali dan tamu, pelanggaran, kehadiran kegiatan asrama, dan jadwal keberangkatan.
• F-14.10 Tiga alur perizinan santri: bermalam (wajib wali/penjemput dan notifikasi wali), tidak bermalam (cukup jam pulang), liburan (memakai kalender/jadwal). Penyetuju, urutan, dan syarat dikonfigurasi di F-13.6.
• F-14.11 Check-in santri baru hasil PPDB/PSB menjadi tahap akhir modul PPDB/PSB (lihat F-23.12), bukan alur terpisah; sistem memperbarui kamar dan status hunian santri.
• F-14.12 Tahfidz terstruktur: target hafalan per marhalah (juz/surah), setoran dan murojaah dicatat musyrif lewat HP, penilaian mumtaz/jayyid; kenaikan marhalah tetap diputuskan admin, tidak otomatis (R5).
• F-14.13 Jadwal keberangkatan santri: jadwal massal per asrama berisi tanggal, tujuan, jam berangkat, daftar santri, dan petugas; terkait izin F-14.4 yang tetap diajukan per santri (R5).
• F-14.14 Gizi dan makan: menu harian, kebutuhan diet/alergi, status gizi, serta stok dapur; terhubung ke data kesehatan F-14.7 dan biaya asrama F-14.8 (R5).
• F-14.15 Tiket perbaikan fasilitas asrama/kamar: pengajuan dengan foto, status, penanggung jawab, dan riwayat perbaikan; merupakan cakupan ringan inventaris aset (5.30), bukan modul inventaris penuh (R5).
5.15 Uang Saku (Dompet Santri)
• F-15.1 Setiap santri/siswa memiliki satu dompet uang saku, melekat pada orangnya dan berlaku di seluruh toko/kantin yayasan, terlepas dari lembaga dan asrama.
• F-15.2 Isi saldo (top up) tahap awal: tunai lewat petugas/bendahara atau transfer manual dengan bukti yang dikonfirmasi petugas; saldo bertambah setelah dikonfirmasi. Metode yang tersedia diatur per yayasan dengan opsi override per lembaga (R5). Virtual account dan QRIS menyusul setelah payment gateway (R7).
• F-15.3 Pengaturan wali: batas belanja harian/mingguan dan pembatasan kategori (misal jajan).
• F-15.4 Transaksi di toko/kantin: kartu RFID, QR code, atau nama/NIS dengan PIN; saldo tidak boleh minus.
• F-15.5 Riwayat transaksi lengkap, notifikasi ke wali opsional, dan bukti transaksi.
• F-15.6 Penarikan dan pengembalian sisa saldo saat santri keluar/lulus dengan persetujuan.
• F-15.7 Pembukuan dana titipan terpisah dari kas lembaga (dana amanah), rekonsiliasi harian.
• F-15.8 Pelaporan: total saldo, arus top up dan belanja, santri dengan saldo rendah.
• F-15.9 Keamanan: PIN, blokir kartu hilang, log audit perubahan saldo.
5.16 Toko Yayasan
• F-16.1 Satu yayasan memiliki beberapa toko (koperasi, kantin, seragam, kitab, minimarket), per lembaga atau lintas lembaga.
• F-16.2 Master produk: nama, kategori, barcode/SKU, varian, harga jual/beli, foto.
• F-16.3 Stok masuk, penyesuaian, opname, stok minimum dengan peringatan.
• F-16.4 Kasir/POS di web atau tablet, scan barcode, cetak/kirim struk, manajemen shift.
• F-16.5 Pembayaran: tunai, uang saku, transfer dicatat manual, atau dibebankan ke tagihan siswa.
• F-16.6 Pre-order seragam/kitab per angkatan/rombel, termasuk paket santri baru.
• F-16.7 Retur, pembatalan, diskon, harga khusus guru/pegawai.
• F-16.8 Laporan penjualan, laba rugi, produk terlaris, nilai stok, piutang.
• F-16.9 Pembukuan toko terpisah per toko; cabang digabung dalam pembukuan toko induk, dengan laporan per cabang dan konsolidasi yayasan.
• F-16.10 Struktur Yayasan → Toko → Cabang, masing-masing dengan profil, alamat, jam buka, status aktif.
• F-16.11 Stok per cabang dengan transfer antar cabang/toko beserta persetujuan dan riwayat.
• F-16.12 Harga dan produk diatur di tingkat toko dengan pengecualian per cabang.
• F-16.13 Pegawai toko ditugaskan ke toko/cabang; satu pegawai boleh bertugas di lebih dari satu cabang.
• F-16.14 Peran toko: Manajer Toko, Manajer Cabang, Kasir, Petugas Gudang, dengan hak berbeda.
• F-16.15 Jadwal kerja dan shift pegawai toko per cabang, absensi, rekap kinerja kasir.
• F-16.16 Laporan per cabang, per toko, dan konsolidasi yayasan.
• F-16.17 Pelanggan diatur per toko: hanya warga yayasan atau juga pembeli umum tunai/QRIS tanpa identitas.
• F-16.18 Uang saku dan pembebanan tagihan hanya untuk warga yayasan.
• F-16.19 Harga dibedakan per kelompok pembeli pada toko yang melayani lebih dari satu kelompok.
5.17 Platform SaaS (Administrasi Platform)
• F-17.1 Registrasi mandiri yayasan, verifikasi, dan onboarding terpandu.
• F-17.2 Harga langganan = biaya per lembaga + biaya per siswa unik; asrama, uang saku, dan toko sebagai add-on (lihat Model Harga).
• F-17.3 Trial, upgrade/downgrade, perpanjangan, penagihan langganan; pembayaran awal transfer manual dikonfirmasi Super Admin, otomatis tahap lanjut.
• F-17.4 Portal Super Admin: daftar yayasan, status langganan, penggunaan, dukungan, impersonasi terbatas tercatat.
• F-17.5 Branding per yayasan: logo, warna, nama aplikasi, dan subdomain aktif sejak R1; custom domain tersedia pada R7 (selaras F-27.7).
• F-17.6 Isolasi data antar yayasan (PostgreSQL RLS + composite FK), backup per yayasan, ekspor data lengkap bila berhenti berlangganan (R1).
• F-17.7 Konfigurasi modul per yayasan (feature flag) dan template data awal.
• F-17.8 Pusat bantuan, tiket dukungan, pemberitahuan pembaruan fitur.
• F-17.9 Perjanjian layanan, kebijakan privasi, pemrosesan data, dan SLA.
• F-17.10 Landing page publik per yayasan: profil, daftar lembaga, informasi PPDB/PSB (R2).
• F-17.11 Panel pengaturan portal untuk admin yayasan: logo, warna, nama aplikasi, konten landing page, dan pengelolaan subdomain (R2); custom domain menyusul di R7. Isolasi data tetap mengikuti F-17.6.
Model Harga
Tagihan bulanan atau tahunan sebuah yayasan = biaya lembaga + biaya siswa. Siswa dihitung sekali per yayasan, bukan per lembaga.
Komponen
Dasar perhitungan
Aturan
Biaya lembaga
Jumlah lembaga aktif
Biaya tetap per lembaga; lembaga pertama dapat termasuk paket dasar
Biaya siswa
Total siswa unik aktif di seluruh yayasan
Satu siswa dihitung sekali walau terdaftar di beberapa lembaga
Add-on modul
Modul aktif (asrama, uang saku, toko, PPDB)
Opsional per yayasan atau per lembaga
Transaksi pembayaran
Top up, virtual account, QRIS
Biaya gateway diteruskan atau dibebankan sesuai kebijakan
Ketentuan perhitungan:
• Siswa unik diidentifikasi dari NIK/NISN atau ID internal per yayasan, dengan deteksi duplikat saat input/impor.
• Siswa aktif = berstatus aktif pada tanggal acuan penagihan; alumni, lulus, dan keluar tidak dihitung.
• Perpindahan lembaga di tengah periode tidak menambah siswa yang ditagih.
• Dashboard Super Admin dan yayasan menampilkan rincian lembaga, siswa unik, dan estimasi tagihan.
• Penambahan lembaga atau lonjakan siswa dihitung pada periode berikutnya (atau prorata sesuai kebijakan).
• Tarif per siswa dapat memakai tier volume.
5.18 Akun, Username & Field Data per Peran
Setiap pengguna memiliki satu akun dengan username dan password. Field data per peran hanya memuat data yang diperlukan.
Username & Login
• F-18.1 Setiap pengguna (pegawai, guru, siswa/santri, wali, pengurus) memiliki username unik dan password.
• F-18.2 Username adalah Nomor Induk Yayasan (NIY), ID unik buatan sistem; NISN, NUPTK, NPK tetap field data, bukan username.
• F-18.3 Username unik di dalam yayasan; login melalui subdomain yayasan atau kode yayasan, sehingga username yang sama di yayasan berbeda tidak bentrok.
• F-18.4 Akun dan NIY dibuat otomatis saat data orang masuk (input/impor) dengan status belum diklaim; pengguna mengaktifkan lewat klaim akun. Untuk PPDB, akun santri dan wali dibuat setelah status diterima (F-23.9).
• F-18.5 Satu orang dengan beberapa peran memakai satu akun dan berpindah peran/lembaga setelah login.
• F-18.6 Satu akun wali menampilkan semua anak, termasuk di lembaga berbeda dalam yayasan.
• F-18.7 Kebijakan password: panjang minimum, hash, lockout, batas masa sesi.
• F-18.8 Lupa password: reset admin atau mandiri lewat OTP WhatsApp/email bagi yang punya kontak terdaftar.
• F-18.9 2FA opsional untuk Admin Yayasan, Admin Lembaga, Bendahara, dan Super Admin.
• F-18.10 Riwayat login dan perangkat aktif; akun dapat dinonaktifkan seketika saat pegawai berhenti atau siswa keluar.
Klaim Akun (Aktivasi Mandiri — R1, Diperkeras sesuai Q6)
1. Admin lembaga/yayasan menerbitkan **kode aktivasi sekali pakai (*one-time activation code*)** yang berbatas waktu (atau sistem mengirim **OTP ke email terdaftar** bagi pengguna yang sudah memiliki email terverifikasi).
2. Pengguna membuka halaman Klaim Akun pada subdomain yayasannya, menyelesaikan verifikasi **Cloudflare Turnstile CAPTCHA**, lalu memasukkan **kode aktivasi sekali pakai (atau OTP email terdaftar) + NIK + tanggal lahir**.
3. Sistem memvalidasi kode aktivasi/OTP (hash), kecocokan NIK (melalui tenant-scoped blind index) dan tanggal lahir; bila seluruhnya cocok dan akun berstatus belum diklaim, proses berlanjut.
4. Sistem menampilkan username (NIY) dan meminta pengguna menetapkan password baru yang memenuhi kebijakan password (atau membuat password sementara satu kali yang wajib segera diganti pada login pertama).
5. Pengguna login memakai NIY dan password, lalu **wajib mengganti password pada login pertama** sebelum dapat mengakses modul lain.
Ketentuan klaim & keamanan autentikasi:
• Hanya untuk akun belum diklaim; setelah berhasil, kode aktivasi langsung hangus (sekali pakai), status akun menjadi aktif, dan klaim ulang tidak dimungkinkan.
• Password disimpan dengan Argon2id/bcrypt dan token sesi disimpan sebagai hash SHA-256; password sementara (bila digunakan) hanya tampil sekali.
• Lupa username memakai verifikasi kode/OTP terdaftar atau bantuan admin lembaga; password tidak pernah ditampilkan dalam bentuk teks biasa.
• Siswa di bawah usia tertentu diklaim wali sesuai pengaturan lembaga.
• Pesan kegagalan bersifat umum (tidak menyebut field mana yang salah).
• **Rate limiting + Turnstile CAPTCHA + lockout 15 menit setelah 5× kegagalan berturut-turut** (baik pada login maupun klaim akun), disertai log audit lengkap setiap percobaan.
Catatan keamanan: kombinasi kode aktivasi sekali pakai / OTP email terdaftar + NIK + tanggal lahir + Turnstile CAPTCHA + lockout 15 menit menghilangkan celah pengambilalihan akun berbasis PII statis semata. Admin dapat menerbitkan ulang kode aktivasi atau mereset status klaim bila terjadi kesalahan (dengan audit log).
Tautan Akun Google (Opsional — Dijadwalkan R2 sesuai Q10)
Peran
Pengisi email
Tautan Google
Pegawai dan Guru
Hanya admin
Berhasil bila email Google sama dengan email admin
Siswa/Santri
Hanya admin
Berhasil bila email Google sama dengan email admin
Wali Siswa
Pengguna sendiri
Dapat menautkan Google pribadi yang terverifikasi
Pengurus dan Admin
Pengguna sendiri atau admin yayasan
Mengikuti pengaturan yayasan
Ketentuan:
• F-18.11 Login Google dapat diaktifkan/dinonaktifkan admin yayasan per lembaga atau per peran.
• F-18.12 Untuk pegawai, guru, dan siswa email ditetapkan admin; pengguna tidak dapat mengubah sendiri.
• F-18.13 Admin dapat membatasi domain email yang diizinkan.
• F-18.14 Penautan lewat menu pengaturan akun; email berbeda ditolak dengan pesan jelas.
• F-18.15 Satu akun Google hanya tertaut ke satu NIY dalam satu yayasan.
• F-18.16 Pelepasan tautan oleh pengguna (masih punya password) atau admin.
• F-18.17 Setiap penetapan, penggantian, penautan, dan pelepasan dicatat.
• F-18.18 Akun dinonaktifkan membuat tautan Google ikut nonaktif.
• F-18.19 Email admin menjadi tujuan OTP pemulihan.
Aktivasi lewat login Google pertama:
• F-18.20 Pegawai/guru/siswa dengan email dari admin dapat aktif langsung lewat "Masuk dengan Google" bila email terverifikasi sama persis; tanpa klaim NIK dan password acak.
• F-18.21 Bila tidak cocok/terdaftar/domain ditolak, login ditolak dengan pesan umum dan diarahkan ke klaim atau admin.
• F-18.22 Setelah aktif NIY tetap tampil; pengguna dapat membuat password sendiri (wajib sebelum melepas tautan).
• F-18.23 Hanya berjalan bila admin mengaktifkan Google dan menetapkan email; satu email untuk satu akun; aktivasi dicatat.
• F-18.24 Risiko tersisa adalah email salah ketik/pribadi; disarankan email resmi lembaga dan pembatasan domain.
Field Identitas per Peran
Peran
Field identitas utama
Field tambahan
Siswa/Santri
NIK, NISN, NIS/nomor induk santri, nomor KK
Nama, tempat/tanggal lahir, jenis kelamin, agama, alamat, asal sekolah, tanggal masuk, kondisi khusus, jurusan/peminatan
Guru
NIK, NUPTK, NPK, NIP (ASN)
Nama dan gelar, pendidikan, sertifikasi, status kepegawaian, mapel, HP, email
Pegawai/Staf
NIK, NPK atau ID pegawai
Nama, jabatan, status, tanggal masuk, pendidikan, HP
Wali Siswa
NIK, nomor HP
Nama, hubungan, pekerjaan, alamat, email wajib untuk PPDB
Pengurus/Admin
NIK opsional, HP, email
Jabatan dan lembaga yang dikelola
Pendaftar
Email wajib, nomor HP
Nama, relasi wali, berkas; tidak punya akun/login
Catatan pengelolaan data:
• NIK, NISN, NUPTK, NPK divalidasi format dan duplikatnya; boleh kosong sementara dengan penanda data belum lengkap.
• Bila NIK belum ada, NIY tetap dibuat dan akun diaktifkan lewat verifikasi admin.
• NIK dan nomor KK dienkripsi, di-masking, hanya untuk peran berwenang sesuai UU PDP.
• Field wajib/opsional dapat diatur per lembaga.
• NIK dipakai untuk deteksi duplikat orang antar lembaga dan perhitungan siswa unik.
5.19 Relasi Keluarga & Riwayat Pendidikan
Relasi Keluarga
• F-19.1 Relasi wali-siswa banyak ke banyak; satu wali banyak anak, satu siswa beberapa wali.
• F-19.2 Setiap relasi punya jenis hubungan (ayah, ibu, wali, kakek/nenek, lain) dan peran (wali utama, kontak darurat, penanggung biaya).
• F-19.3 Hak akses per wali dapat diatur.
• F-19.4 Hubungan saudara berdasarkan KK atau wali yang sama; sistem menyarankan, admin mengoreksi.
• F-19.5 Profil siswa menampilkan saudara beserta lembaga dan kelasnya, termasuk alumni.
• F-19.6 Tagihan keluarga: satu wali melihat dan membayar semua anak sekaligus; diskon saudara otomatis.
• F-19.7 Pegawai/guru yang juga wali terhubung ke akun sama untuk diskon anak pegawai.
Riwayat Pendidikan
• F-19.8 Riwayat internal otomatis per tahun ajaran: lembaga, jenjang, tingkat, rombel, status (aktif, naik, tinggal, pindah, lulus, keluar) beserta tanggal.
• F-19.9 Riwayat eksternal: asal sekolah/pesantren, jenjang, tahun masuk/lulus, nomor ijazah, alasan mutasi.
• F-19.10 Dokumen pendukung: ijazah, SKHUN/transkrip, surat pindah, rapor lama.
• F-19.11 Riwayat bersifat tambah saja; koreksi sebagai revisi dengan log siapa dan kapan.
• F-19.12 Siswa pindah antar lembaga dalam yayasan tetap punya satu riwayat berkelanjutan.
• F-19.13 Riwayat pendidikan dan pengembangan guru/pegawai: pendidikan, pelatihan, sertifikasi, jabatan, penempatan.
• F-19.14 Status alumni otomatis saat siswa berstatus lulus (R5).
• F-19.15 Ijazah digital bernomor otomatis per lembaga dengan QR verifikasi F-6.5; tanda tangan digital opsional; dapat dicetak Admin Lembaga dan Kepala Lembaga (R5).
• F-19.16 Riwayat prestasi, pelanggaran, konseling, perubahan poin, keanggotaan kelompok/organisasi, dan jabatan pengurus ikut tersimpan dalam riwayat orang, bersifat tambah saja; koreksi dicatat sebagai revisi dengan log siapa dan kapan.
• F-19.17 Keterlibatan alumni: direktori alumni, pertemuan/reunion, mentoring, kanal donasi (5.24), dan tracer study; memakai data alumni F-19.14 (R6).
5.20 Jadwal & Perizinan
Jadwal Mengajar
• F-20.1 Jam pelajaran per lembaga: hari efektif, jam ke-1 sampai ke-n, istirahat, perbedaan antar jenjang.
• F-20.2 Jadwal menghubungkan guru, mapel, rombel, ruang, hari, jam, per semester.
• F-20.3 Deteksi bentrok: guru dua rombel jam sama, ruang ganda, bentrok antar lembaga.
• F-20.4 Batas beban mengajar per guru dengan peringatan.
• F-20.5 Guru, siswa, dan wali melihat jadwal masing-masing (mingguan/harian).
• F-20.6 Guru pengganti saat berhalangan; jadwal dan absensi diperbarui.
• F-20.7 Jadwal ujian dan penugasan pengawas.
Jadwal Kerja Pegawai
• F-20.8 Jam kerja dan shift per tempat tugas (lembaga, toko, cabang, asrama).
• F-20.9 Jadwal piket dan giliran jaga (satpam, asrama, kantin) dengan pertukaran disetujui atasan.
• F-20.10 Kalender libur nasional, cuti bersama, dan libur khusus lembaga; jadwal dan absensi mengikuti.
• F-20.11 Lembur dan kerja hari libur diajukan dan dicatat untuk honor.
• F-20.12 Jadwal tunggal per pegawai yang menggabungkan mengajar, tugas tambahan, kantor, dan toko.
Perizinan
Pemohon
Jenis izin
Persetujuan default
Guru dan pegawai
Sakit, cuti, izin pribadi, dinas, cuti melahirkan, terlambat/pulang cepat
Atasan langsung, lalu kepala untuk izin panjang
Siswa/Santri
Sakit, izin keluarga, izin pulang, izin keluar asrama, izin tidak mengikuti kegiatan
Wali kelas atau musyrif; bagi santri, pengasuh
Wali
Mengajukan izin atas nama anak
Sama seperti izin siswa
• F-20.13 Admin lembaga bebas menentukan alur persetujuan per jenis izin dan peran pemohon, termasuk persetujuan otomatis; notifikasi tiap tahap. Untuk izin santri/asrama, konfigurasi yayasan ada di F-13.6.
• F-20.14 Lampiran bukti, alasan, dan rentang tanggal.
• F-20.15 Kuota dan saldo cuti pegawai berkurang otomatis.
• F-20.16 Izin disetujui tercatat di absensi sebagai izin/sakit/cuti, bukan alpa, dan memicu peringatan jadwal bila guru perlu diganti.
• F-20.17 Rekap perizinan per orang, rombel, lembaga, dan riwayat persetujuan.
• F-20.18 Penjadwalan ujian rinci: ruang, tempat duduk, beban pengawas, absensi per ujian, dan catatan kecurangan; bank soal dan ujian online penuh tetap di luar cakupan (R2).
• F-20.19 Alur guru pengganti: permintaan → penugasan → notifikasi → log dan kaitan honor F-22, dengan pool pengganti dan beban kerja terpantau; penugasan F-28.1/F-28.3 yang bentrok dengan jadwal memicu peringatan dan usulan pengganti, keputusan akhir admin (R4).
5.21 Mode Offline & Sinkronisasi (R2 untuk Absensi Siswa & Nilai; R5 untuk Kasir POS & Dompet — Tidak di R1)
Mode offline wajib untuk absensi siswa dan input nilai (**R2**) serta kasir toko dan transaksi dompet batas aman (**R5**), karena koneksi di lembaga tidak selalu stabil. Modul fondasi R1 berjalan online.
• F-21.1 Data kerja disimpan lokal (PWA/IndexedDB terenkripsi): daftar siswa per rombel, jadwal, nilai (R2), serta katalog produk, harga, dan stok cabang (R5).
• F-21.2 Data offline masuk antrean dan dikirim otomatis saat online, dengan indikator menunggu/tersinkron/gagal (R2/R5).
• F-21.3 Absensi offline memakai waktu perangkat (dan lokasi bila ada), disinkron tanpa menimpa data lain; selisih waktu perangkat vs server (UTC) dicatat (R2).
• F-21.4 Input nilai offline menghormati kunci periode; konflik ditandai untuk tinjauan, tidak pernah ditimpa diam-diam (R2).
• F-21.5 Kasir offline: transaksi tunai dan struk tetap jalan, stok lokal berkurang dan disinkron kemudian; bila sinkronisasi mengakibatkan stok cabang menjadi negatif (`< 0`), transaksi tetap dicatat utuh dan sistem memicu **alert stok negatif** untuk rekonsiliasi/opname oleh Manajer Cabang/Petugas Gudang (lihat Lampiran 16.5) (R5).
• F-21.6 Uang saku offline dibatasi memakai saldo terakhir dikurangi batas aman; dicek ulang saat sinkron. Apabila transaksi offline lintas kasir menghasilkan *over-limit* (debit melebihi saldo aktual), transaksi **tidak pernah dibuang diam-diam (*never silent drop*)**, melainkan dicatat sebagai **piutang sementara uang saku + alert rekonsiliasi** ke Bendahara dan Wali serta memblokir debit berikutnya sampai saldo tercukupi (lihat Lampiran 16.4); top up, VA, dan QRIS butuh internet (R5).
• F-21.7 Perangkat offline harus terdaftar; data lokal dienkripsi dan dapat dihapus jarak jauh (R2/R5).
• F-21.8 Masa maksimal offline sebelum wajib sinkron dapat diatur (misal 7 hari) (R2/R5).
• F-21.9 Pengujian mencakup offline panjang, konflik data, dan sinkron massal (R2/R5).
5.22 Penggajian & Honor
Penghitungan gaji dan honor dapat otomatis dari kehadiran dan jam mengajar, manual, atau gabungan.
• F-22.1 Komponen: gaji pokok, honor per jam, honor per hari hadir, transport/makan, tunjangan jabatan/tugas, bonus, potongan.
• F-22.2 Mode otomatis dari absensi dan jam mengajar, tarif per lembaga/status/jenjang.
• F-22.3 Mode manual oleh admin/bendahara (tugas, prestasi, penyesuaian).
• F-22.4 Kedua mode dapat digabung; setiap komponen mencatat sumber dan alasan.
• F-22.5 Pegawai bertugas di beberapa lembaga/toko menerima komponen per penempatan, ditampilkan satu slip gabungan atau terpisah.
• F-22.6 Potongan: ketidakhadiran tanpa izin, keterlambatan, kasbon, dll; izin disetujui tidak dipotong bila aturan demikian. Pemotongan cicilan kasbon otomatis mematuhi batas maksimum potongan (*net pay floor*, default maks 30% gaji bersih dan gaji diterima tidak boleh `< Rp 0`, sisa cicilan digeser ke periode berikutnya; lihat Lampiran 16.6).
• F-22.7 Proses per periode: draft, tinjau, persetujuan, finalisasi, kunci; revisi dicatat.
• F-22.8 Slip gaji digital, PDF, hanya untuk yang bersangkutan dan peran berwenang.
• F-22.9 Terhubung ke kas lembaga/toko dan laporan keuangan; pembayaran awal manual.
• F-22.10 Hak akses ketat (Bendahara, Admin Lembaga, Admin Yayasan) dan log audit.
• F-22.11 PPh 21 dan BPJS di luar cakupan awal; dapat ditambahkan fase lanjut.
5.23 PPDB/PSB (Penerimaan Peserta Didik Baru)
PSB adalah sebutan lain PPDB; satu modul, satu alur, satu data. Masuk R2 (penautan check-in kamar asrama aktif di R5). Pendaftar mengisi formulir tanpa akun; akun santri dan wali dibuat setelah status diterima.
Peran: Pendaftar (publik, tanpa akun), Admin Yayasan, Admin Lembaga, Bendahara/Keuangan, Super Admin Platform (hanya mengelola tenant).
• F-23.1 Form publik memuat identitas calon (nama, NIK, NISN/NIS, tempat/tanggal lahir, jenis kelamin, agama, foto), wali (nama, relasi, NIK, HP, email wajib), alamat, berkas (akta, KK, KTP wali, rapor), hingga dua pilihan lembaga (pendaftaran ganda, F-4.6), dan pilihan jurusan/peminatan untuk lembaga yang mengaktifkan (F-3.9). Pengiriman formulir publik **wajib** menyertakan persetujuan pemrosesan data (`consent`) dan verifikasi Turnstile CAPTCHA (`captcha_token`).
• F-23.2 Setiap pendaftaran mendapat link unik untuk cek status dan hasil tanpa login dengan **token kriptografis ≥ 128-bit** yang dikirim lewat header `X-Link-Token` (atau parameter query pada halaman web dengan `Referrer-Policy: no-referrer`) serta **wajib verifikasi tanggal lahir pendaftar** sebelum menampilkan data/hasil. Berlaku 60 hari sejak pengumuman; dapat diperpanjang atau diterbitkan ulang admin.
• F-23.3 Seleksi (R2): admin menginput secara manual atau mengimpor (Excel/CSV) skor tes eksternal (akademik, baca Al-Qur'an, psikotes, dll.) serta catatan wawancara; sistem menghitung nilai gabungan berdasarkan bobot lembaga secara otomatis dan admin dapat meng-override dengan alasan tercatat. (Tidak mencakup mesin kuis/ujian online, selaras Ruang Lingkup §3).
• F-23.4 Tarif berlapis dan pembayaran 2 tahap: tarif diatur berlapis (default yayasan → override lembaga → override jurusan/peminatan; kosong = mewarisi, 0 = gratis eksplisit) dan dipisahkan menjadi **(1) Biaya Pendaftaran** (pra-seleksi, opsional/boleh 0) dan **(2) Biaya Daftar Ulang** (pasca-status `Diterima`, opsional/boleh 0). Pembayaran awal transfer manual: unggah bukti, verifikasi bendahara secara idempoten, status lunas (F-9.4).
• F-23.5 Kuitansi bernomor otomatis (sekuens atomik) diterbitkan setelah verifikasi pembayaran tiap tahap, termasuk untuk tarif 0.
• F-23.6 Status `Diterima` otomatis berlaku **hanya** apabila (a) gelombang pendaftaran bersifat **non-tes** dengan berkas valid dan Biaya Pendaftaran lunas/0, ATAU (b) pendaftar pada gelombang bertes telah memenuhi ambang batas kelulusan tes/wawancara (`Lulus Seleksi`) — dan pada kedua kondisi tersebut **kuota jurusan/lembaga masih tersedia** (diverifikasi dalam transaksi atomik ber-lock, lihat Lampiran 16.7). Admin yayasan/lembaga dapat meng-override menjadi `Diterima`/`Ditolak` beserta alasan wajib tercatat.
• F-23.7 Hasil diumumkan lewat link unik terproteksi (F-23.2) dan email SMTP; WhatsApp pengembangan lanjutan lewat F-11.5 (R7).
• F-23.8 Daftar ulang: konfirmasi hadir dan pelunasan **Biaya Daftar Ulang** (tahap 2, bila > 0) lewat link unik; data tambahan diisi bila belum lengkap; tatap muka alternatif; data diri memakai form awal.
• F-23.9 Akun santri dan wali dibuat otomatis setelah diterima dengan NIY dan kode aktivasi sekali pakai untuk alur klaim aman (F-18.4); akun pendaftar tidak dibuat saat daftar.
• F-23.10 Penempatan ke lembaga, rombel/kelas, dan (opsional untuk asrama di R5) kamar diputuskan admin. Sistem mengusulkan berdasarkan pilihan pendaftar, jurusan terpilih, dan kuota (atomik ber-lock); penempatan rombel mengikuti jurusan terpilih.
• F-23.11 Alur status resmi (state machine): `Draf → Terkirim → Terverifikasi (Biaya Pendaftaran Lunas/0) → [Seleksi: Tes/Wawancara — opsional bila gelombang non-tes] → Diterima / Ditolak → Daftar Ulang (Konfirmasi & Biaya Daftar Ulang Lunas/0) → Ditempatkan → [Check-in Asrama — opsional untuk non-asrama; terhubung kamar di R5]`. Setiap transisi mencatat actor, waktu (UTC), dan alasan bila override. Penanganan refund pendaftar ditolak/mundur: pada R2 dicatat sebagai pengembalian manual (status, nominal, bukti transfer, log); mulai R3 terintegrasi penuh ke alur refund F-9.12.
• F-23.12 Check-in santri baru bersifat **opsional** (tidak wajib untuk lembaga non-asrama), mencatat tanggal/jam tiba, kamar, dan petugas penerima; di R2 dicatat sebagai status kedatangan administratif sementara, dan penautan penuh ke kamar/status hunian asrama (F-14.11) aktif di **R5**. Check-in lebih dari 3 hari setelah daftar ulang ditandai terlambat, tetap dicatat.
5.24 Dana Donasi (Zakat, Infaq, Sedekah)
• F-24.1 Master donatur (orang atau lembaga), kontak, dan jenis donasi.
• F-24.2 Campaign/program donasi dengan tujuan, target, dan periode; zakat, infaq, dan sedekah dibedakan dalam pelaporan.
• F-24.3 Penerimaan donasi dengan kwitansi dan metode pembayaran yang tersedia.
• F-24.4 Pembukuan terpisah dari kas lembaga (dana amanah) dan rekonsiliasi berkala.
• F-24.5 Penyaluran kepada penerima/mustahik beserta bukti dan laporan penggunaan dana.
• F-24.6 Pelaporan dan audit, termasuk kaitan dengan beasiswa donor F-9.13 dan donasi alumni F-19.17 (R3).
5.25 API & Webhook
• F-25.1 API publik dengan token akses per yayasan, dokumentasi endpoint (OpenAPI 3.0.3), dan pembatasan hak sesuai jabatan F-2.9 (R7).
• F-25.2 Endpoint baca data sesuai izin: siswa, nilai, absensi, keuangan, dan pendaftaran.
• F-25.3 Webhook untuk peristiwa kunci, misal pendaftaran diterima, pembayaran lunas, izin disetujui, dan tagihan terbit.
• F-25.4 Rate limit, log, retry, dan pencabutan token; akses hanya aktif setelah disetujui admin yayasan.
5.26 Kartu Anggota
• F-26.1 Kartu digital berkode QR berisi NIY untuk semua warga yayasan (siswa, santri, guru, pegawai), memuat foto, nama, lembaga, peran, dan masa berlaku (R2).
• F-26.2 UID chip RFID/NFC tetap dicatat sebagai identifier perangkat; QR berisi NIY, UID dipakai untuk blokir kartu.
• F-26.3 Kartu fisik opsional dipakai untuk absensi F-8.2, uang saku F-15.4, dan akses area asrama; setiap pemindaian tercatat. Kartu diterbitkan R2, fungsi uang saku dan akses asrama aktif R5, dan status penempatan di PPDB R2 bersifat sementara sampai data kamar tersedia. Kontrol gerbang/hardware tidak masuk cakupan.
• F-26.4 Kartu dapat diblokir, dicetak ulang, dan dilaporkan hilang dengan log serta notifikasi ke pemilik atau wali.
• F-26.5 Validasi kartu dilakukan petugas yang haknya ditentukan jabatan F-2.9.
5.27 Website, Konten & Humas
• F-27.1 CMS ringan per lembaga dan organisasi memakai subpath di bawah subdomain yayasan dengan tema yayasan; bukan situs statis terpisah (R2).
• F-27.2 Konten dikelola admin lembaga dan pembina organisasi, dengan yayasan sebagai pengawas yang dapat meninjau sebelum publish.
• F-27.3 Halaman profil, berita, agenda, kontak, dan informasi PPDB; form PPDB langsung memakai data F-23.
• F-27.4 Blog dengan kategori, tag, penulis, dan alur draft → review → publish; komentar publik tidak dibuka dulu.
• F-27.5 Pengumuman F-11.1 dan agenda F-11.3 menjadi satu sumber konten yang tampil di portal, website, dan kanal notifikasi.
• F-27.6 Humas: siaran pers, galeri media, dan kontak media, memakai CMS dan kanal F-11.5 yang sama.
• F-27.7 Custom domain menyusul di R7, mengikuti F-17.5.
5.28 Penugasan
• F-28.1 Penugasan memuat judul, penerima, deadline, lampiran, status, dan persetujuan; dipakai guru, pegawai, dan panitia kegiatan organisasi F-7 (R4).
• F-28.2 Tugas dapat dibuat sekali atau berulang dan muncul di kalender pegawai F-20.12.
• F-28.3 Penugasan yang bentrok dengan jadwal mengajar memicu peringatan dan usulan guru pengganti F-20.19; keputusan akhir tetap admin.
• F-28.4 Tugas ditandai selesai dengan catatan dan bukti; riwayat tersimpan per orang.
5.29 Tata Usaha & Surat-Menyurat
• F-29.1 Buku surat masuk dan keluar dengan nomor seri per jenis surat, lembaga, dan tahun (R3).
• F-29.2 Surat masuk dapat didisposisikan ke beberapa jabatan dengan status tindak lanjut yang terpantau sampai selesai.
• F-29.3 Arsip dokumen dan pengelolaan berkas pegawai serta siswa, dengan pencarian dan hak akses sesuai jabatan F-2.9.
• F-29.4 Penerbitan surat memakai template, kop lembaga, nomor otomatis, tanda tangan digital opsional, dan QR verifikasi; surat keterangan F-4.13 dan ijazah F-19.15 memakai registri yang sama.
• F-29.5 Setiap penciptaan, perubahan, dan penghapusan surat tercatat di log aktivitas.
5.30 Inventaris & Perlengkapan
• F-30.1 Master barang: kode, nama, kategori, jenis (aset tetap atau barang habis pakai), lokasi, nilai, kondisi, dan penanggung jawab (R5).
• F-30.2 Mutasi lokasi dan perpindahan tanggung jawab tercatat dalam riwayat.
• F-30.3 Peminjaman memerlukan persetujuan atasan, tanggal pengembalian, dan catatan kondisi; tidak ada denda otomatis.
• F-30.4 Opname berkala dan pemberian tanda aset/inventaris.
• F-30.5 Laporan inventaris terhubung ke kas lembaga F-9.8; stok barang jualan tetap dikelola di modul toko F-16.
5.31 Perpustakaan
• F-31.1 Buku menjadi kategori Inventaris F-30.1 dengan katalog, eksemplar, dan lokasi rak (R5).
• F-31.2 Peminjaman oleh siswa, santri, dan guru dengan tanggal jatuh tempo dan perpanjangan bila diizinkan.
• F-31.3 Denda keterlambatan masuk tagihan F-9 dan faktur gabungan F-9.11.
• F-31.4 Laporan koleksi, peminjaman, dan buku yang paling sering dipinjam.
6. Kebutuhan Non-Fungsional (Target Terukur — Q11 & Q13)
| Aspek | Target / Kebutuhan Terukur |
|---|---|
| Arsitektur & Isolasi Tenant | Multi-tenant shared database (PostgreSQL 17.x) dengan isolasi wajib per `foundation_id` melalui Row-Level Security (RLS) dan composite FK; dalam satu yayasan data dipisah per lembaga; 0 insiden kebocoran lintas tenant. Akses konsol Super Admin Platform memakai DB role terpisah (`postren_platform_admin`) yang diaudit penuh. |
| Platform & Browser | Web responsif/PWA (Android/iOS native deferred — lihat phase-3 approval). Browser didukung: **Chrome, Firefox, Safari (iOS/macOS), dan Edge versi terkini** (2 versi mayor terakhir). |
| Performa & Kapasitas Beban | Halaman utama SSR **p75 < 3 detik** pada koneksi 4G; endpoint API **p95 < 300 ms**; target beban pilot **200 CCU / 50 RPS** untuk skala awal < 5 yayasan dan 5.000 siswa (1–2 tahun pertama), tetap scalable. |
| Ketersediaan & Health Check | SLA **99,5% per bulan** diukur melalui endpoint **`/readyz`** (memverifikasi koneksi database dalam ≤ 2 detik), terpisah dari `/healthz` (liveness proses); terutama terjaga saat ujian, rapor, pembayaran, dan PPDB. |
| Backup, Restore, RPO & RTO | R1: backup harian otomatis `pg_dump` terenkripsi ke object storage S3/Cloudflare R2 (**RPO ≤ 24 jam, RTO ≤ 4 jam**). Saat modul keuangan R3 aktif: ditingkatkan ke WAL Point-in-Time Recovery (PITR) dengan **RPO ≤ 15 menit**. Restore hanya boleh dieksekusi oleh **Super Admin Platform / Platform Ops** (bukan admin yayasan/lembaga) dengan drill berkala dan log audit lengkap. |
| Keamanan & Manajemen Secret | TLS 1.2+ in-transit wajib via reverse proxy **Caddy** (wildcard subdomain); enkripsi PII at-rest (NIK/KK + tenant-scoped HMAC blind index + `pii_key_version`); password hashing Argon2id/bcrypt; token sesi disimpan sebagai hash SHA-256; proteksi brute-force (Turnstile CAPTCHA + rate limit + **lockout 15 menit setelah 5× gagal**); proteksi anti-SSRF webhook (blokir CIDR privat/loopback/metadata); startup **fail-fast** di `APP_ENV=production` jika secret kosong/placeholder. |
| Privasi & Kepatuhan UU PDP | Pemisahan 2 dasar hukum (kontrak/kewajiban pendidikan dengan *acknowledgment* + consent granular opt-in yang memblokir mutlak bila `Tolak`/`Dicabut`); perlindungan Data Pribadi Spesifik (UKS `F-14.7`, konseling `F-4.5`) dengan log baca; SLA pemenuhan hak subjek data ≤ **3×24 jam**; SLA notifikasi insiden kebocoran data **≤ 3×24 jam** (UU PDP Pasal 46); retensi & anonimisasi lintas tabel. |
| Aksesibilitas | Memenuhi standar **WCAG 2.1 Level AA** (kontras teks ≥ 4,5:1, elemen non-teks & indikator fokus ≥ 3:1, navigasi keyboard penuh, target sentuh mobile ≥ 44×44 px pada viewport 375px/768px/1440px). |
| Zona Waktu & Bahasa | Seluruh waktu disimpan dalam **UTC (`timestamptz`)** di basis data dan ditampilkan sesuai zona waktu lembaga (**WIB / WITA / WIT**). Bahasa utama Indonesia, dengan opsi Inggris/Arab untuk dokumen tertentu. |
| Observabilitas, Logging & Alerting | Structured JSON logging memuat `request_id` tanpa PII mentah (NIK/KK/password/token); monitoring metrik & alerting otomatis untuk kegagalan `/readyz`, lonjakan error 5xx, saturasi koneksi DB, dan kapasitas disk. |
| Profil Perangkat & Mode Offline | Antarmuka web hemat data untuk HP guru/wali (layar ≥ 360px, jaringan 3G/4G tidak stabil). Mode offline PWA wajib hanya untuk absensi siswa & input nilai (**R2**, HP/laptop) serta kasir POS & dompet batas aman (**R5**, tablet/desktop kasir) dengan enkripsi penyimpanan lokal dan batas masa sinkronisasi (5.21). |
| Skalabilitas & Integrasi | Dapat menambah lembaga/yayasan tanpa perubahan arsitektur. Integrasi eksternal R7 (Dapodik/EMIS, payment/WhatsApp/SMS gateway, mesin absensi, API publik & webhook) tunduk pada izin jabatan, rate limit, dan ketentuan UU PDP. |
7. Model Data Utama (Garis Besar)
• Yayasan (1) memiliki banyak Lembaga dan banyak Asrama.
• Lembaga memiliki Jenjang, Tahun Ajaran, Kurikulum, Mapel, Rombel, Ekstrakurikuler, Jurusan/Peminatan (opsional), dan Jenis Biaya (termasuk iuran wajib/sukarela).
• Orang (person) adalah entitas dasar yang dapat berperan sebagai pegawai, guru, siswa, wali, atau pendaftar. Identitas siswa tunggal per yayasan.
• Penempatan menghubungkan Pegawai/Guru ke Lembaga (atau Toko/Cabang), jabatan, dan periode. Relasi Keluarga menghubungkan Wali dan Siswa; Riwayat Pendidikan mencatat status siswa per tahun ajaran, termasuk alumni dan ijazah.
• Pengampu menghubungkan Guru ke Mapel, Rombel, dan Tahun Ajaran; Keanggotaan Rombel menghubungkan Siswa ke Rombel.
• Nilai terkait Siswa, Mapel, Jenis Penilaian, dan Periode; Absensi terkait Orang, tanggal, sesi, status; Tagihan dan Pembayaran terkait Siswa, Jenis Biaya, Periode, Cicilan, Denda, dan Kuitansi. Satu wali dapat membayar satu faktur gabungan dengan rincian per lembaga.
• PPDB/PSB memuat Pendaftar, Pendaftaran, Seleksi, Pembayaran Pendaftaran, Kuitansi, Penempatan, dan Check-in santri baru.
• Asrama memuat Kamar, Penempatan, Perizinan (keluar/kembali), Kunjungan (tamu/wali), Tahfidz, dan Jadwal Keberangkatan.
• Dompet Santri terkait Orang, transaksi, dan top up; Toko/Cabang terkait produk, stok, dan kasir.
• Jabatan membentuk hierarki dengan hak per modul; Penempatan, Riwayat Jabatan, dan Riwayat Kontrak terkait Orang dan Lembaga.
• Tata Usaha mengelola Surat Masuk, Surat Keluar, Disposisi, dan Arsip; Penerbitan surat memakai registri nomor yang sama dengan surat keterangan dan ijazah.
• Inventaris memuat Barang, Lokasi, Mutasi, Peminjaman, dan Opname; Buku perpustakaan adalah kategori Barang dengan Peminjaman dan Denda.
• Dana Donasi memuat Donatur, Campaign, Penerimaan, dan Penyaluran dengan pembukuan terpisah dari kas lembaga.
• Website dan Konten memuat Halaman, Artikel, Pengumuman, Agenda, dan Galeri per lembaga/organisasi; Kartu Anggota memetakan NIY dan UID ke Orang.
• Penugasan terkait Orang, Jabatan, Jadwal, dan Lampiran; API dan Webhook terkait token per yayasan dan peristiwa sistem.
8. Alur Pengguna Utama
1. Onboarding yayasan: daftar, buat yayasan, tambah lembaga, atur jenjang, tahun ajaran, kurikulum, jurusan, mapel, rombel, undang admin lembaga.
2. Persiapan tahun ajaran: buat tahun ajaran, rombel, tempatkan siswa, tugaskan guru, atur jadwal, skema biaya, dan iuran.
3. Operasional harian: guru absen dan input jurnal/RPP, bendahara memverifikasi pembayaran, wali memantau dan memilih iuran sukarela.
4. Ujian dan rapor: guru input nilai, wali kelas melengkapi catatan, kepala menyetujui, rapor dicetak/dikirim.
5. Akhir tahun: penutupan periode, kenaikan kelas, kelulusan, status alumni, ijazah, arsip, laporan yayasan.
6. PPDB/PSB: pendaftar isi form tanpa akun, mengikuti seleksi, mengunggah bukti transfer, daftar ulang, lalu admin menempatkannya dan mencatat check-in ke asrama.
7. Asrama: santri mengajukan izin (bermalam/tidak bermalam/liburan), petugas mencatat keluar-kembali, wali menerima notifikasi; tamu dan wali dicatat saat kunjungan; jadwal keberangkatan massal diterbitkan.
8. Tata usaha: surat masuk dicatat dan didisposisikan ke jabatan terkait, ditindaklanjuti, lalu diarsipkan; surat keluar diterbitkan memakai template, nomor, dan tanda tangan.
9. Administrasi warga yayasan: kartu anggota digunakan untuk absensi, uang saku, dan akses; penugasan guru yang bentrok dengan jadwal memicu usulan pengganti.
10. Donasi dan Inventaris: donatur memberi donasi yang dicatat terpisah dan disalurkan; barang inventaris dipinjam dengan persetujuan dan dikembalikan; buku perpustakaan dipinjam dengan denda bila terlambat.
9. Rencana Rilis (Roadmap Tunggal R1–R7)
Seluruh perencanaan pengembangan menggunakan **satu skema roadmap tunggal `R1–R7`** (skema lama Fase 1–3 dihapus sesuai keputusan Q1–Q3 untuk mencegah kontradiksi antar-dokumen).

| Rilis | Isi & Cakupan F-code Utama | Tujuan |
|---|---|---|
| **R1 — Fondasi & Pilot** | Multi-tenant dasar & isolasi RLS (`F-17.6`), yayasan & lembaga (`F-1.1–F-1.6`), subdomain dasar (`F-17.5` tanpa custom domain), 5 base role kanonik & `position_permission` / master jabatan berhierarki (`F-2.7–F-2.9, F-13.2, F-13.8`), pengguna, NIY & klaim akun aman (`F-18.1–F-18.10`), audit trail, backup terenkripsi & impor/ekspor (`F-13.1, F-13.3–F-13.5`), data induk pegawai/guru (`F-2.1–F-2.4, F-2.6`), siswa, wali & pendaftaran ganda (`F-4.1–F-4.4, F-4.6–F-4.12`), relasi keluarga & riwayat pendidikan dasar (`F-19.1–F-19.13`), struktur akademik dasar (`F-3.1–F-3.7, F-3.9`), UU PDP 2 dasar hukum, retensi & SOP insiden 3×24 jam (`F-13.9–F-13.10`). *(Mode offline belum di R1; login Google ditunda ke R2).* | Satu yayasan pilot nyata dapat mengoperasikan seluruh data inti dengan isolasi tenant, hak akses deterministik, dan dasar kepatuhan UU PDP yang lengkap. |
| **R2 — Akademik Harian & PPDB** | Login Google opsional (`F-18.11–F-18.24`), absensi siswa (`F-8.1, F-8.3, F-8.6, F-8.7`), jadwal mengajar & penjadwalan ujian rinci (`F-3.8, F-20.1–F-20.7, F-20.18`), penilaian & rapor (`F-5.1–F-5.7, F-6.1–F-6.6`; distribusi rapor ke wali via PDF/email), mode offline absensi siswa & input nilai (`F-21.1–F-21.4, F-21.7–F-21.9`), jurnal mengajar & RPP (`F-8.8–F-8.9`), pemetaan CP/TP (`F-3.10`), PPDB/PSB lengkap (impor skor tes eksternal, 2 tahap bayar, link token ≥128-bit + DOB, refund manual; `F-23.1–F-23.11`, check-in administratif `F-23.12`), landing page & panel portal yayasan (`F-17.10–F-17.11`), prestasi, konseling/well-being & poin siswa (`F-4.5, F-5.8–F-5.12, F-13.7, F-19.16`), pendaftaran ekstrakurikuler/organisasi (`F-7.1–F-7.4, F-7.8–F-7.10`), kartu anggota digital (`F-26.1–F-26.5`), website/blog/humas (`F-27.1–F-27.6`), pengumuman & siaran darurat push+email (`F-11.1–F-11.6`), UKS/kesehatan (`F-14.7`). | Pilot menjalankan operasional akademik sepanjang semester, menerima siswa baru secara digital, serta memakai kartu digital dan website lembaga. |
| **R3 — Keuangan, Tata Usaha & Portal Wali** | Portal Wali & Siswa (`F-10.1–F-10.6`), tagihan, pembayaran manual, kuitansi, cicilan tanpa bunga, denda harian, iuran wajib/sukarela/organisasi, faktur gabungan (`F-9.1–F-9.11, F-7.7`), refund terintegrasi (`F-9.12`), program beasiswa (`F-9.13`), dana donasi (`F-24.1–F-24.6`), tata usaha & surat-menyurat (`F-29.1–F-29.5`), surat keterangan aktif/pindah memakai registri surat (`F-4.13`), dashboard, KPI pimpinan 5 metrik & report builder (`F-12.1–F-12.5`), serta upgrade backup ke WAL PITR (**RPO ≤ 15 menit**). | Transparansi penuh keuangan, penagihan, donasi, surat-menyurat, dan pemantauan mandiri oleh wali siswa. |
| **R4 — Kepegawaian & Penugasan** | Absensi pegawai (`F-8.2` tanpa hardware sidik jari), jadwal kerja & shift (`F-20.8–F-20.12`), perizinan & cuti pegawai (`F-2.5, F-8.4, F-20.13–F-20.17`), rekrutmen & siklus kontrak (`F-2.10`), penilaian kinerja guru/pegawai (`F-2.11`), kasbon & jaminan (`F-9.14`), penugasan & alur guru pengganti (`F-28.1–F-28.4, F-20.19`). | Administrasi SDM, kehadiran pegawai, kontrak, kinerja, dan penggantian jadwal mengajar terkendali. |
| **R5 — Pesantren, Toko & Aset** | Asrama penuh: kamar, izin 3 alur, kunjungan, tahfidz, jadwal keberangkatan, ta'zir, gizi, perbaikan fasilitas (`F-14.1–F-14.6, F-14.8–F-14.15, F-13.6`), check-in kamar PPDB terhubung hunian (`F-23.12`), absensi kegiatan asrama/organisasi (`F-8.5`), program kerja & pengurus siswa (`F-7.5–F-7.6`), ijazah & status alumni (`F-19.14–F-19.15`), uang saku & aktivasi transaksi/akses kartu (`F-15.1–F-15.9`), toko & cabang (`F-16.1–F-16.19`), kasir POS & dompet offline batas aman (`F-21.5–F-21.6`), inventaris (`F-30.1–F-30.5`), perpustakaan (`F-31.1–F-31.4`). | Operasional pesantren, kantin/toko offline, inventaris, dan perpustakaan berjalan terpadu di pilot. |
| **R6 — Penggajian & SaaS** | Penggajian & honor termasuk potongan kasbon (`F-22.1–F-22.11`), registrasi mandiri yayasan, langganan & penagihan manual, portal Super Admin, feature flag & dukungan (`F-17.1–F-17.4, F-17.7–F-17.9`), keterlibatan alumni (`F-19.17`). | Platform siap dipasarkan dan dikelola untuk banyak yayasan secara komersial. |
| **R7 — Integrasi & API** | Dapodik/EMIS (pemetaan field, validasi, retry, rekonsiliasi), payment gateway (VA, QRIS, e-wallet), WhatsApp & SMS gateway (termasuk SMS blast siaran darurat `F-11.6`), custom domain (`F-17.5, F-27.7`), integrasi mesin absensi sidik jari/RFID hardware (`F-8.2`), API publik & webhook (`F-25.1–F-25.4`), penjadwalan pelajaran otomatis, dan analitik prediktif siswa berisiko. | Ekosistem eksternal terhubung aman dengan otorisasi jabatan, anti-SSRF, rate limit, dan audit log lengkap. |
| **Lanjutan (Pasca-R7)** | Aplikasi white-label bermerek yayasan, marketplace template rapor, program mitra/reseller, LMS/e-learning & bank soal (opsional pasar). | Ekspansi fitur lanjutan sesuai permintaan pasar. |

Prinsip pelaksanaan:
• Mulai dengan satu yayasan pilot nyata; SaaS penuh menyusul setelah produk terbukti dipakai.
• Satu basis kode dan satu basis data multi-tenant (PostgreSQL RLS); hindari arsitektur terpecah.
• Pakai layanan siap pakai untuk object storage S3/R2, reverse proxy Caddy, dan layanan email/push.
• Mode offline dibatasi pada absensi siswa dan nilai (**R2**) serta kasir POS dan saldo uang saku batas aman (**R5**); modul R1 berjalan online.
• Pengujian otomatis untuk perhitungan nilai, tagihan, waterfall parsial, denda, saldo uang saku, penggajian, dan isolasi tenant.
• Dukungan pihak eksternal/kontributor (bila diperlukan): desain antarmuka, komponen web responsif, template rapor, dan pengujian (tanpa aplikasi mobile native yang ditunda).
• Tinjauan keamanan sebelum rilis publik, terutama isolasi tenant, PII/NIK, autentikasi, dan anti-SSRF webhook.
10. Saran Pengembangan Tambahan
Berikut status saran yang sebelumnya tercatat sebagai usulan:
1. PPDB/penerimaan siswa baru online — masuk modul 5.23, R2.
2. Tahfidz dan kajian kitab terstruktur — masuk F-14.12, R5.
3. Penggajian dan honor berbasis kehadiran — masuk 5.22, R6.
4. Notifikasi WhatsApp otomatis — ditunda; email dipakai lebih dulu (F-23.7).
5. Konseling/BK dan catatan kedisiplinan — masuk F-4.5 dan F-14.5; prestasi, poin, dan penghargaan masuk F-5.8–F-5.12.
6. Jurnal mengajar dan RPP — masuk F-8.8/F-8.9, R2.
7. Inventaris dan aset yayasan — masuk modul 5.30, R5; perpustakaan masuk 5.31, R5.
8. Alumni dan data kelulusan, ijazah, surat keterangan — masuk F-4.13, F-19.14, F-19.15.
9. Dashboard analitik pimpinan — masuk F-12.4, R3.
10. Pengembangan lanjutan SaaS: aplikasi white-label, marketplace template rapor, program mitra/reseller — fase lanjut.
11. Analitik prediktif — R7.
12. Dana donasi, kartu anggota, website/blog dan humas, penugasan, tata usaha dan surat, jabatan dan hierarki, inventaris, perpustakaan, serta API dan webhook — masuk R1–R7 sesuai bagian 9.
11. Risiko & Asumsi
| Risiko / Asumsi | Mitigasi |
|---|---|
| Kurikulum dan format rapor sangat beragam | Template fleksibel dan komponen nilai yang dapat diatur |
| Pengguna kurang melek teknologi | UI sederhana (WCAG 2.1 AA), pelatihan, panduan video, impor Excel |
| Koneksi internet tidak stabil | Mode ringan dan offline terbatas pada modul wajib (R2 absensi/nilai, R5 kasir/dompet) |
| Sensitivitas data siswa dan keuangan | 5 base role + `position_permission`, audit trail append-only, enkripsi PII + blind index, backup terenkripsi |
| Cakupan fitur terlalu besar, terutama R2 dan R5 | Roadmap tunggal R1–R7 bertahap; fokus penuh P0 R1 lebih dulu |
| Aturan nasional (Dapodik, EMIS, Kemenag) berubah | Modul integrasi terpisah (R7) dan dapat diperbarui |
| Penyalahgunaan klaim akun & link publik PPDB | Klaim wajib kode aktivasi sekali pakai/OTP + NIK + tanggal lahir + Turnstile CAPTCHA + lockout 15 menit; link PPDB wajib token ≥128-bit + verifikasi tanggal lahir |
| Tarif PPDB bertingkat rawan salah override | Aturan kosong = warisi, 0 = gratis; 2 tahap pembayaran terpisah; log setiap perubahan tarif |
| Denda, cicilan, diskon, dan sinkronisasi offline dapat menimbulkan sengketa | Aturan deterministik di Lampiran 16 (waterfall parsial, hari kalender + grace period, cap diskon 100%, piutang/alert over-limit, alert stok negatif, batas potongan kasbon) |
| Data anak dan UU PDP belum terpenuhi sejak awal | 2 dasar hukum UU PDP (kontrak pendidikan + consent granular opt-in), Data Pribadi Spesifik, hak subjek data ≤ 3×24 jam, notifikasi insiden Pasal 46 ≤ 3×24 jam, dan retensi sejak R1 |
| Hak jabatan bertabrakan dengan RBAC peran | Evaluasi per `(action, scope)` dengan scoped deny-overrides lalu cakupan paling sempit, plus audit log |
| Inventaris bertumpang tindih dengan stok toko | Aset/habis pakai di 5.30, stok jualan tetap di F-16; keduanya terhubung ke kas |
| Akses API/webhook disalahgunakan atau rentan SSRF | Token per yayasan (disetujui admin, revokasi instan), rate limit, izin jabatan, anti-SSRF blokir CIDR privat/loopback/metadata, dan log akses (R7) |
12. Keputusan Default yang Dipakai PRD Ini
Keputusan berikut dipakai sebagai acuan sampai ada perubahan dari pemilik produk (selaras `Q1–Q14`, 29 Nov 2026).

| Topik | Keputusan default |
|---|---|
| Model bisnis | SaaS multi-tenant; satu yayasan memiliki banyak lembaga |
| Model harga | Biaya per lembaga + biaya per siswa unik; siswa dihitung sekali; tier volume opsional; nominal ditetapkan pemilik produk |
| Siswa aktif untuk penagihan | Berstatus aktif pada tanggal acuan; alumni dan siswa keluar tidak dihitung |
| Username | NIY buatan sistem; hanya admin yang dapat mengubah |
| Aktivasi akun | Klaim aman dengan **kode aktivasi sekali pakai dari admin/lembaga (atau OTP email terdaftar) + NIK + tanggal lahir + Turnstile CAPTCHA**, lockout 15 menit setelah 5× gagal, wajib ganti password login pertama (R1); Login Google opsional menyusul di R2 |
| Akun siswa kecil | Diklaim wali secara default; jenjang atas dapat mengklaim sendiri |
| Login Google | Opsional (**R2**); email pegawai/guru/siswa ditetapkan admin; wali dapat menautkan Google pribadi |
| Modul add-on | Asrama, uang saku, toko, dan PPDB dapat diaktifkan per yayasan |
| Platform | Web responsif/PWA (Android/iOS native deferred — lihat phase-3 approval); browser Chrome, Firefox, Safari (iOS/macOS), Edge terkini |
| Urutan rilis | Roadmap tunggal **R1–R7** seperti bagian 9; R2 dan R5 paling padat |
| Portal yayasan | Subdomain aktif sejak R1; landing page dan panel pengaturan R2; custom domain di **R7** |
| PPDB/PSB | Satu modul, R2; tarif berlapis jurusan > lembaga > yayasan (kosong = warisi, 0 = gratis); 2 tahap pembayaran (Biaya Pendaftaran pra-seleksi & Biaya Daftar Ulang pasca-Diterima); input/impor skor tes eksternal (tanpa mesin kuis online); link unik token ≥128-bit + verifikasi tanggal lahir; kuitansi tarif 0; email SMTP; WA R7; refund manual R2 (terintegrasi F-9.12 R3); check-in asrama opsional & kamar R5; akun pasca-diterima |
| Kedatangan | Bukan modul mandiri: check-in santri baru opsional di PPDB/PSB (penautan kamar R5); izin dan kunjungan di asrama R5; jadwal keberangkatan massal di asrama R5 |
| Keuangan | Iuran wajib/sukarela sebagai jenis biaya; cicilan tanpa bunga; pembayaran parsial waterfall; denda hari kalender + grace period berhenti saat Lunas; diskon/beasiswa cap 100%; faktur gabungan lintas lembaga (R3); rincian di Lampiran 16 |
| Uang saku | Metode top up diatur per yayasan dengan override per lembaga (R5); over-limit offline dicatat piutang/alert rekonsiliasi; QRIS/VA di R7 |
| Jurusan/peminatan | Opsional per lembaga; dipakai PPDB, penempatan rombel, dan tarif; tidak mengubah rapor |
| Surat & alumni | Surat keterangan aktif/pindah **R3** (memakai registri surat F-29.4); ijazah dan alumni R5; nomor otomatis sekuens atomik, QR verifikasi, tanda tangan digital opsional |
| Prestasi, konseling & poin | Berlaku untuk semua orang; kategori umum + khusus per peran; poin berlapis yayasan → lembaga → jurusan (kosong = warisi, 0 = tanpa poin); minimum default 0, dapat diubah yayasan; poin otomatis setelah approval; sertifikat digital; tidak memengaruhi gaji; konseling & UKS berstatus Data Pribadi Spesifik |
| Ekstrakurikuler & organisasi | Satu entitas Kelompok/Kegiatan dengan hierarki yayasan/lembaga → induk → unit; mode pendaftaran diatur admin dengan kuota dan approval pembina (R2); iuran berlapis yayasan → lembaga → organisasi (R3); kehadiran lewat F-8.5 (R5); penilaian masuk rapor; program kerja dan pengurus siswa tercatat (R5) |
| Jabatan & hak | 5 base role kanonik + `position_permission(action, scope, allow/deny)` dengan hierarki cakupan `Yayasan > Lembaga > Jurusan > Rombel > Mapel > Asrama > Toko > Self`; resolusi scoped deny-overrides lalu cakupan paling sempit (R1) |
| Tata usaha & surat | Surat masuk/keluar bernomor seri atomik, disposisi ke jabatan, arsip, dan penerbitan surat satu registri dengan surat keterangan serta ijazah (R3) |
| Inventaris & perpustakaan | Aset tetap dan habis pakai, peminjaman dengan persetujuan, opname; buku sebagai kategori inventaris dan denda masuk tagihan; stok toko tetap F-16 (R5) |
| Website, kartu & penugasan | CMS ringan per lembaga/organisasi dengan blog dan humas (R2); kartu digital QR berisi NIY dengan UID chip tercatat (R2, uang saku/akses R5); penugasan bentrok jadwal memicu usulan pengganti (R4) |
| Mode offline | Wajib untuk absensi siswa & input nilai (**R2**) serta kasir POS & dompet batas aman (**R5**); tidak di R1 |

Keputusan tambahan:
• Satu lembaga hanya satu program/jenjang; program berbeda dalam pesantren dibuat lembaga terpisah.
• Pendaftaran ganda wajib didukung sejak R1.
• Pembukuan toko terpisah per toko; cabang digabung ke toko induk.
• Yayasan dapat memiliki banyak asrama; santri dari lembaga mana pun dapat ditempatkan di asrama mana pun.
• Uang saku melekat pada satu orang, bukan lembaga/asrama.
• Target skala awal: < 5 yayasan dan 5.000 siswa dalam 1–2 tahun (beban pilot 200 CCU / 50 RPS).
• Mode offline wajib untuk absensi siswa dan nilai (R2) serta kasir dan dompet batas aman (R5).
• Gaji/honor dapat otomatis, manual, atau gabungan (R6); alur izin guru/pegawai ditentukan admin lembaga (R4).
• Pelanggan toko diatur per toko; pembayaran awal tunai/transfer manual; notifikasi awal push dan email untuk PPDB (WA/SMS di R7).
• Pengembangan oleh 1 pengembang + AI-assisted + human reviewer, bertahap per rilis tunggal R1–R7.
• Prestasi dan poin melekat pada orang (siswa, santri, guru, pegawai), bukan pada lembaga; kategori dibedakan per peran.
• Konseling dicatat per kasus sebagai Data Pribadi Spesifik; penyelesaiannya tidak otomatis memulihkan poin, koreksi admin wajib beralasan dan tercatat.
• Poin prestasi/pelanggaran tidak masuk komponen gaji (F-22); penghargaan berupa sertifikat digital dan tampilan peringkat opsional.
• Ekstrakurikuler dan organisasi memakai satu entitas; iuran dan anggaran program kerja tercatat di modul keuangan yang sama, bukan pembukuan terpisah.
• Hak pendaftaran organisasi (wali, admin, atau keduanya) menjadi pengaturan per kelompok; kuota dan persetujuan pembina tetap berlaku.
• UU PDP bukan sekadar enkripsi: pemisahan 2 dasar hukum (kontrak pendidikan + consent granular opt-in), Data Pribadi Spesifik, hak data subjek, SLA insiden 3×24 jam, dan retensi disiapkan sejak R1.
• Inventaris dan perpustakaan masuk cakupan R5; stok jualan toko tetap dikelola terpisah di F-16.
• Dana donasi (zakat/infaq/sedekah) dibukukan terpisah dari kas lembaga, dengan laporan penyaluran.
13. Catatan Pelaksanaan (Pengembang Tunggal + AI-Assisted + Human Reviewer)
Cakupan PRD besar untuk satu pengembang, sehingga pengerjaan dipecah menjadi rilis kecil R1–R7 yang langsung dipakai satu yayasan pilot nyata. R1, R2, dan R5 perlu dipantau ketat karena paling padat.
• Mulai dengan satu yayasan pilot nyata; fitur SaaS penuh menyusul di R6 setelah terbukti dipakai.
• Satu basis kode dan basis data multi-tenant (PostgreSQL 17.x dengan RLS).
• Layanan siap pakai untuk object storage (S3/R2), reverse proxy Caddy, dan pengiriman email/push.
• Offline hanya untuk absensi siswa & nilai (R2) serta kasir & dompet batas aman (R5); modul R1 online.
• Pengujian otomatis untuk nilai, tagihan, waterfall parsial, denda, saldo uang saku, penggajian, dan isolasi tenant.
• Kontribusi eksternal (bila dipakai) cocok untuk desain UI, komponen web responsif, template rapor, dan pengujian (Android/iOS native deferred — lihat phase-3 approval).
• Tinjauan keamanan sebelum rilis publik, khususnya isolasi data, NIK, manajemen secret fail-fast, dan anti-SSRF webhook/token API.
• API/webhook (R7) hanya menyalin data yang diizinkan jabatan dan dicatat log aksesnya.
• Pengujian mencakup retensi/anonimisasi lintas tabel, disposisi surat, dan rekonsiliasi inventaris/stok/dompet.
14. Pertanyaan Terbuka
1. Berapa biaya per lembaga, per siswa, add-on, masa trial, dan siklus penagihan? Nominal PPDB per jenjang/jurusan juga belum ditetapkan.
2. Jenis lembaga apa yang pertama dikelola, dan berapa estimasi jumlah siswa, guru, lembaga, serta kapasitas tiap jurusan?
3. Kurikulum apa yang dipakai dan apakah contoh format rapor sudah tersedia?
4. Toko yayasan menjual apa, satu toko per lembaga atau untuk seluruh yayasan, dan apakah perlu POS fisik?
5. Bank atau payment gateway apa yang dipakai untuk VA/QRIS (tarif dan biaya integration)?
6. Apakah absensi guru perlu lokasi/selfie/mesin sidik jari?
7. [Dijadwalkan R7] Ruang lingkup Dapodik/EMIS, provider dan tarif payment/WhatsApp gateway, serta token API pihak ketiga masih perlu diputuskan.
8. [Terjawab] Web responsif lebih dulu (Android/iOS deferred — lihat phase-3 approval); pengguna HP terbanyak adalah guru dan wali.
9. [Terjawab] PPDB/PSB masuk R2; penggajian R6; tahfidz dan keberangkatan R5; inventaris dan perpustakaan R5; API dan integrasi R7.
10. Apakah ada data lama (Excel/aplikasi lain) yang perlu dimigrasikan?
11. Target waktu rilis dan anggaran pengembangan?
15. Lampiran Konversi Kode
Kode requirement dinomor-ulang per bagian dengan pola F-<bagian>.<urutan>. Sebagian besar kode lama tetap dikenali; tabel berikut mencatat yang berubah atau ditambah.
Kode lama
Kode baru
Keterangan
F-3.9 (baru)
F-3.9
Jurusan/peminatan ditambah
F-4.13 (baru)
F-4.13
Surat keterangan aktif/pindah
F-8.9 (baru)
F-8.9
RPP lampiran jurnal mengajar
F-9.1
F-9.1
Diperluas dengan iuran wajib/sukarela
F-9.2
F-9.2
Diperluas dengan jurusan dan keringanan iuran
F-9.3
F-9.3
Diperluas dengan jadwal fleksibel, cicilan, denda
F-9.11 (baru)
F-9.11
Faktur gabungan lintas lembaga
F-12.4 (baru)
F-12.4
KPI dashboard real-time; diperluas dengan ringkasan poin dan kehadiran kegiatan organisasi
F-13.6 (baru)
F-13.6
Konfigurasi alur perizinan santri
F-14.4
F-14.4
Diperluas dengan petugas pencatat
F-14.6
F-14.6
Diperluas dengan realisasi tamu/wali
F-14.9
F-14.9
Diperluas dengan rekap kunjungan dan keberangkatan
F-14.10 / F-14.11
F-14.10 / F-14.11
Tiga alur izin dan check-in PPDB
F-14.12 / F-14.13 (baru)
F-14.12 / F-14.13
Tahfidz terstruktur dan jadwal keberangkatan
F-15.2
F-15.2
Diperluas dengan pengaturan metode top up
F-17.5
F-17.5
Subdomain aktif sejak awal
F-17.10 / F-17.11 (baru)
F-17.10 / F-17.11
Landing page dan panel portal yayasan
F-19.14 / F-19.15 (baru)
F-19.14 / F-19.15
Alumni otomatis dan ijazah digital
F-23.1
F-23.1
Diperluas dengan jurusan/peminatan
F-23.4
F-23.4
Tarif berlapis menggantikan tarif per yayasan
F-23.10
F-23.10
Penempatan mengikuti jurusan terpilih
F-4.5
F-4.5
Diperluas dengan konseling per kasus
F-5.8–F-5.12 (baru)
F-5.8–F-5.12
Prestasi, kategori, skema poin, otomatisasi, dan tampilan
F-13.7 (baru)
F-13.7
Konfigurasi approval prestasi dan pelanggaran
F-14.5
F-14.5
Diperluas dengan kronologi, pendampingan, dan kaitan poin
F-19.16 (baru)
F-19.16
Riwayat prestasi, konseling, dan poin
F-7.1–F-7.5
F-7.1–F-7.5
Disusun ulang menjadi entitas Kelompok/Kegiatan
F-7.6–F-7.10 (baru)
F-7.6–F-7.10
Program kerja, anggaran, rapor, prestasi, dan rekap kehadiran organisasi
F-5.1 / F-5.2
F-5.1 / F-5.2
Diperluas dengan penilaian kelompok dan bobot organisasi
F-8.5 / F-8.7
F-8.5 / F-8.7
Diperluas dengan absensi dan rekap kegiatan kelompok
F-9.1 / F-9.8
F-9.1 / F-9.8
Diperluas dengan iuran organisasi dan rincian anggaran program kerja
F-19.16
F-19.16
Diperluas dengan keanggotaan dan jabatan pengurus
F-2.7–F-2.11 (baru)
F-2.7–F-2.11
Jabatan, hierarki, hak, rekrutmen, dan penilaian kinerja
F-3.10 (baru)
F-3.10
Pemetaan CP/TP ke mapel dan penilaian
F-4.5
F-4.5
Diperluas dengan well-being
F-9.12–F-9.14 (baru)
F-9.12–F-9.14
Refund, beasiswa program, dan kasbon
F-11.6 (baru)
F-11.6
Siaran darurat
F-12.5 (baru)
F-12.5
Report builder
F-13.8–F-13.10 (baru)
F-13.8–F-13.10
Gabungan hak, UU PDP, dan retensi data
F-14.7
F-14.7
Diperluas menjadi data kesehatan lengkap
F-14.14 / F-14.15 (baru)
F-14.14 / F-14.15
Gizi dan perbaikan fasilitas asrama
F-19.17 (baru)
F-19.17
Keterlibatan alumni
F-20.18 / F-20.19 (baru)
F-20.18 / F-20.19
Ujian rinci dan alur guru pengganti
5.24–5.31 (baru)
F-24.x–F-31.x
Dana donasi, API, kartu anggota, website/konten, penugasan, tata usaha, inventaris, perpustakaan
Kode lain (F-1.x, F-2.1–F-2.6, F-5.3–F-5.7, F-6.x, F-10.x, F-16.x, F-18.x, F-21.x, F-22.x, F-23.2–F-23.3, F-23.5–F-23.9, F-23.11–F-23.12)
Tetap
Nomor dan makna dipertahankan

16. Lampiran Spesifikasi Kalkulasi & Rekonsiliasi Keuangan (Q7)
Lampiran ini menetapkan aturan deterministik untuk seluruh perhitungan keuangan, rekonsiliasi offline, potongan gaji, dan konkurensi agar tidak terjadi ambiguitas saat implementasi maupun audit.

16.1 Alokasi Pembayaran Parsial (Waterfall & Faktur Gabungan `F-9.11`)
• Pada pembayaran parsial tanpa alokasi eksplisit, sistem menerapkan aturan **waterfall** secara deterministik:
  1. Denda keterlambatan yang sudah terakruasi pada tagihan tertua (bila kebijakan yayasan memilih prioritas pelunasan denda terlebih dahulu; default: pokok iuran wajib tertua lebih dulu atau denda lebih dulu dapat dipilih di pengaturan yayasan dan dicatat pada faktur).
  2. Pokok **iuran wajib** dengan tanggal jatuh tempo paling awal (*oldest-due-first*).
  3. Pokok **iuran wajib** periode berjalan.
  4. Pokok **iuran sukarela/tambahan** (termasuk denda perpustakaan `F-31.3` dan pembebanan toko `F-16.5`) berdasarkan jatuh tempo paling awal.
• Pada **faktur gabungan lintas lembaga (`F-9.11`)**, wali atau bendahara dapat memilih alokasi eksplisit per item lembaga saat membayar sebagian. Jika tidak ada alokasi eksplisit, sistem menerapkan urutan *waterfall* yang sama dengan pemecah seri (*tie-breaker*) deterministik berdasarkan urutan tanggal terbit dan nomor seri tagihan.

16.2 Akruasi Denda Keterlambatan (`F-9.3`)
• Keterlambatan dihitung berdasarkan **hari kalender** setelah melewati `tanggal_jatuh_tempo + masa_tenggang (grace_period)` (default `grace_period = 0` hari, dapat diatur per yayasan/lembaga).
• Akruasi denda harian (nominal tetap per hari) **hanya berjalan ketika status tagihan belum `Lunas`** (`Unpaid` atau `Partially Paid`).
• Akruasi berhenti otomatis saat (a) total akumulasi denda mencapai **batas maksimal denda** yang ditetapkan yayasan, atau (b) tagihan mencapai status **`Lunas`**.
• Tanggal pemotongan akruasi denda mengikuti **tanggal transaksi pembayaran yang terverifikasi** oleh Bendahara (bukan tanggal input administrasi yang tertunda), sehingga wali tidak dirugikan bila verifikasi manual tertunda.

16.3 Presedensi Diskon, Keringanan, & Beasiswa Bertumpuk (`F-9.2`, `F-9.13`)
• Ketika seorang siswa berhak atas lebih dari satu keringanan (misal beasiswa yatim + diskon saudara + diskon pendaftaran ganda), perhitungan diterapkan berurutan secara deterministik:
  1. **Tarif dasar** sesuai jenjang/tingkat/jurusan.
  2. **Keringanan berbasis persentase** (misal beasiswa persen) dihitung terhadap tarif dasar; jika terdapat lebih dari satu diskon persen, seluruh persentase dijumlahkan terlebih dahulu (bukan majemuk) kecuali diatur sebaliknya oleh kebijakan yayasan.
  3. **Keringanan berbasis nominal tetap** (misal diskon saudara/anak pegawai) dikurangkan setelah diskon persentase.
• **Batas Maksimum (*Cap*) 100%**: total gabungan seluruh diskon dan beasiswa dibatasi maksimal **100% dari tarif dasar**. Nilai tagihan akhir minimal adalah **`Rp 0`** (tidak pernah bernilai negatif dan tidak otomatis berubah menjadi saldo kredit/refund).

16.4 Rekonsiliasi Dompet Uang Saku Offline Over-Limit (`F-21.6`)
• Selama perangkat kasir offline, sistem membatasi debit dompet pada `saldo_terakhir_tersinkron - batas_aman`.
• Apabila transaksi offline simultan di lebih dari satu kasir mengakibatkan total debit pasca-sinkronisasi melebihi saldo aktual santri (*over-limit*), sistem **tidak pernah membuang atau membatalkan transaksi secara diam-diam (*never silent drop*)**.
• Sistem wajib: (1) mencatat seluruh transaksi kasir secara penuh pada ledger dana amanah, (2) mencatat selisih kekurangan sebagai **piutang sementara uang saku** (*over-limit receivable*), (3) membekukan sementara transaksi debit dompet berikutnya sampai top up menutup selisih, dan (4) menerbitkan **alert rekonsiliasi** ke Bendahara dan notifikasi ke Wali.

16.5 Rekonsiliasi Stok Negatif Pasca-Sinkronisasi POS (`F-21.5`)
• Transaksi penjualan tunai offline tetap diterima dan dicatat utuh saat perangkat kembali online agar pembukuan kas fisik cocok dengan struk yang sudah tercetak.
• Jika pengurangan stok pasca-sinkronisasi menyebabkan saldo stok cabang bernilai **`< 0`**, sistem tidak menolak transaksi, melainkan menandai item produk dengan **`Alert Stok Negatif`** dan mewajibkan Manajer Cabang atau Petugas Gudang menindaklanjutinya melalui penyesuaian stok / opname (`F-16.3`) yang tercatat di audit log.

16.6 Batas Potongan Kasbon pada Penggajian (`F-22.6`, `F-9.14`)
• Pemotongan cicilan kasbon otomatis pada siklus penggajian (`F-22`) mematuhi **batas maksimum potongan (*net pay floor*)** yang dikonfigurasi yayasan (default maksimal **30%** dari gaji bersih sebelum kasbon, dan gaji bersih yang diterima pegawai tidak boleh **`< Rp 0`**).
• Apabila cicilan kasbon jatuh tempo melebihi plafon potongan periode berjalan, sistem hanya memotong sebesar plafon yang diizinkan, mencatat selisihnya secara transparan di slip gaji, dan menggeser sisa cicilan ke jadwal periode berikutnya tanpa mengubah total pokok utang kasbon.

16.7 Aturan Konkurensi Kritis (Kuota, Pembayaran, & Penomoran)
• **Kuota PPDB (`F-23.6`, `F-23.10`)**: pengecekan dan pengurangan sisa kuota per jurusan/lembaga wajib dijalankan dalam satu transaksi database atomik menggunakan penguncian baris pesimis (`SELECT ... FOR UPDATE`) agar kuota tidak pernah terlampaui pada keputusan paralel.
• **Verifikasi Pembayaran (`F-9.4`, `F-23.4`)**: setiap verifikasi bukti transfer atau pencatatan pembayaran wajib **idempoten** (menggunakan `idempotency_key` di PostgreSQL + penguncian baris tagihan) untuk mencegah *double-credit* maupun penerbitan dua kuitansi untuk satu bukti yang sama.
• **Penomoran Berurutan (*Sequential Numbering*)**: nomor kuitansi (`F-9.5`, `F-23.5`), nomor surat (`F-29.1`, `F-29.4`), surat keterangan (`F-4.13`), sertifikat prestasi (`F-5.11`), ijazah (`F-19.15`), dan NIY (`F-18.2`) wajib dihasilkan menggunakan generator sekuens atomik per `(foundation_id, institution_id, doc_type, year)` di PostgreSQL agar 100% unik dan bebas duplikasi di bawah konkurensi tinggi.
