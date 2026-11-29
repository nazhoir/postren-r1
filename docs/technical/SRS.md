Software Requirements Specification (SRS)
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.1
Tanggal: 29 November 2026
Status: In Review — v1.1 (Sinkronisasi Remediasi & Keputusan Q1–Q14)
Document ID: SRS-001
Owner: System Analyst
Last Updated: 29 November 2026
Objective: Menjabarkan requirement sistem yang dapat diuji dan ditelusuri ke PRD, Use Case, dan AC
Assumptions: Persona hipotetis; data placeholder; clean architecture penuh; manual DI; target NFR mengikuti PRD dan keputusan Q1–Q14 (29 Nov 2026)
Open Questions: Timeline absolut, tarif SaaS final, provider gateway R7, validasi persona
Dependencies: PRD, User Stories, Use Case, Acceptance Criteria, DESIGN.md, openapi.yaml
Change History: v1.0, 28 November 2026, SRS pertama; v1.1, 29 November 2026, pembaruan NFR (SRS-NFR-001/002/006/010/012/014 + SRS-NFR-015 WCAG 2.1 AA + SRS-NFR-016 Secret Management), sinkronisasi tech stack & OpenAPI 3.0.3 SSOT, penyesuaian PL-037 (DDL review manusia), penggantian yayasan_id -> foundation_id, dan kelengkapan traceability F-4.7/4.9/4.10/4.11 (304 F-code)

1. System Overview
Sistem adalah web application multi-tenant untuk yayasan pendidikan. Satu yayasan (`foundation`) memiliki banyak lembaga, asrama, dan organisasi. Pengguna mengakses sistem melalui browser dengan sesi login berbasis NIY. API publik `/api/v1` melayani integrasi pihak ketiga dengan token Bearer per yayasan (`foundation_id`). Arsitektur target adalah clean architecture penuh dengan empat layer dan manual constructor injection dalam satu binary Fiber v3.

2. System Scope
In-scope: seluruh modul fungsional PRD 5.1 sampai 5.31 (bertahap R1–R7), UI web responsif (`templ` + HTMX), API publik OpenAPI 3.0.3 (`/api/v1`), autentikasi dan otorisasi, audit trail, notifikasi email & webhook, penyimpanan berkas objek (MinIO/S3-R2), mode offline terbatas (R2/R5), serta integrasi eksternal R7. Penulisan DDL/migrasi `golang-migrate` mengikuti keputusan `PL-037` (diturunkan dari Q1–Q7 dengan review DBA manusia wajib sebelum `up`).
Out-of-scope: LMS penuh, bank soal/ujian online, PPh 21/BPJS, transportasi penuh, white-label, analitik prediktif sebelum R7, serta aplikasi mobile native (Android/iOS) pada R1.

3. Actors
| Actor | Deskripsi |
|---|---|
| Super Admin Platform | Mengelola tenant, langganan, dukungan, dan token API |
| Admin/Pengurus Yayasan | Kebijakan, jabatan, tarif, branding, konsolidasi |
| Kepala/Admin Lembaga | Operasional lembaga, rapor, surat, pendaftar |
| Guru/Wali Kelas | Absensi, nilai, jurnal, RPP, penugasan |
| Bendahara/Tata Usaha | Tagihan, pembayaran, refund, donasi, surat, arsip |
| Musyrif/Admin Asrama | Izin, kunjungan, tahfidz, kedatangan, UKS, gizi |
| Wali Siswa | Portal anak, pembayaran, izin, iuran |
| Siswa/Santri | Kartu anggota, uang saku, kegiatan |
| Pendaftar | Form PPDB publik tanpa akun |
| Sistem eksternal | Dapodik/EMIS, payment gateway, WhatsApp gateway, API client |

