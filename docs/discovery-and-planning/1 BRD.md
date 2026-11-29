BRD: Business Requirements Document
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.1
Tanggal: 29 November 2026
Status: Approved — 28 Nov 2026 (revisi v1.1 — 29 Nov 2026, konsolidasi keputusan Q1–Q14)
Referensi: [PRD](../requirement-analysis/1%20PRD.md), [Product Vision](2%20Product%20Vision.md), [User Persona](3%20User%20Persona.md)
Document ID: BRD-001
Owner: Product Owner
Last Updated: 29 November 2026
Objective: Menetapkan masalah, tujuan, pemangku kepentingan, dan KPI bisnis yang terukur
Assumptions: Lihat bagian 8, termasuk persona hipotetis tanpa riset pengguna
Open Questions: Tarif langganan, biaya PPDB, provider gateway, dan timeline absolut belum ditetapkan
Dependencies: Product Vision, PRD, User Persona
Change History:
- v1.0, 28 November 2026, dokumen awal hasil konsolidasi discovery
- v1.1, 29 November 2026, penyelarasan KPI-08 (2 dasar hukum UU PDP + Pasal 46 3×24 jam), KPI-09 (5 metrik selaras PRD F-12.4), KPI-12 (isolasi tenant R1/R6 dan API R7), serta penyelarasan cakupan rilis tunggal R1–R7 (Q1–Q14)

1. Ringkasan Eksekutif
Sistem ini adalah platform SaaS multi-tenant untuk yayasan yang mengelola banyak lembaga pendidikan (pesantren, sekolah formal, madrasah, PAUD, dan lainnya). Tujuannya menyatukan data akademik, keuangan, kepegawaian, asrama, dan administrasi dalam satu aplikasi yang dapat dipakai dari web responsif (Android/iOS: deferred — lihat phase-3 approval), dengan isolasi data antar yayasan.
Dokumen ini menjelaskan kebutuhan bisnis, pemangku kepentingan, tujuan, dan ukuran keberhasilan. Detail fungsional ada di [PRD](../requirement-analysis/1%20PRD.md); hipotesis pengguna ada di [Persona](3%20User%20Persona.md), [User Stories](../requirement-analysis/2%20User%20Stories.md), [Use Case](../requirement-analysis/3%20Use%20Case.md), dan [Acceptance Criteria](../requirement-analysis/4%20Acceptance%20Criteria.md).

2. Pernyataan Masalah
• Data lembaga tersebar di buku, Excel, dan aplikasi berbeda, sehingga yayasan sulit melihat kondisi menyeluruh.
• Proses administrasi (surat, rapor, tagihan, izin, inventaris) masih manual dan berulang.
• Wali sulit memantau nilai, absensi, tagihan, dan hasil penerimaan siswa baru secara real-time.
• Yayasan belum memiliki satu identitas digital per yayasan dan per lembaga; website dikelola terpisah.
• Pendataan donasi, zakat/infaq/sedekah, beasiswa, dan penggunaan dana belum rapi dan sulit dipertanggungjawabkan.
• Hak akses belum mengikuti struktur jabatan, sehingga wewenang Wakil Kepala, musyrif, bendahara, dan tata usaha tumpang tindih.
• Data sensitif anak belum dikelola dengan alur persetujuan dan retensi yang jelas sesuai UU PDP.

3. Tujuan Bisnis
• Menyatukan seluruh lembaga dalam satu sistem tenant yang aman dan terisolasi.
• Menurunkan beban administrasi manual yang dapat diukur.
• Meningkatkan transparansi keuangan, tagihan, denda, donasi, dan beasiswa.
• Mempercepat dan merapikan penerimaan peserta didik baru (PPDB/PSB).
• Memberikan identitas digital dan kanal komunikasi resmi bagi yayasan, lembaga, dan organisasi.
• Menyiapkan dasar integrasi (API, Dapodik/EMIS, payment gateway) untuk ekosistem lanjutan.

