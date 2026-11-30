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

## Batasan

- WebKit adalah engine Playwright, bukan Safari/iOS nyata. Pengujian Safari/iOS/macOS tetap manual sesuai `uat-plan.md`.
- UAT dengan yayasan pilot nyata (`BL-006`) belum dijalankan.
- Bukti ini adalah hasil yang dijalankan pada sesi pengembangan, bukan hasil GitHub Actions. Workflow E2E belum tersedia sebagai required check.
- Data uji yang dibuat (lembaga, jabatan, tahun ajaran, absensi) menumpuk di database dev lokal dan tidak dibersihkan otomatis.
