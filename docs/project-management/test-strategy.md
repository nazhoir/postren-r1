# Test Strategy — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi Q1–Q14)
Tanggal: 29 November 2026 · Owner: QA Lead / Human Reviewer · Ref: `TASK-032`, `D-006`, `PL-035`, `Q1`, `Q3`, `Q8`, `Q11`, `Q12`, `Q13`, DoR/DoD

## 1. Tujuan & Ruang Lingkup

Pengujian berjalan terintegrasi sejak awal milestone (bukan menumpuk di akhir rilis). Dokumen ini menetapkan:

1. Matriks cakupan story R1 dengan status yang jujur terhadap kode nyata.
2. Piramida pengujian: Unit, Integrasi DB (`testcontainers-go`), Kontrak API (18 operasi `openapi.yaml`), E2E & Aksesibilitas pada aplikasi `templ` live, Load/Performance (`k6`), Keamanan (SAST/DAST), serta Backup/Restore drill.
3. Lingkungan uji, siklus data uji, dan standar browser lintas-platform.
4. Aturan kelulusan story, coverage gate bertahap, serta jurnal bukti hasil test.

Strategi ini **tidak** mengklaim cakupan atas test yang belum ditulis atau gate yang belum aktif.

## 2. Sumber Kebenaran

- PRD §9 (R1 = Fondasi & pilot, roadmap tunggal `R1–R7`) · `2 User Stories.md` · `4 Acceptance Criteria.md` + reverse matrix
- `docs/technical/openapi.yaml` (OpenAPI 3.0.3 — **18 operasi SSOT**) · `docs/technical/SRS.md` · `docs/technical/threat-model.md`
- `docs/07-development-planning/task-breakdown.md` · `docs/08-development-tracking/task-status.md` · `docs/08-development-tracking/blocker-log.md`

## 3. Matriks Cakupan Story R1 (Snapshot 29 November 2026)

Status `NO TEST` = belum ada test otomatis yang memetakan AC. `PARTIAL` = sebagian AC teruji (mis. unit/integrasi domain lulus, tetapi coverage <80%, UI live/E2E belum lengkap, atau ada gap AC terbuka). `PASS` = seluruh AC terpetakan, test hijau dengan `-race` di CI, dan 0 defect CRITICAL/HIGH.

| Story | AC | F-code | Task Terkait | Status Pengujian Saat Ini | Target Penutupan |
|---|---|---|---|---|---|
| `US-01-01` — Admin buat lembaga & jabatan hierarki | `AC-01-01-01/02` | `F-1.1`, `F-2.7–2.9` | `TASK-013`, `TASK-014`, `TASK-029` | **PARTIAL** — Integrasi `OrganizationService` & unit `PermissionEvaluator` hijau; `position_permission` DB (`000010+`), audit perubahan hak, dan UI live `SCR-02/03` masih berjalan | `TASK-013`, `TASK-029`, `TASK-033`, `TASK-038` |
| `US-01-03` — Hak, UU PDP (2 dasar hukum), isolasi & retensi | `AC-01-03-01…09` | `F-13.8–13.10`, `F-17.6` | `TASK-008`, `TASK-013`, `TASK-016`, `TASK-037` | **PARTIAL** — Isolasi 100× RLS & integrasi `ConsentService` hijau; pembaruan `AC-01-03-01` (5 base role + `position_permission`), 2 dasar hukum UU PDP, dan worker retensi masih berjalan | `TASK-016`, `TASK-033`, `TASK-038` |
| `US-11-04` — NIY otomatis & klaim akun | `AC-11-04-01/02` | `F-18.1–18.24` | `TASK-015`, `TASK-046`, `TASK-027` | **PARTIAL** — `UserService` NIY/duplikat NIK/AES-256-GCM teruji integrasi; klaim akun (`TASK-046`: kode aktivasi/OTP + NIK/DOB + Turnstile) & UI `SCR-01` (`TASK-027`) belum diimplementasi | `TASK-046`, `TASK-027`, `TASK-033`, `TASK-038` |
| `US-11-06` — Data orang, relasi keluarga & absensi multi-lembaga | `AC-11-06-01/02` | `F-8.1–8.7`, `F-4.6–4.12` | `TASK-047`, `TASK-019`, `TASK-038` | **PARTIAL** — API absensi dasar teruji integrasi; tabel/service relasi keluarga & riwayat pendidikan (`TASK-047`) serta E2E multi-lembaga (`TASK-038`) belum diimplementasi | `TASK-047`, `TASK-038` |