4. KPI Keberhasilan (Terukur)
| ID | KPI | Baseline | Target | Waktu ukur | Sumber | Definisi / denominator |
|---|---|---|---|---|---|---|
| KPI-01 | Lembaga pilot terdaftar | 0 dari jumlah lembaga pilot yang disepakati di R1 | 100% | Akhir R1 | F-1.1, F-1.4 | Lembaga dengan profil dan minimal satu pengguna aktif ÷ jumlah lembaga pilot |
| KPI-02 | Waktu pembuatan rapor | Diukur di R1 sebelum R2, belum ada angka final | ≤ 30% dari baseline terukur | Akhir R2 | F-6.1–F-6.5 | Durasi median input nilai selesai sampai rapor disetujui |
| KPI-03 | Pembayaran tepat waktu | Diukur pada bulan pertama R3 | ≥ 85% | Bulan ke-3 setelah R3 | F-9.3, F-9.9 | Tagihan lunas sebelum jatuh tempo ÷ total tagihan jatuh tempo pada bulan itu |
| KPI-04 | Wali aktif | Diukur pada bulan pertama setelah R3 | ≥ 60% | Bulan ke-3 setelah R3 | F-10.1–F-10.6 | Akun wali dengan minimal satu sesi per bulan ÷ total akun wali aktif |
| KPI-05 | Penyelesaian PPDB, kelengkapan | 0% berstatus digital | ≥ 95% | Akhir periode PPDB pertama | F-23.11 | Pendaftar dengan status akhir ÷ total pendaftar |
| KPI-06 | Kecepatan PPDB | Diukur pada periode PPDB pertama | Median ≤ 7 hari kerja | Akhir periode PPDB pertama | F-23.3–F-23.8 | Median hari kerja dari submit sampai status diterima/ditolak |
| KPI-07 | Tunggakan dan denda | Tidak real-time | 100% tercatat harian | Harian sejak R3 | F-9.3, F-9.9 | Selisih tagihan dan pembayaran tersedia per hari untuk setiap lembaga |
| KPI-08 | Kepatuhan UU PDP | 0% terdata dasar hukum dan persetujuan | 100% | Akhir R1 | F-13.9, F-13.10 | (Subjek data anak dengan catatan *acknowledgment* pemberitahuan privasi dasar hukum kontrak/kewajiban pendidikan + status consent granular opt-in [Setuju/Tolak/Dicabut] yang memblokir mutlak pemrosesan opsional bila Tolak) ÷ total subjek data anak |
| KPI-09 | KPI pimpinan | Manual | 5 dari 5 metrik tersedia dan diekspor | Sejak R3 | F-12.4, F-12.5 | Kehadiran (termasuk ekstrakurikuler/organisasi), tunggakan dan denda, penerimaan siswa (PPDB/PSB), tren nilai, serta ringkasan poin prestasi/pelanggaran; diekspor PDF/Excel |
| KPI-10 | Identitas digital yayasan | 0 dari yayasan pilot | 100% | Akhir R2 | F-17.10, F-17.11 | Yayasan dengan subdomain dan landing page aktif ÷ total yayasan pilot |
| KPI-11 | Kesiapan integrasi | 0 endpoint terdokumentasi | 100% endpoint R7 terdokumentasi dan ber-token | Akhir R7 | F-25.1–F-25.4 | Endpoint dengan dokumentasi dan token aktif ÷ total endpoint R7 |
| KPI-12 | Isolasi tenant | Belum diuji otomatis | 0 insiden lintas yayasan pada pengujian | R1, R6, dan R7 | F-17.6 (R1/R6), F-25.1 (R7) | Jumlah percobaan akses lintas yayasan (web/portal dan API R7) yang berhasil ÷ total percobaan uji |

5. Pemangku Kepentingan
| Pihak | Kepentingan | Referensi |
|---|---|---|
| Pengurus yayasan | Pengawasan konsolidasi, keuangan, branding, kebijakan | F-1.x, F-12.4 |
| Admin/kepala lembaga | Operasional akademik, siswa, keuangan, surat | F-3.x, F-6.4, F-29.x |
| Guru dan wali kelas | Input nilai, absensi, RPP, pendampingan | F-5.3, F-8.x |
| Bendahara | Tagihan, pembayaran, denda, refund, kasbon, penggajian | F-9.x, F-22.x |
| Petugas tata usaha | Surat masuk/keluar, disposisi, arsip | F-29.x |
| Musyrif/admin asrama | Perizinan, kunjungan, tahfidz, kedatangan, kesehatan | F-14.x |
| Pegawai/staf dan kasir toko | Absensi, penjualan, stok, shift | F-2.x, F-16.x |
| Pustakawan dan petugas inventaris | Peminjaman buku, mutasi aset, opname | F-30.x, F-31.x |
| Petugas UKS | Imunisasi, insiden, obat, gizi | F-14.7, F-14.14 |
| Donatur | Zakat, infaq, sedekah, bukti donasi | F-24.x |
| Alumni | Direktori, mentoring, donasi | F-19.17 |
| Wali siswa | Memantau anak, membayar, mengajukan izin | F-10.x |
| Siswa/santri dan pendaftar | Mendaftar, mengikuti seleksi, penghargaan, kartu | F-23.x, F-26.x |
| Super Admin platform | Tenant, langganan, dukungan, API | F-17.x, F-25.x |
| Pihak eksternal (Dapodik/EMIS, gateway, regulator UU PDP) | Integrasi data, pembayaran, kepatuhan | F-25.x, F-13.9 |

