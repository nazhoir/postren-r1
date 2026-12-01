# Operational Runbook — Postren

- **Versi**: 1.1
- **Tanggal**: 29 November 2026
- **Status**: In Review — v1.1 (Siap Uji Staging & Pilot R1)
- **Terkait**: [SRS](SRS.md) (`SRS-NFR-002/006/010/012/016`), [Software Architecture](Software-Architecture.md), [ADR](adr.md) (`ADR-006/010/015/017/018/019/020`), [Threat Model](threat-model.md)

Dokumen ini adalah panduan operasional lengkap untuk konfigurasi, health/readiness probe, deployment Caddy + `compose.prod.yml`, rollback, backup & restore drill S3/R2, rotasi kunci PII, respons insiden UU PDP 3×24 jam, dan alerting.

---

## 1. Konfigurasi & Environment Variables Produksi

Sesuai **`SRS-NFR-016` (Fail-Fast Startup)**, saat `APP_ENV=staging` atau `APP_ENV=production`, `packages/config.Load()` **wajib gagal cepat (exit non-zero)** bila variabel wajib kosong atau tidak memenuhi panjang minimum. Jangan pernah menempatkan nilai asli di source code, image Docker, atau log.

| Variable | Wajib (`prod`/`staging`) | Contoh / Format | Fungsi |
|---|---|---|---|
| `APP_ENV` | Ya | `development` \| `test` \| `staging` \| `production` | Mengatur level log, mode fail-fast secret, dan cookie `Secure` |
| `PORT` | Ya | `8090` | Port bind internal Fiber v3 di belakang Caddy (1–65535) |
| `APP_DOMAIN` | Ya | `postren.id` | Domain akar yang dipakai `docker/caddy/Caddyfile` untuk sertifikat dan wildcard `*.{domain}` |
| `ACME_EMAIL` | Ya | `ops@postren.id` | Kontak ACME untuk Let's Encrypt/ZeroSSL di `compose.prod.yml` |
| `TRUSTED_PROXY_CIDR` | **Belum diimplementasikan** | `172.18.0.0/16` | Aplikasi belum mengonfigurasi trusted proxy; `c.IP()` memakai alamat koneksi langsung. Di belakang Caddy, rate-limit per-IP bersifat global sampai ini diimplementasikan (`D-069` hanya untuk staging lokal) |
| `DATABASE_URL` | Ya | `postgres://postren_app:...@postgres:5432/postren?sslmode=disable` | Pool utama aplikasi (role `postren_app`, non-superuser, tunduk RLS `FORCE`) |
| `PLATFORM_DATABASE_URL` | Ya | `postgres://postren_platform_admin:...@postgres:5432/postren?sslmode=disable` | Pool terpisah Super Admin Platform (`BYPASSRLS`, diaudit — ADR-019) |
| `SESSION_SECRET` | Ya (≥ 32 byte hex/base64) | `openssl rand -hex 32` | Penandatanganan CSRF & sesi web (`session.token` disimpan SHA-256) |
| `ENCRYPTION_KEY` | Ya (32 byte / 64 hex) | `openssl rand -hex 32` | Kunci AES-256-GCM enkripsi NIK & KK (`v1`, dukung multi-versi `ENCRYPTION_KEY_V2`) |
| `BLIND_INDEX_KEY` | Ya (≥ 32 byte) | `openssl rand -hex 32` | Kunci HMAC-SHA256 tenant-scoped blind index (`foundation_id:value`) |
| `PII_KEY_VERSION` | Ya | `1` | Versi kunci PII aktif yang ditulis pada kolom `"user".pii_key_version` |
| `WEBHOOK_MASTER_SECRET` | Ya (≥ 32 byte) | `openssl rand -hex 32` | Master secret derivasi kunci HMAC per-tenant webhook (`key_version`) |
| `SMTP_HOST` / `SMTP_PORT` | Ya | `smtp.provider.id` / `587` | Server email untuk OTP, notifikasi PPDB, dan laporan terjadwal |
| `SMTP_USER` / `SMTP_PASS` / `SMTP_FROM` | Ya | `noreply@postren.id` | Kredensial SMTP dan alamat pengirim |
| `TURNSTILE_SITE_KEY` | Ya | `0x4AAAA...` | Site key Cloudflare Turnstile untuk form PPDB publik |
| `TURNSTILE_SECRET_KEY` | Ya | `0x4AAAA...` | Secret verifikasi server-side Turnstile (`createPpdbApplication`) |
| `S3_ENDPOINT` / `S3_REGION` | Ya | `https://<acct>.r2.cloudflarestorage.com` / `auto` | Endpoint MinIO / Cloudflare R2 / S3 object storage (ADR-017) |
| `S3_BUCKET` | Ya | `postren-prod-files` | Nama bucket private (100% non-public) |
| `S3_ACCESS_KEY_ID` / `S3_SECRET_ACCESS_KEY` | Ya | Credential S3/R2 | Kredensial akses object storage |
| `S3_USE_PATH_STYLE` | Opsional | `true` (MinIO) / `false` (R2/S3) | Mode addressing URL object storage |
| `SHADCN_TEMPL_DEV` / `TEMPL_DEV_MODE` | Tidak (dev only) | `false` di produksi | Flag mode asset dev; selalu nonaktif di produksi |