> **Pemindahan Cakupan ke R2 (`Q3`, `Q10`, `ADR-015`):**
> - **`US-11-05` — Absensi offline + sinkron (`AC-11-05-01/02`, `F-21.1–21.9`)** dipindahkan ke **R2** (sejalan dengan jadwal PWA offline R2/R5) dan **tidak** masuk hitungan kelulusan pilot R1.

## 4. Register Deferred (Dikecualikan)

Sebanyak 110 dari 300 F-code berstatus **Deferred** (`D-021`, reverse matrix AC). F-code Deferred **tidak dihitung dalam pass/fail** dan tidak diberi test pada strategi R1 (contoh: `F-3.2–3.9`, `F-4.1`, `F-9.1`, `F-20.1`, `F-23.11`). Promosi F-code Deferred ke Covered memerlukan user story + AC baru serta persetujuan Product Owner lewat change log.

## 5. Piramida & Jenis Pengujian

### 5.1 Unit Test & Coverage Gate (`Q12`)
- Menguji aturan domain dan application (`packages/domain`, `packages/application`) secara terisolasi memakai test double murni.
- **Phased Coverage Gate (wajib sebelum pilot R1)**:
  - **≥80%** pada `packages/domain` dan `packages/application`.
  - **≥60%** total repository.
- Status aktual terakhir: `domain` 61,8% dan `application` 20,0% (`TASK-033` masih `IN REVIEW` hingga melewati ambang ≥80%).

### 5.2 Integration Test Database & Migrasi (`Q9`, `Q12`)
- Menggunakan PostgreSQL nyata melalui `testcontainers-go` (satu container per paket + `TRUNCATE` antar-test agar paralel-aman dan deterministik).
- Menguji urutan **`golang-migrate` `up` → `down` → `up`** serta pemuatan `tests/fixtures/seed.sql` dan `seed_tenant_b.sql` pada CI.
- Mencakup uji isolasi tenant 100× percobaan lewat role non-superuser `postren_app` (GUC `app.foundation_id`), audit `postren_platform_admin`, `SELECT ... FOR UPDATE`, rollback transaksi, trigger append-only `payment_ledger` & `audit_log`, serta `Idempotency-Key` persisten.

### 5.3 API Contract Test — 18 Operasi `openapi.yaml` (`Q8`)
- `tests/contract/` (`task check:contract`) memverifikasi 18/18 operasi pada `docs/technical/openapi.yaml` (OpenAPI 3.0.3 SSOT): `/healthz`, `/readyz`, `POST /api/v1/auth/token`, `DELETE /api/v1/auth/tokens/{id}`, students, ppdb (×3), invoices, payments (×2), attendance (×2), kpi, dan webhooks (`GET/POST/DELETE/rotate`), ditambah endpoint web berproteksi CSRF `POST /app/api-tokens`.
- Memverifikasi error contract `{code, message, request_id}`, penolakan cookie (`RejectCookie`), pagination allowlist, rate limit 429, serta 4 event webhook kanonik (`student.created`, `ppdb.decided`, `payment.recorded`, `attendance.recorded`).