6. Ruang Lingkup
Termasuk (In Scope): seluruh modul 5.1–5.31 dalam [PRD](../requirement-analysis/1%20PRD.md), yaitu fondasi multi-lembaga, pegawai dan jabatan, akademik dan penilaian, siswa dan PPDB/PSB, keuangan dan donasi, asrama dan kesehatan, uang saku dan kartu anggota, toko dan inventaris serta perpustakaan, komunikasi dan website, absensi dan penugasan, tata usaha dan surat, prestasi dan konseling, laporan dan API, serta platform SaaS.
Tidak termasuk untuk R1–R7: LMS/e-learning penuh, bank soal dan ujian online, penggajian dengan PPh 21/BPJS, layanan transportasi penuh, white-label, dan marketplace template rapor (Lanjutan setelah R7). Analitik prediktif masuk R7. Rincian cakupan mengikuti PRD bagian 3 dan 9.

7. Kebutuhan Bisnis
| ID | Kebutuhan bisnis | Referensi PRD |
|---|---|---|
| BR-1 | Yayasan mengelola banyak lembaga dengan data dan identitas terpisah | F-1.x, F-17.x |
| BR-2 | Sistem menyediakan jabatan berhierarki dan hak yang mengikuti tanggung jawab | F-2.7–F-2.9, F-13.8 |
| BR-3 | Proses akademik dan rapor dapat dijalankan serta diaudit | F-3.x, F-5.x, F-6.x |
| BR-4 | Penerimaan siswa baru berjalan online sampai penempatan dan check-in (check-in asrama opsional; penautan kamar di R5) | F-23.1–F-23.12 |
| BR-5 | Keuangan, tagihan, denda, refund, beasiswa, dan donasi tercatat rapi | F-9.x, F-24.x |
| BR-6 | Asrama mengelola izin, kunjungan, tahfidz, kesehatan, dan gizi | F-14.x |
| BR-7 | Yayasan memiliki kanal digital: kartu, website, blog, pengumuman, agenda | F-26.x, F-27.x, F-11.x |
| BR-8 | Administrasi surat dan arsip dapat ditelusuri | F-29.x, F-4.13, F-19.15 |
| BR-9 | Aset, inventaris, dan buku perpustakaan dapat dipertanggungjawabkan | F-30.x, F-31.x |
| BR-10 | Pimpinan memperoleh KPI (5 metrik) dan laporan yang dapat disesuaikan | F-12.4, F-12.5 |
| BR-11 | Data anak dilindungi dengan 2 dasar hukum UU PDP (pemberitahuan privasi wajib + consent granular opt-in), hak data subjek, notifikasi insiden 3×24 jam, dan retensi | F-13.9, F-13.10 |
| BR-12 | Integrasi eksternal tersedia lewat API, webhook, dan gateway | F-25.x, R7 |

8. Asumsi dan Kendala
• Satu yayasan pilot dipakai sebelum penjualan ke banyak yayasan.
• Tidak ada riset pengguna yang dilakukan; seluruh persona bersifat hipotetis dan harus divalidasi saat pilot.
• Satu pengembang dengan bantuan AI dan human reviewer, sehingga rilis dipecah menjadi satu roadmap tunggal R1–R7.
• Koneksi internet tidak selalu stabil; absensi siswa dan input nilai (R2) serta kasir toko dan dompet batas aman (R5) wajib mendukung mode offline (tidak di R1).
• Pengguna non-teknis memerlukan antarmuka sederhana dan impor Excel.
• Tarif langganan dan biaya PPDB per jenjang/jurusan belum ditetapkan.
• Provider payment gateway, WhatsApp/SMS gateway, dan ruang lingkup Dapodik/EMIS masih terbuka (R7).

9. Risiko Bisnis
| Risiko | Dampak | Mitigasi |
|---|---|---|
| Cakupan sangat luas | Rilis terlambat | Roadmap tunggal R1–R7 dan story representatif |
| Perubahan regulasi | Integrasi diubah | Modul integrasi terpisah |
| Salah kelola data anak | Pelanggaran UU PDP | 2 dasar hukum UU PDP, consent granular, retensi, dan SOP insiden 3×24 jam di R1 |
| Sengketa pembayaran | Kehilangan kepercayaan wali | Aturan denda/refund jelas dan tercatat |
| R2 dan R5 terlalu padat | Kualitas menurun | Pemecahan sub-rilis saat implementasi |

10. Hubungan Dokumen
• [PRD](../requirement-analysis/1%20PRD.md) — kebutuhan fungsional dan aturan rinci.
• [Product Vision](2%20Product%20Vision.md) — arah dan positioning produk.
• [User Persona](3%20User%20Persona.md) — hipotesis pengguna, bukan hasil riset.
• [User Stories](../requirement-analysis/2%20User%20Stories.md) — kebutuhan pengguna.
• [Use Case](../requirement-analysis/3%20Use%20Case.md) — alur interaksi aktor dan sistem.
• [Acceptance Criteria](../requirement-analysis/4%20Acceptance%20Criteria.md) — syarat penerimaan dan traceability.
