# Playwright E2E R1 (TASK-038)

> **STATUS: ketiga spec Wave 3 dapat dijalankan (`test.skip` sudah dihapus).**
> Eksekusi per browser pada aplikasi live `http://pilot.localhost:8090`: **2 PASS / 1 FAIL per browser**.
> Yang gagal adalah `UAT-ADM-04` karena tombol `consent-decline` tidak membuka dialog konfirmasi.
> Lihat bagian "Status eksekusi Wave 3". Jangan mengklaim PASS untuk skenario yang gagal.

Skeleton ini menguji alur kritis R1 pada **aplikasi `templ` live**, bukan 12 prototype HTML statis dan bukan data pilot nyata.

## Rute yang tersedia di R1

`/login`, `/claim`, `/change-password`, `/dashboard`, `/students`, `/institutions`, `/staff`,
`/settings/privacy`, `/attendance`, `/app/tenant-switch`, `/healthz`, `/readyz`,
`/app/api-tokens`, `/api/v1/*`.

Rute `/siswa` sudah dihapus; daftar siswa memakai `/students`. Tidak ada alias atau redirect untuk rute lama.
Satu-satunya `test.skip` di suite berada di `helpers.ts` dan hanya aktif bila kredensial lingkungan belum diset.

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
    | `E2E_MFA_NIY`, `E2E_MFA_PASSWORD` | akun khusus tanpa MFA untuk `mfa.spec.ts` |

    Akun `E2E_MFA_*` harus disediakan operator dan **tidak dipakai spec lain**, karena `mfa.spec.ts` mengaktifkan TOTP secara permanen. Sebelum tiap run, reset: `UPDATE account SET two_fa_enabled=false, mfa_secret=NULL WHERE user_id=<id>` lalu hapus `auth_challenge` milik user itu.

    Test yang membutuhkan var di atas **di-skip** dengan alasan eksplisit bila var belum diset, tidak ada angka, NIK, password, atau nama yayasan pilot yang dikarang.

    Perhatikan batas `POST /login` sebanyak 10 percobaan per IP per menit (`ratelimit.Login`). Menjalankan keempat project sekaligus dapat memicu 429 pada project terakhir. Jalankan per project dengan jeda lebih dari 60 detik, seperti pada perintah di bawah.

    Jika `TURNSTILE_SITE_KEY` tidak diset di aplikasi, widget `claim-turnstile` tidak dirender dan spec tidak mengkliknya. Jika diset, operator harus memastikan widget dapat diselesaikan di staging.

## Perintah

