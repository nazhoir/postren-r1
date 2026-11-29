Acceptance Criteria
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.1
Tanggal: 29 November 2026
Status: Approved — 28 Nov 2026 (revisi v1.1 — 29 Nov 2026, konsolidasi keputusan Q1–Q14)
Referensi: [PRD](../requirement-analysis/1%20PRD.md), [User Stories](../requirement-analysis/2%20User%20Stories.md), [Use Case](../requirement-analysis/3%20Use%20Case.md)
Document ID: AC-001
Owner: QA Lead
Last Updated: 29 November 2026
Objective: Menyediakan kriteria penerimaan fungsional dan non-fungsional (NFR) yang terukur, cakupan 100% R1, serta matriks traceability akurat untuk seluruh 304 F-code PRD
Assumptions: Story R2–R7 bersifat representatif; seluruh F-code R1 memiliki story dan AC terukur; F-code R2–R7 tanpa story ditandai Deferred di Lampiran B
Open Questions: Baseline KPI absolut dan validasi persona belum tersedia
Dependencies: PRD, User Stories, Use Case
Change History:
- v1.0, 28 November 2026, dokumen awal dari PRD v1.0
- v1.1, 29 November 2026, perbaikan `AC-01-03-01` (scoped deny-overrides), `AC-01-03-05` (2 dasar hukum UU PDP + Pasal 46 3×24 jam), `AC-01-03-06` (lockout 15 menit), `AC-01-03-07` (restore khusus Super Admin/Ops + RPO/RTO), penuntasan 100% AC R1, penambahan `AC-NFR-01..08`, penyelarasan PPDB/keuangan/offline (Q3/Q6/Q7), dan regenerasi Lampiran B dengan exact token matching untuk 304/304 F-code

Format: Given (kondisi awal) – When (tindakan) – Then (hasil). Setiap AC merujuk ID story dan kode requirement PRD.

Epic 1 — Fondasi & Tata Kelola (R1/R6)
US-01-01 — Ref F-1.1–F-1.6, F-2.7–F-2.9
• AC-01-01-01 Given Admin/Pengurus Yayasan memiliki hak, When ia membuat lembaga dan jabatan "Wakil Kepala Bidang Kurikulum" di bawah "Kepala Lembaga", Then sistem menyimpan lembaga dan jabatan beserta induk, masa jabatan, dan ruang lingkupnya (`F-1.1`, `F-2.7`).
• AC-01-01-02 Given jabatan induk memiliki hak mengubah kurikulum, When jabatan anak dibuat tanpa override dan ditugaskan ke pegawai, Then jabatan anak mewarisi hak tersebut, riwayat masa jabatan tersimpan, dan perubahan tercatat di log (`F-2.8`, `F-2.9`).
• AC-01-01-03 Given Admin Yayasan membuat lembaga baru, When ia melengkapi profil lembaga (nama, jenis, NPSN/NSM, alamat, logo, kop surat, kepala lembaga) dan pengaturan mandiri (jenjang, kurikulum, tahun ajaran, skema biaya, jurusan), Then sistem menyimpan satu lembaga sebagai satu program/jenjang terpisah tanpa memengaruhi konfigurasi lembaga lain (`F-1.2`, `F-1.3`, `F-1.5`).
• AC-01-01-04 Given satu yayasan memiliki minimal dua lembaga aktif dan seorang guru bertugas di keduanya, When Admin Yayasan membuka dashboard konsolidasi, Then jumlah siswa, guru, kehadiran, keuangan, dan hasil PPDB tampil per lembaga, dan data dasar guru dipakai bersama lintas lembaga tanpa duplikasi entitas orang (`F-1.4`, `F-1.6`).

US-01-02 — Ref F-17.1–F-17.4
• AC-01-02-01 Given Super Admin Platform membuka portal (R6), When ia melihat daftar yayasan, Then ditampilkan status langganan, jumlah lembaga, siswa unik, dan tiket dukungan tanpa mengubah data operasional tenant secara langsung (`F-17.1–F-17.4`).
• AC-01-02-02 Given impersonasi terbatas digunakan oleh Super Admin Platform, When sesi berakhir, Then seluruh aktivitas tercatat pada audit log dengan actor, alasan, dan waktu UTC (`F-17.4`).

US-01-03 — Ref F-13.1–F-13.5, F-13.8–F-13.10, F-17.5–F-17.6
• AC-01-03-01 Given seorang pengguna memiliki base role `teacher` dengan penugasan mengajar Mapel Matematika (`allow grade:write` pada `scope: Mapel Matematika`) sekaligus memegang jabatan Wali Kelas 7A (`deny grade:write` pada `scope: Rombel 7A` untuk mapel lain), When ia mengedit nilai Mapel Matematika miliknya, Then akses **diizinkan**; namun When ia mencoba mengedit nilai Mapel Bahasa Indonesia di Rombel 7A yang bukan diampunya, Then akses **ditolak (HTTP 403)** karena aturan *scoped deny-overrides* berlaku pada cakupan tersebut (`F-2.9`, `F-13.8`).
• AC-01-03-01b Given dua jabatan sama-sama memberikan `allow` melihat rapor pada cakupan berbeda (`Lembaga` vs `Rombel`, mengikuti hierarki `Yayasan > Lembaga > Jurusan > Rombel > Mapel > Asrama > Toko > Self`), When pengguna mengakses rapor dalam konteks jabatan aktif tanpa penugasan lain, Then sistem membatasi tampilan pada cakupan paling sempit (`Rombel`) (`F-2.9`, `F-13.8`).
• AC-01-03-02 Given wali memberikan consent granular opt-in untuk publikasi foto anak, When consent dicabut, Then foto segera diblokir agar tidak lagi tampil di website/humas dan pencabutan tercatat di audit log (`F-13.9`).
• AC-01-03-03 Given pengguna Yayasan A dan Yayasan B berada di basis data yang sama, When pengguna Yayasan A mencoba mengakses data Yayasan B (termasuk dengan NIY identik), Then akses ditolak oleh PostgreSQL RLS (`0` baris bocor) dan percobaan tercatat di log isolasi tenant (`F-17.6`).
• AC-01-03-04 Given consent granular opt-in publikasi foto belum diberikan atau berstatus `Tolak`, When website atau direktori publik memuat profil siswa, Then foto dan atribut opsional siswa diblokir mutlak agar tidak ditampilkan (`F-13.9`).
• AC-01-03-05 Given data anak akan dimasukkan untuk keperluan layanan pendidikan, When admin menginput data tanpa mencatat *acknowledgment* pemberitahuan privasi (dasar hukum kontrak/kewajiban pendidikan), Then sistem menolak penyimpanan; dan When wali memilih `Tolak` atau `Dicabut` pada consent granular opt-in (foto/publikasi/integrasi opsional), Then pemrosesan opsional tersebut **diblokir mutlak** (tidak pernah meloloskan pemrosesan) dengan log audit lengkap (`F-13.9`).
• AC-01-03-05b Given permintaan hak subjek data (akses/koreksi/penghapusan-anonimisasi lintas tabel termasuk revokasi sesi/akun/token/portabilitas) atau insiden kebocoran data tercatat, When operator/sistem menanganinya, Then tenggat SLA pemenuhan dan notifikasi tertulis (UU PDP Pasal 46) maksimal **3×24 jam**, serta Data Pribadi Spesifik kesehatan UKS (`F-14.7`) dan konseling (`F-4.5`) hanya dapat diakses jabatan berwenang dengan audit log setiap pembacaan (`F-13.9`).
• AC-01-03-06 Given pengguna gagal login atau gagal klaim akun **5 kali berturut-turut**, When percobaan ke-6 dilakukan, Then akun/identitas terkunci selama **15 menit** (*lockout*), sistem menampilkan pesan kegagalan umum tanpa menyebut field yang salah, percobaan tercatat di log, dan pemulihan mendukung OTP email/WhatsApp serta 2FA opsional (`F-13.1`, `F-18.7–F-18.9`).
• AC-01-03-07 Given backup harian otomatis `pg_dump` terenkripsi tersimpan di S3/R2 (R1: **RPO ≤ 24 jam, RTO ≤ 4 jam**; R3: WAL PITR **RPO ≤ 15 menit**), When **Super Admin Platform / Platform Ops** menjalankan prosedur pemulihan, Then data pulih dalam batas RTO ≤ 4 jam dengan isolasi tenant utuh dan log pemulihan tercatat; permintaan restore oleh peran non-platform (Admin Yayasan/Lembaga) ditolak (`F-13.4`).
• AC-01-03-08 Given jadwal retensi per kategori data terpenuhi (misal pendaftar PPDB tidak diterima > 1 tahun), When sistem menjalankan pekerjaan cleanup/anonimisasi, Then data dihapus atau dianonimkan secara konsisten lintas tabel terkait sesuai `F-13.10`, salinan backup mengikuti siklus rotasi, dan log penghapusan tersedia (`F-13.10`).
• AC-01-03-09 Given riwayat orang sudah memiliki entri, When admin melakukan koreksi, Then entri lama tetap tersimpan sebagai jejak revisi append-only dengan actor dan waktu UTC (`F-13.3`, `F-19.11`).
• AC-01-03-10 Given Admin Yayasan mengubah izin RBAC modul atau pengguna mengubah data sensitif (nilai/keuangan/jabatan), When perubahan disimpan, Then entri audit log append-only tercatat otomatis (actor, waktu UTC, aksi, entitas, sebelum/sesudah) dan tidak dapat diubah/dihapus oleh role DB aplikasi (`F-13.2`, `F-13.3`).
• AC-01-03-11 Given Admin Lembaga mengunggah berkas impor massal Excel/CSV dengan 2 baris tidak valid dari 50 baris, When sistem memproses impor/ekspor, Then baris valid diproses sesuai aturan atau dilaporkan jelas per nomor baris yang gagal tanpa crash; serta subdomain unik per yayasan aktif sejak R1 (custom domain di R7) dengan branding logo/warna terisolasi per yayasan (`F-13.5`, `F-17.5`).

