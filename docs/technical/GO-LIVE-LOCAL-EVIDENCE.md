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

## 3. Kriteria Go-Live yang masih terbuka

- `BL-006`: yayasan pilot nyata dan peserta 4 persona belum ada.
- Safari/iOS nyata masih manual; WebKit bukan pengganti.
- UAT persona pada `uat-plan.md` belum dijalankan.
- Backup terenkripsi S3/R2 dan staging produksi belum diverifikasi.
- Tabel Go/No-Go belum ditandatangani.
