Product Vision
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.1
Tanggal: 29 November 2026
Status: Approved — 28 Nov 2026 (revisi v1.1 — 29 Nov 2026, konsolidasi keputusan Q1–Q14)
Referensi: [BRD](1%20BRD.md), [PRD](../requirement-analysis/1%20PRD.md)
Document ID: PV-001
Owner: Product Owner
Last Updated: 29 November 2026
Objective: Menetapkan arah, pasar, positioning, dan prinsip produk yang konsisten dengan BRD dan roadmap tunggal R1–R7
Assumptions: Beachhead dan segmentasi bersifat hipotetis, belum divalidasi riset
Open Questions: Target waktu absolut dan anggaran belum ditetapkan
Dependencies: BRD, PRD
Change History:
- v1.0, 28 November 2026, dokumen awal hasil konsolidasi discovery
- v1.1, 29 November 2026, penyelarasan penuh roadmap tunggal R1–R7 (F-2.11 di R4, F-4.13 di R3, Portal Wali di R3, Mode Offline di R2/R5, F-25.1 & custom domain di R7, check-in kamar PPDB di R5, penghapusan skema Fase 1–3)

1. Vision Statement
"Menjadi satu sistem operasional terpadu bagi yayasan pendidikan di Indonesia, sehingga setiap lembaga — dari PAUD hingga pesantren — dapat dikelola secara transparan, patuh data, dan siap berkembang tanpa meninggalkan akar komunitasnya."

2. Target Pasar
• Hipotesis beachhead, belum divalidasi: yayasan dengan satu sampai tiga lembaga (sekolah formal, madrasah, atau pesantren) yang saat ini memakai buku, Excel, dan aplikasi terpisah.
• Estimasi awal, asal dari PRD dan belum divalidasi: kurang dari 5 yayasan dan 5.000 siswa dalam 1–2 tahun pertama (target beban pilot 200 CCU / 50 RPS).
• Alasan segmen pilot, hipotesis: kebutuhan konsolidasi paling terasa ketika satu yayasan memiliki lebih dari satu lembaga, tetapi belum cukup besar untuk sistem enterprise. Validasi dilakukan saat pilot R1.
• Ekspansi: lembaga lain dalam yayasan yang sama, lalu yayasan baru lewat SaaS.
• Alternatif yang digantikan: buku absensi, spreadsheet tagihan, berkas surat fisik, dan website yang dikelola terpisah.

3. Positioning
Produk diposisikan sebagai "sistem operasional yayasan", bukan sekadar aplikasi absensi atau pembukuan. Nilai utamanya adalah menyatukan data lintas lembaga dalam satu tenant yang aman, dengan alur kerja yang bisa diatur sesuai jabatan dan kebijakan yayasan, serta mendukung mode offline pada titik operasional kritis (R2 untuk absensi siswa & input nilai; R5 untuk kasir toko & dompet batas aman).

4. Pembeda dan Rilis Pendukung
| Pembeda | Rilis pendukung |
|---|---|
| Multi-lembaga sekaligus multi-tenant, isolasi data (RLS), identitas dan subdomain per yayasan (custom domain di R7) | R1 / R7 |
| 5 base role kanonik RBAC dilengkapi jabatan berhierarki (`position_permission`) dengan cakupan eksplisit | R1 |
| Kepatuhan UU PDP sejak awal: 2 dasar hukum (kontrak pendidikan + consent granular opt-in), retensi, dan SOP insiden 3×24 jam | R1 |
| PPDB/PSB dua tahap pembayaran dengan impor skor tes eksternal sampai penempatan; check-in asrama terhubung kamar di R5 | R2 / R5 |
| Mode offline & sinkronisasi: absensi siswa dan input nilai (R2); kasir POS dan dompet batas aman (R5) | R2 / R5 |
| Keuangan lengkap: cicilan tanpa bunga, denda harian, refund, beasiswa, donasi, dan Portal Wali | R3 |
| Tata usaha, surat keterangan aktif/pindah (F-4.13), dan registri surat dengan nomor otomatis serta QR verifikasi | R3 |
| Kepegawaian terstruktur: absensi pegawai, izin/cuti, rekrutmen, kontrak, penilaian kinerja (F-2.11), kasbon, penugasan, guru pengganti | R4 |
| Asrama penuh: UKS/kesehatan dasar di R2; izin tiga alur, kunjungan, tahfidz, gizi, dan perbaikan fasilitas di R5 | R2 / R5 |
| Kartu anggota digital: kartu diterbitkan R2, transaksi uang saku dan akses asrama aktif R5 | R2 / R5 |
| Website, blog, pengumuman, dan agenda dalam satu sistem | R2 |
| Inventaris dan perpustakaan terintegrasi tagihan denda | R5 |
| API publik (F-25.1–F-25.4), webhook, custom domain (F-17.5/F-27.7), payment/WhatsApp/SMS gateway, mesin absensi, dan Dapodik/EMIS | R7 |

