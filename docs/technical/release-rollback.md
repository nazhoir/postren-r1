# Tagged Release & Rollback SOP (R1)

Status: **PROSEDUR, BELUM DIDEMO DI STAGING**. Langkah di bawah mengikuti konvensi repo saat ini (`compose.prod.yml`, `golang-migrate`, CI 4 hard gate). Belum ada deploy produksi yang dijalankan, jadi RTO belum terukur.

## 1. Prasyarat rilis

1. `main` hijau: 4 required check (`Test, Lint & Coverage`, `Secrets & Vulnerability Scan`, `Migrations & Seed Idempotency`, `Docker Build & Trivy Hard Gate`).
2. Versi migrasi diketahui: `select max(version), dirty from schema_migrations;`.
3. Backup terenkripsi terakhir berhasil dan restore drill pernah dijalankan (`GO-LIVE-LOCAL-EVIDENCE.md` baru drill lokal, bukan S3/R2 produksi).
4. Tag rilis dibuat dari commit `main` yang sudah di-merge admin override dan dicatat di `change-log.md`.

```sh
git checkout main && git pull --ff-only
git tag -a r1-YYYYMMDD-<short-sha> -m "R1 release <short-sha>"
git push origin r1-YYYYMMDD-<short-sha>
```

## 2. Deploy

- Image aplikasi memakai tag rilis yang sama dengan tag Git (bukan `latest`).
- Terapkan `docker compose -f compose.prod.yml up -d --no-deps app` setelah image tersedia.
- Jalankan migrasi secara eksplisit lewat profil `migrate`, bukan otomatis saat `up` biasa (`PL-037`).
- Verifikasi: `/healthz` 200, `/readyz` 200, `task check:contract` 18/18, `task check:load` dengan `BASE_URL` staging.

## 3. Rollback aplikasi (tanpa perubahan skema)

1. Tentukan tag sebelumnya: `git tag --sort=-creatordate | head`.
2. Kembalikan image ke tag sebelumnya: ubah tag image di `compose.prod.yml`/env deploy, lalu `docker compose -f compose.prod.yml up -d --no-deps app`.
3. Jangan mengembalikan kode dengan `git reset --hard` di host produksi tanpa menyimpan bukan commit saat insiden.
4. Verifikasi ulang health, kontrak, dan alur login/MFA.

## 4. Rollback skema — keputusan DBA wajib

Migrasi `000011`–`000014` menambah kolom/tabel (`auth_challenge`, `account.mfa_secret`, `is_emergency_contact`, `is_cost_bearer`, `student_major_enrollment`). `down` dari migrasi ini **menghapus data**, sehingga:

- **Utamakan forward-fix**: patch kode yang kompatibel dengan skema baru, deploy tag perbaikan.
- `task migrate:down` hanya bila DBA menyetujui penghapusan kolom/tabel tersebut dan backup terbaru terverifikasi.
- Setiap `down` wajib dicatat di `change-log.md` beserta alasan, nomor versi, dan `request_id` insiden.

## 5. Verifikasi pasca-rollback

| Pemeriksaan | Perintah / bukti |
|---|---|
| Health | `curl /healthz`, `curl /readyz` → 200 |
| Kontrak | `task check:contract` → 18/18 |
| Beban | `BASE_URL=... task check:load` → p95 < 300 ms, 0 failed check |
| Alur kritis | Playwright `SCR-01`, `UAT-STF-02`, `MFA TOTP` |
| Migrasi | `select max(version), dirty from schema_migrations;` → `dirty=false` |
| Audit | Entri `change-log.md` + insiden tertaut `request_id` |

## 6. Batasan

- Belum ada otomasi toggle feature flag; rollback mengandalkan tag image.
- RTO/RPO belum terukur di staging produksi (`BL-004`).
- Script backup `docker/scripts/backup-db.sh` sudah ada, tetapi unggah terenkripsi ke S3/R2 produksi belum diverifikasi.
