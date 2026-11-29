# Playwright E2E — R1 (TASK-038)

> **STATUS: scaffold kontrak, BELUM dijalankan terhadap UI live.** Suite ini terverifikasi lewat
> `npx playwright test --list` (discovery) dan `go build ./...`, bukan lewat eksekusi browser dengan
> kredensial nyata. Jangan mengklaim E2E PASS sebelum suite dijalankan pada aplikasi live.

Skeleton ini menguji alur kritis R1 pada **aplikasi `templ` live**, bukan 12 prototype HTML statis dan bukan data pilot nyata.

## Rute yang benar-benar tersedia di R1

`/login`, `/claim`, `/change-password`, `/dashboard`, `/siswa`, `/app/tenant-switch`,
`/healthz`, `/readyz`, `/app/api-tokens`, `/api/v1/*`.

Rute **`/students`, `/institutions`, `/staff`, `/settings/privacy`, dan `/attendance` tidak ada**.
Spec yang memakainya di-skip secara eksplisit (lihat bagian "Test yang di-skip").

## Prasyarat

1. Jalankan aplikasi dengan PostgreSQL yang sudah ter-migrasi (`000001–000010+`) dan seed deterministik:
   `tests/fixtures/seed.sql` + `tests/fixtures/seed_tenant_b.sql`.
   Cara lokal: `docker compose up` (web di `127.0.0.1:8090`) atau `task dev`.
2. Set `E2E_BASE_URL` ke URL aplikasi tersebut (default: `http://127.0.0.1:8090`).
   Config **tidak** menyalakan `webServer`; suite tidak memulai aplikasi atau DB.
3. Set kredensial staging melalui environment variable (jangan ditaruh di repo):

   | Var | Dipakai oleh |
   |---|---|
   | `E2E_NIY`, `E2E_PASSWORD` | login NIY (`helpers.ts`), klaim + login ulang (`auth.spec.ts`) |
   | `E2E_CLAIM_NIY`, `E2E_CLAIM_CODE`, `E2E_CLAIM_NIK`, `E2E_CLAIM_BIRTH_DATE`, `E2E_NEW_PASSWORD` | klaim akun + ganti password pertama (`auth.spec.ts`) |

   Test yang membutuhkan var di atas **di-skip** dengan alasan eksplisit bila var belum diset, tidak ada angka, NIK, password, atau nama yayasan pilot yang dikarang.

   Perhatikan batas `POST /login` sebanyak 10 percobaan per IP per menit (`ratelimit.Login`). Menjalankan keempat project sekaligus dapat memicu 429 pada project terakhir. Jalankan per project dengan jeda lebih dari 60 detik, seperti pada perintah di bawah.

   Jika `TURNSTILE_SITE_KEY` tidak diset di aplikasi, widget `claim-turnstile` tidak dirender dan spec tidak mengkliknya. Jika diset, operator harus memastikan widget dapat diselesaikan di staging.

## Perintah

```powershell
npm ci
npm run e2e:install          # chromium, firefox, webkit, msedge (+ deps di Linux)
npx playwright test --list   # discovery tanpa menjalankan browser
$env:E2E_BASE_URL = 'https://staging.example'
$env:E2E_NIY = '20260021'
$env:E2E_PASSWORD = 'password-dari-operator'
foreach ($p in @('chromium','firefox','webkit','msedge')) {
  npx playwright test --project=$p --workers=1 --reporter=line
  Start-Sleep -Seconds 65
}
```

Jangan memakai `npm run e2e` untuk semua project sekaligus pada IP yang sama, karena batas login 10 per menit akan membuat project terakhir gagal dengan 429, bukan karena defect UI.

Webhook/manual trigger: `.github/workflows/e2e.yml` (`workflow_dispatch`, **bukan** required check).

## Browser

Playwright menyediakan Chromium, Firefox, dan WebKit. Project `msedge` memakai
`channel: 'msedge'`, yaitu **Microsoft Edge yang terpasang di sistem**, Playwright tidak
mendistribusikannya. Jika Edge tidak ada, project ini gagal dengan jelas; tidak ada
palsu lulus. WebKit di Windows/Linux adalah engine Playwright, bukan Safari asli;
pengujian Safari iOS/macOS tetap manual sesuai `uat-plan.md` §3 dan `DESIGN.md` §6.

## Cakupan R1 (PL-032)

| Spec | Alur | Ref | Status |
|---|---|---|---|
| `auth.spec.ts` | `/claim` → `/login` → `/change-password` → login ulang → `/dashboard`; login NIY | UAT-STF-01, SCR-01 | aktif |
| `context.spec.ts` | switcher konteks di `/dashboard` | UAT-ADM-01 | aktif |
| `students.spec.ts` | daftar siswa + relasi wali di `/siswa` | UAT-STF-02, SCR-03 | aktif |
| `privacy.spec.ts` | privacy notice wajib vs consent opsional | UAT-ADM-04 | **di-skip** |
| `attendance.spec.ts` | absensi lintas lembaga | UAT-GRU-02 | **di-skip** |

Setelah ganti password berhasil, R1 mengarahkan ke `/login`; spec `auth.spec.ts` login ulang
memakai password baru sebelum menuntut `/dashboard`.

Di luar cakupan: absensi offline `US-11-05` (R2), PPDB/pembayaran (R3), dan verifikasi API teknis (`tests/contract/`, `tests/integration/`).

## Test yang di-skip (3 test × 4 browser project)

| Spec | Test | Alasan |
|---|---|---|
| `context.spec.ts` | `UAT-ADM-02: buat lembaga, jabatan, dan tahun ajaran aktif tunggal` | rute `/institutions` dan `/staff` belum tersedia di R1 |
| `privacy.spec.ts` | `UAT-ADM-04: privacy notice wajib dan consent opsional dapat dicabut` | rute `/settings/privacy` belum tersedia di R1 (privacy notice pada klaim dicakup di `auth.spec.ts`) |
| `attendance.spec.ts` | `UAT-GRU-02: absensi pada dua lembaga` | rute `/attendance` belum tersedia di R1 |

## Kontrak `data-testid` untuk implementasi `templ`

Rute yang dipakai spec: `/login`, `/claim`, `/change-password`, `/dashboard`, `/siswa`.

- Login (`login_form.templ`): `login-niy`, `login-password`, `login-submit`.
- Klaim (`claim.templ`): `privacy-notice`, `claim-activation-code`, `claim-nik`,
  `claim-birth-date`, `claim-turnstile`, `claim-submit`.
- Ganti password (`change_password.templ`): `password-change-form`,
  `password-change-current`, `password-change-new`, `password-change-confirm`,
  `password-change-submit`.
- Dashboard (`dashboard.templ`, `team_switcher.templ`): `dashboard`, `dashboard-metric`,
  `dashboard-empty`, `team-switcher`, `team-switcher-option`.
- Siswa (`siswa.templ`): `student-list`, `student-row`, `student-card`, `student-empty`,
  `student-institution-filter`, `student-guardian`, `guardian-relation`, `guardian-empty`.

Semua spec menerima state kosong (`*-empty`) bila fixture belum punya data; tidak ada
screenshot atau klaim lulus yang dibuat-buat. Trace kegagalan direkam otomatis pada retry pertama.
