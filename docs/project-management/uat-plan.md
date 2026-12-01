# UAT Plan — Pilot R1 (Live `templ` Application)

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi Q1, Q3, Q4, Q5, Q6, Q13)
Tanggal: 29 November 2026
Task: `TASK-040` · Ref: `PL-036`, `PL-039`, `Q1–Q14`, `docs/technical/openapi.yaml` (18 operasi), `docs/technical/threat-model.md`

## 1. Tujuan dan Ruang Lingkup

User Acceptance Testing (UAT) R1 membuktikan bahwa alur operasional inti Postren dapat dijalankan oleh pengguna nyata pada **aplikasi web `templ` live** yang terhubung ke PostgreSQL nyata — bukan 12 file prototype HTML statis (yang telah diarsipkan sebagai referensi historis sesuai `Q13`).

- **Fokus UAT**: skenario end-to-end berbasis **4 persona R1** (Admin Yayasan, Staf/TU, Guru, dan Wali) melalui antarmuka web responsif (`AppSidebar` + `Sheet` mobile; tanpa bottom navigation).
- **Pemisahan Pengujian Teknis**: verifikasi kontrak API mentah (seperti `POST /api/v1/webhooks/{id}/rotate`, `429 RATE_LIMITED`, penolakan cookie pada `/api/v1`, replay `Idempotency-Key`, trigger `UPDATE payment_ledger`, dan 100 percobaan isolasi RLS) dijalankan oleh **automated integration & contract tests** (`tests/contract/`, `tests/integration/`) — lihat §5 — agar peserta UAT non-teknis berfokus pada validasi alur kerja nyata.

## 2. Organisasi Pilot & Jadwal Pelaksanaan (`BL-006` REOPENED)

> [!WARNING]
> Sesuai keputusan **Q3**, blocker `BL-006` tetap dibuka kembali hingga **yayasan pilot nyata** terakuisisi dan dikonfirmasi secara tertulis sebelum UAT Go-Live R1 dimulai. Sesuai instruksi PO, identitas di §2.1–§2.2 kini memakai **data faker berlabel** untuk latihan lokal. Data ini **bukan komitmen, bukan peserta nyata, dan bukan tanggal nyata**; tidak boleh dipakai untuk menutup `BL-006` atau menandatangani tabel Go / No-Go.

> **Penundaan (`D-072`, 1 Des 2026)**: eksekusi UAT pilot nyata dan seluruh persiapan staging dilaksanakan **setelah R1** sesuai instruksi PO. R1 dinyatakan selesai dalam tier `LOCAL ACCEPTED` berdasarkan bukti lokal; tier `PRODUCTION READY` baru dapat dipertimbangkan setelah `BL-004` dan `BL-006` ditutup dengan bukti nyata. Tabel sign-off di §7 tetap `[TBD]`.

### 2.1 Profil Yayasan Pilot (data faker untuk latihan lokal)

| Item | Nilai / Target |
|---|---|
| Nama Yayasan Pilot | `Yayasan Faker Cahaya Nusantara` (faker, bukan yayasan nyata) |
| Skala Target (PL-036) | 1 yayasan, 1–2 lembaga, < 500 siswa, web responsif, impor CSV/form — angka faker: 1 yayasan, 2 lembaga, 348 siswa |
| PIC Yayasan (Sponsor Pilot) | `Dewi Anggraini-Faker`, `Kepala Yayasan (faker)` — tidak ada bukti tertulis |
| Peserta Persona: Admin Yayasan | `Satria Prakoso-Faker` (`FAKER-NIY-0001`) |
| Peserta Persona: Staf / TU | `RinaHandayani-Faker` (`FAKER-NIY-0002`) |
| Peserta Persona: Guru | `Budi Santoso-Faker` (`FAKER-NIY-0003`), `Sari Wulandari-Faker` (`FAKER-NIY-0004`) |
| Peserta Persona: Wali Siswa | `Andi Kurniawan-Faker` (`FAKER-NIY-0005`), `Maya Larasati-Faker` (`FAKER-NIY-0006`) |
| Fasilitator & QA Lead | `[TBD — Human Reviewer / QA Lead]` |