Epic 2 — Akademik & Penilaian (R2/R3)
US-02-01 — Ref F-5.3, F-8.8, F-8.9
• AC-02-01-01 Given guru berada dalam kondisi offline (R2), When ia menginput nilai mapel yang diampunya, Then data masuk antrean lokal terenkripsi dan tersinkron saat online tanpa menimpa data lain (`F-5.3`, `F-21.4`).
• AC-02-01-02 Given jurnal mengajar dibuka, When guru mengunggah lampiran RPP, Then berkas tertaut ke mapel dan tanggal mengajar; RPP tidak diwajibkan bisa diinput offline (`F-8.8`, `F-8.9`).

US-02-02 — Ref F-3.10
• AC-02-02-01 Given kurikulum Merdeka atau KMA aktif, When kepala memetakan CP/TP ke mapel dan penilaian, Then ketercapaian per siswa tampil di rekap (`F-3.10`).
• AC-02-02-02 Given siswa pindah lembaga dalam yayasan yang sama, When data dipindahkan, Then pemetaan capaian kurikulum ikut terwariskan (`F-3.10`).

US-02-03 — Ref F-6.5, F-5.12
• AC-02-03-01 Given rapor sudah disetujui kepala lembaga, When rapor diterbitkan, Then wali dapat menerima rapor PDF/email beserta ringkasan prestasi/poin di R2 dan melihatnya langsung di Portal Wali mulai R3 (`F-6.5`, `F-5.12`).
• AC-02-03-02 Given leaderboard dimatikan yayasan demi privasi, When wali melihat ringkasan poin, Then hanya total poin yang tampil tanpa peringkat (`F-5.12`).
• AC-02-03-03 Given rapor belum disetujui kepala lembaga, When rapor diminta/diakses wali, Then rapor tidak dikirim dan tidak ditampilkan di portal (`F-6.5`).

Epic 3 — Siswa, Wali & PPDB/PSB (R2/R5)
US-03-01 — Ref F-23.1, F-23.2
• AC-03-01-01 Given pendaftar belum punya akun, When ia mengisi form publik PPDB dengan mencentang `consent` dan melampirkan `captcha_token` (Turnstile) valid, Then data tersimpan dan link unik ber-token kriptografis ≥128-bit (`X-Link-Token` / `Referrer-Policy: no-referrer`) diterbitkan; form tanpa `consent` atau CAPTCHA valid ditolak (`F-23.1`, `F-23.2`).
• AC-03-01-02 Given pendaftar mengakses link unik untuk mengecek status, When ia memasukkan tanggal lahir yang cocok dalam masa berlaku 60 hari, Then status tampil; bila tanggal lahir tidak cocok atau link melewati 60 hari, akses ditolak dengan pesan jelas dan admin dapat memperpanjang/menerbitkan ulang token (`F-23.2`).

US-03-02 — Ref F-23.3–F-23.6
• AC-03-02-01 Given gelombang seleksi bertes aktif (R2), When admin menginput manual atau mengimpor (Excel/CSV) skor tes eksternal dan catatan wawancara, Then sistem menghitung nilai gabungan otomatis sesuai bobot lembaga dan admin dapat meng-override dengan alasan tercatat (tanpa mesin kuis online) (`F-23.3`).
• AC-03-02-02 Given berkas valid, Biaya Pendaftaran (tahap 1) lunas/0, dan kuota jurusan masih tersedia (terkunci atomik), When sistem mengevaluasi gelombang non-tes ATAU pendaftar lulus ambang batas tes/wawancara, Then status berubah `Diterima` otomatis dengan log actor; bila kuota penuh, penerimaan otomatis ditahan dan peringatan ditampilkan (`F-23.4`, `F-23.6`).
• AC-03-02-03 Given admin meng-override hasil menjadi `Ditolak`, When status disimpan, Then alasan wajib tercatat di log dan pendaftar melihat status serta alasan umum lewat link unik (`F-23.6`).
• AC-03-02-04 Given tarif Biaya Pendaftaran (atau Biaya Daftar Ulang) ditetapkan `0`, When pendaftar menyelesaikan tahap tersebut, Then tidak diminta unggah bukti transfer, kuitansi bernomor sekuens atomik `F-23.5` langsung terbit, dan status pembayaran tahap tersebut lunas otomatis (`F-23.4`, `F-23.5`).

US-03-03 — Ref F-23.8, F-23.10, F-23.11, F-23.12
• AC-03-03-01 Given status pendaftar `Diterima`, When pendaftar mengonfirmasi daftar ulang via link unik dan melunasi Biaya Daftar Ulang (tahap 2, bila > 0), Then data diri tidak diminta ulang kecuali field yang belum lengkap dan transisi status `F-23.11` tercatat beserta actor dan waktu UTC (`F-23.8`, `F-23.11`).
• AC-03-03-02 Given penempatan dibuat, When sistem mengusulkan rombel, Then usulan mengikuti jurusan terpilih dan sisa kuota atomik, lalu admin mengunci keputusan (`F-23.10`).
• AC-03-03-03 Given lembaga berasrama mencatat check-in santri baru 4 hari setelah daftar ulang, When petugas mencatat, Then status tetap tersimpan dan ditandai terlambat (untuk lembaga non-asrama check-in bersifat opsional; di R2 dicatat sebagai status administratif sementara dan penautan penuh ke kamar/hunian `F-14.11` aktif di R5) (`F-23.12`).

