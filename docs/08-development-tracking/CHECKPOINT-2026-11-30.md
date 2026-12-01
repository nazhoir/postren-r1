# Checkpoint — 30 November 2026

Status: **CHECKPOINT**. Dokumen ini membekukan keadaan repo pada akhir sesi kerja 30 November 2026, bukan persetujuan Go-Live.

## Posisi repo

- Branch: `main` dan `develop` sejajar di `5ea27a0` (`Merge pull request #50`).
- Working tree bersih.
- PR #1–#50 MERGED (admin override; approval manusia belum terpakai).
- CI 4/4 SUCCESS pada PR #48, #49, dan #50: `Test, Lint & Coverage`, `Secrets & Vulnerability Scan`, `Migrations & Seed Idempotency`, `Docker Build & Trivy Hard Gate`.
- Terakhir diverifikasi: `go build ./...`, `go vet ./...`, `go test ./...` exit 0.

## Yang sudah nyata (terverifikasi lokal)

| Area | Bukti |
|---|---|
| Kontrak API | 18/18 `operationId`, `task check:contract` exit 0 |
| Migrasi | File `000001`–`000014`; `up/down/up` + seed terverifikasi di container; DB dev lokal sudah memakai kolom/tabel baru |
| Keamanan | `threat-model.md` v1.6: 9/9 temuan CRITICAL/HIGH `VERIFIED` di mesin pengembangan |
| Autentikasi | Login two-step, challenge MFA, TOTP + OTP email admin, session penuh hanya setelah verifikasi; `mfa.spec.ts` PASS di 4 browser |
| Webhook | Producer transaksional, retry/dead-letter, `SKIP LOCKED`, fan-out, nonce, anti-SSRF |
| Penyimpanan | Adapter S3/MinIO + rute unggah/unduh, MIME + magic bytes, presigned GET |
| E2E | 4 spec lama diperbaiki; `SCR-01` dan `UAT-STF-02` assertion ketat; chromium 2/2 PASS |
| Data inti | Audit failed claim, contact roles keluarga, pendaftaran jurusan satu per lembaga, validator/v10 pada klaim |
| Operasi | Skrip k6 di repo (`task check:load`), SOP tagged release/rollback |

## Status tracking

- `IN REVIEW`: 31 task; `IN PROGRESS`: 1 (`TASK-040`); `BLOCKED`: 0 (`task-status.md`).
- Tidak ada task yang dinaikkan ke `DONE` hanya karena kode selesai—bukti staging dan UAT nyata belum ada.

## Blocker dan keputusan terbuka

- `BL-004` **OPEN**: kredensial staging/produksi SMTP, Turnstile, S3/R2 belum diisi.
- `BL-006` **REOPENED**: yayasan pilot nyata dan 6 peserta belum tersedia; paket pilot memakai faker berlabel, bukan bukti komitmen.
- Safari/iOS asli belum diuji; WebKit Playwright bukan pengganti.
- Vercel `app-postren` **sengaja tidak dihapus** sesuai keputusan PO.
- Semua status `VERIFIED` di atas hanya untuk mesin pengembangan, bukan staging/produksi.

## Tugas berikutnya yang disarankan

1. **TASK-033 — coverage gate** (rekomendasi pertama). Ukur dan naikkan coverage: terakhir terukur `domain` 58,6% dan `application` 43,9%, sementara target `PL-035`/`Q12` adalah ≥80%. Ini gate kualitas yang masih bisa dikerjakan tanpa data dari PO.
2. **TASK-041 lanjutan**: pindahkan hook audit dari handler web ke layer service/API agar mutasi yang dipanggil dari jalur lain juga tercatat.
3. **Item yang menunggu kamu**: isi `BL-004` (kredensial staging) dan `BL-006` (yayasan + peserta nyata), lalu UAT Go/No-Go dan Safari/iOS manual.

Checkpoint ini tidak mengubah status task dan tidak menandatangani dokumen atas nama siapa pun.

## Addendum — 1 Desember 2026

Bagian di atas tetap menjadi catatan historis akhir sesi 30 November. Posisi dan rekomendasi di bawah ini menggantikannya setelah pekerjaan pasca-checkpoint selesai.

- `main` dan `develop` sejajar di `0ae35cd` (`Merge pull request #75`). Working tree bersih.
- PR #51–#75 MERGED; CI 4/4 SUCCESS pada seluruh PR integrasi #53–#75 (admin override; approval manusia masih belum terpakai).
- `go build ./...`, `go vet ./...`, `go test ./...`, `task check:contract`, dan `task check:a11y` exit 0.
- Rekomendasi 1 dan 2 di atas sudah terselesaikan: TASK-033 coverage `domain` 96,6% / `application` 81,3% (> target 80%), dan hook audit sudah dipindah ke layer service (`CH-EXEC-085`/`086`).
- Pekerjaan lain yang masuk `main`: TASK-007 test integrasi Postgres, TASK-013 `position_permission` + enforcement, TASK-030 tenant switch + membership check, TASK-053 a11y Q13, TASK-018 idempotensi persisten + perbaikan bug tanggal, grant RBAC pada seed, dan perbaikan race navigasi login E2E. Rincian di `CH-EXEC-087`–`CH-EXEC-090`.
- E2E lokal: keempat project (`chromium`, `firefox`, `webkit`, `msedge`) masing-masing `10 passed, 1 skipped, exit 0` dengan `--workers=1 --retries=0`. Lihat `E2E-RUN-EVIDENCE-R1.md`.

Blocker `BL-004`, `BL-006`, pengujian Safari/iOS asli, dan keputusan Go/No-Go manusia tetap terbuka. Addendum ini tidak menaikkan status task ke `DONE` dan tidak menandatangani dokumen atas nama siapa pun.