---

## 2. Health Probe (`/healthz`) vs Readiness Probe (`/readyz`)

| Endpoint | Jenis | Cek DB | Respons Sukses (`200`) | Respons Gagal | Penggunaan |
|---|---|---|---|---|---|
| `GET /healthz` | Liveness | Tidak | `{"status":"ok","request_id":"req_..."}` | `500` | Docker `HEALTHCHECK` (`wget -q --spider http://localhost:8090/healthz`, karena image Alpine tidak memiliki `curl`) |
| `GET /readyz` | Readiness & SLA | Ya (`pgxpool.Ping`, timeout **2 detik**) | `{"status":"ready","db_pool":{"open":10,"idle":8,"in_use":2},"request_id":"req_..."}` | `503 SERVICE_UNAVAILABLE` (`status: "not_ready"`) | Monitoring uptime SLA 99,5% (`SRS-NFR-002`), healthcheck Caddy upstream, verifikasi pasca-deploy |

---

## 3. Logging & Graceful Shutdown

- **Logging**: JSON terstruktur ke `stdout` melalui `log/slog`. Middleware Fiber v3 (`packages/observability/http.go`) menetapkan `X-Request-ID` (menerima header inbound yang cocok `^[A-Za-z0-9_-]{1,64}$`, selain itu membuat `req_` + 32 hex `crypto/rand`) dan mencatat hanya `method`, `c.Path()` (tanpa query string), `status`, `duration_ms`, dan `request_id`. Dilarang mencatat secret, cookie, token, `X-Link-Token`, password, NIK/KK, atau body request.
- **Urutan Graceful Shutdown (`SIGTERM` / `SIGINT`)**:
  1. Menandai status readiness menjadi `not_ready` sehingga `/readyz` membalas `503` dan Caddy berhenti merutekan request baru.
  2. Menjalankan `app.ShutdownWithTimeout(10 * time.Second)` untuk menyelesaikan request HTTP yang masih aktif.
  3. Membatalkan context `OutboxWorker` dan `InProcessScheduler`, menunggu goroutine menyelesaikan unit kerja aktif.
  4. Memanggil **`pool.Close()`** (serta `platformPool.Close()` jika terinisialisasi) sebelum proses exit `0`.
  - Gunakan `docker stop` (mengirim `SIGTERM`), bukan `docker kill` atau `taskkill /F`.

---

## 4. SOP Deployment (`staging` → `production`) & Rollback

### Topologi & Baseline VPS
- **VPS Minimum Pilot**: **4 vCPU / 8 GB RAM / 100 GB NVMe SSD**, Ubuntu LTS + Docker Engine + Compose v2.
- **Stack `compose.prod.yml`**: `caddy` (port 80/443, TLS 1.2+ otomatis wildcard `*.{domain}` via DNS-01 ACME) → `web` (Postren binary pada jaringan internal Docker, tidak diekspos langsung ke publik) → `postgres` (`postgres:17-alpine`, volume terenkripsi/persisten) + `minio` (jika tidak memakai Cloudflare R2).
- **Aturan Emas**: Setiap rilis **wajib** dideploy dan diverifikasi di lingkungan **`staging`** (`*.staging.{domain}`) terlebih dahulu sebelum produksi.

### Prosedur Deploy Standar
1. Pastikan CI hijau (`go test ./...`, `task check:imports`, `task check:secrets`, `govulncheck`, Trivy image scan, `contract_test.go`).
2. Ambil backup pre-release on-demand dari PostgreSQL produksi (lihat §5) sebelum menjalankan migrasi DB.
3. Jalankan migrasi `golang-migrate` (yang sudah di-sign-off DBA pada `schema-review-R1.1.md`):
   ```bash
   migrate -path ./migrations -database "$MIGRATE_DATABASE_URL" up
   ```
4. Pull/build image bertag commit SHA (jangan memakai tag `:latest` tak terpin) dan update service:
   ```bash
   docker compose -f compose.prod.yml up -d --no-deps web
   ```