Epic 4 — Keuangan & Donasi (R3)
US-04-01 — Ref F-9.3, F-9.4
• AC-04-01-01 Given bendahara membuat tagihan dengan 3 termin cicilan dan keringanan/beasiswa bertumpuk, When sistem menjadwalkan tagihan, Then termin tampil tanpa bunga, urutan diskon mengikuti Lampiran 16.3 dengan batas maksimum (*cap*) **100%** (tagihan akhir ≥ Rp 0), dan pembayaran parsial tanpa alokasi eksplisit dialokasikan dengan aturan **waterfall** tertua/wajib lebih dulu (`F-9.3`, `F-9.4`).
• AC-04-01-02 Given tagihan melewati tanggal jatuh tempo + *grace period*, When sistem menghitung denda keterlambatan harian, Then denda dihitung berdasarkan **hari kalender** hanya selama tagihan belum `Lunas`, berhenti pada tanggal pembayaran terverifikasi atau saat mencapai batas maksimal yayasan, dan verifikasi bendahara bersifat idempoten (`F-9.3`, `F-9.4`).

US-04-02 — Ref F-9.11, F-9.12
• AC-04-02-01 Given wali memiliki anak di dua lembaga, When ia membuka tagihan, Then satu faktur gabungan dengan rincian per lembaga dan opsi alokasi eksplisit (atau waterfall default) ditampilkan (`F-9.11`).
• AC-04-02-02 Given pembayaran lebih diajukan refund, When bendahara menyetujui, Then kuitansi pembatalan diterbitkan dan selisih dikembalikan dengan audit log (`F-9.12`).
• AC-04-02-03 Given pendaftar PPDB ditolak atau mundur, When pengembalian diproses, Then pada R2 tercatat sebagai catatan pengembalian manual (nominal, bukti transfer, log) dan mulai R3 terintegrasi penuh dengan alur refund & kuitansi pembatalan `F-9.12` (`F-9.12`, `F-23.11`).
• AC-04-02-04 Given beasiswa dicabut, When tagihan disusun ulang, Then keringanan dihapus dan selisih menjadi tagihan baru dengan alasan wajib tercatat (`F-9.12`).

US-04-03 — Ref F-24.1–F-24.5
• AC-04-03-01 Given donatur memberi zakat/infaq/sedekah, When admin mencatat penerimaan, Then kwitansi terbit dan dana dibukukan terpisah dari kas operasional lembaga (dana amanah) (`F-24.1–F-24.4`).
• AC-04-03-02 Given dana disalurkan ke mustahik, When bukti penyaluran diunggah, Then laporan penggunaan dana tersedia untuk audit (`F-24.5`).

Epic 5 — Asrama & Kesehatan (R2/R5)
US-05-01 — Ref F-14.4, F-14.10
• AC-05-01-01 Given santri mengajukan izin bermalam (R5), When musyrif menyetujui, Then petugas mencatat waktu keluar dan wali menerima notifikasi (`F-14.4`, `F-14.10`).
• AC-05-01-02 Given santri kembali ke asrama, When petugas mencatat waktu masuk, Then status izin berubah menjadi selesai dengan actor dan waktu UTC (`F-14.4`, `F-14.10`).

US-05-02 — Ref F-14.6, F-14.12
• AC-05-02-01 Given tamu datang, When satpam mengisi nama, keperluan, dan orang yang dikunjungi, Then waktu masuk-keluar tercatat tanpa persetujuan admin (`F-14.6`).
• AC-05-02-02 Given musyrif mencatat setoran hafalan (R5), When marhalah belum tercapai, Then penilaian mumtaz/jayyid tersimpan tanpa menaikkan marhalah otomatis (`F-14.12`).

US-05-03 — Ref F-14.7, F-14.14
• AC-05-03-01 Given petugas UKS mengisi alergi/riwayat kesehatan santri (Data Pribadi Spesifik, R2), When data disimpan, Then informasi hanya dapat diakses jabatan berwenang dengan audit log baca dan ringkasan rapor tetap menjaga privasi (`F-14.7`).
• AC-05-03-02 Given menu harian diubah (R5), When ada santri dengan diet/alergi khusus, Then sistem memberi peringatan kepada pengelola dapur asrama tanpa mengekspos rekam medis penuh (`F-14.14`).
• AC-05-03-03 Given kasus konseling dinyatakan selesai (R2), When petugas menutup kasus, Then poin yang sudah dikurangi tidak otomatis pulih; koreksi admin wajib beralasan dan tercatat (`F-4.5`, `F-14.7`).

Epic 6 — Komunikasi & Organisasi (R2/R5/R7)
US-06-01 — Ref F-27.1–F-27.4
• AC-06-01-01 Given admin lembaga mengubah halaman website, When belum ditinjau yayasan, Then perubahan berstatus menunggu tinjauan (`F-27.1–F-27.3`).
• AC-06-01-02 Given artikel blog disetujui, When dipublish, Then artikel muncul di website lembaga dan dapat dibagikan sebagai pengumuman (`F-27.4`).

US-06-02 — Ref F-7.1–F-7.6
• AC-06-02-01 Given kuota unit organisasi penuh (R2), When wali mendaftar mandiri, Then pendaftaran ditolak dengan pesan kuota penuh (`F-7.1–F-7.4`).
• AC-06-02-02 Given program kerja dan pengurus organisasi dibuat (R5), When realisasi diunggah, Then laporan menunggu persetujuan pembina atau kepala lembaga (`F-7.5`, `F-7.6`).

US-06-03 — Ref F-11.1, F-11.6
• AC-06-03-01 Given siaran darurat dibuat di R2, When dikirim, Then pesan eskalasi tersebar melalui **push notification dan email darurat** memakai kontak darurat `F-19.2` (SMS blast aktif mulai R7 bersama integrasi SMS gateway) (`F-11.1`, `F-11.6`).
• AC-06-03-02 Given pengumuman/agenda dibuat, When disimpan, Then konten tampil di portal dan website dari satu sumber konten (`F-11.1`).

Epic 7 — Identitas & Dokumen (R2/R3/R5)
US-07-01 — Ref F-26.1–F-26.5
• AC-07-01-01 Given kartu digital QR berisi NIY (R2), When dipindai petugas, Then absensi tercatat dan hak jabatan petugas divalidasi (`F-26.1–F-26.3`, `F-26.5`).
• AC-07-01-02 Given kartu hilang, When petugas memblokir UID, Then kartu tidak bisa dipakai lagi (termasuk transaksi uang saku & akses asrama di R5) dan notifikasi dikirim ke pemilik atau wali (`F-26.2`, `F-26.4`).

US-07-02 — Ref F-29.1–F-29.5
• AC-07-02-01 Given surat masuk dicatat (R3), When sistem membuat nomor, Then nomor unik dihasilkan secara atomik per jenis, lembaga, dan tahun (`F-29.1`).
• AC-07-02-02 Given surat didisposisikan ke dua jabatan, When satu jabatan selesai, Then status tindak lanjut menampilkan progres masing-masing (`F-29.2`, `F-29.3`).
• AC-07-02-03 Given disposisi ditolak, When surat dikembalikan, Then alasan tercatat dan setiap perubahan masuk log aktivitas `F-29.5` (`F-29.2`, `F-29.5`).

US-07-03 — Ref F-29.4, F-4.13, F-19.15
• AC-07-03-01 Given admin menerbitkan surat keterangan aktif/pindah (R3), When disetujui, Then nomor otomatis dari registri `F-29.4` dan QR verifikasi tercantum (`F-29.4`, `F-4.13`).
• AC-07-03-02 Given ijazah diterbitkan (R5), When diunduh, Then nomor menggunakan registri atomik yang sama dengan surat keterangan dan dapat diverifikasi via QR (`F-29.4`, `F-19.15`).
• AC-07-03-03 Given sertifikat prestasi dicetak, When diverifikasi, Then nomor otomatis per lembaga dan QR verifikasi F-6.5 terbaca valid (`F-29.4`).

Epic 8 — Operasional & Aset (R4/R5)
US-08-01 — Ref F-28.1–F-28.3, F-20.19
• AC-08-01-01 Given penugasan seminar dibuat untuk guru yang mengajar pada jam itu (R4), When sistem mendeteksi bentrok, Then peringatan dan usulan guru pengganti ditampilkan (`F-28.1–F-28.3`, `F-20.19`).
• AC-08-01-02 Given admin menunjuk pengganti, When tugas disimpan, Then jadwal dan absensi diperbarui dan kaitan honor tercatat (`F-20.19`).

