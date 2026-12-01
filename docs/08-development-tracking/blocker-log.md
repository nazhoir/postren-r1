# Blocker Log — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Terakhir diperbarui: 30 November 2026 (Rekonsiliasi R1)

| Blocker ID | Related Task | Description | Impact | Owner | Resolution Plan | Target Resolution | Status |
|---|---|---|---|---|---|---|---|
| BL-001 | `TASK-006, 007, 008, 034, 035, 037` | Skema R1 belum direview & ditandatangani DBA manusia | Critical path mandek | DBA / Human Reviewer | `schema-review-R1.md` (Q1–Q7) telah **SIGNED/APPROVED** 29 Nov 2026. Audit formal lanjutan untuk 6 tabel beta (`000002–000009`) dilacak pada `TASK-050` (`schema-review-R1.1.md`, `Q1`). | Selesai (29 Nov 2026) | **RESOLVED** |
| BL-002 | `TASK-015` | Task SP 13 belum dipecah | Estimasi & DoR tidak terpenuhi | Project Lead | Dipecah menjadi `TASK-015` (5 SP), `TASK-046` (5 SP), dan `TASK-047` (3 SP) (`PL-017`). | Selesai (28 Nov 2026) | **RESOLVED** |
| BL-003 | `TASK-003, 004, 052` | Branch protection server-side belum aktif (GitHub HTTP 403 pada repo private Free) & repo lama masih mengandung history 2024 + check Vercel gagal | Merge-gate `ci` belum mengunci PR secara nyata; AC `TASK-003/004` tetap belum penuh | Developer / DevOps | Sesuai **Q12** (`PL-061`): repo bersih `nazhoir/postren-r1` dibuat dengan commit root tunggal (tanpa history 2024), remote `origin` dipindah, repo lama menjadi `origin-legacy` (tidak dihapus). Repo dibuat **public** atas keputusan PO 29 Nov 2026 karena branch protection tidak tersedia pada private plan Free. Branch protection aktif di `main` & `develop` dengan 4 required check (`Test, Lint & Coverage`, `Secrets & Vulnerability Scan`, `Migrations & Seed Idempotency`, `Docker Build & Trivy Hard Gate`), strict + 1 approval. Bukti: `gh api .../branches/{main,develop}/protection` dan PR #1. Integrasi Vercel lama (`app-postren`) belum dihapus dan tetap menjadi catatan tersendiri. | Selesai (29 Nov 2026), dengan catatan visibilitas public | **RESOLVED** |
| BL-004 | `TASK-011, 020, 043, 044, 046, 051, 052` | Kredensial & kesiapan layanan eksternal staging/produksi (SMTP relay internal, Cloudflare Turnstile site/secret key, bucket S3/MinIO) belum diisi pada lingkungan deploy | Verifikasi end-to-end pengiriman email, CAPTCHA, dan object storage di `staging` tertunda | Product Owner / DevOps | Vendor R1 telah dikunci (`PL-039`, `PL-045`, `Q10`). Lingkungan **lokal** kini siap dan terverifikasi: Mailpit (`127.0.0.1:1026`, web `:8026`), MinIO (`127.0.0.1:9000`, bucket `postren-dev-files`), dan dummy key Turnstile resmi Cloudflare untuk `localhost`. Bukti: `docs/technical/LOCAL-DEV-SERVICES-EVIDENCE.md`. Kredensial **staging/produksi** nyata masih harus diisi via secret store; Pembayaran R1 memakai transfer manual + tunai. | Tahap 2B–2C (Sebelum Staging UAT) | **OPEN** |
| BL-005 | `TASK-029, 015, 047` | Gap story/AC pada `F-4.1`, `F-3.1`, `F-9.1`, `F-20.1`, `SCR-03` | Task tidak memiliki batas uji jelas | Business Analyst | Diselesaikan melalui `PL-028`: F-code tanpa AC ditandai Deferred; cakupan `SCR-03` R1 ditetapkan untuk daftar siswa aktif & relasi wali. | Selesai (29 Nov 2026) | **RESOLVED** |
| BL-006 | `TASK-040` (`TASK-031` logo selesai) | **Yayasan pilot nyata belum terakuisisi** untuk menjalankan UAT berbasis persona sebelum Go-Live R1 | UAT `TASK-040` tidak dapat diselesaikan secara sah dan persona hipotetis (`R-01`) belum tervalidasi pengguna nyata | Product Owner / Sponsor | Logo SVG Postren (`PL-030`) dan kriteria skala pilot (`PL-036`: 1 yayasan, 1–2 lembaga, <500 siswa) sudah selesai. Namun sesuai **Q3** (`PL-052`), `BL-006` **dibuka kembali** hingga minimal 1 yayasan pilot nyata terkonfirmasi tertulis beserta daftar peserta 4 persona (Admin Yayasan, Staf/TU, Guru, Wali) di `uat-plan.md`. Atas instruksi PO, paket pilot kini berisi data **faker berlabel** untuk latihan lokal (`pilot-profile.md`, `personas-and-participants.md`, `uat-plan.md` §2). Data faker bukan bukti tertulis dan tidak mengubah status blocker. | Sebelum UAT Go-Live R1 (Tahap 3) | **REOPENED** |
| BL-007 | `TASK-038` | Sebagian skenario E2E sebelumnya menyentuh R2/R3 | Cakupan E2E R1 kabur | QA Lead | Diselesaikan melalui `PL-032` & `Q3`: E2E R1 dibatasi pada alur R1 di aplikasi `templ` live; `US-11-05` absensi offline dipindah ke R2. | Selesai (29 Nov 2026) | **RESOLVED** |
| BL-008 | `TASK-001` (DoD #9) | Repo awalnya belum diinisialisasi git | Tidak ada branch/PR untuk audit | DevOps | Selesai pada repo lama (`git init`, commit awal, remote terhubung, PR awal ter-merge). PR baseline **#1** di repo bersih `postren-r1` telah di-merge ke `main` dengan admin override pada 29 Nov 2026 (tanpa approval manusia), dicatat di `BL-003`. | Selesai (28 Nov 2026) | **RESOLVED** |

> **Aturan**: Task dengan blocker berstatus `OPEN` atau `REOPENED` tidak boleh dinyatakan `DONE` sebelum resolusi terverifikasi dengan bukti nyata.

> **Penundaan pasca-R1 (`D-072`, 1 Des 2026)**: PO meminta R1 diselesaikan lebih dulu dengan bukti lokal, lalu staging dilaksanakan setelah R1. `BL-004` dan `BL-006` tetap `OPEN`/`REOPENED`, bukan dihapus, dan menjadi blocker fase pasca-R1. Status `DONE` pada task R1 berarti `LOCAL ACCEPTED`, bukan `PRODUCTION READY`.

> **Catatan Vercel (30 Nov 2026)**: Project lama `app-postren` belum dihapus dan tetap menjadi catatan PO, dilacak di `TASK-052`. Ini bukan blocker untuk merge kode: PR #1–#10 sudah MERGED dengan CI `develop` 4/4 job SUCCESS dan branch protection aktif. Penghapusan menunggu konfirmasi PO terpisah. `BL-003` tetap `RESOLVED` dan `BL-006` tetap `REOPENED`.

## Data yang harus diisi (1 Desember 2026)

Daftar ini sengaja dikosongkan. Nilainya harus berasal dari PO/DevOps dan disimpan di secret store—bukan dari contoh, fakta lokal, atau dokumentasi pilot faker.

**BL-004 — staging/produksi**
- SMTP: host, port, user, password, alamat `From`, mode TLS.
- Cloudflare Turnstile: `site key` dan `secret key` untuk domain staging.
- Object storage (S3/R2): endpoint, bucket, region, `access key`, `secret key`, dan apakah memakai `path-style`.
- Domain staging yang dipakai untuk redirect/callback/webhook.
- Apakah staging berada di belakang reverse proxy (mis. Vercel). Aplikasi belum mengonfigurasi `ProxyHeader`/trusted proxy, sehingga `c.IP()` memakai alamat proxy dan batas login per-IP dapat menjadi global. Konfirmasi topologi agar rate-limit tidak bisa dikunci oleh satu klien.

**BL-006 — pilot nyata**
- Nama yayasan, nomor legal/akta, dan bukti konfirmasi tertulis (email atau pesan dari sponsor/PO).
- 1–2 lembaga: nama, jenis, jenjang, dan kota.
- 6 peserta nyata yang mencakup keempat persona (`Admin Yayasan`, `Staf/TU`, `Guru`, `Wali`): nama, identifier yang disepakati, peran, dan kontak.
- Tanggal pelaksanaan UAT dan penandatangan keputusan Go/No-Go.

Data faker di `pilot-profile.md` dan `personas-and-participants.md` hanya untuk latihan lokal; tidak bisa menggantikan daftar di atas dan tidak menutup `BL-006`.

> **Keputusan 1 Desember 2026 (`D-067`–`D-070`)**: PO menetapkan staging = stack development lokal dengan kredensial development, data pilot faker berlabel untuk latihan, tanpa reverse proxy, dan approval/Go-No-Go diserahkan bebas. Ini **tidak** menutup `BL-004` untuk cakupan produksi dan **tidak** menutup `BL-006` untuk pilot nyata. Rincian di `docs/project-management/decision-log.md` §3.