5. Verifikasi smoke test:
   ```bash
   curl -fsS https://demo.example.com/healthz
   curl -fsS https://demo.example.com/readyz
   ```
6. Pantau log JSON (`docker compose -f compose.prod.yml logs -f --tail=100 web`) selama 15 menit untuk memastikan 0 lonjakan 5xx dan 0 error koneksi DB.

### SOP Rollback (Binary & Database Non-Destruktif)
- **Prinsip Migrasi Aman (Expand-Contract)**: Migrasi produksi dilarang langsung melakukan `DROP COLUMN`/`DROP TABLE` yang merusak binary versi sebelumnya dalam rilis yang sama. Perubahan destruktif dilakukan pada rilis terpisah setelah binary lama tidak lagi digunakan.
- **Langkah Rollback Binary** (target < 5 menit):
  1. Kembalikan tag image `POSTREN_IMAGE_TAG` di `.env` produksi ke SHA rilis sehat sebelumnya.
  2. Jalankan `docker compose -f compose.prod.yml up -d --no-deps web`.
  3. Verifikasi `GET /readyz` mengembalikan `200` dan error rate 5xx kembali normal.
- **Rollback Database**:
  - Jika migrasi bersifat aditif (expand), **tidak perlu** `migrate down` saat rollback binary.
  - Hanya jalankan `migrate down 1` bila migrasi gagal di tengah atau merusak invariant, dan pastikan backup pre-release (§5) siap dipulihkan jika terjadi korupsi data.

---

## 5. SOP Backup Harian Terenkripsi ke S3/R2 & Restore Drill

Target `SRS-NFR-012`: **RPO ≤ 24 jam, RTO ≤ 4 jam** untuk R1 (wajib ditingkatkan ke **WAL PITR RPO ≤ 15 menit** sebelum modul keuangan penuh R3 live).

### Backup Harian Otomatis (Cron Host 02:00 WIB)
1. Dump konsisten format custom PostgreSQL `17.x`:
   ```bash
   TS=$(date -u +%Y%m%dT%H%M%SZ)
   docker compose -f compose.prod.yml exec -T postgres \
     pg_dump -U postgres -Fc --no-owner --no-privileges postren \
     > "/var/backups/postren/postren_${TS}.dump"
   ```
2. Enkripsi berkas dump sebelum keluar dari VPS (memakai `age` atau `gpg` public key offline):
   ```bash
   age -r "$BACKUP_AGE_RECIPIENT" -o "/var/backups/postren/postren_${TS}.dump.age" \
     "/var/backups/postren/postren_${TS}.dump"
   rm -f "/var/backups/postren/postren_${TS}.dump"
   ```
3. Unggah ke bucket backup S3/R2 terpisah (dengan versioning & object lock/retention 30 hari) dan verifikasi checksum SHA-256.
4. Hapus arsip lokal > 7 hari; kirim notifikasi gagal ke kanal alert jika exit code ≠ 0.

### SOP Restore Drill (Wajib Bulanan di `staging`)
1. Unduh file `postren_<TS>.dump.age` terbaru dari bucket S3/R2 ke host `staging`.
2. Dekripsi menggunakan kunci privat backup dari vault offline (`age -d`).
3. Buat database target bersih (`createdb postren_restore_drill`) dan pulihkan:
   ```bash
   pg_restore -U postgres -d postren_restore_drill --clean --if-exists --no-owner postren_<TS>.dump
   ```
4. Verifikasi integritas: cek jumlah baris tabel inti (`foundation`, `"user"`, `audit_log`, `payment_ledger`), cek RLS aktif (`relforcerowsecurity = true`), jalankan query smoke test via `postren_app`, dan catat durasi aktual (harus < 4 jam) di log operasional.

---

## 6. SOP Rotasi Kunci PII (`ENCRYPTION_KEY` & `BLIND_INDEX_KEY`)

Dilakukan secara berkala (tahunan) atau segera bila terjadi dugaan paparan kunci (berbasis `pii_key_version` pada tabel `"user"`, ADR-015):

1. Hasilkan kunci versi baru (`v+1`) dengan `openssl rand -hex 32`.
2. Tambahkan `ENCRYPTION_KEY_V{v+1}` dan `BLIND_INDEX_KEY_V{v+1}` ke secret manager **tanpa menghapus kunci versi lama `v`**; tetap set `PII_KEY_VERSION=v`, deploy aplikasi agar aplikasi mampu membaca kedua versi.
3. Ubah `PII_KEY_VERSION={v+1}` dan deploy ulang sehingga semua penulisan baru memakai kunci `v+1`.
4. Jalankan worker/perintah re-encrypt bertahap (batch 500 baris per transaksi) untuk setiap baris `"user" WHERE pii_key_version < {v+1}`: dekripsi NIK/KK memakai kunci `v`, enkripsi ulang memakai `v+1`, hitung ulang tenant-scoped HMAC `HMAC(BLIND_INDEX_KEY_V{v+1}, foundation_id || ":" || normalized)`, dan perbarui `pii_key_version = v+1`.
5. Verifikasi `SELECT count(*) FROM "user" WHERE pii_key_version < {v+1}` menghasilkan `0`.
6. Cabut kunci lama `v` dari environment dan catat kegiatan rotasi pada `audit_log` serta log operasional.