US-08-02 — Ref F-30.1–F-30.4
• AC-08-02-01 Given barang inventaris dipinjam (R5), When atasan menyetujui, Then tanggal pengembalian dan kondisi awal tercatat (`F-30.1–F-30.3`).
• AC-08-02-02 Given barang dikembalikan rusak atau dilakukan opname, When petugas mencatat kondisi, Then catatan masuk riwayat mutasi tanpa denda otomatis (`F-30.2`, `F-30.4`).

US-08-03 — Ref F-31.1–F-31.3
• AC-08-03-01 Given buku dipinjam terlambat (R5), When sistem menghitung denda, Then tagihan siswa bertambah dan muncul di faktur gabungan (`F-31.2`, `F-31.3`).
• AC-08-03-02 Given eksemplar buku dipindah rak, When mutasi dicatat, Then lokasi barang di inventaris ikut berubah (`F-31.1`).

Epic 9 — Pelaporan, Prestasi & Integrasi (R2/R3/R7)
US-09-01 — Ref F-12.4, F-12.5
• AC-09-01-01 Given pimpinan membuka dashboard (R3), When data berubah, Then seluruh **5 metrik KPI** (kehadiran termasuk ekstrakurikuler/organisasi, tunggakan dan denda, penerimaan siswa PPDB/PSB, tren nilai, serta ringkasan poin prestasi/pelanggaran) diperbarui dalam satu tampilan dan dapat diekspor PDF/Excel (`F-12.4`).
• AC-09-01-02 Given laporan kustom disimpan di report builder, When dijadwalkan, Then laporan dikirim ke email pada periode yang ditentukan dan dapat diekspor (`F-12.5`).

US-09-02 — Ref F-5.8–F-5.11
• AC-09-02-01 Given prestasi disetujui (R2), When sistem menghitung poin, Then poin bertambah, log tercatat, dan sertifikat digital ber-QR diterbitkan (`F-5.8`, `F-5.9`, `F-5.11`).
• AC-09-02-02 Given pelanggaran disetujui, When poin dikurangi, Then total tidak jatuh di bawah batas minimum yayasan (`F-5.10`, `F-5.11`).
• AC-09-02-03 Given aturan tarif atau poin di lembaga kosong, When sistem menghitung, Then nilai diwarisi dari yayasan; nilai `0` diperlakukan sebagai nol eksplisit (`F-5.10`).
• AC-09-02-04 Given batas minimum poin diubah yayasan menjadi negatif, When poin dikurangi, Then sistem mengikuti batas baru dan perubahan aturan tercatat di log (`F-5.10`).

US-09-03 — Ref F-25.1–F-25.4
• AC-09-03-01 Given token API diterbitkan lewat konsol web terproteksi CSRF (R7), When pihak ketiga meminta data lewat `/api/v1/*`, Then hanya data sesuai hak jabatan yang dikembalikan (cookie sesi ditolak pada `/api/v1/*`) (`F-25.1`, `F-25.2`).
• AC-09-03-02 Given webhook gagal dikirim atau menargetkan IP privat/loopback/metadata, When sistem memprosesnya, Then target internal diblokir (anti-SSRF), kegagalan jaringan dicoba ulang dengan log retry, dan token dapat dicabut instan (`F-25.3`, `F-25.4`).
• AC-09-03-03 Given token Yayasan A digunakan untuk meminta data Yayasan B, When API menerima permintaan, Then respons ditolak (0 data bocor) dan percobaan tercatat di log (`F-25.1`, `F-25.4`).
• AC-09-03-04 Given token belum disetujui admin yayasan atau rate limit terlampaui, When pihak ketiga memanggil endpoint, Then akses ditolak dengan kode error HTTP standar (401/403/429) (`F-25.4`).

Epic 10 — SDM & Penggajian (R4/R6)
US-10-01 — Ref F-2.10, F-2.11
• AC-10-01-01 Given calon pegawai diterima (R4), When masa percobaan berakhir, Then status berubah menjadi pegawai tetap/kontrak aktif dan pengingat perpanjangan muncul (`F-2.10`).
• AC-10-01-02 Given penilaian kinerja guru/pegawai dibuat (R4), When disetujui, Then rating dan rencana pengembangan tersimpan di riwayat pegawai terpisah dari poin prestasi dan penggajian (`F-2.11`).

US-10-02 — Ref F-22.1–F-22.11, F-9.14
• AC-10-02-01 Given kasbon disetujui (R4), When penggajian R6 dihitung, Then potongan cicilan kasbon diterapkan otomatis sesuai **batas maksimum potongan (*net pay floor*, Lampiran 16.6)** sehingga gaji diterima tidak pernah `< Rp 0`, sisa cicilan yang melebihi plafon digeser ke periode berikutnya, dan saldo kasbon berkurang akurat (`F-22.1–F-22.11`, `F-9.14`).
• AC-10-02-02 Given jaminan pegawai diterima, When dicatat, Then pembukuannya terpisah dari kas operasional lembaga (`F-9.14`).

US-10-03 — Ref F-19.17, F-24.6
• AC-10-03-01 Given siswa lulus (status alumni R5), When modul keterlibatan alumni aktif di R6, Then alumni masuk direktori dan dapat diundang ke kegiatan/mentoring (`F-19.17`).
• AC-10-03-02 Given alumni memberi donasi, When dicatat, Then donasi masuk modul dana amanah 5.24 dan dapat dialokasikan untuk beasiswa donor (`F-24.6`).

Epic 11 — Fondasi Data Induk, Portal & Operasional Inti (R1/R2/R3/R4/R5)
US-11-01 — Ref F-10.1–F-10.6
• AC-11-01-01 Given wali memiliki anak di dua lembaga (Portal Wali aktif di R3), When ia login, Then semua anak, nilai, absensi, tagihan, dan hasil PPDB tampil dalam satu akun (`F-10.1–F-10.5`).
• AC-11-01-02 Given wali memilih iuran sukarela di awal periode, When disimpan, Then pilihan tercatat dan iuran tidak ditagih bila tidak dipilih (`F-10.6`).

US-11-02 — Ref F-15.1–F-15.9
• AC-11-02-01 Given siswa memiliki dompet uang saku (R5), When ia berbelanja di dua toko berbeda dalam satu yayasan, Then saldo tetap satu, pembukuan dana amanah terpisah dari kas lembaga, dan transaksi online ditolak bila saldo kurang (`F-15.1–F-15.5`, `F-15.7–F-15.9`).
• AC-11-02-02 Given saldo ditarik saat siswa keluar/lulus, When bendahara menyetujui, Then sisa saldo dikembalikan dan dompet dinonaktifkan dengan audit log (`F-15.6`).

US-11-03 — Ref F-16.1–F-16.19, F-21.5
• AC-11-03-01 Given kasir bekerja offline (R5), When transaksi tunai dibuat dan disinkronkan saat online, Then struk tercetak, transaksi diterima utuh, dan bila stok cabang menjadi `< 0` sistem menerbitkan **`Alert Stok Negatif`** untuk penyesuaian/opname oleh Manajer Cabang/Petugas Gudang (`F-16.1–F-16.19`, `F-21.5`).
• AC-11-03-02 Given pembayaran online memakai uang saku, When saldo kurang atau melampaui batas harian wali, Then transaksi ditolak (`F-16.5`, `F-16.18`).