```powershell
npm ci
npm run e2e:install          # chromium, firefox, webkit, msedge (+ deps di Linux)
npx playwright test --list   # discovery tanpa menjalankan browser
$env:E2E_BASE_URL = 'http://pilot.localhost:8090'
$env:E2E_NIY = '20260021'
$env:E2E_PASSWORD = 'password-dari-operator'

# Menjalankan hanya tiga spec Wave 3, satu browser per run:
foreach ($p in @('chromium','firefox','webkit','msedge')) {
  npx playwright test --project=$p --workers=1 --reporter=line `
    --grep 'UAT-ADM-02|UAT-ADM-04|UAT-GRU-02'
  Start-Sleep -Seconds 65
}
```

Untuk seluruh suite, hilangkan `--grep`. Jangan memakai `npm run e2e` untuk semua project sekaligus pada IP yang sama, karena batas login 10 per menit akan membuat project terakhir gagal dengan 429, bukan karena defect UI.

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
| `students.spec.ts` | daftar siswa + relasi wali di `/students` | UAT-STF-02, SCR-03 | aktif |
| `major.spec.ts` | buat jurusan & daftarkan siswa di `/institutions` | UAT-ADM-02b (TASK-017) | aktif |
| `family.spec.ts` | relasi wali + flag darurat/penanggung biaya di `/students` | UAT-STF-02b (TASK-047) | aktif |
| `context.spec.ts` | `/institutions` + `/staff`, lembaga, jabatan, tahun ajaran aktif | UAT-ADM-02 | aktif |
| `privacy.spec.ts` | `/settings/privacy`, privacy notice, consent opsional, audit | UAT-ADM-04 | aktif, **FAIL pada dialog** |
| `attendance.spec.ts` | `/attendance`, filter lembaga, tanggal, hadir, duplikat | UAT-GRU-02 | aktif |

Setelah ganti password berhasil, R1 mengarahkan ke `/login`; spec `auth.spec.ts` login ulang
memakai password baru sebelum menuntut `/dashboard`.

Di luar cakupan: absensi offline `US-11-05` (R2), PPDB/pembayaran (R3), dan verifikasi API teknis (`tests/contract/`, `tests/integration/`).

## Status eksekusi Wave 3 dan 4

Perintah: `npx playwright test --project=<p> --workers=1 --reporter=line --grep 'UAT-ADM-02|UAT-ADM-04|UAT-GRU-02'`, dengan env seperti pada bagian "Perintah".

Wave 3 menemukan `UAT-ADM-04` gagal di keempat browser karena tombol `Tolak` tidak memasang
`data-templ-controls`. Perbaikan `alertdialog.TriggerFor("consent-confirm-dialog")` sudah masuk
dan terverifikasi ulang pada Wave 4.

| Test | chromium | firefox | webkit | msedge |
|---|---|---|---|---|
| `UAT-ADM-02` | PASS | PASS | PASS | PASS |
| `UAT-GRU-02` | PASS | PASS | PASS | PASS |
| `UAT-ADM-04` | PASS | PASS | PASS | PASS |

Bukti perintah dan keluaran mentah tercatat di
`docs/08-development-tracking/E2E-RUN-EVIDENCE-R1.md`. `npx playwright test --list` hanya
membuktikan discovery 40 instance, bukan PASS; jangan memakanya sebagai bukti eksekusi.

Console: tidak ada console error pada run akhir keempat browser. Catatan 404 `favicon.ico`
pada run awal sudah ditutup dengan `<link rel="icon" href="data:,"/>` di `base.templ`.

`UAT-GRU-02` menerima dua hasil yang sah. Run awal chromium menghasilkan `attendance-saved`,
semua run berikutnya di keempat browser menghasilkan `attendance-duplicate-error`
dengan `role="alert"` dan `aria-live="polite"`.

## Kontrak `data-testid` yang dipakai

Rute: `/login`, `/claim`, `/change-password`, `/dashboard`, `/students`, `/institutions`,
`/staff`, `/settings/privacy`, `/attendance`.

- Login (`login_form.templ`): `login-niy`, `login-password`, `login-submit`.
- Klaim (`claim.templ`): `privacy-notice`, `claim-activation-code`, `claim-nik`,
  `claim-birth-date`, `claim-turnstile`, `claim-submit`.
- Ganti password (`change_password.templ`): `password-change-form`,
  `password-change-current`, `password-change-new`, `password-change-confirm`,
  `password-change-submit`.
- Dashboard (`dashboard.templ`, `team_switcher.templ`): `dashboard`, `dashboard-metric`,
  `dashboard-empty`, `team-switcher`, `team-switcher-option`.
- Students (`students.templ`): `student-list`, `student-row`, `student-card`, `student-empty`,
  `student-institution-filter`, `student-guardian`, `guardian-relation`, `guardian-empty`.
- Lembaga (`institutions.templ`): `institution-list`, `institution-create`, `institution-name`,
  `institution-submit`, `institution-saved`, `position-list`, `position-create`, `position-name`,
  `position-submit`, `position-saved`, `academic-year-create`, `academic-year-name`,
  `academic-year-active`, `academic-year-submit`, `academic-year-list`,
  `academic-year-active-row`.
- Privasi (`settings_privacy.templ`): `privacy-notice`, `consent-purpose`, `consent-optional`,
  `consent-decline`, `consent-confirm-dialog`, `consent-confirm`, `consent-audit`, `consent-empty`.
- Absensi (`attendance.templ`): `attendance-form`, `attendance-institution`, `attendance-student`,
  `attendance-date`, `attendance-present`, `attendance-submit`, `attendance-saved`,
  `attendance-duplicate-error`, `attendance-empty`.

Semua spec menerima state kosong (`*-empty`) bila fixture belum punya data; tidak ada
screenshot atau klaim lulus yang dibuat-buat. Trace kegagalan direkam otomatis pada retry pertama.

## Asumsi dan batasan yang masih berlaku

- Form lembaga mewajibkan `type` dan `education_level`, tetapi kedua field itu tidak ada
  dalam tabel `data-testid` kontrak. Spec mengisinya lewat `input[name="type"]` dan
  `input[name="education_level"]`, bukan menambah selector baru.
- Spec memilih lembaga pada form tahun ajaran lewat `select[name="institution_id"]` dan
  memakai `INSTITUTION_A` dari `fixtures.ts`. Tanpa itu, backend memilih lembaga pertama
  dan jumlah baris aktif bisa dua karena seed sudah punya tahun ajaran aktif.
- Filter absensi diterapkan lewat query `?institution_id=` karena `attendancePageData`
  hanya membaca filter dari query pada GET. Setelah submit duplikat, halaman kembali ke
  `/attendance?duplicate=1` tanpa query lembaga, jadi pilihan lembaga hilang.
- `UAT-GRU-02` saat ini menguji satu lembaga (`INSTITUTION_A`), bukan dua lembaga seperti
  judul skenario. Alasan: satu login per project membatasi percobaan dan contract hanya
  menuntut satu alur simpan atau duplikat.
- Setiap test menunggu URL pasca-login sebelum `page.goto()`. Ini mencegah race yang
  terlihat pada WebKit saat klik login belum selesai berpindah halaman.
- Console error dicekap di tiap test. Hanya error dengan URL `*/favicon.ico` yang dicatat
  dan tidak menggagalkan test, karena itu request aset aplikasi, bukan alur UAT.

## Request ke role lain

- **Frontend:** `settings_privacy.templ` memanggil `alertdialog.Trigger(ctx)` di luar
  `alertdialog.AlertDialog`, sehingga `data-templ-controls` pada `consent-decline` kosong.
  Tombol tidak membuka dialog. Perbaiki dengan `alertdialog.TriggerFor("consent-confirm-dialog")`
  atau pindahkan tombol ke dalam cakupan `AlertDialog`, lalu generate ulang templ.
- **Frontend:** `/favicon.ico` mengembalikan 404 sehingga Edge mencatat console error pada
  setiap halaman. Tambahkan aset favicon atau tautan ikon yang valid.
- **Backend:** redirect duplikat absensi ke `/attendance?duplicate=1` tidak membawa
  `institution_id`, sehingga filter lembaga hilang setelah duplikat. Pertahankan query
  filter bila state UI perlu tetap konsisten.
