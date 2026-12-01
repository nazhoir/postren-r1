# Development Task Breakdown — Postren (R1 MVP & Remediasi Tahap 2)

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q1–Q14` · 29 November 2026)

- **Estimasi (`Q2`)**: Menggunakan **Story Points (SP) Fibonacci** (`1, 2, 3, 5, 8`) sebagai ukuran kompleksitas relatif pada model eksekusi **1 developer + AI-assisted + human reviewer** (simulasi jam FTE lama dihapus).
- **Single Source of Truth Status**: Status aktual seluruh **53 task** (`TASK-001` s.d. `TASK-053`) dipelihara di `../08-development-tracking/task-status.md`.
- **DoD & Dependency**: DoD standar mengacu pada `definition-of-done.md` v2.0; seluruh `Deps` diselaraskan 100% dengan `task-dependencies.md` v2.0.
- **Konstanta Kanonik**: GUC tenant RLS = **`app.foundation_id`** (`PL-043`, `Q9`); kontrak API SSOT = **`openapi.yaml` (OpenAPI 3.0.3, 18 operasi)** (`Q8`).

---

## Workstream: Platform & Enablers

**TASK-001 — Skeleton clean architecture**
Parent: EPIC-00/FEAT-004 · Ref: ADR-001/002, SRS-NFR-004 · Type: ARCHITECTURE · Fungsi: Architecture & Backend · Prio: P0 · SP: 8 HIGH · Deps: — · Blocker: —
Objective: Ubah scaffold flat menjadi layout Clean Architecture Fiber v3 tanpa merusak perilaku dasar.
Implementation: `apps/web/main.go`; `packages/{domain,application,infrastructure,adapter}`; composition root manual tanpa library DI; checker import terlarang di `packages/archcheck`.
Output: layout direktori + `main.go` + import checker.
AC: `go build ./...` sukses; checker gagal bila domain mengimpor infra/`net/http`/`database/sql`; home tetap render.
Risk: LOW.

**TASK-002 — Config, logging, `/healthz`, graceful shutdown**
Parent: EPIC-00/FEAT-004 · Ref: ADR-010, SRS-NFR-010 · Type: DEVOPS/BACKEND · Fungsi: Architecture & Backend · Prio: P0 · SP: 8 HIGH · Deps: TASK-001 · Blocker: —
Objective: Satu sumber konfigurasi env dan observabilitas minimal.
Implementation: `config.Load()` (`PORT`, `DATABASE_URL`, `SESSION_SECRET`, `APP_ENV`); `log/slog` JSON + `request_id`; `GET /healthz` publik; `signal.NotifyContext` drain. *(Endpoint `/readyz` + `fail-fast` penuh ditambahkan pada `TASK-051` per `Q11`/`Q14`.)*
Output: `packages/config`, `packages/observability`, runbook singkat.
AC: `/healthz` 200 tanpa auth; `request_id` sama di log & response error; SIGTERM tanpa goroutine bocor.
Risk: LOW.

**TASK-003 — Git init & kebijakan branch**
Parent: EPIC-00 · Ref: D-004, PL-019, Q12 · Type: DEVOPS · Fungsi: DevOps & CI/CD · Prio: P0 · SP: 2 HIGH · Deps: — · Blocker: `BL-003` OPEN (branch protection server-side, dituntaskan di `TASK-052`)
Objective: Repo menjadi version-controlled dengan proteksi branch aktif sebelum pilot R1.
Implementation: Host = GitHub; `git init`; `.gitignore` (`bin/`, `output.css`, `.env`); `main`/`develop`/`feature/<id>`/`fix/<id>`; proteksi branch server-side aktif (`TASK-052`).
Output: repo git + `docs/project-management/git-policy.md`.
AC: `git status` bersih; branch tersedia; push langsung ke `main` & merge saat CI merah ditolak di server.
Risk: LOW.

**TASK-004 — CI pipeline & quality gates**
Parent: EPIC-00 · Ref: D-006, ADR-001/003, PL-020, Q12 · Type: DEVOPS · Fungsi: DevOps & CI/CD · Prio: P0 · SP: 5 HIGH · Deps: TASK-003, TASK-032 · Blocker: `BL-003` OPEN (branch protection & upgrade hard-gate Q12 di `TASK-052`)
Objective: Setiap push/PR terverifikasi otomatis dengan hard gate keamanan dan mutu.
Implementation: GitHub Actions (`.github/workflows/ci.yml`); `go test -v -race -count=1 ./...`, `go vet`, `archcheck`, `check:contract`, `check:a11y`, `govulncheck`, ditambah upgrade Q12 pada `TASK-052` (Trivy, `golangci-lint`, `gosec`, `gitleaks`, coverage gate, `migrate up/down/up`, SHA-pinned Actions).
Output: `.github/workflows/ci.yml`.
AC: PR dengan test/gate gagal tidak dapat di-merge; pipeline hijau di Go `1.27.4`.
Risk: LOW.

**TASK-005 — Docker Compose satu host + migration runner**
Parent: EPIC-00 · Ref: ADR-006/003/007, SRS-NFR-012, PL-037 · Type: DEVOPS · Fungsi: DevOps & DB · Prio: P0 · SP: 5 MEDIUM · Deps: TASK-002, TASK-006 · Blocker: —
Objective: Jalankan app + Postgres + Mailpit + migrasi `golang-migrate` yang direview DBA manusia.
Implementation: `compose.yml` app+db+mailpit+migrate+volume+healthcheck; `.env.example`; role non-superuser `postren_app`; migrasi `000001`–`000009`. *(Migrasi `000010+` & `compose.prod.yml` di `TASK-050`/`052`.)*
Output: `compose.yml`, `migrations/`, README migrasi.
AC: `docker compose config` lolos; restart DB tidak kehilangan data; `up`/`down` idempoten.
Risk: MEDIUM.

**TASK-006 — Review skema R1 oleh DBA manusia**
Parent: EPIC-01 · Ref: ADR-007, ERD §1/§10, PL-018, D-052 · Type: DISCOVERY · Fungsi: Human DBA Reviewer · Prio: P0 · SP: 5 MEDIUM · Deps: — · Blocker: — (`BL-001` RESOLVED 29 Nov 2026)
Objective: Hasilkan desain skema R1 (14 entity inti) yang disetujui & ditandatangani DBA manusia.
Implementation: Review entity R1, flag tenant-scoped, UUIDv7, RLS, retensi, enkripsi AES-256-GCM NIK/KK (`schema-review-R1.md` Q1–Q7 SIGNED 29 Nov 2026). Audit formal 6 tabel beta (`000002–000009`) dilanjutkan di `TASK-050` (`schema-review-R1.1.md`, `Q1`).
Output: `docs/technical/schema-review-R1.md` (SIGNED).
AC: DBA menandatangani Q1–Q7; seluruh open question R1 terjawab.
Risk: HIGH (RESOLVED).

**TASK-007 — DB tooling (`pgx/v5`), pool & transaksi**
Parent: EPIC-00 · Ref: ADR-003/008, D-051 · Type: DATABASE · Fungsi: Database & Backend · Prio: P0 · SP: 5 HIGH · Deps: TASK-006 · Blocker: —
Objective: Konvensi akses DB `pgx/v5` yang aman, transaksional, dan teruji terhadap Postgres nyata.
Implementation: `pgx/v5` (`pgxpool` + `pgx.RowToStructByName`); pool + `TransactionManager` dengan `ctx`; query parameterized; `pgx.ErrNoRows` → `ErrNotFound`; `SELECT ... FOR UPDATE`; selaras skema `timestamptz` & composite FK (`TASK-050`).
Output: `packages/infrastructure/persistence/postgres`, integration test pool/timeout/rollback.
AC: rollback saat error teruji pada Postgres nyata; 0 SQL konkatenasi input; timeout `ctx` membatalkan query.
Risk: LOW.

**TASK-008 — Tenant resolver (`app.foundation_id`) & RLS**
Parent: EPIC-00/FEAT-004 · Ref: ADR-011, SRS-NFR-008, AC-01-03-03, PL-043, Q9 · Type: SECURITY/DATABASE · Fungsi: Database & Security · Prio: P0 · SP: 8 MEDIUM · Deps: TASK-006, TASK-007, TASK-001 · Blocker: —
Objective: Isolasi yayasan sebagai pertahanan berlapis di level aplikasi dan PostgreSQL RLS.
Implementation: resolver tenant dari subdomain/sesi/token (bukan body client); **`SET LOCAL app.foundation_id`**; policy RLS pada seluruh tabel tenant-scoped via role non-superuser `postren_app`, ditambah role DB `postren_platform_admin` (`BYPASSRLS`, teraudit) untuk Super Admin (`TASK-050`, `Q9`).
Output: middleware resolver HTTP + policy RLS + test isolasi.
AC: 0 kebocoran lintas yayasan pada 100 percobaan; token A ditolak di tenant B; resolver HTTP penuh teruji.
Risk: HIGH.

**TASK-009 — Dokumentasi workflow lokal**
Parent: EPIC-00 · Ref: D-042, Q10 · Type: DOCUMENTATION · Fungsi: DevOps · Prio: P1 · SP: 2 HIGH · Deps: TASK-002, TASK-005 · Blocker: —
Objective: Developer baru dapat menjalankan lingkungan lokal secara mandiri dalam ≤10 menit.
Implementation: `README.md` bagian Local Development: `cp .env.example .env`, `task dev`, `task build`, `docker compose up`, port lokal, migrasi `000010+`, dan self-hosted HTMX v2.
Output: `README.md` terverifikasi di mesin bersih.
AC: urutan perintah berhasil di mesin bersih tanpa langkah tersembunyi; cocok dengan `Taskfile.yml` aktual.
Risk: LOW.

**TASK-010 — Secret management**
Parent: EPIC-00 · Ref: ADR-006, `secret-scan.md`, Q12 · Type: SECURITY · Fungsi: Security & DevOps · Prio: P0 · SP: 3 HIGH · Deps: TASK-002 · Blocker: —
Objective: Tidak ada secret di source code, container image, maupun log.
Implementation: `.env.example` placeholder; secret via env/secret store; scan repo & image (`task check:secrets`, diperkuat `gitleaks` di `TASK-052`); test token tidak tercetak di log.
Output: panduan secret + hasil scan bersih.
AC: scan working tree & history 0 secret; token/password tidak muncul di log.
Risk: LOW.

---

## Workstream: Identity, Access & Core Domain

**TASK-011 — Auth/session web + CSRF + hardening**
Parent: EPIC-01/FEAT-004 · Ref: SRS-FUNC-013/018, F-13.1, ADR-005, AC-01-03-06, PL-039/045, Q9 · Type: BACKEND/SECURITY · Fungsi: Backend & Security · Prio: P0 · SP: 8 MEDIUM · Deps: TASK-001, TASK-008 · Blocker: —
Objective: Autentikasi web aman dengan session cookie terpisah dari Bearer API.
Implementation: login NIY+password (`Argon2id`), lockout 5×/15 menit, SMTP email OTP nyata (Mailpit dev / relay staging+prod); cookie `HttpOnly`/`Secure`/`SameSite`; CSRF per sesi untuk mutasi; 2FA opsional via flag. *(Penyimpanan hash SHA-256 `session.token` dituntaskan di `TASK-050`/`051` per `Q9`.)*
Output: middleware auth/CSRF, handler login, `AccountRepository`/`SessionRepository`, test.
AC: cookie aman; POST tanpa CSRF → 403; 5 gagal → lockout; token tidak muncul di log.
Risk: MEDIUM.

**TASK-012 — API token issue/rotate/revoke**
Parent: EPIC-09/FEAT-026 · Ref: F-25.1/25.4, `POST /api/v1/auth/token`, `DELETE /api/v1/auth/tokens/{id}`, `POST /app/api-tokens`, Q8 · Type: API · Fungsi: Backend · Prio: P1 · SP: 5 HIGH · Deps: TASK-011, TASK-008 · Blocker: —
Objective: Penerbitan, rotasi, dan pencabutan token API per yayasan sesuai `openapi.yaml` SSOT.
Implementation: `POST /api/v1/auth/token` (grant kredensial), opaque token hash SHA-256, `expires_in`, audit events. *(Penambahan `DELETE /api/v1/auth/tokens/{id}` & pemindahan pertukaran sesi→token ke `POST /app/api-tokens` berproteksi CSRF sesuai `Q8` dituntaskan di `TASK-051`.)*
Output: handler + `TokenRepository` + test.
AC: expired/revoked → 401; tidak ada `foundation_id` dari body client.
Risk: LOW.

**TASK-013 — `PermissionEvaluator` (5 base role + `position_permission`)**
Parent: EPIC-01/FEAT-002 · Ref: F-2.7–2.9, F-13.8, AC-01-03-01, Q5 · Type: BACKEND · Fungsi: Backend · Prio: P0 · SP: 8 HIGH · Deps: TASK-011 · Blocker: —
Objective: Hak akses mengikuti 5 peran dasar kanonik dan jabatan dengan aturan deterministik.
Implementation: 5 base role (`platform_admin`, `staff`, `teacher`, `guardian`, `student`) + tabel `position_permission` (`action + scope + allow/deny`, `000010+`); `deny-overrides` lalu cakupan paling sempit (`Yayasan > Lembaga > Jurusan > Rombel > Mapel > Asrama > Toko > Self`); multi-jabatan deterministik; audit perubahan hak + wiring handler.
Output: domain service + repo `position_permission` + middleware + table-driven test.
AC: allow+deny → tolak; dua allow → paling sempit; urutan dibalik hasil sama; perubahan hak tercatat di `audit_log`.
Risk: LOW.

**TASK-014 — Yayasan & multi-lembaga**
Parent: EPIC-01/FEAT-001 · Ref: SRS-FUNC-001, F-1.1/1.5 · Type: BACKEND · Fungsi: Backend · Prio: P0 · SP: 8 HIGH · Deps: TASK-008, TASK-013 · Blocker: —
Objective: Satu yayasan mengelola banyak lembaga tanpa duplikasi data.
Implementation: CRUD yayasan/lembaga (profil, jenis, satu jenjang per lembaga, subdomain unik per yayasan); agregat konsolidasi dasar.
Output: domain + service + repo `pgx` + test integrasi.
AC: lembaga A tidak tampil di yayasan B; subdomain duplikat → `ErrConflict`; aturan satu jenjang per lembaga teruji.
Risk: LOW.

**TASK-015 — Data orang, NIY & proteksi PII**
Parent: EPIC-11/FEAT-006 · Ref: SRS-FUNC-018, F-18.1–18.10, Q9 · Type: BACKEND · Fungsi: Backend · Prio: P0 · SP: 5 HIGH · Deps: TASK-011, TASK-013, TASK-008 · Blocker: —
Objective: Satu sumber data per orang dengan NIY otomatis dan PII terenkripsi.
Implementation: `domain.User`/`UserView`/`Assignment`; NIY otomatis (`YYYYNNNN`); deteksi duplikat NIK per yayasan via blind index; enkripsi AES-256-GCM NIK/KK (hardening index `blind_index` + HMAC per-tenant + `pii_key_version` di `TASK-050`/`051`).
Output: domain + service + repo `pgx` + `PIIProtector` + test integrasi.
AC: NIY unik & otomatis; duplikat NIK per yayasan ditolak; NIK/KK tidak tampil di `UserView`/respons mentah.
Risk: LOW.

**TASK-046 — Klaim akun & wajib ganti password**
Parent: EPIC-11/FEAT-005 · Ref: F-18.11–18.24, AC-11-04-01/02, Q6 · Type: BACKEND/SECURITY · Fungsi: Backend & Security · Prio: P0 · SP: 5 MEDIUM · Deps: TASK-015, TASK-011, TASK-051 · Blocker: —
Objective: Pengguna dapat mengklaim akunnya sekali secara aman dan wajib mengganti password awal.
Implementation: klaim mensyaratkan **kode aktivasi sekali pakai dari admin (atau email OTP)** + **NIK & tanggal lahir** (abaikan case/spasi) + **Cloudflare Turnstile** (`Q6`); password sementara/set password baru dengan kewajiban ganti pada login pertama; rate limit + riwayat klaim/login di `audit_log`.
Output: service + handler klaim & ganti password + test integrasi.
AC: klaim ulang ditolak; pesan gagal generik; tanpa kode aktivasi/Turnstile ditolak; percobaan klaim tercatat di audit.
Risk: MEDIUM.

**TASK-047 — Relasi keluarga & riwayat pendidikan**
Parent: EPIC-11/FEAT-006 · Ref: SRS-FUNC-019, F-19.1/19.2/19.8/19.11/19.12, Q9 · Type: BACKEND · Fungsi: Backend · Prio: P0 · SP: 3 HIGH · Deps: TASK-015, TASK-017, TASK-050 · Blocker: —
Objective: Relasi wali–siswa lintas lembaga dan riwayat pendidikan append-only dapat ditelusuri.
Implementation: tabel relasi keluarga many-to-many & riwayat pendidikan (`000010+` `Q9`); peran relasi (wali utama, kontak darurat, penanggung biaya); satu wali melihat banyak anak lintas lembaga; riwayat append-only per TA dengan catatan revisi.
Output: domain + service + repo `pgx` + handler + test integrasi.
AC: riwayat lama tidak dapat ditimpa; wali melihat semua anaknya lintas lembaga; revisi tercatat di audit.
Risk: LOW.

**TASK-016 — UU PDP: 2 dasar hukum, hak subjek, `Anonymize` & retensi**
Parent: EPIC-01/FEAT-003 · Ref: F-13.9/13.10, F-17.6, AC-01-03-02/04/05, Q4 · Type: BACKEND/SECURITY · Fungsi: Backend & Security · Prio: P0 · SP: 8 HIGH · Deps: TASK-015, TASK-046, TASK-006 · Blocker: —
Objective: Memenuhi UU PDP melalui 2 dasar hukum yang jelas, hak subjek, dan retensi teraudit.
Implementation: `ConsentService` append-only, expiry 5 tahun, `Export` bebas NIK/KK, `Anonymize` + audit. *(Pemisahan 2 dasar hukum — wajib pendidikan dengan *privacy notice* vs opt-in granular di mana `Tolak` memblokir pemrosesan opsional — serta `Anonymize` penuh & worker retensi diselaraskan di `TASK-051` per `Q4`.)*
Output: domain + service + repo `pgx` + handler + test integrasi.
AC: pemrosesan opsional tanpa/ditolak consent diblokir; ekspor tanpa NIK/KK mentah; anonimisasi & penghapusan tercatat.
Risk: LOW.

**TASK-017 — Struktur akademik inti**
Parent: EPIC-02/FEAT-007 · Ref: SRS-FUNC-003, F-3.1, Q9 · Type: BACKEND · Fungsi: Backend · Prio: P0 · SP: 8 HIGH · Deps: TASK-014, TASK-008 · Blocker: —
Objective: Pengelolaan Tahun Ajaran, jenjang, rombel, mapel, dan jurusan per lembaga.
Implementation: 1 TA aktif unik per lembaga; rombel (kapasitas >0 + wali kelas); mapel (KKM 0–100, bobot >0); jurusan opsional berkuota; aturan 1 siswa 1 jurusan per lembaga menggunakan tabel pendaftaran kelas/jurusan (`000010+` `Q9`). *(F-3.2–3.9 tetap Deferred `PL-028`.)*
Output: domain + service + repo `pgx` + test integrasi.
AC: dua TA aktif ditolak (`ErrConflict`); kapasitas rombel & aturan 1 siswa 1 jurusan per lembaga teruji.
Risk: MEDIUM.

**TASK-018 — Fondasi REST `/api/v1`, error contract, idempotency**
Parent: EPIC-09/FEAT-026 · Ref: ADR-004, API-Dok §3/§7/§8, Q8, Q9 · Type: API · Fungsi: Backend · Prio: P0 · SP: 8 HIGH · Deps: TASK-002, TASK-008 · Blocker: —
Objective: Satu kontrak error, autentikasi Bearer, dan idempotency persisten untuk **18 operasi OpenAPI SSOT**.
Implementation: router `/api/v1` + `/healthz` + `/readyz`; error `{code, message, request_id}`; mapping 400/401/403/404/409/429/500; pagination allowlist; rate limit; `RejectCookie`; `Idempotency-Key` persisten via tabel `idempotency_key` (`000010+` `Q9`) + middleware tenant/RLS API penuh.
Output: middleware + store idempotency Postgres + test kontrak.
AC: semua respons memuat `request_id`; 0 fallback HTML; replay idempotency konsisten lintas restart; tenant/RLS aktif pada semua rute API.
Risk: LOW.

**TASK-019 — Handler R1 & pemetaan kontrak `openapi.yaml` SSOT**
Parent: EPIC-09/FEAT-026 · Ref: `openapi.yaml` (OpenAPI 3.0.3 — **18 operasi SSOT**), Q1, Q8 · Type: API · Fungsi: Backend · Prio: P1 · SP: 5 HIGH · Deps: TASK-018, TASK-014 · Blocker: —
Objective: Seluruh operasi terdaftar pada router Fiber sesuai `openapi.yaml` SSOT tanpa endpoint 501 palsu dan tanpa ekspansi fitur beta.
Implementation: 14 operasi awal telah diimplementasikan nyata (students, auth/token, ppdb ×3, invoices, payments ×2, attendance ×2, kpi, webhooks register/rotate) tanpa respons 501 (`CH-EXEC-060`). Penambahan 4 operasi sisanya untuk mencapai **18 operasi SSOT** (`/readyz`, `DELETE /api/v1/auth/tokens/{id}`, `GET /api/v1/webhooks`, `DELETE /api/v1/webhooks/{id}`) + pemindahan sesi→token ke `POST /app/api-tokens` CSRF (`Q8`) dilakukan pada `TASK-051`; endpoint beta R2/R3/R7 dibekukan per `Q1`.
Output: handler terstruktur + tabel pemetaan `operationId` cocok `openapi.yaml`.
AC: 100% operasi terdaftar di router & cocok `task check:contract`; 0 respons HTML pada `/api/v1/*`.
Risk: LOW.

**TASK-020 — Outbox worker & webhook HMAC/nonce/anti-SSRF**
Parent: EPIC-09/FEAT-026 · Ref: ADR-012, F-25.3, API-Dok §6, Q8, Q9 · Type: BACKEND/SECURITY · Fungsi: Backend & Security · Prio: P1 · SP: 8 MEDIUM · Deps: TASK-006, TASK-018, TASK-050 · Blocker: —
Objective: Pengiriman event webhook andal, aman dari SSRF/replay, dan tidak kehilangan event saat gagal kirim.
Implementation: `outbox_event` transaksional (perbaikan trigger + partisi retensi di `000010+` `Q9`); worker polling + retry (in-process scheduler + advisory lock `Q10`); 4 event kanonik (`student.created`, `ppdb.decided`, `payment.recorded`, `attendance.recorded`, `Q8`); HMAC-SHA256 per tenant + grace 5 menit + penolakan replay nonce + validasi anti-SSRF pada URL webhook.
Output: outbox worker + verifier + anti-SSRF validator + test integrasi.
AC: event tersimpan saat gagal kirim & dicoba ulang; nonce duplikat & IP privat/SSRF ditolak; retry tidak mengubah data utama.
Risk: MEDIUM.

---

## Workstream: Frontend & Design (Live `templ` + WCAG 2.1 AA)

**TASK-021 — Design handoff & kelengkapan spesifikasi layar R1 live**
Parent: EPIC-00/FEAT-010 · Ref: R-15, R-16, `DESIGN.md` v1.1, Q13 · Type: DESIGN · Fungsi: Frontend & UX · Prio: P1 · SP: 3 HIGH · Deps: — · Blocker: —
Objective: Satu sumber kebenaran desain untuk aplikasi `templ` live setelah pengarsipan 12 prototype HTML statis.
Implementation: `User-Flow.md` v1.1 (19 node keputusan) & `design-handoff.md`; lengkapi spesifikasi layar R1 yang kurang dan arsipkan `docs/design/prototype/` sebagai referensi historis (`TASK-053`, `Q13`).
Output: `User-Flow.md`, `design-handoff.md`, spesifikasi layar R1 live lengkap.
AC: setiap keputusan punya cabang sukses/alternatif/error; 0 kontradiksi dengan `AppSidebar`/`Sheet` (tanpa bottom nav).
Risk: LOW.

**TASK-022 — Pola state loading/empty/error (live `templ`)**
Parent: EPIC-00 · Ref: UI spec §4, R-25/27, Q13 · Type: DESIGN · Fungsi: Frontend & UX · Prio: P1 · SP: 3 HIGH · Deps: — · Blocker: —
Objective: Kosakata dan komponen state konsisten di seluruh layar R1 live `templ`.
Implementation: `state-patterns.md` + komponen skeleton/alert/empty untuk `SCR-01–03`; verifikasi kontras OKLCH ≥3:1 & `prefers-reduced-motion` langsung pada `templ` live (`TASK-053`).
Output: state pattern sheet + komponen state terverifikasi.
AC: 3 state di tiap SCR live; status teks+ikon; kontras OKLCH ≥3:1; `prefers-reduced-motion` dihormati.
Risk: LOW.

**TASK-023 — Accessibility WCAG 2.1 AA & target ≥44 px**
Parent: EPIC-00 · Ref: R-03/25/32/39, Q13 · Type: DESIGN/QA · Fungsi: Frontend & QA · Prio: P1 · SP: 3 HIGH · Deps: TASK-022 · Blocker: —
Objective: Interaksi tidak hover-only, fokus terlihat jelas, dan seluruh layar R1 lolos WCAG 2.1 AA.
Implementation: audit & perbaikan token kontras OKLCH (`TASK-053`), tombol `"Menu"` (`Sheet`) berlabel + `aria-expanded`/`aria-controls`, urutan Tab, `Escape`, dan zoom 200% asli pada `templ` live.
Output: `accessibility-checklist.md` + bukti uji live `templ`.
AC: 0 target <44 px; 0 `outline:none` tanpa pengganti; 1 `h1`/halaman; `html lang="id"`; zoom 200% lulus.
Risk: LOW.

**TASK-024 — Reuse komponen `packages/ui`**
Parent: EPIC-00 · Ref: `components.json`, UI spec §3, R-09/14/26, Q10 · Type: FRONTEND · Fungsi: Frontend · Prio: P2 · SP: 2 HIGH · Deps: TASK-021, TASK-022 · Blocker: —
Objective: Konsisten dengan preset `shadcn-templ` v2 dan token `globals.css`.
Implementation: pakai `button`/`field`/`input`/`card`/`table`/`breadcrumb`/`alert`/`skeleton`/`sidebar`/`badge`; token OKLCH via `globals.css`; target interaktif ≥44 px; self-host HTMX v2 stabil (`TASK-051`, `Q10`).
Output: komponen `packages/ui` terpakai tanpa duplikasi ad-hoc.
AC: 0 duplikasi komponen ad-hoc; tombol & item navigasi ≥44 px; 0 console error.
Risk: LOW.

**TASK-025 — API client & auth state**
Parent: EPIC-11 · Ref: F-18.x, F-13.2, UF-01 · Type: FRONTEND · Fungsi: Frontend & Backend · Prio: P0 · SP: 8 LOW-MED · Deps: TASK-018 (SS) · Blocker: —
Objective: Satu klien API & konteks sesi nyata untuk seluruh halaman `templ` R1.
Implementation: `adapter/apiclient` dengan timeout/context & error contract `{code, message, request_id}`; integrasi sesi web nyata di middleware & handler halaman `apps/web`; 401 → pesan umum; helper peran/jabatan/tenant.
Output: `adapter/apiclient` + middleware sesi web + integrasi halaman R1.
AC: 0 kredensial di HTML/log; 401/403/5xx punya state; isolasi tenant pada sesi web terverifikasi.
Risk: MEDIUM.

**TASK-026 — App shell & `AppSidebar`/`Sheet` role-aware**
Parent: EPIC-00/FEAT-010 · Ref: IA-01/02/10/11, F-13.8, R-24/39, Q13 · Type: FRONTEND · Fungsi: Frontend · Prio: P0 · SP: 5 MEDIUM · Deps: TASK-025 · Blocker: —
Objective: Satu shell responsif untuk semua layar R1 dengan navigasi per peran dan tanpa bottom navigation.
Implementation: `sidebar.Provider` → `AppSidebar` → `sidebar.Inset`; rail collapsible desktop/tablet, `Sheet` mobile via tombol `"Menu"` (`< md`); `NavMain` terfilter server-side sesuai sesi nyata; skip link & landmark.
Output: shell `templ` terhubung sesi nyata + test filter peran & browser.
AC: 375/768/1440 px tanpa horizontal scroll; `Escape` menutup `Sheet` & mengembalikan fokus; menu Wali ≠ Admin Yayasan; 0 bottom navigation.
Risk: LOW.

**TASK-027 — Form login & klaim akun (`SCR-01`) pada `templ` live**
Parent: EPIC-11/FEAT-005 · Ref: SCR-01, F-18.1–18.24, AC-11-04-01/02, Q4, Q6 · Type: FRONTEND · Fungsi: Frontend · Prio: P0 · SP: 5 MEDIUM · Deps: TASK-025, TASK-022, TASK-046 · Blocker: Menunggu `TASK-046` (FS)
Objective: Mengganti stub `/login` dengan alur masuk, klaim akun, dan wajib ganti password nyata.
Implementation: form masuk + form klaim (`kode aktivasi/OTP` + `NIK/DOB` + `Turnstile`); pengakuan *privacy notice* & pilihan consent opsional (`Q4`); state empty/loading/error; layar wajib ganti password login pertama.
Output: `login.templ`, `claim.templ`, `change_password.templ`, handler & test.
AC: error `role="alert"`/`aria-live`; tombol disabled saat loading; 1 kolom mobile; kontras OKLCH ≥4,5:1.
Risk: LOW.

**TASK-028 — Validasi form bersama (`validator/v10`)**
Parent: EPIC-11 · Ref: UI spec §4, R-27, F-18.x, Q10 · Type: FRONTEND · Fungsi: Frontend & Backend · Prio: P0 · SP: 3 HIGH · Deps: TASK-022 · Blocker: —
Objective: Satu pola validasi server-side (`validator/v10`) dan pesan error terarah di seluruh form R1.
Implementation: `go-playground/validator/v10` (`Q10`) di server + atribut `required`/`type` di HTML; error per field + ringkasan `alert.Alert` untuk form login, klaim, dan form R1 live.
Output: helper validasi terpadu + pola field error.
AC: submit kosong menghasilkan error per field terarah; zoom 200% tidak memotong pesan; screen reader mengumumkan error.
Risk: LOW.

**TASK-029 — Layar R1 `SCR-01–03` pada `templ` live**
Parent: EPIC-11/FEAT-006 · Ref: SCR-01–03, F-4.6–4.12, AC-01-01-01/02, PL-028 · Type: FRONTEND · Fungsi: Frontend · Prio: P0 · SP: 5 MEDIUM · Deps: TASK-026, TASK-027, TASK-028, TASK-021, TASK-047, TASK-053 · Blocker: —
Objective: Realisasi dashboard yayasan (`SCR-02`) dan daftar siswa/relasi wali (`SCR-03`) dengan data Postgres nyata.
Implementation: ringkasan agregat nyata dari Postgres + tabel lembaga (`SCR-02`); daftar siswa aktif, filter lembaga & relasi wali lintas lembaga (`SCR-03`, tanpa NIK/KK mentah); status teks+ikon; tabel berubah menjadi kartu di ≤640 px.
Output: `pages/students.templ`, update `pages/dashboard.templ`, rute & test.
AC: tabel → kartu di ≤640 px; 0 angka palsu/placeholder; 1 `h1` per halaman; lulus WCAG 2.1 AA.
Risk: MEDIUM.

**TASK-030 — Tenant switching context (`TeamSwitcher`)**
Parent: EPIC-01 · Ref: IA-01, F-17.5, `team_switcher.templ`, PL-030 · Type: FRONTEND · Fungsi: Frontend · Prio: P0 · SP: 5 MEDIUM · Deps: TASK-025, TASK-026 · Blocker: —
Objective: Konteks yayasan/lembaga aktif jelas, aman, dan tidak membocorkan data antar-tenant.
Implementation: `TeamSwitcher` dinamis dari session/API + logo glyph SVG Postren (`PL-030`); invalidasi cache/state saat switch; evaluasi ulang hak akses; indikator konteks aktif yang jelas.
Output: komponen switcher dinamis + handler + test.
AC: switch tidak membocorkan data tenant/lembaga sebelumnya; label deskriptif; target ≥44 px.
Risk: MEDIUM.

**TASK-031 — QA responsive breakpoints (4 browser live `templ`)**
Parent: EPIC-00 · Ref: UI spec §5, R-03/16, Q13 · Type: QA · Fungsi: QA & Frontend · Prio: P1 · SP: 3 HIGH · Deps: TASK-026, TASK-027, TASK-029, TASK-023, TASK-053 · Blocker: —
Objective: Verifikasi responsivitas & interaksi layar R1 live pada 4 browser target.
Implementation: uji `375 / 768 / 1440 px` pada `SCR-01–03` live `templ` di Chrome, Firefox, Safari (iOS/macOS), dan Edge; kumpulkan screenshot bukti, cek console, zoom 200%, dan theme toggle.
Output: laporan QA breakpoint + bukti screenshot.
AC: 0 horizontal scroll; 0 teks terpotong pada zoom 200%; `Sheet` tertutup `Escape`; 0 dead-end.
Risk: LOW.

---

## Workstream: QA & Security

**TASK-032 — Test strategy (`test-strategy.md`)**
Parent: EPIC-00 · Ref: R-03, D-006, PL-035, Q11, Q12, Q13 · Type: DOCUMENTATION/QA · Fungsi: QA Reviewer · Prio: P0 · SP: 3 HIGH · Deps: — · Blocker: —
Objective: Menetapkan standar uji menyeluruh (unit, integrasi, kontrak 18 ops, E2E 4 browser, `k6`, SAST/DAST, backup drill) dan memastikan cakupan story R1 jujur.
Implementation: `docs/project-management/test-strategy.md` v2.0 (seluruh story R1 terpetakan, `US-11-05` dipindah ke R2, 110 F-code Deferred dikecualikan, coverage gate ≥80% domain/app & ≥60% total).
Output: `docs/project-management/test-strategy.md` + matriks story R1 hijau.
AC: tiap story R1 memiliki ≥1 test otomatis lulus; 110 F-code Deferred tidak dihitung pass/fail.
Risk: LOW.

**TASK-033 — Unit test domain & application R1 (target ≥80%)**
Parent: EPIC-01 · Ref: AC-01-01-01/02, AC-01-03-01, PL-035, Q12 · Type: QA · Fungsi: QA & Backend · Prio: P0 · SP: 5 HIGH · Deps: TASK-013, TASK-015, TASK-046, TASK-047, TASK-016 (SS) · Blocker: —
Objective: Menguji seluruh aturan bisnis inti tanpa framework/DB dengan coverage ≥80%.
Implementation: table-driven test untuk 5 base role & `position_permission` deny-overrides, NIY/klaim, relasi keluarga, 2 dasar hukum UU PDP, dan akademik memakai test double murni.
Output: `*_test.go` di `packages/domain` & `packages/application`.
AC: `go test -race ./...` lolos di CI; coverage **≥80%** di `packages/domain` dan `packages/application`; tiap aturan punya kasus negatif.
Risk: LOW.

**TASK-034 — Integration test dengan Postgres nyata (`testcontainers-go`)**
Parent: EPIC-00 · Ref: ADR-003/008/014, SRS §9, Q12 · Type: QA · Fungsi: QA & Backend · Prio: P0 · SP: 8 MEDIUM · Deps: TASK-005, TASK-007, TASK-035 · Blocker: —
Objective: Memverifikasi query, transaksi, RLS, dan migrasi terhadap PostgreSQL nyata.
Implementation: `testcontainers-go` (1 container per paket + `TRUNCATE` per test); uji `404`/`408`/rollback/`SELECT ... FOR UPDATE`; dilengkapi uji `golang-migrate up/down/up` + `seed.sql` di CI (`TASK-052`).
Output: `tests/integration/`.
AC: test repeatable & parallel-safe; 0 error 500 palsu untuk not found.
Risk: MEDIUM.

**TASK-035 — Data test & fixtures dua tenant**
Parent: EPIC-00 · Ref: SRS-NFR-008, AC-01-03-03 · Type: QA · Fungsi: QA & DB · Prio: P0 · SP: 3 HIGH · Deps: TASK-006 · Blocker: —
Objective: Menyediakan data uji deterministik untuk pengujian isolasi 2 yayasan.
Implementation: `tests/fixtures/seed.sql` (Tenant A) + `seed_tenant_b.sql` (Tenant B) dengan NIY identik, konflik jabatan, consent/non-consent, dan data akademik/keuangan.
Output: `tests/fixtures/seed.sql` & `seed_tenant_b.sql`.
AC: pemuatan ulang deterministik; dua tenant tidak saling melihat data.
Risk: LOW.

**TASK-036 — Contract check `openapi.yaml` SSOT (18 operasi)**
Parent: EPIC-09 · Ref: Q8, API-Dok §4, `openapi.yaml` · Type: QA · Fungsi: QA & Backend · Prio: P1 · SP: 5 HIGH · Deps: TASK-019 · Blocker: —
Objective: Memastikan router dan respons aplikasi cocok 100% dengan `openapi.yaml` (OpenAPI 3.0.3, 18 operasi SSOT).
Implementation: `TestContractMatchesOpenAPI` (`task check:contract`) memverifikasi method, path, `operationId`, error shape `{code, message, request_id}`, pagination allowlist, 409/429, dan `RejectCookie`. *(Diperbarui dari 14 → 18 operasi di `TASK-051`.)*
Output: `tests/contract/` + step wajib di CI.
AC: 18/18 operasi cocok tanpa drift; error shape valid untuk seluruh operasi.
Risk: LOW.

**TASK-037 — Isolasi tenant otomatis (100× percobaan)**
Parent: EPIC-00/FEAT-004 · Ref: SRS-NFR-008, ADR-011, Q9 · Type: QA/SECURITY · Fungsi: QA & Security · Prio: P0 · SP: 8 HIGH · Deps: TASK-034, TASK-008, TASK-035 · Blocker: —
Objective: Membuktikan 0 kebocoran lintas yayasan di level aplikasi maupun RLS Postgres (`app.foundation_id`).
Implementation: `tests/integration/tenant_isolation_test.go` menjalankan 100 percobaan akses lintas tenant melalui role non-superuser `postren_app` & memverifikasi entri audit.
Output: `tests/integration/tenant_isolation_test.go`.
AC: 0 kebocoran dari 100 percobaan; 100 percobaan tercatat pada `audit_log`.
Risk: HIGH.

**TASK-038 — Playwright E2E alur kritis R1 (4 browser live `templ`)**
Parent: EPIC-11 · Ref: AC-01-01-01, AC-01-03-01/03, PL-032, Q13 · Type: QA · Fungsi: QA · Prio: P0 · SP: 8 MEDIUM · Deps: TASK-035, TASK-027, TASK-029, TASK-030, TASK-053 · Blocker: —
Objective: Menjamin alur inti R1 bebas regresi langsung pada aplikasi `templ` live.
Implementation: Playwright E2E untuk alur R1: klaim akun + wajib ganti password → login NIY → switcher konteks → buat lembaga/jabatan/akademik → daftar siswa & relasi keluarga (`SCR-03`) → UU PDP consent/privacy notice → absensi multi-lembaga; menggunakan fixture 2 tenant. *(Absensi offline `US-11-05` di luar R1 sesuai `Q3`.)*
Output: konfigurasi Playwright + suite E2E di CI/staging.
AC: 100% skenario R1 lulus pada **Chrome, Firefox, Safari (WebKit), dan Edge** (`Q13`).
Risk: MEDIUM.

**TASK-039 — Accessibility WCAG 2.1 AA audit & regression check (live `templ`)**
Parent: EPIC-00 · Ref: R-13, SRS-NFR-014, Q13 · Type: QA · Fungsi: QA · Prio: P1 · SP: 3 MEDIUM · Deps: TASK-027, TASK-029, TASK-030, TASK-053 · Blocker: —
Objective: Memastikan seluruh layar R1 live lolos WCAG 2.1 AA di mode terang dan gelap.
Implementation: audit otomatis (`tests/a11y` / axe) + uji manual keyboard-only, kontras OKLCH, focus-trap pada `Sheet`, dan zoom 200% langsung pada aplikasi `templ` live.
Output: `docs/technical/a11y-audit.md` terbaru + regression test.
AC: 0 temuan CRITICAL/HIGH WCAG 2.1 AA; semua kontrol dapat dijangkau keyboard.
Risk: LOW.

**TASK-040 — UAT berbasis persona & bug verification loop (`BL-006`)**
Parent: EPIC-00 · Ref: R-01, R-16, PL-036, Q3, Q13 · Type: QA · Fungsi: Human Reviewer / QA + Yayasan Pilot · Prio: P0 · SP: 5 MEDIUM · Deps: TASK-038, TASK-037, TASK-052 · Blocker: **`BL-006` REOPENED** (akuisisi yayasan pilot nyata, `Q3`)
Objective: Memvalidasi alur R1 oleh pengguna nyata 4 persona pada aplikasi `templ` live sebelum Go-Live.
Implementation: eksekusi `docs/project-management/uat-plan.md` v2.0 (Admin Yayasan, Staf/TU, Guru, Wali) pada `staging`; pelaporan bug dengan `request_id` + *Bug Fix Brief* + regression test + retest pelapor; penandatanganan Go/No-Go.
Output: hasil UAT persona terisi, bug log tertutup, tabel Go/No-Go ditandatangani.
AC: 100% skenario UAT persona PASS; 0 defect BLOCKER/HIGH OPEN; yayasan pilot nyata menandatangani sign-off.
Risk: MEDIUM.

**TASK-041 — Audit logging append-only**
Parent: EPIC-01 · Ref: SRS-NFR-009, F-13.3, AC-01-02-02, Q9 · Type: SECURITY · Fungsi: Security & Backend · Prio: P1 · SP: 5 MEDIUM · Deps: TASK-007, TASK-034 · Blocker: —
Objective: 100% mutasi sensitif tercatat secara append-only dan tidak dapat dimodifikasi.
Implementation: tabel `audit_log` dengan trigger anti-UPDATE/DELETE; hook audit pada seluruh mutasi sensitif (auth/klaim, perubahan hak `position_permission`, PDP consent/anonymize, keuangan/ledger, webhook, serta akses `postren_platform_admin`).
Output: `AuditService` + `AuditRepository` + wiring hook lengkap + test.
AC: tiap mutasi sensitif menghasilkan 1 entri audit; `UPDATE`/`DELETE` pada `audit_log` ditolak DB.
Risk: LOW.

**TASK-042 — Dependency & image vulnerability scan**
Parent: EPIC-00 · Ref: D-006, ADR-003, Q12 · Type: SECURITY · Fungsi: Security & DevOps · Prio: P1 · SP: 3 HIGH · Deps: TASK-004 · Blocker: —
Objective: Dependensi Go dan container image bebas CVE `HIGH`/`CRITICAL`.
Implementation: `govulncheck ./...` hard gate + Dependabot + `vulnerability-log.md`; penggantian Docker Scout advisory menjadi **Trivy** (`trivy fs` & `trivy image`) hard gate di `TASK-052` (`Q12`).
Output: workflow scan + `vulnerability-log.md` + baseline.
AC: 0 CVE `HIGH`/`CRITICAL` OPEN tanpa waiver tertulis; temuan `MEDIUM` memiliki owner bernama & due date.
Risk: LOW.

**TASK-043 — Threat model review**
Parent: EPIC-00 · Ref: SRS §10, R-07/08, D-040, Q4, Q6, Q9 · Type: SECURITY · Fungsi: Security · Prio: P1 · SP: 5 MEDIUM · Deps: TASK-008, TASK-011 · Blocker: —
Objective: Seluruh ancaman privasi, autentikasi, SSRF, dan isolasi tenant terpetakan dan memiliki bukti mitigasi.
Implementation: STRIDE pada login/klaim, PPDB publik, pembayaran/ledger, webhook/outbox, dan ekspor/anonimisasi data anak (`docs/technical/threat-model.md`); menutup seluruh temuan HIGH termasuk `R-07`, SHA-256 session, anti-SSRF, dan nonce replay melalui `TASK-050`/`051`.
Output: `docs/technical/threat-model.md` terverifikasi terhadap kode akhir.
AC: tiap ancaman HIGH memiliki mitigasi aktif + bukti test; `R-07` & `R-08` tertutup.
Risk: LOW.

**TASK-044 — Rate limiting sesuai kontrak**
Parent: EPIC-09 · Ref: API-Dok §8, F-25.4, PL-036 · Type: SECURITY · Fungsi: Security & Backend · Prio: P1 · SP: 5 MEDIUM · Deps: TASK-011, TASK-002 · Blocker: —
Objective: Membatasi abuse pada API, PPDB publik, login, dan klaim akun tanpa melanggar kontrak JSON.
Implementation: `ratelimit.API()` (60/min/token) di `/api/v1`, `ratelimit.PPDB()` (10/min/IP) di `/api/v1/ppdb`, serta rate limit login & klaim akun; respons `429 RATE_LIMITED` dengan `request_id`; `/healthz` & `/readyz` bebas limit.
Output: middleware limiter + test integrasi.
AC: request melewati kuota → `429` JSON + `request_id`; pengguna normal tidak terdampak.
Risk: LOW.

**TASK-045 — Local & staging smoke check**
Parent: EPIC-00 · Ref: D-004, ADR-010, Q11 · Type: DEVOPS/QA · Fungsi: DevOps & QA · Prio: P2 · SP: 2 HIGH · Deps: TASK-009 · Blocker: —
Objective: Memastikan alur build, Compose, migrasi, healthcheck, dan test konsisten ujung ke ujung.
Implementation: eksekusi `task build`, `docker compose up`, `/healthz`, `/readyz`, `/api/v1/students`, dan `go test ./...`; catat versi toolchain di `README.md`.
Output: checklist smoke di `README.md` terverifikasi.
AC: semua perintah sukses berurutan; versi toolchain tercatat akurat.
Risk: LOW.

---

## Workstream: Pasca-R1 Deferred & Beta Terkendali

**TASK-048 — Integrasi Dapodik/EMIS (Deferred pasca-R1)**
Parent: EPIC-09/11 · Ref: PL-040, Q3 · Type: INTEGRATION · Fungsi: — · Prio: P3 · SP: — · Deps: — · Blocker: Deferred pasca-R1 (`PL-040`)
Objective: Sinkronisasi data siswa/rombel dari Dapodik/EMIS pada rilis R7 setelah pilot R1 selesai.
Implementation: port `SiswaExternalSource` + adapter nyata (tidak dikerjakan di R1).
Output: backlog R7.
AC: tidak ada fitur atau endpoint R1 yang bergantung pada task ini.
Risk: MEDIUM.

**TASK-049 — Ledger pembayaran manual/tunai (`payment_ledger` append-only)**
Parent: EPIC-04/09 · Ref: TM-01 (`threat-model.md`), PL-039, Q1 · Type: BACKEND/DATABASE · Fungsi: Backend & DBA · Prio: P1 · SP: 5 HIGH · Deps: TASK-006, TASK-007, TASK-008 · Blocker: —
Objective: Mencatat pembayaran transfer manual/tunai dan koreksinya secara append-only & teraudit.
Implementation: `migrations/000002_payment_ledger.*.sql` (RLS + trigger anti-UPDATE/DELETE), `domain.PaymentLedger`, `PaymentService` + audit, repo `pgx`, test integrasi (`CH-EXEC-046/064`). Masuk cakupan audit DBA formal `schema-review-R1.1.md` pada `TASK-050` (`Q1`).
Output: migrasi `000002`, service, repo, test integrasi.
AC: mutasi menghasilkan entri baru; `UPDATE`/`DELETE` ditolak trigger DB; audit tercatat.
Risk: HIGH (DONE; audit formal beta di `TASK-050`).

---

## Workstream: Remediasi Tahap 2 (`Q1–Q14`)

**TASK-050 — Tahap 2A: Audit DBA Beta (`schema-review-R1.1.md`) & Migrasi Forward-Only `000010+`**
Parent: EPIC-00/01 · Ref: Q1, Q5, Q9, Q14 · Type: DATABASE/SECURITY · Fungsi: Database + Human DBA Reviewer · Prio: P0 · SP: 8 MEDIUM · Deps: TASK-005, TASK-006 · Blocker: —
Objective: Menutup gap audit 6 tabel beta (`000002–000009`) dan menerapkan seluruh perbaikan integritas & keamanan skema secara forward-only.
Implementation: susun & tandatangani `docs/technical/schema-review-R1.1.md`; tulis migrasi forward-only `000010+` mencakup `timestamptz`, perbaikan trigger `outbox_event` + partisi retensi, index `blind_index` + kolom `pii_key_version`, composite FK tenant-scoped, kolom hash SHA-256 `session.token`, tabel `position_permission` (`action + scope + allow/deny`), tabel `idempotency_key`, tabel relasi keluarga & pendaftaran kelas/jurusan, serta role DB `postren_platform_admin` (`BYPASSRLS`, teraudit).
Output: `schema-review-R1.1.md` (SIGNED DBA), `migrations/000010+.*.sql`, update `seed.sql` & test integrasi.
AC: DBA menandatangani `schema-review-R1.1.md` & migrasi `000010+`; `golang-migrate up/down/up` + `seed.sql` lulus di Postgres nyata; 100× test isolasi tenant tetap 0 kebocoran.
Risk: HIGH.

**TASK-051 — Tahap 2B: Hardening Keamanan, Kontrak 18 Operasi SSOT & Worker**
Parent: EPIC-00/01/09 · Ref: Q4, Q6, Q8, Q9, Q10, Q14 · Type: BACKEND/SECURITY · Fungsi: Backend & Security · Prio: P0 · SP: 8 MEDIUM · Deps: TASK-050 · Blocker: —
Objective: Menutup seluruh celah keamanan kode, menyelaraskan 18 operasi `openapi.yaml` SSOT, dan mengaktifkan worker/validasi R1.
Implementation: konfigurasi `fail-fast` saat startup; simpan hash SHA-256 `session.token`; proteksi anti-SSRF pada webhook URL; HMAC `blind_index` per-tenant + `pii_key_version`; lengkapi 18 operasi (`GET /readyz` cek DB, `DELETE /api/v1/auth/tokens/{id}`, `GET/DELETE /api/v1/webhooks`) + pindahkan sesi→token ke `POST /app/api-tokens` CSRF; 4 event webhook kanonik + outbox worker/retry + penolakan nonce replay via in-process scheduler + advisory lock; 2 dasar hukum UU PDP + `Anonymize` penuh; validasi `validator/v10`; self-host HTMX v2 stabil; adapter penyimpanan S3/MinIO (`{foundation_id}/{category}/{uuid}`); bekukan ekspansi endpoint beta R2/R3/R7.
Output: kode hardening + `tests/contract` 18/18 + test keamanan & integrasi.
AC: `task check:contract` lulus 18/18 operasi; seluruh temuan HIGH di `threat-model.md` tertutup dengan bukti test; `go test -race ./...` hijau.
Risk: HIGH.

**TASK-052 — Tahap 2C: Clean Repo, Branch Protection, CI Hard-Gates & Baseline Produksi**
Parent: EPIC-00 · Ref: Q11, Q12, Q14, `BL-003` · Type: DEVOPS/SECURITY · Fungsi: DevOps & Security · Prio: P0 · SP: 5 MEDIUM · Deps: TASK-004, TASK-050 · Blocker: `BL-003` (migrasi repo/plan), `BL-004` (kredensial staging/prod)
Objective: Mengaktifkan proteksi merge nyata, hard gate CI penuh, dan kesiapan deploy staging/produksi yang teruji beban & backup.
Implementation: buat repo bersih (atau arsipkan history 2024 + hapus integrasi Vercel) & aktifkan branch protection pada `main`/`develop`; perbarui `.github/workflows/ci.yml` dengan SHA-pinned Actions, **Trivy** hard gate (menggantikan Docker Scout), `golangci-lint`, `gosec`, `gitleaks`, phased coverage gate (≥60% total, ≥80% `domain`/`application`), dan uji `golang-migrate up/down/up` + `seed.sql`; siapkan `compose.prod.yml` + Caddy TLS 1.2+ + lingkungan `staging` terpisah + job `pg_dump` terenkripsi harian ke S3/R2 + alerting + script `k6` (200 CCU / 50 RPS / API p95 < 300 ms) + tagged CD/release & rollback SOP.
Output: `.github/workflows/ci.yml`, `compose.prod.yml`, Caddyfile, backup/restore script, `k6` script, SOP rollback, bukti branch protection aktif.
AC: PR dengan CI merah tertolak di server (`BL-003` CLOSED); seluruh hard gate CI hijau; backup/restore drill RPO ≤24 jam & `k6` target lulus di `staging`.
Risk: HIGH.

**TASK-053 — Tahap 2D: WCAG 2.1 AA OKLCH, Spek R1 & Pengarsipan Prototype Statis**
Parent: EPIC-00/FEAT-010 · Ref: Q13, Q14 · Type: DESIGN/FRONTEND · Fungsi: Frontend & QA · Prio: P0 · SP: 5 MEDIUM · Deps: TASK-022, TASK-023 · Blocker: —
Objective: Memastikan sistem desain & UI live `templ` patuh WCAG 2.1 AA dan bebas ambiguitas dari prototype HTML lama.
Implementation: perbaiki pasangan kontras OKLCH di `packages/ui/styles/globals.css` agar lulus WCAG 2.1 AA (mode terang & gelap); lengkapi spesifikasi layar & state pattern R1 yang masih kurang; beri penanda arsip historis pada 12 file di `docs/design/prototype/`; siapkan harness audit a11y & cross-browser (Chrome, Firefox, Safari iOS/macOS, Edge) langsung terhadap aplikasi `templ` live.
Output: `globals.css` terverifikasi AA, spesifikasi R1 lengkap, penanda arsip prototype, laporan uji a11y live.
AC: 0 pelanggaran kontras WCAG 2.1 AA pada `templ` live; 0 referensi aktif ke bottom navigation; 12 prototype statis bertanda arsip historis.
Risk: MEDIUM.