### 5.4 E2E, Cross-Browser & Aksesibilitas WCAG 2.1 AA (`Q13`)
- Dijalankan **langsung pada aplikasi `templ` live** menggunakan Playwright (`TASK-038`, `TASK-039`, `TASK-031`). 12 file HTML statis di `docs/design/prototype/` telah **diarsipkan sebagai referensi historis** dan tidak lagi menjadi objek pengujian utama.
- **Matriks Browser & Viewport**:
  | Browser / Engine | Platform Target | Viewport Uji |
  |---|---|---|
  | Chromium (Chrome) | Desktop & Android mobile emulation | `375 px`, `768 px`, `1440 px` |
  | Firefox (Gecko) | Desktop | `375 px`, `768 px`, `1440 px` |
  | WebKit (**Safari**) | **iOS & macOS** | `375 px`, `768 px`, `1440 px` |
  | Microsoft **Edge** | Desktop (Windows) | `768 px`, `1440 px` |
- **Kriteria Aksesibilitas**: 0 temuan CRITICAL/HIGH WCAG 2.1 AA, kontras OKLCH terverifikasi (≥4,5:1 teks normal, ≥3:1 komponen UI/fokus), target sentuh ≥44 px, navigasi keyboard-only + `Escape` pada `Sheet` `"Menu"`, zoom 200% tanpa teks terpotong, dan penghormatan `prefers-reduced-motion`.

### 5.5 Load & Performance Testing (`k6` — `Q11`)
- Dijalankan terhadap lingkungan **`staging`** (`compose.prod.yml` + Caddy TLS 1.2+ + PostgreSQL nyata) sebelum Go-Live R1 dan setiap perubahan skema/indeks besar.
- **Target Baseline Produksi R1**:
  - Konkurensi: **200 CCU** (*Concurrent Users*).
  - Throughput: **50 RPS** (*Requests Per Second*).
  - Latensi API: **p95 < 300 ms** (termasuk query dengan RLS aktif).
  - Error rate: **< 0,5%** (tidak termasuk respons 429 yang memang diuji).
- Skenario `k6`: campuran login/sesi, daftar siswa berpaginasi, pencatatan absensi, cek status PPDB publik, dan pembacaan KPI agregat lintas 2+ tenant.

### 5.6 Keamanan — SAST, Dependency/Image Scan & DAST (`Q12`)
- **SAST & Static Analysis (CI Hard Gate)**: `golangci-lint`, **`gosec ./...`**, `packages/archcheck`, dan **`gitleaks`** (secret scan working tree & history).
- **Supply-Chain & Image CVE (CI Hard Gate)**: `govulncheck ./...` dan **Trivy** (`trivy fs` + `trivy image`, **menggantikan Docker Scout advisory**); 0 CVE `HIGH`/`CRITICAL` tanpa waiver tertulis.
- **DAST & Uji Keamanan Runtime (Pre-Pilot Staging)**: OWASP ZAP baseline scan terhadap `staging` (verifikasi header keamanan Caddy TLS 1.2+, cookie `HttpOnly/Secure/SameSite`, CSRF, anti-XSS/SQLi), ditambah automated security tests untuk lockout 5×/15m, Turnstile, `X-Link-Token` ≥128-bit + DOB, serta HMAC webhook + anti-replay nonce.

### 5.7 Backup & Restore Drill (`Q11`)
- Dilakukan minimal sekali sebelum pilot Go-Live R1 dan dijadwalkan berkala di operasional.
- Prosedur: jalankan job `pg_dump` terenkripsi ke bucket S3/R2, unduh arsip backup ke instance Postgres staging kosong, dekripsi & pulihkan, lalu verifikasi jumlah baris tenant, integritas RLS, dan endpoint `/readyz` (`200 OK`).
- **Kriteria Lulus**: membuktikan **RPO ≤ 24 jam** dan **RTO ≤ 4 jam** (R1; WAL PITR dengan RPO ≤ 15 menit direncanakan pada R3).

## 6. Lingkungan Uji & Siklus Hidup Data Uji

