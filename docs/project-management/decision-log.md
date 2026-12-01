# Decision Log — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Sinkronisasi Remediasi Q1–Q14)
Tanggal: 29 November 2026
Status: Approved — 29 November 2026 (lihat `docs/approval/phase-5-approval.md`)

## 1. Keputusan Produk, Arsitektur & Remediasi (`D-001` – `D-066`)

| ID | Keputusan | Status | Dampak |
|---|---|---|---|
| D-001 | Mode kerja EXISTING DOCUMENT AUDIT, lalu phase gate | CONFIRMED | Review 7 dokumen sebelum lanjut |
| D-002 | Target berikutnya Phase 3 UI/UX Design | CONFIRMED | Selesai — Phase 4 APPROVED 28 Nov 2026 |
| D-003 | Semua persona hypothetical, bukan hasil riset | CONFIRMED | Ditandai eksplisit di Persona dan BRD |
| D-004 | Struktur folder existing dipertahankan, folder baru sesuai kebutuhan fase | CONFIRMED | `docs/project-management` dan `docs/approval` dibuat |
| D-005 | Sub-agent review silang digunakan sebelum gate | CONFIRMED | 3 reviewer independen dijalankan |
| D-006 | Gate lulus bila tidak ada temuan CRITICAL/HIGH; MEDIUM/LOW dicatat | CONFIRMED | Kriteria GATE 1 dan GATE 2 |
| D-007 | F-5.28 diperbaiki ke F-28.1/F-28.3 | CONFIRMED | Traceability Penugasan |
| D-008 | UC-01 bayar diverifikasi sebelum status diterima | CONFIRMED | Urutan alur PPDB (diperinci 2 tahap bayar di D-059) |
| D-009 | F-22 ditetapkan R6 | CONFIRMED | Penggajian tidak lagi R4/R6 |
| D-010 | Analitik prediktif R7, sebutan Fase 4 dihapus | CONFIRMED | Konsistensi roadmap (seluruh Fase 1–3 dihapus di D-055) |
| D-011 | AC RPP offline dihapus | CONFIRMED | Offline tetap absensi/nilai/kasir/uang saku (di R2/R5) |
| D-012 | Header v2.1 diganti "Cakupan dokumen ini" | CONFIRMED | Semua dokumen Versi 1.0 |
| D-013 | Diagram UC memakai UC-D1…UC-D10 + pemetaan | CONFIRMED | Menghindari tabrakan ID |
| D-014 | Persona 10 dipecah jadi tiga persona | CONFIRMED | Total 13 persona |
| D-015 | Indikator persona ditautkan ke KPI BRD | CONFIRMED | KPI-01…KPI-12 |
| D-016 | Aturan konflik hak: deny-overrides, lalu cakupan paling sempit | CONFIRMED | F-2.9 dan AC-01-03-01 (diperinci di D-057) |
| D-017 | KPI PDP: consent ATAU penolakan/pencabutan tercatat | CONFIRMED | BRD KPI-08 (diselaraskan 2 dasar hukum di D-056) |
| D-018 | Portal Wali R3, KPI wali aktif 3 bulan setelah R3 | CONFIRMED | Menghilangkan konflik MVP/R3 |
| D-019 | Denda berhenti saat batas maksimal tercapai | CONFIRMED | F-9.3 (diperinci di D-059: hanya sebelum lunas) |
| D-020 | Kartu R2 diterbitkan, uang saku/akses R5 | CONFIRMED | F-26.3 |
| D-021 | Reverse matrix per F-code ditambahkan | CONFIRMED | 300 F-code, 190 covered, 110 deferred |
| D-022 | UC-06 consent sebelum input data anak | CONFIRMED | AC-01-03-05 (diselaraskan 2 dasar hukum di D-056) |
| D-023 | Empat UC baru: UC-11…UC-14 | CONFIRMED | Komunikasi, Organisasi, Portal Wali, Offline |
| D-024 | Tarif 0 → kwitansi langsung, lunas otomatis | CONFIRMED | AC-03-02-04 |
| D-025 | Analitik prediktif berlabel placeholder R7 | CONFIRMED | Matriks AC |
| D-026 | KPI BRD dibuat terhitung dan ditambah KPI baru | CONFIRMED | BRD bagian 4 |
| D-027 | Arsitektur clean architecture penuh | CONFIRMED | ADR-001 |
| D-028 | Manual constructor injection | CONFIRMED | ADR-002 |
| D-029 | SRS seluruh modul 5.1–5.31 dengan ID unik | CONFIRMED | Phase 4 intake |
| D-030 | ERD logis tanpa DDL buatan AI | SUPERSEDED by PL-037/D-061 | AI boleh menulis migrasi `golang-migrate` dengan audit & sign-off DBA manusia |
| D-031 | REST JSON `/api/v1` + OpenAPI 3 | CONFIRMED | ADR-004 (SSOT 18 operasi di D-060) |
| D-032 | Mermaid + satu file `.drawio` | CONFIRMED | Phase 4 intake |
| D-033 | ADR terpusat di `docs/technical/adr.md` | CONFIRMED | Phase 4 intake |
| D-034 | Session cookie web + Bearer API | CONFIRMED | ADR-005 (SHA-256 `session.token` di D-061) |
| D-035 | Docker Compose satu host | CONFIRMED | ADR-006 (baseline produksi VPS + Caddy di D-063) |
| D-036 | Observability minimal | CONFIRMED | ADR-010 (`/healthz` + `/readyz` + alerting di D-063) |
| D-037 | Dependency rule diperbaiki Infra → Application port/out | CONFIRMED | Review GATE 4 |
| D-038 | OpenAPI lengkap 13 operasi (12 path) | SUPERSEDED by D-060 | Diperluas menjadi 18 operasi OpenAPI 3.0.3 SSOT |
| D-039 | Tenant PPDB dari subdomain/link token + validasi server | CONFIRMED | Review GATE 4 (`X-Link-Token` ≥128-bit + DOB di D-058) |
| D-040 | Shared schema + RLS dan outbox | CONFIRMED | ADR-011/012 (GUC `app.foundation_id` + multi-role DB di D-061) |
| D-041 | CSRF, webhook HMAC-SHA256, token expiry/rotasi | CONFIRMED | Review GATE 4 |
| D-042 | Web-only dengan catatan deviasi PRD | CONFIRMED | SRS NFR-014 |
| D-043 | Upgrade toolchain Go ke 1.27.4 (`go.mod`, `Dockerfile`, arsitektur) | CONFIRMED | Toolchain lokal go1.27.4 |
| D-044 | Android/iOS ditandai deferred di BRD, Persona, PRD | CONFIRMED | Mengikuti keputusan web-only phase-3 |
| D-045 | Hitungan API distandardkan 12 path / 13 operasi | SUPERSEDED by D-060 | Kini 18 operasi di `openapi.yaml` SSOT |
| D-046 | Baris prototype stale diganti pointer ke `docs/design/prototype/` | SUPERSEDED by D-065 | 12 prototype HTML statis diarsipkan; uji pada aplikasi `templ` live |
| D-047 | Status 21 dokumen diubah jadi Approved 28 Nov 2026 | CONFIRMED | Pointer ke approval per phase |
| D-048 | BOM dihapus; tautan diseragamkan `%20` | CONFIRMED | Normalisasi mekanis |
| D-049 | Fakta PM log diperbarui; R-10/R-15/R-16 tetap terbuka | CONFIRMED | Phase-4 approved; open item tidak ditutup |
| D-050 | Nama produk ditetapkan Postren di seluruh header dokumen | CONFIRMED | Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan |
| D-051 | Tech stack & arsitektur dilengkapi via grilling (29 Nov 2026): Fiber v3 tunggal, `pgx/v5` + `golang-migrate`, `validator/v10`, `testify` + `testcontainers-go` + Playwright, `Argon2id`, `excelize`, PWA offline R2/R5 | CONFIRMED (diselaraskan D-060/D-062) | ADR-001..015 berstatus Accepted; `swaggo/swag` → `openapi.yaml` SSOT (D-060); `samber/hot` ditunda ke R2 (D-062) |
| D-052 | Sign-off DBA R1 (`schema-review-R1.md` Q1–Q7: UUIDv7, RLS tanpa partisi, retensi, enkripsi AES-256-GCM NIK/KK) & sinkronisasi desain/tracking | CONFIRMED | `BL-001` RESOLVED; `DESIGN.md` v1.1, `phase-3-approval.md`, `design-handoff.md`, `task-status.md`, `test-strategy.md` sinkron |
| D-053 | **Q1 (29 Nov 2026 / `PL-050`)**: Pertahankan `migrations/000002–000009` (6 tabel beta) & 18 operasi API (endpoint beta R2/R3/R7 dibekukan) dengan audit DBA formal (`schema-review-R1.1.md`), bekukan ekspansi fitur R2/R3/R7, fokus 100% menuntaskan P0 R1 (`TASK-027, 029, 030, 038, 046, 047`) + perbaikan kritis DB/keamanan (`000010+`) | CONFIRMED | Menutup gap audit 6 tabel beta & memfokuskan kapasitas pada rilis pilot R1 |
| D-054 | **Q2 (29 Nov 2026 / `PL-051`)**: Selaraskan seluruh dokumen planning (`effort-estimation.md`, `sprint-capacity-plan.md`, `resource-allocation.md`, `sprint-backlog.md`, `project-execution-plan.md`) ke model eksekusi nyata **1 developer + AI-assisted + human reviewer**; hapus simulasi fiktif 3,0/3,5 FTE jam; gunakan milestone prioritas & quality gate | CONFIRMED | Menghapus overload fiktif 367% QA & 211% Backend dari planning |
| D-055 | **Q3 (29 Nov 2026 / `PL-052`)**: Gunakan roadmap tunggal **`R1–R7`** (hapus `Fase 1–3`); `F-23.3` impor nilai eksternal di R2; `F-11.6` push+email di R2 (SMS ke R7); **buka kembali `BL-006`** untuk akuisisi yayasan pilot nyata sebelum UAT Go-Live R1 | CONFIRMED | Konsistensi roadmap lintas dokumen & validasi pilot nyata |
| D-056 | **Q4 (29 Nov 2026 / `PL-053`)**: Kepatuhan UU PDP dengan 2 dasar hukum (dasar hukum pendidikan wajib dgn pengakuan *privacy notice* vs persetujuan *opt-in* granular di mana `Tolak` memblokir pemrosesan opsional) + `Anonymize` penuh + SOP insiden 3×24 jam (Pasal 46 UU PDP) | CONFIRMED | Kepatuhan hukum UU PDP tanpa memblokir operasional pendidikan wajib |
| D-057 | **Q5 (29 Nov 2026 / `PL-054`)**: Tetapkan 5 peran dasar kanonik (`platform_admin`, `staff`, `teacher`, `guardian`, `student`) + tabel `position_permission` (`action + scope + allow/deny`), urutan cakupan eksplisit `Yayasan > Lembaga > Jurusan > Rombel > Mapel > Asrama > Toko > Self`, dan perbaiki `AC-01-03-01` | CONFIRMED | Otorisasi granular terstruktur & dapat diaudit |
| D-058 | **Q6 (29 Nov 2026 / `PL-055`)**: Klaim akun mewajibkan kode aktivasi sekali pakai dari admin (atau email OTP) + NIK/tanggal lahir + Turnstile; cek status PPDB publik mewajibkan `X-Link-Token` ≥128-bit + verifikasi tanggal lahir; submit PPDB mewajibkan `consent` & `captcha_token` | CONFIRMED | Menutup vektor enumerasi & pengambilalihan akun/PPDB publik |
| D-059 | **Q7 (29 Nov 2026 / `PL-056`)**: PPDB 2 tahap pembayaran (`Biaya Pendaftaran` vs `Biaya Daftar Ulang`) + `Check-in Asrama` opsional (kamar R5); keuangan memakai waterfall pembayaran parsial, denda hanya berjalan sebelum lunas, diskon maks 100%, dan over-limit dompet offline dicatat sebagai piutang/peringatan | CONFIRMED | Aturan bisnis PPDB & keuangan konsisten lintas PRD/UC/AC/SRS |
| D-060 | **Q8 (29 Nov 2026 / `PL-057`)**: `openapi.yaml` (OpenAPI 3.0.3, **18 operasi**: `/healthz`, `/readyz`, `POST /api/v1/auth/token`, `DELETE /api/v1/auth/tokens/{id}`, students, ppdb ×3, invoices, payments ×2, attendance ×2, kpi, webhooks `GET/POST/DELETE/rotate`) sebagai SSOT (menggantikan `swaggo/swag`); sesi→token dipindah ke `POST /app/api-tokens` berproteksi CSRF; 4 event webhook kanonik (`student.created`, `ppdb.decided`, `payment.recorded`, `attendance.recorded`) | CONFIRMED | Kontrak API tunggal tanpa drift antara dokumentasi, router, dan test |
| D-061 | **Q9 (29 Nov 2026 / `PL-058`)**: Migrasi forward-only `000010+` (`timestamptz`, perbaikan trigger `outbox_event` + partisi retensi, index `blind_index` + HMAC per-tenant + `pii_key_version`, composite FK, SHA-256 `session.token`, `position_permission`, `idempotency_key`, relasi keluarga/kelas); role DB `postren_platform_admin` (`BYPASSRLS`, teraudit) untuk Super Admin; GUC kanonik `app.foundation_id` | CONFIRMED | Integritas data, keamanan sesi/PII, dan pemisahan hak DB produksi |
| D-062 | **Q10 (29 Nov 2026 / `PL-059`)**: `validator/v10` di R1, self-host HTMX v2 stabil, tunda `samber/hot` & Google OAuth ke R2; S3/MinIO storage (`{foundation_id}/{category}/{uuid}`); in-process scheduler + PostgreSQL advisory lock | CONFIRMED | Stack R1 ramping, self-hosted, dan bebas ketergantungan CDN eksternal |
| D-063 | **Q11 (29 Nov 2026 / `PL-060`)**: Baseline produksi Single VPS (min 4 vCPU / 8 GB RAM / 100 GB SSD) + Caddy TLS 1.2+ wajib + `compose.prod.yml` + lingkungan `staging` terpisah + `/healthz` & `/readyz` (cek DB, SLA 99,5%) + `pg_dump` terenkripsi harian ke S3/R2 (RPO ≤24 jam R1; WAL PITR RPO ≤15 menit di R3) + alerting + target 200 CCU / 50 RPS / API p95 < 300 ms | CONFIRMED | Kesiapan operasional & standar pengujian beban/backup sebelum Go-Live |
| D-064 | **Q12 (29 Nov 2026 / `PL-061`)**: Repo Git bersih (atau arsip 2024 + hapus Vercel) dengan branch protection aktif; CI hard-gate **Trivy** (ganti Scout), `golangci-lint` + `gosec`, phased coverage gate (≥60% total, ≥80% `domain`/`application` pre-pilot), `golang-migrate up/down/up` + `seed.sql` test, `gitleaks`, SHA-pinned Actions, tagged CD/release + rollback SOP | CONFIRMED | Mengunci kualitas, keamanan supply-chain, dan disiplin rilis |
| D-065 | **Q13 (29 Nov 2026 / `PL-062`)**: Perbaikan kontras OKLCH WCAG 2.1 AA, tambahkan Safari (iOS/macOS) & Edge ke SRS, lengkapi spesifikasi/state pattern R1, arsipkan 12 prototype HTML statis sebagai referensi historis, jalankan a11y/E2E/UAT persona langsung pada aplikasi `templ` live | CONFIRMED | Validasi UX & aksesibilitas langsung pada kode produksi |
| D-066 | **Q14 (29 Nov 2026 / `PL-063`)**: Urutan eksekusi remediasi bertahap sesuai `postren-remediation-plan.md`: **Tahap 1** Sinkronisasi Dokumen & Kontrak hingga nol kontradiksi, lalu **Tahap 2** Perbaikan Kode, Migrasi `000010+`, Keamanan (`fail-fast`, SHA-256 session, anti-SSRF, PII), CI/CD hard-gates & WCAG 2.1 AA sebelum menuntaskan sisa P0 R1 (`TASK-027, 029, 030, 038, 046, 047`) | CONFIRMED | Menjaga ketertiban urutan kerja antara spesifikasi, hardening, dan fitur |