4. Functional Requirements
| SRS ID | Modul PRD | Requirement sistem | F-code | Rilis | Actor | AC referensi |
|---|---|---|---|---|---|---|
| SRS-FUNC-001 | 5.1 | Yayasan mengelola banyak lembaga dengan profil, pengaturan, dan dashboard konsolidasi | F-1.1–F-1.6 | R1 | Admin Yayasan | AC-01-01-01/02 |
| SRS-FUNC-002 | 5.2 | Data pegawai, jabatan berhierarki, rekrutmen, kontrak, kinerja, beban mengajar | F-2.1–F-2.11 | R1/R4 | Admin SDM | AC-10-01-01/02 |
| SRS-FUNC-003 | 5.3 | Jenjang, tingkat, rombel, mapel, kurikulum, tahun ajaran, jurusan, pemetaan CP/TP | F-3.1–F-3.10 | R1/R2 | Admin Lembaga | AC-02-02-01/02 |
| SRS-FUNC-004 | 5.4 | Data siswa dan wali, pendaftaran ganda, surat keterangan | F-4.1–F-4.13 | R1/R2/R3 | Admin Lembaga | AC-11-06-01/02 |
| SRS-FUNC-005 | 5.5 | Jenis penilaian, bobot, input nilai, prestasi, kategori, skema poin, sertifikat | F-5.1–F-5.12 | R2 | Guru, Admin Yayasan | AC-02-01-01/02, AC-09-02-01/02 |
| SRS-FUNC-006 | 5.6 | Rapor per jenis ujian, template, validasi, tanda tangan, QR, arsip | F-6.1–F-6.6 | R2 | Kepala, Guru | AC-02-03-01/02/03 |
| SRS-FUNC-007 | 5.7 | Kelompok/kegiatan: ekstrakurikuler, organisasi, kehadiran, penilaian, program kerja | F-7.1–F-7.10 | R2/R5 | Pembina | AC-06-02-01/02 |
| SRS-FUNC-008 | 5.8 | Absensi siswa, pegawai, kegiatan; status lengkap; jurnal dan RPP | F-8.1–F-8.9 | R1/R2 | Guru | AC-11-06-01/02 |
| SRS-FUNC-009 | 5.9 | Tagihan, jadwal, cicilan, denda, refund, beasiswa, faktur gabungan, kasbon | F-9.1–F-9.14 | R3/R4/R6 | Bendahara | AC-04-01-01/02, AC-04-02-01/02/03/04 |
| SRS-FUNC-010 | 5.10 | Portal wali: nilai, absensi, tagihan, hasil PPDB | F-10.1–F-10.6 | R3 | Wali | AC-11-01-01/02 |
| SRS-FUNC-011 | 5.11 | Pengumuman, broadcast, agenda, pusat notifikasi, siaran darurat | F-11.1–F-11.6 | R2 | Admin Yayasan | AC-06-03-01/02 |
| SRS-FUNC-012 | 5.12 | Dashboard dan laporan, KPI, report builder, jadwal email | F-12.1–F-12.5 | R3 | Pimpinan | AC-09-01-01/02 |
| SRS-FUNC-013 | 5.13 | Autentikasi, RBAC, log, backup, consent, retensi, konfigurasi alur | F-13.1–F-13.10 | R1 | Admin Yayasan | AC-01-03-01/02/03/04/05 |
| SRS-FUNC-014 | 5.14 | Asrama: kamar, izin tiga alur, kunjungan, tahfidz, UKS, gizi, fasilitas | F-14.1–F-14.15 | R2/R5 | Musyrif | AC-05-01-01/02, AC-05-03-03 |
| SRS-FUNC-015 | 5.15 | Dompet uang saku satu orang, top up, batas belanja, transaksi, penarikan | F-15.1–F-15.9 | R5 | Siswa, Bendahara | AC-11-02-01/02 |
| SRS-FUNC-016 | 5.16 | Toko, produk, stok, kasir offline, pembukuan per toko | F-16.1–F-16.19 | R5 | Kasir | AC-11-03-01/02 |
| SRS-FUNC-017 | 5.17 | SaaS: registrasi, langganan, portal Super Admin, branding, subdomain, custom domain | F-17.1–F-17.11 | R1/R6/R7 | Super Admin | AC-01-02-01/02 |
| SRS-FUNC-018 | 5.18 | Akun, NIY, klaim akun, Google, field data per peran | F-18.1–F-18.24 | R1 | Warga yayasan | AC-11-04-01/02 |
| SRS-FUNC-019 | 5.19 | Relasi keluarga, riwayat pendidikan, alumni, ijazah, tracer | F-19.1–F-19.17 | R1/R5/R6 | Admin Lembaga | AC-10-03-01/02 |
| SRS-FUNC-020 | 5.20 | Jadwal mengajar, ujian, kerja, perizinan, guru pengganti | F-20.1–F-20.19 | R1/R2/R4 | Guru, Admin SDM | AC-08-01-01/02 |
| SRS-FUNC-021 | 5.21 | Mode offline dan sinkronisasi dengan konflik ditandai | F-21.1–F-21.9 | R1/R5 | Guru, Kasir | AC-11-05-01/02 |
| SRS-FUNC-022 | 5.22 | Penggajian dan honor, slip digital, hak akses ketat | F-22.1–F-22.11 | R6 | Bendahara | AC-10-02-01/02 |
| SRS-FUNC-023 | 5.23 | PPDB/PSB: form, kuis, tarif, refund, daftar ulang, penempatan, check-in | F-23.1–F-23.12 | R2 | Pendaftar, Admin | AC-03-02-01/02/03/04 |
| SRS-FUNC-024 | 5.24 | Dana zakat, infaq, sedekah, donatur, campaign, penyaluran | F-24.1–F-24.6 | R3/R6 | Donatur, Bendahara | AC-04-03-01/02 |
| SRS-FUNC-025 | 5.25 | API publik, token, webhook, rate limit, log akses | F-25.1–F-25.4 | R7 | Super Admin | AC-09-03-01/02/03/04 |
| SRS-FUNC-026 | 5.26 | Kartu anggota digital QR, UID fisik, blokir, cetak ulang | F-26.1–F-26.5 | R2/R5 | Warga yayasan | AC-07-01-01/02 |
| SRS-FUNC-027 | 5.27 | Website, blog, pengumuman, agenda, humas | F-27.1–F-27.7 | R2 | Admin Lembaga | AC-06-01-01/02 |
| SRS-FUNC-028 | 5.28 | Penugasan, berulang, kalender, bentrok jadwal, pengganti | F-28.1–F-28.4 | R4 | Atasan, Guru | AC-08-01-01/02 |
| SRS-FUNC-029 | 5.29 | Surat masuk/keluar, nomor seri, disposisi, arsip | F-29.1–F-29.5 | R3 | Tata Usaha | AC-07-02-01/02/03 |
| SRS-FUNC-030 | 5.30 | Inventaris aset dan barang habis pakai, mutasi, peminjaman, opname | F-30.1–F-30.5 | R5 | Petugas Inventaris | AC-08-02-01/02 |
| SRS-FUNC-031 | 5.31 | Perpustakaan: katalog, peminjaman, denda masuk tagihan | F-31.1–F-31.4 | R5 | Pustakawan | AC-08-03-01/02 |