| Lingkungan | Infrastruktur | Sumber Data | Aturan Kebersihan Data |
|---|---|---|---|
| **Lokal / CI Unit** | Go 1.27.4 (`-race` wajib di Linux CI) | Test double in-memory | Stateless, deterministik |
| **CI Integration / Contract** | Postgres via `testcontainers-go` | `tests/fixtures/seed.sql` + `seed_tenant_b.sql` | Migrasi `up/down/up` + `TRUNCATE` per test |
| **Staging (E2E, k6, DAST, UAT)** | VPS/host terpisah dengan `compose.prod.yml`, Caddy TLS 1.2+, Mailpit/SMTP staging, MinIO/S3 staging | Seed pilot sintetis / teranonimisasi | Reset terjadwal antar-siklus; **dilarang** menyalin PII produksi mentah ke staging |

## 7. Aturan Kelulusan Story

Sebuah story dinyatakan **PASS** hanya jika:
1. Ada test otomatis (`*_test.go` dan/atau Playwright E2E) yang memetakan AC-nya secara eksplisit.
2. Seluruh suite hijau pada CI Linux dengan `go test -v -race -count=1 ./...` serta memenuhi coverage gate (≥80% domain/app, ≥60% total).
3. Seluruh kriteria DoD terpenuhi: code review selesai, 0 defect CRITICAL/HIGH (`D-006`), dan dokumentasi/kontrak sinkron.
4. Status `Covered` di matriks AC berarti memiliki story+AC — **bukan** berarti sudah memiliki test. Demo manual tidak mengubah status menjadi `DONE`.

## 8. Peta Task Pengujian per Milestone (Diselaraskan dengan `task-breakdown.md`)

| Milestone / Sprint Asal | Task Test / QA | Fokus | Status Aktual |
|---|---|---|---|
| M0 / S1 | `TASK-032`, `TASK-006`, `TASK-035` | Test strategy, DBA sign-off R1, fixture dua tenant | `006`/`035` DONE; `032` IN REVIEW (diperbarui ke v2.0 Q1–Q14) |
| M1 / S2 | `TASK-008`, `TASK-011`, `TASK-013`, `TASK-018` | RLS, Auth/CSRF, RBAC `position_permission`, fondasi REST | `011` DONE; `008`/`013`/`018` IN REVIEW (hardening `000010+`) |
| M2 / S3 | `TASK-015`, `TASK-016`, `TASK-017`, `TASK-019`, `TASK-046`, `TASK-047` | Integrasi domain inti, PDP, klaim akun, relasi keluarga, kontrak 18 operasi | `015`/`016`/`019` DONE (update ke 18 ops/Q4–Q8); `017` IN REVIEW; `046`/`047` READY |
| M3–M4 / S4 | `TASK-033`, `TASK-034`, `TASK-036`, `TASK-037`, `TASK-039`, `TASK-031`, `TASK-041`, `TASK-042` | Unit domain/app (≥80%), integrasi DB, kontrak 18 ops, isolasi 100×, a11y live `templ`, audit, vuln scan Trivy | `034`/`036`/`037`/`042` DONE (update Trivy & 18 ops); `031`/`033`/`039`/`041` IN REVIEW |
| M5 / S5 | `TASK-038`, `TASK-040`, `TASK-043`, `TASK-044`, `TASK-045` | Playwright E2E live `templ` (4 browser), UAT persona pilot, threat model, rate limit, smoke + k6 + backup drill | `044`/`045` DONE; `040`/`043` IN REVIEW; `038` READY |

## 9. Integrasi CI & Jurnal Hasil Test

- CI GitHub Actions (`.github/workflows/ci.yml`) menjalankan `go test -v -race -count=1 ./...` di runner Linux (host Windows lokal memakai `go test ./... -count=1` bersifat PROVISIONAL karena CGO=0).
- Peningkatan CI wajib sesuai **Q12**: mengganti Docker Scout advisory dengan **Trivy** hard gate, menambahkan `golangci-lint`, **`gosec`**, **`gitleaks`**, coverage gate bertahap, uji `golang-migrate up/down/up` + `seed.sql`, serta SHA-pinning Actions dan aktivasi branch protection (`BL-003`).

