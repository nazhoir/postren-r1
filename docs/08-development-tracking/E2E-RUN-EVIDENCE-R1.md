# Bukti Eksekusi Playwright R1

Dokumen ini mencatat perintah dan keluaran yang benar-benar dijalankan pada mesin lokal untuk R1. Angka di sini bukan hasil `npx playwright test --list`, yang hanya melakukan discovery.

## Lingkungan

- Aplikasi: `http://pilot.localhost:8090`, dijalankan dengan `APP_ENV=development`, `PORT=8090` dari `.env` lokal.
- Database dev lokal: PostgreSQL 17 pada `127.0.0.1:5434`, migrasi `schema_migrations` versi 10, `dirty=false`.
- Env test:
  - `E2E_BASE_URL=http://pilot.localhost:8090`
  - `E2E_NIY=20260021`, `E2E_PASSWORD=E2EPassword123`
  - Untuk alur klaim: `E2E_CLAIM_NIY=20260022`, `E2E_CLAIM_CODE=claim-e2e-001`, `E2E_CLAIM_NIK=3207000000000015`, `E2E_CLAIM_BIRTH_DATE=1990-06-15`, `E2E_NEW_PASSWORD=NewClaimPassword123`.
- Kredensial uji hanya ada di database dev lokal dan environment shell, tidak di repositori.

## Perintah