US-11-04 — Ref F-18.1–F-18.10 (R1), F-18.11–F-18.24 (R2)
• AC-11-04-01 Given orang diinput atau diimpor (R1), When data tersimpan, Then NIY unik per yayasan dibuat otomatis dengan status belum diklaim dan admin dapat menerbitkan **kode aktivasi sekali pakai** (`F-18.1–F-18.4`).
• AC-11-04-02 Given pengguna belum mengklaim akun (R1), When ia menyelesaikan **Turnstile CAPTCHA** dan memasukkan **kode aktivasi sekali pakai (atau OTP email terdaftar) + NIK + tanggal lahir** yang cocok, Then NIY ditampilkan, kode aktivasi hangus, dan pengguna **wajib menetapkan/mengganti password pada login pertama** (`F-18.4`, `F-18.7`, `F-18.8`, `F-18.9`).
• AC-11-04-03 Given pengguna memiliki multi-peran atau multi-lembaga (R1), When ia login, Then ia dapat berpindah peran/lembaga dari satu akun, riwayat login/perangkat tercatat, dan bila akun dinonaktifkan oleh admin seluruh sesi aktif langsung dicabut pada permintaan berikutnya (`F-18.5`, `F-18.6`, `F-18.10`).
• AC-11-04-04 Given admin mengaktifkan Login Google dan menetapkan email resmi pegawai/guru/siswa (R2), When pengguna melakukan login Google pertama dengan email terverifikasi yang cocok dan domain diizinkan, Then akun aktif otomatis dan tertaut 1:1 ke NIY dengan log audit; email berbeda ditolak dengan pesan umum (`F-18.11–F-18.24`).

US-11-05 — Ref F-21.1–F-21.4, F-21.7–F-21.9 (R2), F-21.5–F-21.6 (R5)
• AC-11-05-01 Given perangkat offline terdaftar dengan penyimpanan lokal terenkripsi (R2 untuk absensi siswa & nilai; R5 untuk kasir POS & dompet — bukan R1), When data dicatat tanpa internet, Then antrean masuk dengan indikator `menunggu`, tersinkron otomatis saat online beserta pencatatan selisih waktu perangkat vs server UTC, dan menghormati batas maksimal hari offline (`F-21.1–F-21.3`, `F-21.7–F-21.9`).
• AC-11-05-02 Given konflik nilai terjadi saat sinkronisasi offline (R2), When perangkat kembali online, Then konflik ditandai untuk ditinjau dan tidak pernah ditimpa diam-diam (`F-21.4`).
• AC-11-05-03 Given dua kasir offline menerima debit dompet santri yang totalnya melebihi saldo aktual (*over-limit*, R5), When keduanya tersinkron, Then sistem **tidak pernah membuang transaksi diam-diam (*never silent drop*)**, melainkan mencatat selisih sebagai **piutang sementara uang saku**, membekukan debit lanjutan sampai top up, dan mengirim alert rekonsiliasi ke Bendahara & Wali (`F-21.6`).

US-11-06 — Ref F-8.1, F-8.3, F-8.6, F-8.7 (R2), F-8.2, F-8.4 (R4), F-8.5 (R5)
• AC-11-06-01 Given guru mencatat absensi siswa (R2), When status dipilih, Then sistem menyimpan hadir/sakit/izin/alpa/terlambat per tempat tugas, mengirim notifikasi ketidakhadiran ke wali, dan menyediakan rekap ekspor Excel/PDF (`F-8.1`, `F-8.3`, `F-8.6`, `F-8.7`).
• AC-11-06-02 Given pegawai melakukan check-in/out atau mengajukan izin/cuti (R4; mesin sidik jari R7) atau pembina mencatat absensi kegiatan asrama/organisasi (R5), When data disimpan, Then kehadiran dan status persetujuan izin tercatat akurat pada rekap masing-masing (`F-8.2`, `F-8.4`, `F-8.5`).

US-11-07 — Ref F-4.1–F-4.4, F-4.6–F-4.12, F-19.1–F-19.13 (R1)
• AC-11-07-01 Given Admin Lembaga mengelola data siswa dan wali di R1, When ia membuat/mengedit data induk siswa (NIK terenkripsi + blind index, data asrama opsional), data wali multi-anak, atau mengimpor massal Excel/CSV, Then sistem memvalidasi format, mendeteksi duplikat NIK lintas lembaga, dan menampilkan laporan baris gagal tanpa membatalkan baris valid (`F-4.1`, `F-4.2`, `F-4.3`, `F-4.4`).
• AC-11-07-02 Given seorang siswa terdaftar ganda di dua lembaga dalam satu yayasan (R1), When status/nilai di Lembaga A diubah atau siswa pindah dari Lembaga A, Then identitas NIY/NIK tetap satu (`F-4.6`), status akademik tiap lembaga tetap terpisah (`F-4.7`), relasi faktur gabungan (`F-4.8`) dan deteksi bentrok jadwal (`F-4.9`) terjaga, pindah lembaga menutup status lama sementara pendaftaran ganda membiarkan keduanya aktif (`F-4.10`), dompet melekat pada orang (`F-4.11`), dan siswa dihitung 1× sebagai siswa unik SaaS (`F-4.12`).
• AC-11-07-03 Given satu siswa memiliki beberapa wali dan satu wali memiliki beberapa anak (R1), When admin menetapkan relasi keluarga dengan peran (`wali utama`, `kontak darurat`, `penanggung biaya`) dan hak akses per wali, Then hubungan saudara terdeteksi dari KK/wali, tampilan saudara muncul di profil siswa, tagihan keluarga tertaut, dan pegawai-sebagai-wali terhubung pada akun yang sama (`F-19.1–F-19.7`).
• AC-11-07-04 Given siswa dan pegawai memiliki riwayat pendidikan (R1), When tahun ajaran ditutup, siswa pindah antar lembaga dalam yayasan, atau dokumen ijazah/rapor lama diunggah, Then riwayat internal/eksternal tercatat append-only (koreksi sebagai revisi ber-log), satu riwayat berkelanjutan dipertahankan lintas lembaga yayasan, dan riwayat pendidikan/sertifikasi pegawai tersimpan lengkap (`F-19.8–F-19.13`).

US-11-08 — Ref F-2.1–F-2.4, F-2.6, F-3.1–F-3.7, F-3.9 (R1)
• AC-11-08-01 Given Admin Lembaga mengelola data pegawai dan guru di R1, When ia menyimpan biodata induk (NIK/NUPTK/NPK/status kepegawaian), menempatkan pegawai ke satu/lebih lembaga, mengubah jabatan, menugaskan guru ke mapel-rombel-TA, dan mencatat beban jam mengajar per minggu, Then seluruh data dan riwayat mutasi tersimpan tanpa duplikasi orang (`F-2.1`, `F-2.2`, `F-2.3`, `F-2.4`, `F-2.6`).
• AC-11-08-02 Given Admin Lembaga menyiapkan struktur akademik lembaga di R1, When ia membuat jenjang, tingkat kelas, rombel (kapasitas, wali kelas, ruang), mata pelajaran (kelompok, KKM/KKTP, bobot jam), kurikulum, dan jurusan/peminatan opsional, Then seluruh entitas terisolasi per lembaga dan siap digunakan pada penempatan siswa (`F-3.1–F-3.5`, `F-3.9`).
• AC-11-08-03 Given tahun ajaran dan semester aktif di R1, When admin menempatkan siswa ke rombel sesuai kapasitas/jurusan, mencatat mutasi masuk/keluar, menutup periode, atau memproses kenaikan kelas/kelulusan, Then status rombel dan riwayat pendidikan siswa (`F-19.8`) diperbarui secara atomik dan tercatat di audit log (`F-3.6`, `F-3.7`).