| Tanggal | Perintah / Run | Paket / Ruang Lingkup | Gagal | Skip | Bukti | Status |
|---|---|---|---:|---:|---|---|
| 28 Nov 2026 | `go test ./... -count=1` | 4 paket fondasi awal | 0 | 0 | output terminal | PROVISIONAL |
| 28 Nov 2026 | `task check:imports` | `packages/archcheck` | 0 | 0 | ok packages/archcheck | PASS |
| 28 Nov 2026 | CI `ci` PR run `46166564188` | 15/15 step termasuk `-race` & `docker build` | 0 | 0 | https://github.com/nazhoir/postren/actions/runs/46166564188 | PASS |
| 28 Nov 2026 | CI `ci` PR run `46167296816` | 15/15 step | 0 | 0 | https://github.com/nazhoir/postren/actions/runs/46167296816 | PASS |
| 28 Nov 2026 | CI `ci` push run `46167740168` | Branch `postren-2026` pasca-merge PR #1 | 0 | 0 | https://github.com/nazhoir/postren/actions/runs/46167740168 | PASS |
| 29 Nov 2026 | CI `ci` PR run `46169719344` | 15/15 step (`TASK-010`) | 0 | 0 | https://github.com/nazhoir/postren/actions/runs/46169719344 | PASS |
| 29 Nov 2026 | CI `ci` PR run `46171251104` | Gagal di `Check secrets` (`task` CLI hilang) → diperbaiki | 1 | — | https://github.com/nazhoir/postren/actions/runs/46171251104 | FAIL → FIXED |
| 29 Nov 2026 | CI `ci` PR run `46171670914` | 15/15 step; `govulncheck` PASS; Scout advisory gagal auth | 0 | 0 | https://github.com/nazhoir/postren/actions/runs/46171670914 | PASS |
| 29 Nov 2026 | CI `ci` PR run `46173391396` | 15/15 step (`TASK-021`) | 0 | 0 | https://github.com/nazhoir/postren/actions/runs/46173391396 | PASS |
| 29 Nov 2026 | Verifikasi lokal akhir pra-remediasi (`CH-EXEC-065`) | `go build`, `go test ./...`, `check:contract` (14 ops), `check:a11y`, `check:secrets`, 19 test integrasi testcontainers | 0 | 0 | Log tracking `CH-EXEC-062..065` | PASS (CGO=0 lokal; coverage `domain` 61,8% / `app` 20,0% belum memenuhi gate ≥80%) |

*Tambahkan baris baru pada setiap milestone remediasi beserta perintah persis, angka coverage, hasil k6/DAST/backup drill, dan URL run CI.*

## 10. Risiko & Blocker Pengujian Aktif

- **`BL-003` / `DR-16` (OPEN)**: branch protection server-side belum aktif & CI masih perlu upgrade ke hard gate Q12 (Trivy, `golangci-lint`, `gosec`, `gitleaks`, coverage gate, migration test).
- **`BL-006` (REOPENED — Q3)**: yayasan pilot nyata belum terakuisisi untuk menjalankan UAT persona `TASK-040`.
- **Coverage & E2E Gap**: `TASK-033` (coverage domain/application belum ≥80%), `TASK-038` (Playwright E2E belum diimplementasi pada `templ` live), serta `TASK-027/029/030/046/047` (P0 R1 yang harus rampung sebelum UAT).
- **Skema & Kontrak Upgrade (`Q1`, `Q8`, `Q9`)**: audit formal `schema-review-R1.1.md`, migrasi `000010+`, dan pembaruan contract test dari 14 → 18 operasi `openapi.yaml`.