5. Prinsip Produk
• Satu sumber data untuk setiap orang (NIY), bukan duplikat per lembaga.
• Aturan dapat diatur yayasan/lembaga, bukan hardcode.
• Setiap perubahan penting tercatat di log append-only dan dapat ditelusuri.
• Data sensitif anak diproses minimal dengan pemisahan dasar hukum wajib pendidikan dan consent granular opt-in, hak subjek data, retensi jelas, serta notifikasi insiden 3×24 jam sesuai UU PDP.
• Fitur baru harus punya aktor, alur data, dan rilis tunggal (R1–R7) yang jelas.
• Antarmuka web responsif sederhana dan aksesibel (WCAG 2.1 AA) untuk guru senior dan wali.

6. Horizon Produk (Roadmap Tunggal R1–R7)
| Rilis | Fokus | Hasil yang diharapkan |
|---|---|---|
| R1 Fondasi & Pilot | Tenant & RLS, lembaga, NIY & klaim aman, 5 base role + jabatan berhierarki, data induk & relasi keluarga, struktur akademik dasar, UU PDP (2 dasar hukum, retensi, SOP 3×24 jam) | Pilot mengisi data dasar dengan hak akses jelas dan dasar hukum privasi lengkap |
| R2 Akademik & PPDB | Absensi siswa offline (F-8.1/8.3/8.6/8.7), jadwal mengajar, nilai offline, rapor, RPP, PPDB (impor skor eksternal, 2 tahap bayar, link token+DOB), kartu digital, website/landing page, UKS, penjadwalan ujian, CP/TP, siaran darurat (push+email), login Google opsional | Pilot memakai sistem sepanjang semester dan menerima siswa baru secara digital |
| R3 Keuangan, TU & Portal Wali | Portal Wali (F-10.x), tagihan, cicilan, denda, refund, beasiswa, donasi, tata usaha, surat & surat keterangan aktif/pindah (F-4.13), KPI pimpinan (5 metrik), report builder, WAL PITR (RPO ≤ 15 menit) | Transparansi keuangan, administrasi surat, dan pemantauan wali real-time |
| R4 Kepegawaian & Penugasan | Absensi pegawai (F-8.2, tanpa hardware) & izin/cuti (F-8.4), jadwal kerja, rekrutmen, kontrak, penilaian kinerja (F-2.11), kasbon, penugasan, guru pengganti | SDM, kehadiran pegawai, dan penggantian jadwal terkendali |
| R5 Pesantren, Toko & Aset | Asrama penuh (izin 3 alur, kunjungan, tahfidz, gizi, check-in kamar F-23.12), absensi kegiatan (F-8.5), uang saku & toko/POS offline (F-21.5–F-21.6), inventaris, perpustakaan, ijazah & alumni | Operasional pesantren, kantin/toko offline, dan aset rapi |
| R6 Penggajian & SaaS | Penggajian & potongan kasbon, langganan manual, portal Super Admin, registrasi yayasan baru, keterlibatan alumni | Siap dijual ke yayasan lain |
| R7 Integrasi & API | Dapodik/EMIS, payment gateway (VA/QRIS), WhatsApp & SMS gateway (termasuk SMS blast darurat), integrasi mesin absensi sidik jari, custom domain (F-17.5/F-27.7), API publik & webhook (F-25.1–F-25.4), penjadwalan otomatis, analitik prediktif | Ekosistem eksternal terhubung aman dengan izin dan log akses |

7. Ukuran Keberhasilan Produk
Highlight, bukan daftar lengkap, dari KPI kanonik di [BRD bagian 4](1%20BRD.md): lembaga pilot terdaftar (`KPI-01`), waktu pembuatan rapor (`KPI-02`), pembayaran tepat waktu (`KPI-03`), wali aktif (`KPI-04`), kelengkapan dan kecepatan PPDB (`KPI-05`, `KPI-06`), tunggakan dan denda (`KPI-07`), kepatuhan UU PDP (`KPI-08`), KPI pimpinan 5 metrik (`KPI-09`), identitas digital yayasan (`KPI-10`), kesiapan integrasi (`KPI-11`), dan isolasi tenant (`KPI-12`). Definisi, baseline, denominator, target, dan sumber ada di BRD.

8. Non-Goals
• LMS/e-learning penuh, bank soal, dan mesin ujian/kuis online penuh tidak masuk R1–R7 (seleksi PPDB F-23.3 di R2 memakai input/impor skor tes eksternal).
• Aplikasi mobile native Android/iOS ditunda (deferred — lihat phase-3 approval); layanan berjalan pada web responsif/PWA.
• PPh 21 dan BPJS tidak dihitung.
• Layanan transportasi penuh dan kontrol akses gerbang/hardware tidak masuk cakupan.
• Analitik prediktif masuk R7; white-label dan marketplace template rapor masuk Lanjutan setelah R7.