5. Non-Functional Requirements
| SRS ID | Kebutuhan | Target/ukuran terukur | Sumber |
|---|---|---|---|
| SRS-NFR-001 | Performa & kapasitas | SSR p75 < 3 detik pada jaringan 4G (tanpa lazy hero image), API p95 < 300 ms, target kapasitas pilot **200 CCU / 50 RPS** | PRD bagian 6, Q1–Q14 |
| SRS-NFR-002 | Ketersediaan (SLA) | 99,5% per bulan (~3,6 jam error budget/bulan), diukur melalui endpoint **`/readyz`** yang memeriksa `pgxpool.Ping` (timeout 2 detik) | PRD bagian 6, Q1–Q14 |
| SRS-NFR-003 | Skala awal | < 5 yayasan dan 5.000 siswa aktif dalam 1–2 tahun | PRD bagian 6 |
| SRS-NFR-004 | Skalabilitas | Menambah lembaga tidak mengubah struktur kode atau skema tenant | PRD bagian 6 |
| SRS-NFR-005 | Keamanan transit dan stored | TLS 1.2+ wajib via Caddy reverse proxy, Argon2id untuk password, SHA-256 hash untuk `session.token` & `api_token.hash`, enkripsi NIK dan KK (AES-256-GCM + tenant-scoped blind index HMAC + `pii_key_version`) | PRD bagian 6, F-18 |
| SRS-NFR-006 | Privasi & UU PDP | 2 dasar hukum pemrosesan (persetujuan eksplisit & pemenuhan kewajiban kontrak/hukum pendidikan); 100% data anak memiliki consent (`granted`/`declined`) sebelum diproses; **notifikasi kebocoran data maksimal 3×24 jam** (Pasal 46 UU PDP); retensi tabel inti (`audit_log` 5 tahun, `outbox_event` 30 hari sukses / 90 hari dead-letter, `consent` akun aktif + 5 tahun, `idempotency_key` 24 jam, `session` sesuai expiry) | F-13.9/F-13.10, UU PDP |
| SRS-NFR-007 | Offline (ditunda R2/R5) | Antrean tersinkron ≤ 5 menit setelah online; saldo offline dibatasi batas aman yang dikonfigurasi yayasan (PWA offline sync ditunda ke R2/R5) | F-21.x, ADR-015 |
| SRS-NFR-008 | Isolasi tenant | 0 akses lintas yayasan pada 100% percobaan uji otomatis (`foundation_id` + PostgreSQL RLS `FORCE` dengan GUC `app.foundation_id`) | AC-01-03-03, ADR-011 |
| SRS-NFR-009 | Audit | 100% perubahan pada nilai, keuangan, token/webhook, dan surat mencatat actor, waktu, dan alasan pada `audit_log` append-only | F-13.3, F-29.5 |
| SRS-NFR-010 | Observability & Alerting | `/healthz` (liveness tanpa DB), `/readyz` (readiness + statistik `pgxpool` `open`/`idle`/`in_use`), log terstruktur `log/slog` JSON ke stdout dengan `request_id`, serta alerting pada kegagalan `/readyz`, lonjakan 5xx rate, dan utilisasi disk/DB | ADR-010, Q1–Q14 |
| SRS-NFR-011 | Bahasa | Bahasa Indonesia default; Inggris/Arab opsi dokumen tertentu | PRD bagian 6 |
| SRS-NFR-012 | Backup dan pemulihan | Backup harian `pg_dump` terenkripsi ke S3/R2 (**RPO ≤ 24 jam, RTO ≤ 4 jam** untuk R1); wajib ditingkatkan ke WAL PITR (**RPO ≤ 15 menit**) sebelum modul keuangan penuh R3 live | PRD F-13.4, Q1–Q14 |
| SRS-NFR-013 | Indikator bisnis | Waktu rapor turun ≥ 70% dari baseline terukur; pembayaran tepat waktu ≥ 85% | BRD KPI-02/KPI-03 |
| SRS-NFR-014 | Kompatibilitas browser | Web responsif penuh pada **Chrome, Firefox, Safari (iOS/macOS), dan Edge terkini**; aplikasi mobile native tidak masuk R1 | Keputusan Phase 3, Q1–Q14 |
| SRS-NFR-015 | Aksesibilitas (WCAG 2.1 AA) | Kontras teks ≥ 4,5:1 dan komponen UI/border/focus ≥ 3:1 (termasuk token OKLCH `--ring`, `--input`, `--muted-foreground`, destructive), target sentuh ≥ 44 px, navigasi keyboard + focus-trap, zoom 200% tanpa overflow | DESIGN.md, a11y-audit.md |
| SRS-NFR-016 | Secret Management & Fail-Fast Startup | Zero secret di git/image/log (`task check:secrets`); semua secret produksi dikelola via environment variable/secret manager; aplikasi wajib **fail-fast** saat startup jika secret wajib (`DATABASE_URL`, `SESSION_SECRET`, `ENCRYPTION_KEY`, `BLIND_INDEX_KEY`, `WEBHOOK_MASTER_SECRET`) kosong atau tidak memenuhi panjang minimum | ADR-006, TASK-010, secret-scan.md |

Deviasi platform: PRD bagian 6 dan bagian 12 menyebut Android lebih dulu, tetapi Phase 3 memutuskan web-only. SRS mengikuti keputusan Phase 3 dan deviasi ini tercatat untuk transparansi roadmap.

6. Business Rules Kritis
• Hak gabungan peran + jabatan dengan deny-overrides, lalu cakupan paling sempit (F-2.9, F-13.8).
• Tarif dan poin berlapis: yayasan → lembaga → jurusan/unit; kosong = warisi, 0 = nol eksplisit (F-9.1, F-5.10, F-23.4).
• Denda berhenti saat batas maksimal tercapai atau lunas (F-9.3).
• Tanpa consent atau catatan penolakan, data anak tidak diproses (F-13.9).
• Check-in santri baru R2 bersifat sementara; kamar dan dompet aktif R5 (F-26.3).
• Selesainya konseling tidak otomatis memulihkan poin (F-14.5, AC-05-03-03).