### 2.2 Jadwal UAT (label faker, bukan tanggal nyata)

| Tahap | Target Waktu | Keluaran |
|---|---|---|
| 1. Persiapan Staging & Seed Pilot | `H-3 (faker)` | Lingkungan `staging` hijau (`/healthz`, `/readyz`), akun admin awal & kode aktivasi siap |
| 2. Sesi Orientasi Peserta (60 menit) | `H-1 (faker)` | Demo alur login/klaim, pembagian akun uji, cara lapor temuan + `request_id` |
| 3. Eksekusi UAT Berbasis Persona | `Hari 1–3 (faker)` | Seluruh skenario `UAT-ADM/STF/GRU/WLI` dieksekusi di desktop & mobile |
| 4. Triage, Perbaikan & Retest | `Hari 4–5 (faker)` | Seluruh temuan BLOCKER/HIGH diperbaiki dengan regression test & diverifikasi ulang pelapor |
| 5. Rapat Keputusan Go / No-Go R1 | `Hari 6 (faker)` | Tabel Sign-Off §7 ditandatangani |

## 3. Lingkungan, Perangkat & Data Uji

- **Lingkungan**: server **`staging`** terpisah yang menjalankan `compose.prod.yml` di balik Caddy TLS 1.2+ (`https://pilot-staging.postren.example`), terhubung ke PostgreSQL nyata dengan migrasi `000001–000010+`, SMTP staging (Mailpit/relay), Cloudflare Turnstile test/staging key, dan penyimpanan objek S3/MinIO (`{foundation_id}/{category}/{uuid}`).
- **Perangkat & Browser (Q13)**: peserta wajib menguji kombinasi **Chrome, Firefox, Safari (iOS & macOS), dan Edge** pada viewport mobile (`375 px`), tablet (`768 px`), dan desktop (`1440 px`).
- **Data Uji**: menggunakan dataset pilot/seed yang bersih (`tests/fixtures/seed.sql` + tenant pembanding `seed_tenant_b.sql` untuk pemeriksaan isolasi visual). **Dilarang menaruh password atau data PII asli di dokumen ini.** Kredensial awal diberikan secara aman melalui alur klaim akun.
- **Pelacakan Bukti**: setiap bug wajib menyertakan **`request_id`** (terlihat di pesan error UI atau header `X-Request-ID`), URL halaman, browser/OS, dan screenshot/rekaman singkat.

## 4. Skenario UAT Berbasis Persona (Live `templ` UI)

### 4.1 Persona: Admin Yayasan

| ID | Skenario | Langkah di Aplikasi `templ` Live | Kriteria Lulus (Expected) |
|---|---|---|---|
| UAT-ADM-01 | Login, `TeamSwitcher` & Isolasi Tenant | Masuk sebagai Admin Yayasan A (SCR-01); tinjau dashboard (SCR-02); periksa switcher konteks yayasan/lembaga; coba akses URL detail milik Yayasan B. | Dashboard menampilkan metrik asli dari Postgres (0 angka placeholder); switcher bekerja ≥44 px; akses lintas tenant ditolak dengan pesan aman + `request_id`. |
| UAT-ADM-02 | Multi-Lembaga, Struktur Akademik & RBAC | Tambah/ubah lembaga, tetapkan 1 Tahun Ajaran aktif per lembaga (coba aktifkan 2 TA sekaligus), tambah rombel/mapel/jurusan; atur jabatan & hak di `position_permission` (uji konflik allow + deny). | 2 TA aktif ditolak dengan pesan per field; aturan `deny-overrides` & urutan cakupan (`Yayasan > Lembaga > ... > Self`) berlaku konsisten saat diuji pada akun penerima hak. |
| UAT-ADM-03 | Data Orang, NIY Otomatis & Kode Aktivasi | Tambah data orang baru (siswa/guru/staf) di SCR-03; coba duplikasi NIK dalam yayasan sama; terbitkan kode aktivasi sekali pakai untuk klaim akun. | NIY terbit otomatis & unik; duplikat NIK ditolak; NIK/KK tampil tersamar (masked), tidak pernah muncul mentah di halaman daftar; kode aktivasi/OTP terkirim. |
| UAT-ADM-04 | Kepatuhan UU PDP & Audit Log | Tinjau pengakuan *privacy notice* layanan pendidikan wajib vs persetujuan *opt-in* opsional; ubah status consent opsional ke `Tolak`; jalankan permintaan ekspor & anonimisasi subjek uji; periksa audit log. | Pemrosesan opsional terhenti saat `Tolak` tanpa merusak data wajib pendidikan; ekspor bebas NIK/KK mentah; anonimisasi membersihkan PII & seluruh aksi tercatat append-only di audit log. |