Kriteria Penerimaan Non-Fungsional (NFR — Terukur, Q11 & Q13)
• AC-NFR-01 (Performa & Beban Pilot) Given lingkungan uji dengan populasi data pilot (≤ 5 yayasan, 5.000 siswa) dijalankan uji beban **200 CCU / 50 RPS**, When pengguna membuka halaman SSR utama pada profil jaringan 4G dan memanggil endpoint API, Then **SSR p75 < 3 detik**, **API p95 < 300 ms**, dan error rate 5xx < 0,5%.
• AC-NFR-02 (Ketersediaan & Health Check) Given layanan berjalan di produksi di belakang reverse proxy Caddy TLS 1.2+, When probe memeriksa `/healthz` dan `/readyz`, Then `/healthz` mengembalikan `200 OK` untuk liveness proses, `/readyz` memverifikasi koneksi PostgreSQL dalam ≤ 2 detik (`503` jika DB gagal), dan ketersediaan bulanan yang diukur melalui `/readyz` mencapai **≥ 99,5%**.
• AC-NFR-03 (Isolasi Multi-Tenant & RLS) Given minimal dua tenant aktif (Yayasan A dan Yayasan B) pada basis data yang sama, When uji integrasi otomatis menjalankan 100% skenario baca/tulis/hapus lintas `foundation_id` (web & API), Then **0 insiden kebocoran data lintas tenant** terjadi dan rute konsol platform khusus hanya dapat memakai DB role `postren_platform_admin` yang diaudit penuh.
• AC-NFR-04 (Keamanan Startup, Enkripsi & Anti-SSRF) Given aplikasi dijalankan pada `APP_ENV=production`, When secret wajib kosong atau berisi placeholder, Then aplikasi melakukan **fail-fast** saat startup; seluruh token sesi disimpan sebagai hash SHA-256, NIK/KK terenkripsi + tenant-scoped HMAC blind index (`pii_key_version`), password di-hash Argon2id/bcrypt, dan konfigurasi webhook menolak alamat IP privat/loopback/metadata (anti-SSRF).
• AC-NFR-05 (Backup, Restore, RPO & RTO) Given backup harian otomatis `pg_dump` terenkripsi ke object storage S3/R2 aktif, When Super Admin Platform / Platform Ops menjalankan uji drill pemulihan, Then basis data pulih dalam **RTO ≤ 4 jam** dengan **RPO ≤ 24 jam** pada R1 (dan **RPO ≤ 15 menit** melalui WAL PITR saat R3 keuangan aktif), tanpa kebocoran data antar-tenant.
• AC-NFR-06 (Aksesibilitas WCAG 2.1 AA) Given seluruh layar web `templ` R1 diaudit otomatis (`axe-core`/Playwright) dan uji navigasi keyboard manual pada viewport 375px, 768px, dan 1440px, Then terdapat **0 pelanggaran Critical/Serious WCAG 2.1 Level AA** (rasio kontras teks ≥ 4,5:1, komponen non-teks/indikator fokus ≥ 3:1, target sentuh mobile ≥ 44×44 px).
• AC-NFR-07 (Kompatibilitas Browser & Zona Waktu) Given alur E2E kritis dijalankan pada **Chrome, Firefox, Safari (iOS/macOS), dan Edge versi terkini**, When transaksi dibuat dari lembaga pada zona **WIB, WITA, dan WIT**, Then seluruh alur lulus tanpa cacat fungsional/tata letak, dan seluruh stempel waktu tersimpan dalam **UTC (`timestamptz`)** serta ditampilkan akurat sesuai zona waktu lembaga.
• AC-NFR-08 (Observabilitas, Logging & Alerting) Given permintaan normal dan error simulasi terjadi, When log aplikasi diperiksa, Then setiap baris berformat JSON terstruktur memuat `request_id` dan **0 kebocoran PII mentah** (NIK, KK, password, token), serta alert otomatis terpicu saat `/readyz` gagal, error 5xx melonjak, atau disk mendekati batas.

Lampiran A — Matriks Traceability (Story & NFR ke PRD, Use Case, AC, dan Rilis)
| F-code / NFR | Story | Use Case | AC | Rilis |
|---|---|---|---|---|
| F-1.1–F-1.6, F-2.7–F-2.9 | US-01-01 | UC-06 | AC-01-01-01/02/03/04 | R1 |
| F-17.1–F-17.4 | US-01-02 | UC-06 | AC-01-02-01/02 | R6 |
| F-13.1–F-13.5, F-13.8–F-13.10, F-17.5–F-17.6 | US-01-03 | UC-06 | AC-01-03-01/01b/02/03/04/05/05b/06/07/08/09/10/11 | R1 (custom domain F-17.5 R7) |
| F-5.3, F-8.8–F-8.9 | US-02-01 | UC-07 | AC-02-01-01/02 | R2 |
| F-3.10 | US-02-02 | UC-07 | AC-02-02-01/02 | R2 |
| F-6.5, F-5.12 | US-02-03 | UC-07, UC-13 | AC-02-03-01/02/03 | R2/R3 |
| F-23.1–F-23.2 | US-03-01 | UC-01 | AC-03-01-01/02 | R2 |
| F-23.3–F-23.6 | US-03-02 | UC-01 | AC-03-02-01/02/03/04 | R2 |
| F-23.8, F-23.10–F-23.12 | US-03-03 | UC-01 | AC-03-03-01/02/03 | R2/R5 |
| F-9.3–F-9.4 | US-04-01 | UC-03 | AC-04-01-01/02 | R3 |
| F-9.11–F-9.12 | US-04-02 | UC-03 | AC-04-02-01/02/03/04 | R3 |
| F-24.1–F-24.5 | US-04-03 | UC-03 | AC-04-03-01/02 | R3 |
| F-14.4, F-14.10 | US-05-01 | UC-04 | AC-05-01-01/02 | R5 |
| F-14.6, F-14.12 | US-05-02 | UC-04 | AC-05-02-01/02 | R5 |
| F-14.7, F-14.14 | US-05-03 | UC-04 | AC-05-03-01/02/03 | R2/R5 |
| F-27.1–F-27.4 | US-06-01 | UC-11 | AC-06-01-01/02 | R2 |
| F-7.1–F-7.6 | US-06-02 | UC-12 | AC-06-02-01/02 | R2/R5 |
| F-11.1, F-11.6 | US-06-03 | UC-11 | AC-06-03-01/02 | R2 (SMS blast R7) |
| F-26.1–F-26.5 | US-07-01 | UC-02 | AC-07-01-01/02 | R2/R5 |
| F-29.1–F-29.5 | US-07-02 | UC-05 | AC-07-02-01/02/03 | R3 |
| F-29.4, F-4.13, F-19.15 | US-07-03 | UC-05 | AC-07-03-01/02/03 | R3/R5 |
| F-28.1–F-28.3, F-20.19 | US-08-01 | UC-10 | AC-08-01-01/02 | R4 |
| F-30.1–F-30.4 | US-08-02 | UC-08 | AC-08-02-01/02 | R5 |
| F-31.1–F-31.3 | US-08-03 | UC-08 | AC-08-03-01/02 | R5 |
| F-12.4–F-12.5 | US-09-01 | UC-09 | AC-09-01-01/02 | R3 |
| F-5.8–F-5.11 | US-09-02 | UC-07 | AC-09-02-01/02/03/04 | R2 |
| F-25.1–F-25.4 | US-09-03 | UC-09 | AC-09-03-01/02/03/04 | R7 |
| F-2.10–F-2.11 | US-10-01 | UC-10 | AC-10-01-01/02 | R4 |
| F-22.1–F-22.11, F-9.14 | US-10-02 | UC-10 | AC-10-02-01/02 | R6 (kasbon R4) |
| F-19.17, F-24.6 | US-10-03 | UC-03 | AC-10-03-01/02 | R6 (donasi R3) |
| F-10.1–F-10.6 | US-11-01 | UC-13 | AC-11-01-01/02 | R3 |
| F-15.1–F-15.9 | US-11-02 | UC-08 | AC-11-02-01/02 | R5 |
| F-16.1–F-16.19, F-21.5 | US-11-03 | UC-08 | AC-11-03-01/02 | R5 |
| F-18.1–F-18.24 | US-11-04 | UC-06 | AC-11-04-01/02/03/04 | R1 (F-18.1–10) / R2 (F-18.11–24) |
| F-21.1–F-21.9 | US-11-05 | UC-14 | AC-11-05-01/02/03 | R2 (F-21.1–4,7–9) / R5 (F-21.5–6) |
| F-8.1–F-8.7 | US-11-06 | UC-02 | AC-11-06-01/02 | R2/R4/R5 (hardware R7) |
| F-4.1–F-4.4, F-4.6–F-4.12, F-19.1–F-19.13 | US-11-07 | UC-06 | AC-11-07-01/02/03/04 | R1 |
| F-2.1–F-2.4, F-2.6, F-3.1–F-3.7, F-3.9 | US-11-08 | UC-06 | AC-11-08-01/02/03 | R1 |
| NFR §6 (Performa, SLA, RLS, Keamanan, Backup, WCAG, Browser/TZ, Observabilitas) | — (Cross-cutting NFR) | UC-01..UC-14 | AC-NFR-01..AC-NFR-08 | R1–R7 |
| Analitik prediktif (placeholder perencanaan R7, belum requirement aktif) | — | UC-09 | — | R7 |