7. Data Requirements
Model data logis dan pemetaan tabel fisik ada di [ERD](ERD.md) dan [Schema Review R1.1](schema-review-R1.1.md). Sistem wajib menyimpan `foundation_id` (GUC PostgreSQL `app.foundation_id`) pada setiap entity tenant-scoped, audit fields (`created_at`, `updated_at` bertipe `timestamptz`, `actor_id`), dan soft delete (`deleted_at`) untuk master entity sementara `audit_log`, `outbox_event` (terkendali), dan `payment_ledger` bersifat append-only. Sesuai `PL-037`, DDL migrasi `golang-migrate` dapat disusun dari keputusan Q1–Q7 dengan **review DBA manusia wajib sebelum `migrate up`**.

8. Integration Requirements & Tech Stack
• Runtime & Web Framework: **Go `1.27.4`**, **Fiber v3 (`v3.7.0`)** satu binary untuk Web UI dan REST API, berada di belakang **Caddy** reverse proxy (TLS 1.2+ otomatis dan routing wildcard subdomain).
• Frontend Web SSR: **`templ`**, **`shadcn-templ v2`**, **Tailwind CSS `v4.3.3`**, dan **HTMX v2 stable self-hosted** (tanpa ketergantungan CDN publik).
• REST API: `/api/v1` (Fiber v3 + **`go-playground/validator/v10`**), kontrak OpenAPI 3.0.3 ([openapi.yaml](openapi.yaml)) sebagai Single Source of Truth (menggantikan `swaggo/swag`), opaque Bearer token per `foundation_id` (cookie ditolak 100% di `/api/v1`; penerbitan token dari web memakai `POST /app/api-tokens` dengan CSRF), serta idempotency key persisten di PostgreSQL untuk pembayaran/refund.
• Database: **PostgreSQL `17.x`** dengan **`pgx/v5`** (`pgxpool` + `RowToStructByName`), migrasi eksternal **`golang-migrate`**, shared schema + RLS `FORCE` (`app.foundation_id`).
• File Storage: **MinIO / S3-compatible (Cloudflare R2)** dengan prefix `{foundation_id}/{category}/{uuid}`, validasi MIME + magic bytes, batas ukuran berkas, dan unduhan terautentikasi.
• Notifikasi & Webhook: Email SMTP + `OutboxWorker` dengan retry & anti-SSRF pada URL webhook tenant.
• Ditunda ke R2+: **`samber/hot`** in-memory cache, **Google OAuth**, dan **PWA offline sync** (Service Worker + IndexedDB + Web Crypto) ditunda ke R2/R5; integrasi Dapodik/EMIS, payment gateway, WhatsApp gateway, dan custom domain tetap di R7.

9. Error Handling
• Gunakan error domain di layer domain, lalu petakan ke kode HTTP di adapter.
• `pgx.ErrNoRows` / `sql.ErrNoRows` diterjemahkan menjadi `404 NOT_FOUND`, bukan `500`.
• `context.Canceled` dan deadline diteruskan ke caller (`408 TIMEOUT` bila melampaui deadline).
• Error respons API konsisten: `code`, `message`, `request_id` (termasuk `TIMEOUT` dan `SERVICE_UNAVAILABLE`).
• UI menampilkan pesan yang menyebut penyebab dan tindakan berikutnya (Wireframe-Specification.md bagian state dan DESIGN.md bagian 4).

10. Security Requirements
• Session web: cookie `HttpOnly`, `Secure`, `SameSite=Strict`, `session.token` disimpan sebagai SHA-256 hash di DB; API: opaque Bearer token (SHA-256 hash di `api_token`). Prefix `/api/v1/*` menolak cookie 100%.
• Login NIY dengan Argon2id, 2FA opsional, lockout 5x/15 menit, rate limiting per IP & per token, serta Cloudflare Turnstile pada PPDB publik.
• RBAC + hak jabatan (`position_permission`) dengan aturan deny-overrides + cakupan paling sempit.
• Proteksi anti-SSRF wajib (HTTPS-only + pemblokiran IP privat/loopback/metadata pada DNS & `DialContext`) untuk semua URL webhook tenant.
• Secret dikelola sesuai `SRS-NFR-016` (fail-fast startup, zero secret di source/image/log).
• Tidak ada Swagger UI publik; dokumentasi kontrak menggunakan `openapi.yaml`.

11. Traceability
Setiap SRS-FUNC merujuk F-code PRD, tetapi tidak semua F-code memiliki AC. Status Covered/Deferred per F-code ada di bagian 12. Matriks AC penuh berada di [Acceptance Criteria](../requirement-analysis/4%20Acceptance%20Criteria.md). Diagram arsitektur dan keputusan teknis ada di [Software Architecture](Software-Architecture.md) dan [ADR](adr.md).


12. Traceability per F-code

Status diambil dari matriks terbalik di Acceptance Criteria. Rentang F-code di bagian 4 tidak boleh dibaca sebagai klaim cakupan AC penuh.

Total F-code: 304. Covered: 190. Deferred: 114.