### 4.2 Persona: Staf / Tata Usaha (TU)

| ID | Skenario | Langkah di Aplikasi `templ` Live | Kriteria Lulus (Expected) |
|---|---|---|---|
| UAT-STF-01 | Klaim Akun Pertama & Wajib Ganti Password | Buka halaman klaim akun (SCR-01); masukkan kode aktivasi/OTP + NIK & tanggal lahir + lolos Turnstile; coba klaim ulang kode yang sama; login & ganti password pertama kali. | Klaim pertama berhasil & memaksa ganti password; klaim ulang ditolak dengan pesan generik; percobaan salah berulang memicu lockout 5×/15 menit. |
| UAT-STF-02 | Kelola Siswa, Relasi Keluarga & Responsif | Buka daftar siswa & wali (SCR-03) di desktop (`1440 px`) dan ponsel (`375 px`); filter per lembaga; tambahkan relasi wali–anak lintas lembaga & riwayat pendidikan per TA. | Di ≤640 px tabel berubah menjadi tampilan kartu tanpa scroll horizontal; riwayat pendidikan lama tidak dapat ditimpa; 1 wali dapat tertaut ke beberapa anak lintas lembaga. |
| UAT-STF-03 | PPDB Publik & Pembayaran Manual/Tunai | Uji form PPDB publik dengan consent + Turnstile (ulangi tanpa consent); cek status PPDB memakai `X-Link-Token` + verifikasi tanggal lahir; verifikasi pendaftar & catat pembayaran manual/tunai (`Biaya Pendaftaran`) + koreksi. | Tanpa consent/Turnstile ditolak; cek status gagal bila DOB salah; pembayaran & koreksi tercatat append-only (nominal tidak tertimpa) dan tampil akurat di riwayat. |

### 4.3 Persona: Guru

| ID | Skenario | Langkah di Aplikasi `templ` Live | Kriteria Lulus (Expected) |
|---|---|---|---|
| UAT-GRU-01 | Navigasi Role-Aware & Mobile `Sheet` | Login sebagai Guru di desktop & ponsel (Chrome/Safari iOS); buka navigasi melalui tombol `"Menu"` (`Sheet`); tekan `Escape` & uji navigasi keyboard (`Tab`). | Menu khusus Admin Yayasan tidak muncul; tidak ada bottom navigation; tombol `"Menu"` ≥44 px; `Escape` menutup `Sheet` dan mengembalikan fokus dengan kontras fokus terlihat jelas. |
| UAT-GRU-02 | Absensi Multi-Lembaga & Pola State UI | Catat absensi harian siswa pada kelas yang diampu di dua lembaga berbeda; uji input kosong/duplikat pada hari yang sama; periksa state loading, empty (kelas kosong), dan error. | Absensi tersimpan per lembaga/hari; duplikat ditolak dengan pesan jelas ber-`role="alert"`; state empty/loading/error konsisten dengan teks+ikon (tidak bergantung warna saja). |

### 4.4 Persona: Wali Siswa

