# Secret Scan & Handling — Postren

- **Snapshot**: 29 November 2026 · **Versi**: 1.1
- **Commit yang Dipindai**: `cfcebfc`
- **Referensi Spesifikasi**: **`SRS-NFR-016` (Secret Management & Fail-Fast Startup)**, `ADR-006`, `docs/technical/runbook.md`, `TASK-010`
- **Status**: Scan working tree & history bersih (**0 secret nyata**); fail-fast startup validation untuk secret produksi dikunci di `SRS-NFR-016` (remediasi `TM-08`).

---

## 1. Ruang Lingkup Pemeriksaan (`TASK-010`)

Bukti bahwa tidak ada secret di source code, build context Docker, maupun log aplikasi:

| Pemeriksaan | Perintah | Hasil |
|---|---|---|
| Working tree | `task check:secrets` (`git grep` pola assignment/format token) | `no secret-like values found` |
| History git | `git log --all -G'<regex>'` untuk `ghp_`, `sk-[A-Za-z0-9]{20,}`, `AKIA`, private key, DSN berpassword | `0 commit` |
| Log aplikasi | `go test ./packages/observability -run TestTokenIsNotLogged -count=1` | `PASS` |
| Build context | `.dockerignore` mengecualikan `.env*` | `.env` tidak masuk build context Docker |

---

## 2. Pengecualian Scan (False Positive Control)

- `:(exclude).agents/**` — dokumentasi skill berisi contoh literal (`SuperSecret123!`, `your-bot-token`) yang bukan kredensial proyek.
- `:(exclude)docs/**` — dokumen teknis/AC menyebut nama variabel `SECRET`, `TOKEN`, `PASSWORD` secara sah.
- `:(exclude).env.example` — hanya berisi placeholder `REPLACE_WITH_*`.
- `:(exclude)Taskfile.yml` — mendefinisikan pola regex pemindaian itu sendiri.

Catatan: prefix `sk-` cocok dengan kata seperti `flask-`/`mask-` pada aset UI, sehingga history scan menggunakan regex spesifik `sk-[A-Za-z0-9]{20,}`.

---

## 3. Temuan & Perilaku Logging Aktual (Fiber v3)

- **0 secret nyata** di working tree maupun seluruh riwayat git pada commit `cfcebfc`.
- Tidak ditemukan private key, GitHub token (`ghp_`), key `sk-` 20+, AWS key (`AKIA`), atau DSN berpassword literal.
- `packages/observability/http.go` (Fiber v3 middleware) hanya mencatat `method`, **`c.Path()`** (path tanpa query string), `status`, `duration_ms`, dan `request_id`. Test sentinel (`TestTokenIsNotLogged`) memastikan header `Authorization`, cookie, dan body tidak pernah ikut tercatat.

---

## 4. Batas yang Jujur

- **Image scan**: Langkah Docker Scout sebelumnya bersifat advisory karena membutuhkan kredensial Docker Hub; image scan dialihkan ke **Trivy** di CI (lihat [dependency-vuln-baseline.md](dependency-vuln-baseline.md)).
- **Token di URL path & query string dilarang**: `c.Path()` ikut dicatat di log. Seluruh endpoint baru wajib mengirim token via header (`Authorization`, `X-Link-Token`) atau body, **bukan** lewat path (`/api/v1/tokens/{opaque}`) maupun query string (`?link_token=...`).
- **Fail-fast startup (`SRS-NFR-016` / `TM-08`)**: Saat `APP_ENV=staging|production`, aplikasi wajib menolak menyala bila secret wajib kosong/lemah (ditargetkan pada Tahap 2 remediasi `packages/config`).
- **Rotasi awal**: Belum ada kredensial produksi nyata di repo ini; rotasi nyata berlaku sejak kredensial staging/produksi pertama dibuat. Jalankan ulang `task check:secrets` sebelum setiap rilis.

---

## 5. Prosedur Pembuatan & Rotasi Secret Lingkungan Nyata

1. Salin `.env.example` → `.env` (file `.env` di-ignore git dan `.dockerignore`).
2. Hasilkan seluruh secret kriptografis secara independen dengan `openssl rand -hex 32`:
   - `SESSION_SECRET`
   - `ENCRYPTION_KEY` (AES-256-GCM 32 byte untuk NIK/KK)
   - `BLIND_INDEX_KEY` (HMAC-SHA256 tenant-scoped)
   - `WEBHOOK_MASTER_SECRET`
3. Isi kredensial eksternal unik per environment (`staging` ≠ `production`): `DATABASE_URL` (`postren_app`), `PLATFORM_DATABASE_URL` (`postren_platform_admin`), `SMTP_*`, `TURNSTILE_*`, dan `S3_*`.
4. Jalankan `task check:secrets`; wajib menghasilkan `no secret-like values found`.
5. Jika secret pernah terekspos (log, commit, PR, atau chat): segera rotasi nilai tersebut (untuk `ENCRYPTION_KEY`/`BLIND_INDEX_KEY` ikuti SOP §6 di [runbook.md](runbook.md)), lalu bersihkan riwayat git bila ter-commit — jangan hanya menghapus dari HEAD.

---

## 6. Referensi Spesifikasi (`TASK-010`)

Spesifikasi awal `TASK-010` merujuk `SRS-NFR-005` (TLS/Argon2id/enkripsi PII). Mulai SRS `v1.1`, manajemen secret, larangan secret di repo/image/log, dan validasi fail-fast startup ditetapkan secara eksplisit pada **`SRS-NFR-016` (Secret Management & Fail-Fast Startup)** sebagai rujukan kanonik `TASK-010`, bersama `ADR-006` dan [runbook.md](runbook.md).