| F-code | SRS ID | Status AC | Catatan |
|---|---|---|---|
| F-1.1 | SRS-FUNC-001 | Covered | Lihat matriks story di atas |
| F-1.2 | SRS-FUNC-001 | Deferred | Belum ada story/AC; owner Product Owner |
| F-1.3 | SRS-FUNC-001 | Deferred | Belum ada story/AC; owner Product Owner |
| F-1.4 | SRS-FUNC-001 | Deferred | Belum ada story/AC; owner Product Owner |
| F-1.5 | SRS-FUNC-001 | Deferred | Belum ada story/AC; owner Product Owner |
| F-1.6 | SRS-FUNC-001 | Deferred | Belum ada story/AC; owner Product Owner |
| F-10.1 | SRS-FUNC-010 | Covered | Lihat matriks story di atas |
| F-10.2 | SRS-FUNC-010 | Covered | Lihat matriks story di atas |
| F-10.3 | SRS-FUNC-010 | Covered | Lihat matriks story di atas |
| F-10.4 | SRS-FUNC-010 | Covered | Lihat matriks story di atas |
| F-10.5 | SRS-FUNC-010 | Covered | Lihat matriks story di atas |
| F-10.6 | SRS-FUNC-010 | Covered | Lihat matriks story di atas |
| F-11.1 | SRS-FUNC-011 | Covered | Lihat matriks story di atas |
| F-11.2 | SRS-FUNC-011 | Deferred | Belum ada story/AC; owner Product Owner |
| F-11.3 | SRS-FUNC-011 | Deferred | Belum ada story/AC; owner Product Owner |
| F-11.4 | SRS-FUNC-011 | Deferred | Belum ada story/AC; owner Product Owner |
| F-11.5 | SRS-FUNC-011 | Deferred | Belum ada story/AC; owner Product Owner |
| F-11.6 | SRS-FUNC-011 | Covered | Lihat matriks story di atas |
| F-12.1 | SRS-FUNC-012 | Deferred | Belum ada story/AC; owner Product Owner |
| F-12.2 | SRS-FUNC-012 | Deferred | Belum ada story/AC; owner Product Owner |
| F-12.3 | SRS-FUNC-012 | Deferred | Belum ada story/AC; owner Product Owner |
| F-12.4 | SRS-FUNC-012 | Covered | Lihat matriks story di atas |
| F-12.5 | SRS-FUNC-012 | Covered | Lihat matriks story di atas |
| F-13.1 | SRS-FUNC-013 | Covered | Lihat matriks story di atas |
| F-13.10 | SRS-FUNC-013 | Covered | Lihat matriks story di atas |
| F-13.2 | SRS-FUNC-013 | Deferred | Belum ada story/AC; owner Product Owner |
| F-13.3 | SRS-FUNC-013 | Deferred | Belum ada story/AC; owner Product Owner |
| F-13.4 | SRS-FUNC-013 | Deferred | Belum ada story/AC; owner Product Owner |
| F-13.5 | SRS-FUNC-013 | Deferred | Belum ada story/AC; owner Product Owner |
| F-13.6 | SRS-FUNC-013 | Deferred | Belum ada story/AC; owner Product Owner |
| F-13.7 | SRS-FUNC-013 | Deferred | Belum ada story/AC; owner Product Owner |
| F-13.8 | SRS-FUNC-013 | Covered | Lihat matriks story di atas |
| F-13.9 | SRS-FUNC-013 | Covered | Lihat matriks story di atas |
| F-14.1 | SRS-FUNC-014 | Covered | Lihat matriks story di atas |
| F-14.10 | SRS-FUNC-014 | Covered | Lihat matriks story di atas |
| F-14.11 | SRS-FUNC-014 | Deferred | Belum ada story/AC; owner Product Owner |
| F-14.12 | SRS-FUNC-014 | Covered | Lihat matriks story di atas |
| F-14.13 | SRS-FUNC-014 | Deferred | Belum ada story/AC; owner Product Owner |
| F-14.14 | SRS-FUNC-014 | Covered | Lihat matriks story di atas |
| F-14.15 | SRS-FUNC-014 | Deferred | Belum ada story/AC; owner Product Owner |
| F-14.2 | SRS-FUNC-014 | Deferred | Belum ada story/AC; owner Product Owner |
| F-14.3 | SRS-FUNC-014 | Deferred | Belum ada story/AC; owner Product Owner |
| F-14.4 | SRS-FUNC-014 | Covered | Lihat matriks story di atas |
| F-14.5 | SRS-FUNC-014 | Deferred | Belum ada story/AC; owner Product Owner |
| F-14.6 | SRS-FUNC-014 | Covered | Lihat matriks story di atas |
| F-14.7 | SRS-FUNC-014 | Covered | Lihat matriks story di atas |
| F-14.8 | SRS-FUNC-014 | Deferred | Belum ada story/AC; owner Product Owner |
| F-14.9 | SRS-FUNC-014 | Deferred | Belum ada story/AC; owner Product Owner |
| F-15.1 | SRS-FUNC-015 | Covered | Lihat matriks story di atas |
| F-15.2 | SRS-FUNC-015 | Covered | Lihat matriks story di atas |
| F-15.3 | SRS-FUNC-015 | Covered | Lihat matriks story di atas |
| F-15.4 | SRS-FUNC-015 | Covered | Lihat matriks story di atas |
| F-15.5 | SRS-FUNC-015 | Covered | Lihat matriks story di atas |
| F-15.6 | SRS-FUNC-015 | Covered | Lihat matriks story di atas |
| F-15.7 | SRS-FUNC-015 | Covered | Lihat matriks story di atas |
| F-15.8 | SRS-FUNC-015 | Covered | Lihat matriks story di atas |
| F-15.9 | SRS-FUNC-015 | Covered | Lihat matriks story di atas |
| F-16.1 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.10 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.11 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.12 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.13 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.14 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.15 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.16 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.17 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.18 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.19 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.2 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.3 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.4 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.5 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.6 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.7 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.8 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-16.9 | SRS-FUNC-016 | Covered | Lihat matriks story di atas |
| F-17.1 | SRS-FUNC-017 | Covered | Lihat matriks story di atas |
| F-17.10 | SRS-FUNC-017 | Deferred | Belum ada story/AC; owner Product Owner |
| F-17.11 | SRS-FUNC-017 | Deferred | Belum ada story/AC; owner Product Owner |
| F-17.2 | SRS-FUNC-017 | Covered | Lihat matriks story di atas |
| F-17.3 | SRS-FUNC-017 | Covered | Lihat matriks story di atas |
| F-17.4 | SRS-FUNC-017 | Covered | Lihat matriks story di atas |
| F-17.5 | SRS-FUNC-017 | Deferred | Belum ada story/AC; owner Product Owner |
| F-17.6 | SRS-FUNC-017 | Covered | Lihat matriks story di atas |
| F-17.7 | SRS-FUNC-017 | Deferred | Belum ada story/AC; owner Product Owner |
| F-17.8 | SRS-FUNC-017 | Deferred | Belum ada story/AC; owner Product Owner |
| F-17.9 | SRS-FUNC-017 | Deferred | Belum ada story/AC; owner Product Owner |
| F-18.1 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.10 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.11 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.12 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.13 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.14 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.15 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.16 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.17 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.18 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.19 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.2 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.20 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.21 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.22 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.23 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.24 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.3 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.4 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.5 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.6 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.7 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.8 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-18.9 | SRS-FUNC-018 | Covered | Lihat matriks story di atas |
| F-19.1 | SRS-FUNC-019 | Covered | Lihat matriks story di atas |
| F-19.10 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-19.11 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-19.12 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-19.13 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-19.14 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-19.15 | SRS-FUNC-019 | Covered | Lihat matriks story di atas |
| F-19.16 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-19.17 | SRS-FUNC-019 | Covered | Lihat matriks story di atas |
| F-19.2 | SRS-FUNC-019 | Covered | Lihat matriks story di atas |
| F-19.3 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-19.4 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-19.5 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-19.6 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-19.7 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-19.8 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-19.9 | SRS-FUNC-019 | Deferred | Belum ada story/AC; owner Product Owner |
| F-2.1 | SRS-FUNC-002 | Covered | Lihat matriks story di atas |
| F-2.10 | SRS-FUNC-002 | Covered | Lihat matriks story di atas |
| F-2.11 | SRS-FUNC-002 | Covered | Lihat matriks story di atas |
| F-2.2 | SRS-FUNC-002 | Deferred | Belum ada story/AC; owner Product Owner |
| F-2.3 | SRS-FUNC-002 | Deferred | Belum ada story/AC; owner Product Owner |
| F-2.4 | SRS-FUNC-002 | Deferred | Belum ada story/AC; owner Product Owner |
| F-2.5 | SRS-FUNC-002 | Deferred | Belum ada story/AC; owner Product Owner |
| F-2.6 | SRS-FUNC-002 | Deferred | Belum ada story/AC; owner Product Owner |
| F-2.7 | SRS-FUNC-002 | Covered | Lihat matriks story di atas |
| F-2.8 | SRS-FUNC-002 | Covered | Lihat matriks story di atas |
| F-2.9 | SRS-FUNC-002 | Covered | Lihat matriks story di atas |
| F-20.1 | SRS-FUNC-020 | Covered | Lihat matriks story di atas |
| F-20.10 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.11 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.12 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.13 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.14 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.15 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.16 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.17 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.18 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.19 | SRS-FUNC-020 | Covered | Lihat matriks story di atas |
| F-20.2 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.3 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.4 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.5 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.6 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.7 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.8 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-20.9 | SRS-FUNC-020 | Deferred | Belum ada story/AC; owner Product Owner |
| F-21.1 | SRS-FUNC-021 | Covered | Lihat matriks story di atas |
| F-21.2 | SRS-FUNC-021 | Covered | Lihat matriks story di atas |
| F-21.3 | SRS-FUNC-021 | Covered | Lihat matriks story di atas |
| F-21.4 | SRS-FUNC-021 | Covered | Lihat matriks story di atas |
| F-21.5 | SRS-FUNC-021 | Covered | Lihat matriks story di atas |
| F-21.6 | SRS-FUNC-021 | Covered | Lihat matriks story di atas |
| F-21.7 | SRS-FUNC-021 | Covered | Lihat matriks story di atas |
| F-21.8 | SRS-FUNC-021 | Covered | Lihat matriks story di atas |
| F-21.9 | SRS-FUNC-021 | Covered | Lihat matriks story di atas |
| F-22.1 | SRS-FUNC-022 | Covered | Lihat matriks story di atas |
| F-22.10 | SRS-FUNC-022 | Covered | Lihat matriks story di atas |
| F-22.11 | SRS-FUNC-022 | Covered | Lihat matriks story di atas |
| F-22.2 | SRS-FUNC-022 | Covered | Lihat matriks story di atas |
| F-22.3 | SRS-FUNC-022 | Covered | Lihat matriks story di atas |
| F-22.4 | SRS-FUNC-022 | Covered | Lihat matriks story di atas |
| F-22.5 | SRS-FUNC-022 | Covered | Lihat matriks story di atas |
| F-22.6 | SRS-FUNC-022 | Covered | Lihat matriks story di atas |
| F-22.7 | SRS-FUNC-022 | Covered | Lihat matriks story di atas |
| F-22.8 | SRS-FUNC-022 | Covered | Lihat matriks story di atas |
| F-22.9 | SRS-FUNC-022 | Covered | Lihat matriks story di atas |
| F-23.1 | SRS-FUNC-023 | Covered | Lihat matriks story di atas |
| F-23.10 | SRS-FUNC-023 | Covered | Lihat matriks story di atas |
| F-23.11 | SRS-FUNC-023 | Deferred | Belum ada story/AC; owner Product Owner |
| F-23.12 | SRS-FUNC-023 | Covered | Lihat matriks story di atas |
| F-23.2 | SRS-FUNC-023 | Covered | Lihat matriks story di atas |
| F-23.3 | SRS-FUNC-023 | Covered | Lihat matriks story di atas |
| F-23.4 | SRS-FUNC-023 | Covered | Lihat matriks story di atas |
| F-23.5 | SRS-FUNC-023 | Covered | Lihat matriks story di atas |
| F-23.6 | SRS-FUNC-023 | Covered | Lihat matriks story di atas |
| F-23.7 | SRS-FUNC-023 | Deferred | Belum ada story/AC; owner Product Owner |
| F-23.8 | SRS-FUNC-023 | Covered | Lihat matriks story di atas |
| F-23.9 | SRS-FUNC-023 | Deferred | Belum ada story/AC; owner Product Owner |
| F-24.1 | SRS-FUNC-024 | Covered | Lihat matriks story di atas |
| F-24.2 | SRS-FUNC-024 | Covered | Lihat matriks story di atas |
| F-24.3 | SRS-FUNC-024 | Covered | Lihat matriks story di atas |
| F-24.4 | SRS-FUNC-024 | Covered | Lihat matriks story di atas |
| F-24.5 | SRS-FUNC-024 | Covered | Lihat matriks story di atas |
| F-24.6 | SRS-FUNC-024 | Covered | Lihat matriks story di atas |
| F-25.1 | SRS-FUNC-025 | Covered | Lihat matriks story di atas |
| F-25.2 | SRS-FUNC-025 | Covered | Lihat matriks story di atas |
| F-25.3 | SRS-FUNC-025 | Covered | Lihat matriks story di atas |
| F-25.4 | SRS-FUNC-025 | Covered | Lihat matriks story di atas |
| F-26.1 | SRS-FUNC-026 | Covered | Lihat matriks story di atas |
| F-26.2 | SRS-FUNC-026 | Covered | Lihat matriks story di atas |
| F-26.3 | SRS-FUNC-026 | Covered | Lihat matriks story di atas |
| F-26.4 | SRS-FUNC-026 | Covered | Lihat matriks story di atas |
| F-26.5 | SRS-FUNC-026 | Covered | Lihat matriks story di atas |
| F-27.1 | SRS-FUNC-027 | Covered | Lihat matriks story di atas |
| F-27.2 | SRS-FUNC-027 | Covered | Lihat matriks story di atas |
| F-27.3 | SRS-FUNC-027 | Covered | Lihat matriks story di atas |
| F-27.4 | SRS-FUNC-027 | Covered | Lihat matriks story di atas |
| F-27.5 | SRS-FUNC-027 | Deferred | Belum ada story/AC; owner Product Owner |
| F-27.6 | SRS-FUNC-027 | Deferred | Belum ada story/AC; owner Product Owner |
| F-27.7 | SRS-FUNC-027 | Deferred | Belum ada story/AC; owner Product Owner |
| F-28.1 | SRS-FUNC-028 | Covered | Lihat matriks story di atas |
| F-28.2 | SRS-FUNC-028 | Covered | Lihat matriks story di atas |
| F-28.3 | SRS-FUNC-028 | Covered | Lihat matriks story di atas |
| F-28.4 | SRS-FUNC-028 | Deferred | Belum ada story/AC; owner Product Owner |
| F-29.1 | SRS-FUNC-029 | Covered | Lihat matriks story di atas |
| F-29.2 | SRS-FUNC-029 | Covered | Lihat matriks story di atas |
| F-29.3 | SRS-FUNC-029 | Covered | Lihat matriks story di atas |
| F-29.4 | SRS-FUNC-029 | Covered | Lihat matriks story di atas |
| F-29.5 | SRS-FUNC-029 | Covered | Lihat matriks story di atas |
| F-3.1 | SRS-FUNC-003 | Covered | Lihat matriks story di atas |
| F-3.10 | SRS-FUNC-003 | Covered | Lihat matriks story di atas |
| F-3.2 | SRS-FUNC-003 | Deferred | Belum ada story/AC; owner Product Owner |
| F-3.3 | SRS-FUNC-003 | Deferred | Belum ada story/AC; owner Product Owner |
| F-3.4 | SRS-FUNC-003 | Deferred | Belum ada story/AC; owner Product Owner |
| F-3.5 | SRS-FUNC-003 | Deferred | Belum ada story/AC; owner Product Owner |
| F-3.6 | SRS-FUNC-003 | Deferred | Belum ada story/AC; owner Product Owner |
| F-3.7 | SRS-FUNC-003 | Deferred | Belum ada story/AC; owner Product Owner |
| F-3.8 | SRS-FUNC-003 | Deferred | Belum ada story/AC; owner Product Owner |
| F-3.9 | SRS-FUNC-003 | Deferred | Belum ada story/AC; owner Product Owner |
| F-30.1 | SRS-FUNC-030 | Covered | Lihat matriks story di atas |
| F-30.2 | SRS-FUNC-030 | Covered | Lihat matriks story di atas |
| F-30.3 | SRS-FUNC-030 | Covered | Lihat matriks story di atas |
| F-30.4 | SRS-FUNC-030 | Covered | Lihat matriks story di atas |
| F-30.5 | SRS-FUNC-030 | Deferred | Belum ada story/AC; owner Product Owner |
| F-31.1 | SRS-FUNC-031 | Covered | Lihat matriks story di atas |
| F-31.2 | SRS-FUNC-031 | Covered | Lihat matriks story di atas |
| F-31.3 | SRS-FUNC-031 | Covered | Lihat matriks story di atas |
| F-31.4 | SRS-FUNC-031 | Deferred | Belum ada story/AC; owner Product Owner |
| F-4.1 | SRS-FUNC-004 | Covered | Lihat matriks story di atas |
| F-4.10 | SRS-FUNC-004 | Deferred | Pendaftaran ganda: pindah lembaga menutup status lama; owner Product Owner |
| F-4.11 | SRS-FUNC-004 | Deferred | Pendaftaran ganda: uang saku melekat pada orang; owner Product Owner |
| F-4.12 | SRS-FUNC-004 | Covered | Lihat matriks story di atas |
| F-4.13 | SRS-FUNC-004 | Covered | Lihat matriks story di atas |
| F-4.2 | SRS-FUNC-004 | Deferred | Belum ada story/AC; owner Product Owner |
| F-4.3 | SRS-FUNC-004 | Deferred | Belum ada story/AC; owner Product Owner |
| F-4.4 | SRS-FUNC-004 | Deferred | Belum ada story/AC; owner Product Owner |
| F-4.5 | SRS-FUNC-004 | Deferred | Belum ada story/AC; owner Product Owner |
| F-4.6 | SRS-FUNC-004 | Covered | Lihat matriks story di atas |
| F-4.7 | SRS-FUNC-004 | Deferred | Pendaftaran ganda: status/nilai/absensi/rapor terpisah per lembaga; owner Product Owner |
| F-4.8 | SRS-FUNC-004 | Covered | Lihat matriks story di atas |
| F-4.9 | SRS-FUNC-004 | Deferred | Pendaftaran ganda: gabungan jadwal dengan peringatan bentrok; owner Product Owner |
| F-5.1 | SRS-FUNC-005 | Covered | Lihat matriks story di atas |
| F-5.10 | SRS-FUNC-005 | Covered | Lihat matriks story di atas |
| F-5.11 | SRS-FUNC-005 | Covered | Lihat matriks story di atas |
| F-5.12 | SRS-FUNC-005 | Covered | Lihat matriks story di atas |
| F-5.2 | SRS-FUNC-005 | Deferred | Belum ada story/AC; owner Product Owner |
| F-5.3 | SRS-FUNC-005 | Covered | Lihat matriks story di atas |
| F-5.4 | SRS-FUNC-005 | Deferred | Belum ada story/AC; owner Product Owner |
| F-5.5 | SRS-FUNC-005 | Deferred | Belum ada story/AC; owner Product Owner |
| F-5.6 | SRS-FUNC-005 | Deferred | Belum ada story/AC; owner Product Owner |
| F-5.7 | SRS-FUNC-005 | Deferred | Belum ada story/AC; owner Product Owner |
| F-5.8 | SRS-FUNC-005 | Covered | Lihat matriks story di atas |
| F-5.9 | SRS-FUNC-005 | Covered | Lihat matriks story di atas |
| F-6.1 | SRS-FUNC-006 | Deferred | Belum ada story/AC; owner Product Owner |
| F-6.2 | SRS-FUNC-006 | Deferred | Belum ada story/AC; owner Product Owner |
| F-6.3 | SRS-FUNC-006 | Deferred | Belum ada story/AC; owner Product Owner |
| F-6.4 | SRS-FUNC-006 | Deferred | Belum ada story/AC; owner Product Owner |
| F-6.5 | SRS-FUNC-006 | Covered | Lihat matriks story di atas |
| F-6.6 | SRS-FUNC-006 | Deferred | Belum ada story/AC; owner Product Owner |
| F-7.1 | SRS-FUNC-007 | Covered | Lihat matriks story di atas |
| F-7.10 | SRS-FUNC-007 | Deferred | Belum ada story/AC; owner Product Owner |
| F-7.2 | SRS-FUNC-007 | Covered | Lihat matriks story di atas |
| F-7.3 | SRS-FUNC-007 | Covered | Lihat matriks story di atas |
| F-7.4 | SRS-FUNC-007 | Covered | Lihat matriks story di atas |
| F-7.5 | SRS-FUNC-007 | Covered | Lihat matriks story di atas |
| F-7.6 | SRS-FUNC-007 | Covered | Lihat matriks story di atas |
| F-7.7 | SRS-FUNC-007 | Deferred | Belum ada story/AC; owner Product Owner |
| F-7.8 | SRS-FUNC-007 | Deferred | Belum ada story/AC; owner Product Owner |
| F-7.9 | SRS-FUNC-007 | Deferred | Belum ada story/AC; owner Product Owner |
| F-8.1 | SRS-FUNC-008 | Covered | Lihat matriks story di atas |
| F-8.2 | SRS-FUNC-008 | Covered | Lihat matriks story di atas |
| F-8.3 | SRS-FUNC-008 | Covered | Lihat matriks story di atas |
| F-8.4 | SRS-FUNC-008 | Covered | Lihat matriks story di atas |
| F-8.5 | SRS-FUNC-008 | Covered | Lihat matriks story di atas |
| F-8.6 | SRS-FUNC-008 | Covered | Lihat matriks story di atas |
| F-8.7 | SRS-FUNC-008 | Covered | Lihat matriks story di atas |
| F-8.8 | SRS-FUNC-008 | Covered | Lihat matriks story di atas |
| F-8.9 | SRS-FUNC-008 | Covered | Lihat matriks story di atas |
| F-9.1 | SRS-FUNC-009 | Covered | Lihat matriks story di atas |
| F-9.10 | SRS-FUNC-009 | Deferred | Belum ada story/AC; owner Product Owner |
| F-9.11 | SRS-FUNC-009 | Covered | Lihat matriks story di atas |
| F-9.12 | SRS-FUNC-009 | Covered | Lihat matriks story di atas |
| F-9.13 | SRS-FUNC-009 | Deferred | Belum ada story/AC; owner Product Owner |
| F-9.14 | SRS-FUNC-009 | Covered | Lihat matriks story di atas |
| F-9.2 | SRS-FUNC-009 | Deferred | Belum ada story/AC; owner Product Owner |
| F-9.3 | SRS-FUNC-009 | Covered | Lihat matriks story di atas |
| F-9.4 | SRS-FUNC-009 | Covered | Lihat matriks story di atas |
| F-9.5 | SRS-FUNC-009 | Deferred | Belum ada story/AC; owner Product Owner |
| F-9.6 | SRS-FUNC-009 | Deferred | Belum ada story/AC; owner Product Owner |
| F-9.7 | SRS-FUNC-009 | Deferred | Belum ada story/AC; owner Product Owner |
| F-9.8 | SRS-FUNC-009 | Deferred | Belum ada story/AC; owner Product Owner |
| F-9.9 | SRS-FUNC-009 | Deferred | Belum ada story/AC; owner Product Owner |