| ID | Skenario | Langkah di Aplikasi `templ` Live | Kriteria Lulus (Expected) |
|---|---|---|---|
| UAT-WLI-01 | Akses Data Anak Lintas Lembaga (Self-Scope) | Klaim akun & login sebagai Wali yang memiliki >1 anak di lembaga berbeda; periksa ringkasan anak & status kehadiran/PPDB; coba buka URL menu admin/staf. | Hanya data anak milik wali sendiri yang tampil; menu/halaman admin menghasilkan penolakan akses bersih (403) tanpa membocorkan data orang lain. |
| UAT-WLI-02 | Pengalaman Mobile, Zoom 200% & Privasi | Uji seluruh layar wali di Safari iOS dan Chrome Android, termasuk perbesaran teks/zoom 200% dan toggle mode terang/gelap; periksa tampilan *privacy notice* & preferensi consent opsional. | 0 horizontal overflow; seluruh tombol/input nyaman disentuh (≥44 px); teks & tautan terbaca jelas (WCAG 2.1 AA) di mode terang maupun gelap. |

## 5. Skenario Teknis di Luar UAT Manual (Dipindah ke Automated Tests)

Skenario API/infrastruktur berikut diverifikasi otomatis di CI (`tests/contract/`, `tests/integration/`) dan **tidak** dijalankan manual oleh peserta UAT:

| Area Uji | Lokasi Verifikasi Otomatis | Target Bukti |
|---|---|---|
| Kontrak 18 operasi `openapi.yaml` & error shape `{code,message,request_id}` | `tests/contract/` (`task check:contract`) | 18/18 operationId cocok; 0 fallback HTML |
| Pertukaran sesi→token (`POST /app/api-tokens` + CSRF) & `DELETE /api/v1/auth/tokens/{id}` | `tests/integration/` | CSRF wajib; token revoked → 401 |
| Penolakan session cookie pada `/api/v1/*` (`RejectCookie`) | `tests/contract/` & `tests/integration/` | Cookie di `/api/v1/*` selalu 401 |
| Rate limit API (60/min/token) & PPDB (10/min/IP) → `429 RATE_LIMITED` | `tests/integration/` | Request ke-61/ke-11 → 429 + `request_id` |
| Webhook `GET/POST/DELETE/rotate` + HMAC per tenant + grace 5 menit + 4 event kanonik | `tests/integration/` | Secret v1≠v2; grace 5 menit; replay nonce ditolak |
| Isolasi tenant 100× percobaan via `postren_app` (non-superuser) & `postren_platform_admin` | `tests/integration/tenant_isolation_test.go` | 0 kebocoran lintas tenant; 100 entri audit |
| Trigger append-only `payment_ledger` & `audit_log` (`UPDATE`/`DELETE` ditolak DB) | `tests/integration/` | DB menolak mutasi langsung |
| `Idempotency-Key` persisten lintas request | `tests/integration/` | Replay mengembalikan respons pertama tanpa duplikat |

## 6. Form Feedback Peserta & Loop Verifikasi Bug

### 6.1 Form Laporan Temuan

```text
ID ticket        : UAT-<nomor>
Tanggal / jam    :
Nama / persona   : Admin Yayasan | Staf/TU | Guru | Wali
Skenario (ID)    : UAT-ADM-01 … UAT-WLI-02
Lingkungan       : staging / commit / tag, browser + OS + viewport (375/768/1440)
Langkah repro    : 1. … 2. … 3. …
Expected         :
Actual           :
request_id       : (dari pesan UI / header X-Request-ID)
Bukti            : path screenshot / log
Severity         : BLOCKER | HIGH | MEDIUM | LOW
Status           : OPEN | INVESTIGATING | FIXED | VERIFIED | REJECTED
PIC / due date   :
```

### 6.2 Loop Verifikasi Bug

1. **Catat** temuan dengan form §6.1; `request_id` wajib. Temuan `BLOCKER`/`HIGH` masuk ke `docs/08-development-tracking/blocker-log.md`.
2. **Reproduksi** pada `staging`/Postgres nyata menggunakan dataset pilot; buat *Bug Fix Brief* untuk defect kritikal.
3. **Perbaiki** pada branch `fix/<ID>` disertai **regression test** (unit test untuk aturan domain, integration/Playwright test untuk DB/RLS/UI).
4. **Verifikasi CI**: seluruh hard gate hijau (`go test -race`, coverage gate, `golangci-lint`, `gosec`, `gitleaks`, Trivy, `check:contract`, `check:a11y`, E2E).
5. **Retest oleh Pelapor**: peserta UAT terkait mengulang langkah di `staging`; status berubah `FIXED → VERIFIED` hanya setelah pelapor mengonfirmasi lulus.
6. **Tutup** ticket dengan tautan commit/PR dan nama test regresi.