## 2. Sinkronisasi Planning Decisions (`PL-035` – `PL-049`)

Keputusan operasional dari `docs/07-development-planning/planning-decision-log.md` periode 29 November 2026 disinkronkan ke log proyek utama agar tidak ada keputusan yang hanya hidup di satu dokumen:

| Ref PL | Ringkasan Keputusan | Status | Catatan Sinkronisasi |
|---|---|---|---|
| PL-035 | Branch integrasi `postren-2026` (mirror `develop`) & target coverage ≥80% domain/app, ≥60% total | CONFIRMED | Diperkuat di `D-064` (Q12) |
| PL-036 | Parameter default R1 (API 60/min, PPDB 10/min, lockout 5×/15m, gratis 0 Rp, 5 jabatan standar) & skala pilot (1 yayasan, 1–2 lembaga, <500 siswa) | CONFIRMED | `BL-006` dibuka kembali untuk akuisisi pilot nyata di `D-055` (Q3) |
| PL-037 | AI boleh menulis migrasi `golang-migrate` dengan review & approval manusia sebelum `up`; field `email` untuk OTP | CONFIRMED | Menggantikan `D-030` (AI-no-DDL); diperkuat di `D-061` (Q9) |
| PL-038 | Semua UI wajib memakai data valid dari seed Postgres nyata; hapus `[REAL DATA]` & "Coming soon" | CONFIRMED | Prototype statis diarsipkan di `D-065` (Q13) |
| PL-039 | Vendor R1 nyata: OTP via SMTP relay internal, CAPTCHA Cloudflare Turnstile, pembayaran transfer manual + tunai; jalur fake dihapus kecuali unit test | CONFIRMED | Menggantikan port fake R1 (`PL-010/027`) |
| PL-040 | Integrasi Dapodik/EMIS ditunda ke pasca-R1 (`TASK-048` BACKLOG/deferred) | CONFIRMED | Di luar cakupan R1 |
| PL-041 | Seluruh test DB memakai PostgreSQL nyata via `testcontainers-go` | CONFIRMED | Sesuai ADR-014 |
| PL-042 | Pembukaan kembali 12 task bergantung data untuk verifikasi ulang terhadap Postgres nyata | CONFIRMED | Dilanjutkan verifikasi ketat & downgrade jujur di `task-status.md` |
| PL-043 | Standar bahasa Inggris untuk nama fisik tabel, kolom, identifier Go, dan GUC RLS kanonik **`app.foundation_id`** (`jurusan` → `major`) | CONFIRMED | Wajib konsisten di seluruh dokumen & kode |
| PL-044 | Skema auth better-auth (`user`, `account`, `session`, `verification`) + `foundation_id` + UUIDv7 `text` + Argon2id | CONFIRMED | Disempurnakan `D-057`/`D-061` (`position_permission`, SHA-256 `session.token`) |
| PL-045 | Mailpit (`1025`/`8025`) sebagai SMTP dev R1 tanpa auth; relay produksi via env | CONFIRMED | `compose.yml` & `.env.example` |
| PL-046 | Penyelarasan struct domain terhadap kolom migrasi (`User`, `UserView`, `Assignment`, `RoleAssignment`, `Account`, `LoginAccount`) | CONFIRMED | `packages/domain` & `persistence/postgres` |
| PL-047 | **Nomor dilewati (reserved)** | RESERVED | Tidak dipakai saat sesi 29 Nov 2026; dicatat eksplisit agar tidak ada celah diam-diam |
| PL-048 | Penerima webhook R1 via `WEBHOOK_URL`; `503 NOT_CONFIGURED` bila kosong | CONFIRMED | `000008_webhook_subscription` |
| PL-049 | Secret webhook per tenant via `WEBHOOK_MASTER_SECRET` + `key_version` + rotasi & grace period 5 menit | CONFIRMED | `000009_webhook_key_version`; diselaraskan ke 18 operasi SSOT (`D-060`) |

