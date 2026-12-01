# Bukti Go-Live Lokal

Status: bukti dari mesin pengembangan, **bukan staging produksi**. Dipakai untuk menutup bagian dari kriteria Go-Live R1 yang bisa diverifikasi tanpa yayasan pilot.

## 1. Uji beban k6

- Tool: `k6 v0.54.0` (diunduh ke temp, tidak masuk repositori).
- Aplikasi: `http://pilot.localhost:8090`, `APP_ENV=development`, migrasi lokal versi 10.
- Skrip: `tmp/loadtest/smoke.js` (di `tmp/`, gitignored).
- Skenario: `constant-arrival-rate`, 50 request/detik selama 30 detik, `preAllocatedVUs=200`, `maxVUs=200`.
- Target: `GET /healthz`.
- Threshold: `http_req_duration p(95)<300ms`, `checks rate==1`.

Hasil:
```
✓ healthz 200
✓ checks.........................: 100.00% 1501 out of 1501
✓ http_req_duration..............: avg=554.6µs p(95)=1.27ms max=6.03ms
http_req_failed..................: 0.00% 0 out of 1501
http_reqs........................: 1501  50.028312/s
vus_max..........................: 200
K6_EXIT=0
```

Catatan jujur: endpoint yang sangat cepat berarti VU aktual rendah walaupun 200 VU dialokasikan. Ini membuktikan laju 50 RPS dan latensi p95, bukan 200 koneksi simultan yang benar-benar sibuk. Belum ada uji terhadap endpoint API ber-DB dengan beban penuh.

## 2. Drill backup dan restore

- Sumber: container `postren-db-1` (PostgreSQL 17, database dev).
- Perintah: `pg_dump -Fc` di dalam container, disalin ke file temp, dipulihkan ke container `postgres:17-alpine` sementara `postren-restore-test` dengan `pg_restore --no-owner --no-privileges`.
- Database sumber dan tujuan tidak diubah; container tujuan dihapus setelah verifikasi.

Hasil:
```
DUMP_EXIT=0
COPY_EXIT=0 (147173 byte)
RESTORE_EXIT=0
SOURCE=1/28/3/10
RESTORED=1/28/3/10
```

Artinya jumlah `foundation` / `"user"` / `attendance` dan versi migrasi identik setelah restore.

Batasan: drill ini memakai dump lokal, bukan `pg_dump` terenkripsi ke S3/R2 seperti kriteria produksi. RPO ≤24 jam belum dibuktikan pada staging.

## 3. Quality gate lokal — 1 Desember 2026

Pemeriksaan yang dijalankan ulang pada sesi ini, dengan catatan jujur soal tooling:

| Perintah | Hasil mesin ini | Keterangan |
|---|---|---|
| `go build ./...`, `go vet ./...`, `go test ./...` | exit 0 | seluruh paket |
| `task check:imports` | exit 0 (`ok postren/packages/archcheck`) | domain bebas import terlarang |
| `task check:contract` | exit 0 | kontrak API sesuai `openapi.yaml` |
| `task check:a11y` | exit 0 | invarian aksesibilitas |
| `task check:secrets` | exit 1 | `gitleaks` tidak terpasang lokal; fallback `git grep` menandai 4 DSN sintetis di `*_test.go`. CI menjalankan gitleaks 8.24.3 dan lolos—ini keterbatasan fallback, bukan secret bocor. |
| `task check:lint` | exit 127 | `golangci-lint` tidak ada di PATH mesin ini; CI menjalankannya dan lolos. |
| `task check:cover` | exit 2 | `go test -race` butuh cgo; `CGO_ENABLED=0` dan `gcc` tidak tersedia lokal. CI menjalankan `go test -v -race -count=1 -coverprofile=coverage.out ./...`. |
| `task check:load` | tidak dijalankan | `k6` tidak terpasang setelah restart mesin; hasil 50 RPS di bagian 1 berasal dari run sebelumnya dengan binary di `tmp/`. |

Jadi bukti yang bisa diulang di sesi ini hanya `build`, `vet`, `test`, `imports`, `contract`, dan `a11y`. Empat gate lainnya bergantung pada CI atau binary yang tidak tersedia lokal; jangan dibaca sebagai kegagalan produk.

## 4. Kriteria Go-Live yang masih terbuka

- `BL-006`: yayasan pilot nyata dan peserta 4 persona belum ada.
- Safari/iOS nyata masih manual; WebKit bukan pengganti.
- UAT persona pada `uat-plan.md` belum dijalankan.
- Backup terenkripsi S3/R2 dan staging produksi belum diverifikasi.
- Tabel Go/No-Go belum ditandatangani.

## 5. Staging lokal sesuai keputusan 1 Desember 2026

PO menetapkan lingkungan "staging" R1 = stack development lokal, memakai kredensial development, data pilot faker berlabel, tanpa reverse proxy, dengan approval/Go-No-Go diserahkan bebas (`D-067`–`D-070` di `decision-log.md`).

Verifikasi yang dijalankan setelah keputusan:

```
docker ps  → postren-db-1 / postren-mailpit-1 / postren-minio-1: Up (healthy)
GET /healthz → 200
GET /readyz  → 200 {"status":"ready","db_pool":{"open":5,"idle":5,"in_use":0}}
npx playwright test --project=chromium --workers=1 --retries=0 \
  --grep 'SCR-01: login|UAT-STF-02' → 2 passed (8.3s), exit 0
```

Batas tetap: ini bukti mesin pengembangan yang **ditetapkan** sebagai staging, bukan staging/produksi nyata. `BL-004` tetap `OPEN` untuk cakupan produksi dan `BL-006` tetap `REOPENED` untuk pilot nyata. Tidak ada tanda tangan atau persona faker yang dijadikan bukti komitmen.

## 6. Penutupan R1 lokal dan pintu masuk staging

R1 dinyatakan selesai dalam tier `LOCAL ACCEPTED` (`D-072`): 51 task `DONE` dengan bukti unit/integrasi, E2E 4 browser, dan CI 4/4; `TASK-040` tetap `IN PROGRESS` karena UAT pilot nyata ditunda pasca-R1. `DONE` tidak berarti `PRODUCTION READY`.

Prasyarat yang diverifikasi sebelum `compose.prod.yml` bisa dijalankan:

```
docker compose --env-file .env -f compose.prod.yml config --quiet
  → gagal: PLATFORM_DATABASE_URL, SMTP_USER, SMTP_PASSWORD,
    POSTGRES_PLATFORM_ADMIN_PASSWORD, APP_DOMAIN, ACME_EMAIL kosong
docker/db/certs/ → belum ada (CA/server cert belum dibuat)
docker/caddy/Caddyfile → memakai ACME external; tidak bisa untuk domain *.localhost
```

Jadi simulasi staging lokal memerlukan: (1) env staging yang lengkap dengan nilai development, (2) sertifikat self-signed / `tls internal` lewat override Caddyfile lokal, dan (3) keputusan apakah `X-Forwarded-For` dari container Caddy sudah masuk allowlist `TRUSTED_PROXY_CIDR`. Ini belum dilakukan—tidak ada klaim staging hijau.