## 7. Kriteria Exit & Sign-Off Go / No-Go R1

### Kriteria Go-Live R1
1. Yayasan pilot nyata terkonfirmasi (`BL-006` CLOSED) dan seluruh skenario `UAT-ADM-01` s.d. `UAT-WLI-02` berstatus **PASS / VERIFIED**.
2. **0 defect `BLOCKER` atau `HIGH`** berstatus `OPEN`.
3. Seluruh pengujian otomatis §5 hijau di CI (coverage ≥60% total & ≥80% `domain`/`application`; E2E Playwright hijau di Chrome, Firefox, Safari/WebKit, dan Edge).
4. Uji beban `k6` (200 CCU / 50 RPS / API p95 < 300 ms) dan drill backup/restore (`pg_dump` terenkripsi ke S3/R2, RPO ≤24 jam) berhasil pada `staging`.
5. Branch protection aktif dan prosedur rollback rilis terverifikasi (`Q12`).

### Penilaian cakupan lokal — 1 Desember 2026

Berdasarkan `D-067`–`D-071`, lingkungan "staging" untuk latihan R1 adalah stack development lokal dengan kredensial development dan data faker berlabel. Penilaian di bawah **hanya** untuk cakupan itu.

| Kriteria | Status lokal | Bukti |
|---|---|---|
| 1. Yayasan pilot nyata + skenario UAT nyata | **NO-GO** | `BL-006` tetap `REOPENED`; paket pilot adalah faker berlabel, bukan bukti komitmen |
| 2. 0 defect `BLOCKER`/`HIGH` OPEN | **PASS (lokal)** | 9/9 temuan CRITICAL/HIGH di `threat-model.md` v1.6 terverifikasi di mesin pengembangan; tidak ada defect produk OPEN yang tercatat |
| 3. Otomatisasi hijau | **PARTIAL** | CI 4/4 SUCCESS pada PR #1–#95; `go build/vet/test`, `check:contract`, `check:a11y` exit 0; E2E 4 browser `10 passed, 1 skipped` dengan `--workers=1 --retries=0`, tetapi E2E belum required check CI |
| 4. Beban + backup/restore | **PARTIAL** | k6 50 RPS / p95 1,27 ms lokal; drill dump/restore lokal dengan jumlah baris identik; backup terenkripsi S3/R2 dan RPO ≤24 jam belum |
| 5. Branch protection + rollback | **PASS** | Branch protection aktif di `main`/`develop` (4 required check); SOP `release-rollback.md` tersedia |

**Rekomendasi:** `GO` untuk **latihan lokal/faker** saja; `NO-GO` untuk Go-Live produksi sampai `BL-004` dan `BL-006` ditutup dengan bukti nyata. Ini bukan keputusan manusia dan bukan tanda tangan—tabel sign-off di bawah sengaja tetap `[TBD]`.

### Tabel Sign-Off Go / No-Go

| Peran | Nama | Keputusan (`GO` / `NO-GO` / `CONDITIONAL`) | Tanggal | Catatan / Tanda Tangan |
|---|---|---|---|---|
| Product Owner / Project Sponsor | `[TBD]` | `[PENDING]` | `[TBD]` | |
| PIC Yayasan Pilot | `[TBD]` | `[PENDING]` | `[TBD]` | |
| Developer / Tech Lead | `[TBD]` | `[PENDING]` | `[TBD]` | |
| Human Reviewer / QA Lead | `[TBD]` | `[PENDING]` | `[TBD]` | |
| DBA / Security Reviewer | `[TBD]` | `[PENDING]` | `[TBD]` | |
