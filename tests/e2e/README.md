# Playwright E2E — R1 (TASK-038)

> **STATUS: scaffold kontrak, BELUM lolos terhadap UI live.** 28 test hanya terverifikasi lewat `npx playwright test --list` (discovery). Sebagian `data-testid` dan rute yang dipakai spec (`/students`, `/institutions`, `/staff`, `/settings/privacy`, `/attendance`) belum tersedia di aplikasi `templ`, sehingga **TASK-038 tetap IN REVIEW**. Jangan mengklaim E2E PASS sebelum selector dan rute diselaraskan lalu suite dijalankan terhadap aplikasi live dengan kredensial nyata.

Skeleton ini menguji alur kritis R1 pada **aplikasi `templ` live**, bukan 12 prototype HTML statis dan bukan data pilot nyata.

## Prasyarat

1. Jalankan aplikasi dengan PostgreSQL yang sudah ter-migrasi (`000001–000010+`) dan seed deterministik:
   `tests/fixtures/seed.sql` + `tests/fixtures/seed_tenant_b.sql`.
   Cara lokal: `docker compose up` (web di `127.0.0.1:8090`) atau `task dev`.
2. Set `E2E_BASE_URL` ke URL aplikasi tersebut (default: `http://127.0.0.1:8090`).
   Config **tidak** menyalakan `webServer`; suite tidak memulai aplikasi atau DB.
3. Set kredensial staging melalui environment variable (jangan ditaruh di repo):

   | Var | Dipakai oleh |
   |---|---|
   | `E2E_NIY`, `E2E_PASSWORD` | login NIY + semua alur lain (`helpers.ts`) |
   | `E2E_CLAIM_CODE`, `E2E_CLAIM_NIK`, `E2E_CLAIM_BIRTH_DATE`, `E2E_NEW_PASSWORD` | klaim akun + ganti password pertama |
   | `E2E_INSTITUTION_NAME`, `E2E_POSITION_NAME`, `E2E_ACADEMIC_YEAR_NAME` | buat lembaga/jabatan/tahun ajaran |
   | `E2E_ATTENDANCE_DATE` (`YYYY-MM-DD`) | absensi dua lembaga |

   Test yang membutuhkan var di atas **di-skip** dengan alasan eksplisit bila var belum diset — tidak ada angka, NIK, password, atau nama yayasan pilot yang dikarang.

## Perintah

```powershell
npm ci
npm run e2e:install          # chromium, firefox, webkit, msedge (+ deps di Linux)
npx playwright test --list   # discovery tanpa menjalankan browser
$env:E2E_BASE_URL = 'https://staging.example'
npm run e2e
```

Webhook/manual trigger: `.github/workflows/e2e.yml` (`workflow_dispatch`, **bukan** required check).

## Browser

Playwright menyediakan Chromium, Firefox, dan WebKit. Project `msedge` memakai
`channel: 'msedge'`, yaitu **Microsoft Edge yang terpasang di sistem** — Playwright tidak
mendistribusikannya. Jika Edge tidak ada, project ini gagal dengan jelas; tidak ada
palsu lulus. WebKit di Windows/Linux adalah engine Playwright, bukan Safari asli;
pengujian Safari iOS/macOS tetap manual sesuai `uat-plan.md` §3 dan `DESIGN.md` §6.

## Cakupan R1 (PL-032)

| Spec | Alur | Ref |
|---|---|---|
| `auth.spec.ts` | klaim akun + wajib ganti password; login NIY | UAT-STF-01, SCR-01 |
| `context.spec.ts` | switcher konteks + isolasi tenant B; lembaga/jabatan/tahun ajaran | UAT-ADM-01/02 |
| `students.spec.ts` | daftar siswa + relasi wali di dua lembaga | UAT-STF-02, SCR-03 |
| `privacy.spec.ts` | privacy notice wajib vs consent opsional | UAT-ADM-04 |
| `attendance.spec.ts` | absensi lintas lembaga | UAT-GRU-02 |

Di luar cakupan: absensi offline `US-11-05` (R2), PPDB/pembayaran (R3), dan verifikasi API teknis (`tests/contract/`, `tests/integration/`).

## Kontrak `data-testid` untuk implementasi `templ`

Rute yang diasumsikan: `/login`, `/dashboard`, `/students`, `/institutions`, `/staff`, `/settings/privacy`, `/attendance`.

- Auth: `privacy-notice`, `claim-tab`, `claim-activation-code`, `claim-nik`,
  `claim-birth-date`, `claim-turnstile`, `claim-submit`, `password-change-form`,
  `password-change-new`, `password-change-confirm`, `password-change-submit`,
  `login-niy`, `login-password`, `login-submit`, `dashboard`, `dashboard-metric`,
  `dashboard-empty`.
- Konteks & struktur: `team-switcher`, `team-switcher-option`, `team-switcher-empty`,
  `context-label`, `institution-list`, `institution-create`, `institution-name`,
  `institution-submit`, `institution-saved`, `position-list`, `position-create`,
  `position-name`, `position-submit`, `position-saved`, `academic-year-create`,
  `academic-year-name`, `academic-year-active`, `academic-year-submit`,
  `academic-year-list`, `academic-year-active-row`.
- Siswa: `student-list`, `student-row`, `student-card`, `student-empty`,
  `student-institution-filter`, `student-guardian`, `guardian-relation`, `guardian-empty`.
- Privasi: `consent-purpose`, `consent-optional`, `consent-decline`,
  `consent-confirm-dialog`, `consent-confirm`, `consent-audit`, `consent-empty`.
- Absensi: `attendance-form`, `attendance-institution`, `attendance-student`,
  `attendance-date`, `attendance-present`, `attendance-submit`, `attendance-saved`,
  `attendance-duplicate-error`, `attendance-empty`.

Semua spec menerima state kosong (`*-empty`) bila fixture belum punya data; tidak ada
screenshot atau klaim lulus yang dibuat-buat. Trace kegagalan direkam otomatis pada retry pertama.