## 3. Keputusan pasca-checkpoint (1 Desember 2026)

| ID | Keputusan | Status | Dampak & batas |
|---|---|---|---|
| D-067 | Lingkungan "staging" R1 = stack **development lokal**; kredensial development lokal dipakai | CONFIRMED (PO, 1 Des 2026) | Tidak ada verifikasi staging/produksi nyata. Semua bukti tetap berlabel "mesin pengembangan". `BL-004` tidak ditutup untuk cakupan produksi. |
| D-068 | Data pilot untuk latihan UAT lokal memakai **faker berlabel** | CONFIRMED (PO, 1 Des 2026) | `BL-006` tetap `REOPENED` untuk yayasan dan 6 peserta nyata. Tidak boleh ada klaim UAT pilot sah atau tanda tangan atas nama persona. |
| D-069 | Staging lokal **tidak** berada di belakang reverse proxy | CONFIRMED (PO, 1 Des 2026) | `c.IP()` langsung alamat klien; rate-limit login per-IP valid. Topologi VPS/Caddy produksi tetap memerlukan tinjauan trusted proxy terpisah. |
| D-070 | Keputusan Go/No-Go dan approval PR diserahkan bebas (admin override) | CONFIRMED (PO, 1 Des 2026) | Merge tetap memakai admin override. Keputusan yang diambil hanya berlaku untuk cakupan lokal/faker, bukan produksi. |
| D-071 | Bahasa kode vs UI: Inggris untuk tabel, kolom, identifier Go, GUC, enum/role, URL/route, identifier DOM, dan nama file template; Indonesia untuk seluruh teks UI; nama orang/data tersimpan bebas | CONFIRMED (PO, 1 Des 2026) | Rute `/siswa` dihapus tanpa alias menjadi `/students`. Menyempurnakan `PL-043` yang sebelumnya belum mengatur rute, DOM, dan nama file. |
| D-072 | R1 diselesaikan lebih dulu dengan bukti lokal; staging, kredensial produksi, dan UAT pilot nyata dilaksanakan setelah R1 | CONFIRMED (PO, 1 Des 2026) | Dua tier penerimaan: `R1 LOCAL ACCEPTED` (unit/integrasi/E2E/CI lokal) dan `PRODUCTION READY` (staging + pilot nyata). `DONE` pada task R1 berarti lokal terverifikasi, bukan siap produksi. `BL-004`/`BL-006` tetap terbuka dan menjadi blocker pasca-R1. |