Lampiran B — Matriks Traceability Terbalik (F-code ke Cakupan, Exact Token Match)

Total F-code unik: 304. Covered: 226. Deferred: 78. (Cakupan R1: 66/66 = 100%).

| F-code | Status | Catatan |
|---|---|---|
| F-1.1 | Covered | US-01-01 (AC-01-01-01/02/03/04) |
| F-1.2 | Covered | US-01-01 (AC-01-01-01/02/03/04) |
| F-1.3 | Covered | US-01-01 (AC-01-01-01/02/03/04) |
| F-1.4 | Covered | US-01-01 (AC-01-01-01/02/03/04) |
| F-1.5 | Covered | US-01-01 (AC-01-01-01/02/03/04) |
| F-1.6 | Covered | US-01-01 (AC-01-01-01/02/03/04) |
| F-2.1 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-2.2 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-2.3 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-2.4 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-2.5 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-2.6 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-2.7 | Covered | US-01-01 (AC-01-01-01/02/03/04) |
| F-2.8 | Covered | US-01-01 (AC-01-01-01/02/03/04) |
| F-2.9 | Covered | US-01-01 (AC-01-01-01/02/03/04) |
| F-2.10 | Covered | US-10-01 (AC-10-01-01/02) |
| F-2.11 | Covered | US-10-01 (AC-10-01-01/02) |
| F-3.1 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-3.2 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-3.3 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-3.4 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-3.5 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-3.6 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-3.7 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-3.8 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-3.9 | Covered | US-11-08 (AC-11-08-01/02/03) |
| F-3.10 | Covered | US-02-02 (AC-02-02-01/02) |
| F-4.1 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-4.2 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-4.3 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-4.4 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-4.5 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-4.6 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-4.7 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-4.8 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-4.9 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-4.10 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-4.11 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-4.12 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-4.13 | Covered | US-07-03 (AC-07-03-01/02/03) |
| F-5.1 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-5.2 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-5.3 | Covered | US-02-01 (AC-02-01-01/02) |
| F-5.4 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-5.5 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-5.6 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-5.7 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-5.8 | Covered | US-09-02 (AC-09-02-01/02/03/04) |
| F-5.9 | Covered | US-09-02 (AC-09-02-01/02/03/04) |
| F-5.10 | Covered | US-09-02 (AC-09-02-01/02/03/04) |
| F-5.11 | Covered | US-09-02 (AC-09-02-01/02/03/04) |
| F-5.12 | Covered | US-02-03 (AC-02-03-01/02/03) |
| F-6.1 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-6.2 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-6.3 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-6.4 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-6.5 | Covered | US-02-03 (AC-02-03-01/02/03) |
| F-6.6 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-7.1 | Covered | US-06-02 (AC-06-02-01/02) |
| F-7.2 | Covered | US-06-02 (AC-06-02-01/02) |
| F-7.3 | Covered | US-06-02 (AC-06-02-01/02) |
| F-7.4 | Covered | US-06-02 (AC-06-02-01/02) |
| F-7.5 | Covered | US-06-02 (AC-06-02-01/02) |
| F-7.6 | Covered | US-06-02 (AC-06-02-01/02) |
| F-7.7 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-7.8 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-7.9 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-7.10 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-8.1 | Covered | US-11-06 (AC-11-06-01/02) |
| F-8.2 | Covered | US-11-06 (AC-11-06-01/02) |
| F-8.3 | Covered | US-11-06 (AC-11-06-01/02) |
| F-8.4 | Covered | US-11-06 (AC-11-06-01/02) |
| F-8.5 | Covered | US-11-06 (AC-11-06-01/02) |
| F-8.6 | Covered | US-11-06 (AC-11-06-01/02) |
| F-8.7 | Covered | US-11-06 (AC-11-06-01/02) |
| F-8.8 | Covered | US-02-01 (AC-02-01-01/02) |
| F-8.9 | Covered | US-02-01 (AC-02-01-01/02) |
| F-9.1 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-9.2 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-9.3 | Covered | US-04-01 (AC-04-01-01/02) |
| F-9.4 | Covered | US-04-01 (AC-04-01-01/02) |
| F-9.5 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-9.6 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-9.7 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-9.8 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-9.9 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-9.10 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-9.11 | Covered | US-04-02 (AC-04-02-01/02/03/04) |
| F-9.12 | Covered | US-04-02 (AC-04-02-01/02/03/04) |
| F-9.13 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-9.14 | Covered | US-10-02 (AC-10-02-01/02) |
| F-10.1 | Covered | US-11-01 (AC-11-01-01/02) |
| F-10.2 | Covered | US-11-01 (AC-11-01-01/02) |
| F-10.3 | Covered | US-11-01 (AC-11-01-01/02) |
| F-10.4 | Covered | US-11-01 (AC-11-01-01/02) |
| F-10.5 | Covered | US-11-01 (AC-11-01-01/02) |
| F-10.6 | Covered | US-11-01 (AC-11-01-01/02) |
| F-11.1 | Covered | US-06-03 (AC-06-03-01/02) |
| F-11.2 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-11.3 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-11.4 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-11.5 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-11.6 | Covered | US-06-03 (AC-06-03-01/02) |
| F-12.1 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-12.2 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-12.3 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-12.4 | Covered | US-09-01 (AC-09-01-01/02) |
| F-12.5 | Covered | US-09-01 (AC-09-01-01/02) |
| F-13.1 | Covered | US-01-03 (AC-01-03-01/01b/02/03/04/05/05b/06/07/08/09/10/11) |
| F-13.2 | Covered | US-01-03 (AC-01-03-01/01b/02/03/04/05/05b/06/07/08/09/10/11) |
| F-13.3 | Covered | US-01-03 (AC-01-03-01/01b/02/03/04/05/05b/06/07/08/09/10/11) |
| F-13.4 | Covered | US-01-03 (AC-01-03-01/01b/02/03/04/05/05b/06/07/08/09/10/11) |
| F-13.5 | Covered | US-01-03 (AC-01-03-01/01b/02/03/04/05/05b/06/07/08/09/10/11) |
| F-13.6 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-13.7 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-13.8 | Covered | US-01-03 (AC-01-03-01/01b/02/03/04/05/05b/06/07/08/09/10/11) |
| F-13.9 | Covered | US-01-03 (AC-01-03-01/01b/02/03/04/05/05b/06/07/08/09/10/11) |
| F-13.10 | Covered | US-01-03 (AC-01-03-01/01b/02/03/04/05/05b/06/07/08/09/10/11) |
| F-14.1 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-14.2 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-14.3 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-14.4 | Covered | US-05-01 (AC-05-01-01/02) |
| F-14.5 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-14.6 | Covered | US-05-02 (AC-05-02-01/02) |
| F-14.7 | Covered | US-05-03 (AC-05-03-01/02/03) |
| F-14.8 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-14.9 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-14.10 | Covered | US-05-01 (AC-05-01-01/02) |
| F-14.11 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-14.12 | Covered | US-05-02 (AC-05-02-01/02) |
| F-14.13 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-14.14 | Covered | US-05-03 (AC-05-03-01/02/03) |
| F-14.15 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-15.1 | Covered | US-11-02 (AC-11-02-01/02) |
| F-15.2 | Covered | US-11-02 (AC-11-02-01/02) |
| F-15.3 | Covered | US-11-02 (AC-11-02-01/02) |
| F-15.4 | Covered | US-11-02 (AC-11-02-01/02) |
| F-15.5 | Covered | US-11-02 (AC-11-02-01/02) |
| F-15.6 | Covered | US-11-02 (AC-11-02-01/02) |
| F-15.7 | Covered | US-11-02 (AC-11-02-01/02) |
| F-15.8 | Covered | US-11-02 (AC-11-02-01/02) |
| F-15.9 | Covered | US-11-02 (AC-11-02-01/02) |
| F-16.1 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.2 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.3 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.4 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.5 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.6 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.7 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.8 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.9 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.10 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.11 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.12 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.13 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.14 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.15 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.16 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.17 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.18 | Covered | US-11-03 (AC-11-03-01/02) |
| F-16.19 | Covered | US-11-03 (AC-11-03-01/02) |
| F-17.1 | Covered | US-01-02 (AC-01-02-01/02) |
| F-17.2 | Covered | US-01-02 (AC-01-02-01/02) |
| F-17.3 | Covered | US-01-02 (AC-01-02-01/02) |
| F-17.4 | Covered | US-01-02 (AC-01-02-01/02) |
| F-17.5 | Covered | US-01-03 (AC-01-03-01/01b/02/03/04/05/05b/06/07/08/09/10/11) |
| F-17.6 | Covered | US-01-03 (AC-01-03-01/01b/02/03/04/05/05b/06/07/08/09/10/11) |
| F-17.7 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-17.8 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-17.9 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-17.10 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-17.11 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-18.1 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.2 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.3 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.4 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.5 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.6 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.7 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.8 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.9 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.10 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.11 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.12 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.13 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.14 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.15 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.16 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.17 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.18 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.19 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.20 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.21 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.22 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.23 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-18.24 | Covered | US-11-04 (AC-11-04-01/02/03/04) |
| F-19.1 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.2 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.3 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.4 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.5 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.6 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.7 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.8 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.9 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.10 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.11 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.12 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.13 | Covered | US-11-07 (AC-11-07-01/02/03/04) |
| F-19.14 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-19.15 | Covered | US-07-03 (AC-07-03-01/02/03) |
| F-19.16 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-19.17 | Covered | US-10-03 (AC-10-03-01/02) |
| F-20.1 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.2 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.3 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.4 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.5 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.6 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.7 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.8 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.9 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.10 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.11 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.12 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.13 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.14 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.15 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.16 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.17 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.18 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-20.19 | Covered | US-08-01 (AC-08-01-01/02) |
| F-21.1 | Covered | US-11-05 (AC-11-05-01/02/03) |
| F-21.2 | Covered | US-11-05 (AC-11-05-01/02/03) |
| F-21.3 | Covered | US-11-05 (AC-11-05-01/02/03) |
| F-21.4 | Covered | US-11-05 (AC-11-05-01/02/03) |
| F-21.5 | Covered | US-11-03 (AC-11-03-01/02), US-11-05 (AC-11-05-01/02/03) |
| F-21.6 | Covered | US-11-05 (AC-11-05-01/02/03) |
| F-21.7 | Covered | US-11-05 (AC-11-05-01/02/03) |
| F-21.8 | Covered | US-11-05 (AC-11-05-01/02/03) |
| F-21.9 | Covered | US-11-05 (AC-11-05-01/02/03) |
| F-22.1 | Covered | US-10-02 (AC-10-02-01/02) |
| F-22.2 | Covered | US-10-02 (AC-10-02-01/02) |
| F-22.3 | Covered | US-10-02 (AC-10-02-01/02) |
| F-22.4 | Covered | US-10-02 (AC-10-02-01/02) |
| F-22.5 | Covered | US-10-02 (AC-10-02-01/02) |
| F-22.6 | Covered | US-10-02 (AC-10-02-01/02) |
| F-22.7 | Covered | US-10-02 (AC-10-02-01/02) |
| F-22.8 | Covered | US-10-02 (AC-10-02-01/02) |
| F-22.9 | Covered | US-10-02 (AC-10-02-01/02) |
| F-22.10 | Covered | US-10-02 (AC-10-02-01/02) |
| F-22.11 | Covered | US-10-02 (AC-10-02-01/02) |
| F-23.1 | Covered | US-03-01 (AC-03-01-01/02) |
| F-23.2 | Covered | US-03-01 (AC-03-01-01/02) |
| F-23.3 | Covered | US-03-02 (AC-03-02-01/02/03/04) |
| F-23.4 | Covered | US-03-02 (AC-03-02-01/02/03/04) |
| F-23.5 | Covered | US-03-02 (AC-03-02-01/02/03/04) |
| F-23.6 | Covered | US-03-02 (AC-03-02-01/02/03/04) |
| F-23.7 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-23.8 | Covered | US-03-03 (AC-03-03-01/02/03) |
| F-23.9 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-23.10 | Covered | US-03-03 (AC-03-03-01/02/03) |
| F-23.11 | Covered | US-03-03 (AC-03-03-01/02/03) |
| F-23.12 | Covered | US-03-03 (AC-03-03-01/02/03) |
| F-24.1 | Covered | US-04-03 (AC-04-03-01/02) |
| F-24.2 | Covered | US-04-03 (AC-04-03-01/02) |
| F-24.3 | Covered | US-04-03 (AC-04-03-01/02) |
| F-24.4 | Covered | US-04-03 (AC-04-03-01/02) |
| F-24.5 | Covered | US-04-03 (AC-04-03-01/02) |
| F-24.6 | Covered | US-10-03 (AC-10-03-01/02) |
| F-25.1 | Covered | US-09-03 (AC-09-03-01/02/03/04) |
| F-25.2 | Covered | US-09-03 (AC-09-03-01/02/03/04) |
| F-25.3 | Covered | US-09-03 (AC-09-03-01/02/03/04) |
| F-25.4 | Covered | US-09-03 (AC-09-03-01/02/03/04) |
| F-26.1 | Covered | US-07-01 (AC-07-01-01/02) |
| F-26.2 | Covered | US-07-01 (AC-07-01-01/02) |
| F-26.3 | Covered | US-07-01 (AC-07-01-01/02) |
| F-26.4 | Covered | US-07-01 (AC-07-01-01/02) |
| F-26.5 | Covered | US-07-01 (AC-07-01-01/02) |
| F-27.1 | Covered | US-06-01 (AC-06-01-01/02) |
| F-27.2 | Covered | US-06-01 (AC-06-01-01/02) |
| F-27.3 | Covered | US-06-01 (AC-06-01-01/02) |
| F-27.4 | Covered | US-06-01 (AC-06-01-01/02) |
| F-27.5 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-27.6 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-27.7 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-28.1 | Covered | US-08-01 (AC-08-01-01/02) |
| F-28.2 | Covered | US-08-01 (AC-08-01-01/02) |
| F-28.3 | Covered | US-08-01 (AC-08-01-01/02) |
| F-28.4 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-29.1 | Covered | US-07-02 (AC-07-02-01/02/03) |
| F-29.2 | Covered | US-07-02 (AC-07-02-01/02/03) |
| F-29.3 | Covered | US-07-02 (AC-07-02-01/02/03) |
| F-29.4 | Covered | US-07-02 (AC-07-02-01/02/03), US-07-03 (AC-07-03-01/02/03) |
| F-29.5 | Covered | US-07-02 (AC-07-02-01/02/03) |
| F-30.1 | Covered | US-08-02 (AC-08-02-01/02) |
| F-30.2 | Covered | US-08-02 (AC-08-02-01/02) |
| F-30.3 | Covered | US-08-02 (AC-08-02-01/02) |
| F-30.4 | Covered | US-08-02 (AC-08-02-01/02) |
| F-30.5 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
| F-31.1 | Covered | US-08-03 (AC-08-03-01/02) |
| F-31.2 | Covered | US-08-03 (AC-08-03-01/02) |
| F-31.3 | Covered | US-08-03 (AC-08-03-01/02) |
| F-31.4 | Deferred | Belum ada story/AC (R2–R7); owner Product Owner |