```powershell
$env:E2E_BASE_URL='http://pilot.localhost:8090'
$env:E2E_NIY='20260021'
$env:E2E_PASSWORD='E2EPassword123'
foreach ($p in @('chromium','firefox','webkit','msedge')) {
  npx playwright test --project=$p --workers=1 --reporter=line `
    --grep 'UAT-ADM-02|UAT-ADM-04|UAT-GRU-02'
  Start-Sleep -Seconds 65
}
```

Jeda 65 detik dipakai karena `POST /login` dibatasi 10 percobaan per IP per menit.

## Hasil akhir (setelah perbaikan dialog consent)

| Project | Keluaran ringkas | Hasil |
|---|---|---|
| chromium | `3 passed (11.4s)` | 3/3 PASS |
| firefox | `3 passed (24.2s)` | 3/3 PASS |
| webkit | `3 passed (10.7s)` | 3/3 PASS |
| msedge | `3 passed (11.1s)` | 3/3 PASS |

Test yang dijalankan: `UAT-ADM-02` (lembaga, jabatan, tahun ajaran aktif), `UAT-ADM-04` (privacy notice dan pencabutan consent), `UAT-GRU-02` (absensi). Total 12 instance PASS, 0 FAIL.

Untuk `UAT-GRU-02`, keluaran yang dicatat pada setiap project:
`[UAT-GRU-02] outcome: attendance-duplicate-error (role=alert, aria-live=polite)`.
Hasil `attendance-saved` juga pernah muncul pada run awal dan diterima oleh spec sebagai hasil sah.

## Hasil alur klaim dan responsif

Perintah memakai file `tests/e2e/auth.spec.ts` dan `tests/e2e/responsive.spec.ts` dengan env klaim di atas:

- chromium: `5 passed (7.8s)`.
- firefox, webkit, msedge: masing-masing 3 instance responsif PASS; alur klaim PASS pada keempat browser pada run terpisah.

## Status keseluruhan suite

Tanpa `E2E_CLAIM_*`: 36 PASS, 4 SKIP credential-gated, 0 FAIL dari 40 instance di 4 project.
Dengan kredensial klaim, alur klaim dan responsif juga PASS di 4 browser. Empat SKIP credential-gated
bukan kegagalan dan tidak dihapus dengan mengarang kredensial.

## Verifikasi ulang 30 November 2026

Setelah penambahan rute `/app/mfa/*`, `/app/platform/impersonate`, `/app/files*`, dan field opsional `mfa_code` pada form login, suite dijalankan ulang:

```
$env:E2E_BASE_URL='http://pilot.localhost:8090'
$env:E2E_NIY='20260021'; $env:E2E_PASSWORD='E2EPassword123'

npx playwright test --reporter=list        # workers=2 → 19 PASS, 4 SKIP, 1 flaky, 16 FAIL
npx playwright test --project=chromium --workers=1 --reporter=list
                                            # 5 PASS, 1 SKIP, 4 FAIL (2.1m)
```

16 FAIL pada run pertama berasal dari `ratelimit.Login()` (10 POST `/login` per IP per menit) karena 2 worker × 4 project mengirim lebih dari 10 login bersamaan. Dengan `--workers=1`, alur login berhasil (`POST /login` 303 → `/dashboard`) dan gagal tersisa 4 spesifik: `UAT-GRU-02`, `SCR-01`, `UAT-ADM-02`, `UAT-STF-02`.

Contoh kegagalan `SCR-01`: spec mengharapkan `dashboard-empty` bila tidak ada `dashboard-metric`, tetapi elemen itu tidak ditemukan di UI live. Kegagalan `UAT-STF-02` serupa pada selector `student-institution-filter`. Ini adalah drift selector spec terhadap UI yang sudah berubah, bukan kegagalan rute baru—perubahan terakhir hanya menyentuh `/app/*` dan form login. Perbaikan spec E2E belum dilakukan.

## Perbaikan spec dan uji TOTP browser (30 November 2026)

Perbaikan test-only pada 4 spec lama:
- `SCR-01`: tidak lagi mengira `dashboard-empty` menggantikan metrik; bila alert ringkasan muncul, metrik dilewati dengan catatan.
- `UAT-STF-02`: menunggu filter siswa muncul; empty/loading state diterima.
- `UAT-ADM-02`: jabatan diverifikasi di `/institutions` (pada `/staff` hanya jabatan ber-assignment yang tampil).
- `UAT-GRU-02`: query `institution_id` diterapkan sebelum form di-assert.

Dua bug nyata ditemukan dan diperbaiki saat uji TOTP:
- `AuthChallengeRepository.Find` meng-scan `resend_at` NULL sebagai `time.Time`, sehingga challenge TOTP sel terbaca sebagai `email_otp`.
- Tombol verifikasi menonaktifkan diri di `onclick` sebelum native POST terkirim; indikator loading kini tanpa menonaktifkan tombol.

Eksekusi:
```
$env:E2E_BASE_URL='http://pilot.localhost:8090'
$env:E2E_NIY='20260021'; $env:E2E_PASSWORD='E2EPassword123'
$env:E2E_MFA_NIY='99999997'; $env:E2E_MFA_PASSWORD='E2EPassword123'

npx playwright test --project=chromium --workers=1 \
  --grep 'SCR-01: login|UAT-STF-02|UAT-ADM-02|UAT-GRU-02|MFA TOTP'
# 5 passed (25.7s)
```
Uji TOTP browser nyata (`mfa.spec.ts`) juga PASS di firefox, webkit, dan msedge (1 passed tiap project). Alur: login → `/settings/security` → enroll → kode TOTP dihitung helper `node:crypto` → confirm → logout → login → `/mfa/verify` → kode salah ditolak → kode benar → `/dashboard`.

Akun uji MFA dihapus dari database lokal setelah verifikasi.

## Perbaikan error ringkasan dashboard (30 November 2026)

Run TOTP sebelumnya memperlihatkan alert "Jumlah orang terdata gagal dimuat" pada `/dashboard`. Diagnosis tim menemukan akar masalah: `UserRepository.List` memindai `birth_place` dan `birth_date` yang nullable ke field non-pointer `domain.UserView`. Satu baris uji sintetis aktif memiliki kedua kolom NULL, sehingga `/dashboard` **dan** `/siswa` gagal. `UAT-STF-02` sebelumnya false-pass karena spec kembali lebih awal saat filter tidak muncul.

Perbaikan: pemindaian memakai `sql.NullString`/`sql.NullTime`, handler `/dashboard` mencatat `slog.Error` dengan `request_id` (tanpa PII), serta regression test `TestUserListToleratesNullBirthDate`. `SCR-01` dikembalikan ke assertion metrik ketat; `UAT-STF-02` kini gagal keras bila alert tampil atau tidak ada state sah.

```
go build ./...  exit 0
go vet ./...    exit 0
go test ./...   exit 0
go test ./packages/infrastructure/persistence/postgres -run TestUserListToleratesNullBirthDate -count=1  PASS
npx playwright test --project=chromium --workers=1 --retries=0 \
  --grep 'SCR-01: login|UAT-STF-02' --reporter=list
2 passed (5.2s)
```

Orkestrator mengulang E2E setelah perbaikan dengan server yang dijalankan ulang; hasil 2/2 PASS. Baris sintetis dengan kolom NULL sengaja dipertahankan sebagai kasus regresi. Bukti tim: `tmp/orchestrator/DIAGNOSIS.md`, `tmp/orchestrator/VERIFICATION.md` (gitignored).

## Verifikasi ulang 1 Desember 2026 — race navigasi login WebKit

Setelah integrasi RBAC `position_permission` dan perbaikan grant seed, suite penuh dijalankan ulang pada keempat project.

**Akar masalah yang ditemukan:** trace Playwright (`1-trace.network`) menunjukkan `POST /login` WebKit berakhir dengan `_failureText: "Load request cancelled"`. Helper `login()` mengembalikan kontrol segera setelah `click()`, lalu caller memanggil `page.goto()`—navigasi form yang masih berjalan dibatalkan browser sehingga session tidak terbentuk dan halaman kembali ke `/login`. Bukan bug kredensial, RBAC, atau rate-limiter: tidak ada `status=429` di log server, dan setiap `POST /login` yang selesai menghasilkan `303`.

**Perbaikan test-only:** `tests/e2e/helpers.ts` kini menunggu URL pasca-login (`/dashboard` atau `/change-password`) sebelum helper kembali.

Hasil setelah perbaikan, dengan container dan server lokal sehat:

| Project | Hasil | Exit |
|---|---|---|
| chromium | `10 passed, 1 skipped (28.1s)` | 0 |
| webkit | `10 passed, 1 skipped (49.3s)` | 0 |
| firefox | `10 passed, 1 skipped (54.1s)` | 0 |
| msedge | `10 passed, 1 skipped (40.2s)` | 0 |

Sebelum perbaikan, WebKit gagal pada `UAT-ADM-01`, `UAT-STF-02`, dan `MFA TOTP` dengan gejala halaman tetap di `/login`.
Pada putaran pertama setelah restart mesin, Firefox (`3 failed, 2 flaky`) dan Edge (`1 failed`) mengalami *test timeout* 30 detik. Putaran ulang dengan server dan kontainer yang sudah sehat menghasilkan 10/10 PASS di kedua browser tanpa retry, sehingga kegagalan tersebut bersifat transien akibat lingkungan, bukan kegagalan assertion produk. Seluruh 4 project kini `10 passed, 1 skipped, exit 0` dengan `--workers=1 --retries=0`.

Akun uji MFA (`E2E_MFA_NIY`) wajib di-reset sebelum tiap project (`two_fa_enabled=false`, `mfa_secret=NULL`, hapus `auth_challenge`) karena pendaftaran TOTP permanen. Selama restart mesin, Docker Desktop dan kontainer `postren-db-1` harus dihidupkan ulang sebelum `go run ./apps/web`; tanpa itu aplikasi gagal di `dependency_setup_failed` dan seluruh E2E gagal di `page.goto('/login')`.

## Batasan

- WebKit adalah engine Playwright, bukan Safari/iOS nyata. Pengujian Safari/iOS/macOS tetap manual sesuai `uat-plan.md`.
- UAT dengan yayasan pilot nyata (`BL-006`) belum dijalankan.
- Bukti ini adalah hasil yang dijalankan pada sesi pengembangan, bukan hasil GitHub Actions. Workflow E2E belum tersedia sebagai required check.
- Data uji yang dibuat (lembaga, jabatan, tahun ajaran, absensi) menumpuk di database dev lokal dan tidak dibersihkan otomatis.

## Addendum — perubahan rute `/siswa` menjadi `/students`

Sesuai `D-071`, rute daftar siswa diubah menjadi `/students` tanpa alias atau redirect. Entri historical di atas masih memakai `/siswa` dan sengaja tidak ditulis ulang—pada saat itu itulah rute yang berlaku. Seluruh contoh perintah dan daftar rute terkini memakai `/students`; spec `students.spec.ts` dan `responsive.spec.ts` sudah mengikuti rute baru. Setelah perubahan ini, suite dijalankan ulang dengan server yang sudah memakai kode baru: `GET /students` → 200 dan `GET /siswa` → 404. Hasil `--workers=1 --retries=0`: chromium `10 passed, 1 skipped (24.0s)`, webkit `10 passed, 1 skipped (28.0s)`, firefox `10 passed, 1 skipped (39.9s)`, msedge `10 passed, 1 skipped (48.1s)`—semua exit 0.