---

## 7. SOP Insiden Kebocoran Data UU PDP (Batas 3×24 Jam — Pasal 46)

Sesuai `SRS-NFR-006` dan Pasal 46 UU No. 27 Tahun 2022 tentang Pelindungan Data Pribadi, notifikasi tertulis wajib disampaikan paling lambat **3×24 jam (72 jam)** sejak kegagalan pelindungan data diketahui:

| Jendela Waktu | Fase | Tindakan Wajib |
|---|---|---|
| **T+0 s.d. T+2 jam** | Deteksi & Isolasi | Identifikasi vektor serangan, cabut API token/sesi terdampak (`DELETE /api/v1/auth/tokens/{id}`, hapus/invalidate `session`), blokir IP di Caddy/firewall, simpan bukti log `slog` & `audit_log` tanpa mengubah jejak forensik. |
| **T+2 s.d. T+24 jam** | Investigasi & Penilaian Dampak | Tentukan cakupan `foundation_id` terdampak, kategori data (apakah PII terenkripsi AES-256-GCM atau plaintext), jumlah subjek data (siswa/wali/pegawai), serta apakah kunci enkripsi ikut terpapar (jika ya, jalankan §6). |
| **T+24 s.d. T+48 jam** | Penyusunan Notifikasi | Siapkan pemberitahuan tertulis memuat 3 elemen wajib Pasal 46 ayat (2) UU PDP: **(1) Data Pribadi yang terungkap**, **(2) kapan dan bagaimana Data Pribadi terungkap**, dan **(3) upaya penanganan serta pemulihan oleh pengendali data**. |
| **Maks. T+72 jam (3×24 jam)** | Penyampaian Resmi | Kirim notifikasi tertulis kepada **Yayasan/Subjek Data Pribadi terdampak** dan **Lembaga/Otoritas Pelindungan Data Pribadi** sesuai ketentuan berlaku. |
| **T+72 jam s.d. T+14 hari** | Pemulihan & Post-Mortem | Tutup akar masalah di kode/infrastruktur, rotasi seluruh kredensial terkait, tambahkan regression test, dan terbitkan laporan post-mortem. |

---

## 8. Aturan Alerting Produksi (`SRS-NFR-010`)

| Sinyal | Kondisi Pemicu | Severitas | Aksi Awal On-Call |
|---|---|---|---|
| `/readyz` down | Status ≠ `200` sebanyak 3× berturut-turut (interval 30 detik) | **CRITICAL** | Cek status container `web` & `postgres`, cek log `slog`, uji `pgxpool` konektivitas |
| Lonjakan HTTP 5xx | Rasio `status >= 500` > **1%** selama 5 menit (atau > 10 error/menit) | **HIGH** | Inspeksi `request_id` dari log `slog` JSON, evaluasi rollback (§4) |
| Kapasitas Disk VPS / Volume DB | Utilisasi disk > **80%** (WARNING) / > **90%** (CRITICAL) | **HIGH / CRITICAL** | Cek pertumbuhan WAL/log/partisi `outbox_event`, verifikasi cleanup scheduler |
| Saturasi DB Pool | `db_pool.in_use / db_pool.open > 85%` selama > 3 menit | **HIGH** | Periksa `pg_stat_activity` untuk query lambat / lock blocking |
| Backup Harian Gagal | Job backup S3/R2 exit ≠ 0 atau tidak ada objek baru > 26 jam | **HIGH** | Jalankan backup manual (§5) dan periksa kredensial/kuota S3/R2 |
| Outbox Dead-Letter | `outbox_event` berstatus `dead_letter` bertambah > 10 dalam 15 menit | **MEDIUM** | Periksa konektivitas SMTP / endpoint webhook tenant (dan cek blokir anti-SSRF) |

---

## 9. Verifikasi Lokal Pengembang

```bash
go build ./...
go test ./... -count=1
task check:imports
task check:secrets
curl -i http://localhost:8090/healthz
curl -i http://localhost:8090/readyz
```

Catatan: `go test -race` membutuhkan cgo/gcc (aktif otomatis di runner Linux GitHub Actions CI).
