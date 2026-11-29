# Git Policy & CI/CD Governance — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi Q12)
Tanggal: 29 November 2026
Status: ACTIVE — Transisi menuju repo bersih dengan branch protection aktif (`BL-003` / `DR-16`)

## 1. Strategi Branch

| Branch | Sumber | Fungsi |
|---|---|---|
| `main` | baseline rilis | Branch produksi stabil. **Dilarang** commit langsung atau force-push. Merge hanya dari `develop`/`postren-2026` setelah rilis disetujui. |
| `develop` (mirror remote `postren-2026` selama masa transisi) | `main` | Branch integrasi utama; target seluruh PR feature/fix. |
| `feature/<TASK-ID>` | `develop` | Satu task per branch; hapus setelah merge. |
| `fix/<TASK-ID>` | `develop` | Perbaikan defect/keamanan; hapus setelah merge. |
| `release/vX.Y.Z` (opsional) | `develop` | Stabilisasi pra-rilis jika dibutuhkan sebelum tag produksi. |

Branch `feature/*` dan `fix/*` dibuat **on-demand**, bukan placeholder kosong.

## 2. Aturan Commit & Kebersihan Repo

1. Semua perubahan wajib masuk melalui Pull Request ke branch integrasi.
2. Merge ke `main` hanya dilakukan setelah seluruh quality gate hijau dan persetujuan rilis tercatat.
3. Format commit message: `type: ringkasan singkat` (`feat`, `fix`, `chore`, `docs`, `test`, `refactor`, `ci`, `security`).
4. **Dilarang** meng-commit secret, `.env`, private key, token, atau kredensial. Hanya `.env.example` (placeholder) yang boleh masuk repo.
5. File generated `*_templ.go` di-commit agar `go build` berjalan tanpa codegen tambahan; `output.css`, bundle JS hasil build, dan `bin/` diabaikan di `.gitignore`.
6. `git status --porcelain` harus bersih sebelum task dinyatakan selesai.

## 3. Rencana Kebersihan Repo & Branch Protection (Q12)

### Kondisi Transisi Saat Ini
- Remote saat ini masih menunjuk ke `https://github.com/nazhoir/postren` (private, mengandung history proyek lama 2024 pada `main` dan integrasi Vercel lama yang menghasilkan check gagal di luar scope Postren).
- Branch integrasi sementara adalah `postren-2026`; hanya hook lokal `.git/hooks/pre-push` yang aktif (bersifat guardrail lokal, dapat dilewati `--no-verify`).
- Branch protection server-side sebelumnya ditolak GitHub (`HTTP 403` pada repo private Free), sehingga `BL-003` dan `DR-16` tetap berstatus **OPEN** sampai rencana Q12 selesai dieksekusi.

### Target Wajib Pra-Pilot R1 (Q12)
1. **Repo Bersih**: Buat repository Git baru yang bersih khusus Postren 2026 **atau** arsipkan history 2024 ke branch/repo arsip terpisah dan **hapus integrasi Vercel lama** agar status check PR bersih.
2. **Branch Protection Aktif** (melalui GitHub Rulesets / plan yang mendukung proteksi branch):
   - Aktif pada `main` dan `develop`.
   - Wajib melalui Pull Request dengan minimal 1 persetujuan human reviewer.
   - Wajib **required status check `ci` hijau** sebelum merge (pemblokiran nyata di sisi server, bukan hanya hook lokal).
   - Nonaktifkan force-push dan penghapusan branch.

## 4. CI Pipeline & Hard Quality Gates (Q12)

Workflow `.github/workflows/ci.yml` berjalan pada `push` dan `pull_request` (dilarang memakai `pull_request_target`) ke `main`, `develop`, dan `postren-2026`.

### Standar Keamanan Workflow
- Seluruh GitHub Actions pihak ketiga wajib **SHA-pinned** (bukan tag mengambang seperti `@v4`).
- Toolchain Go dipin eksplisit ke **`1.27.4`**.
- Prinsip *least privilege* pada blok `permissions:` (`contents: read` secara default).

### Daftar Gate Wajib (Hard Gate pada job `ci`)

| # | Gate | Perintah / Tool | Kriteria Lulus |
|---|---|---|---|
| 1 | Build & Static Vet | `go build ./...` & `go vet ./...` | Exit 0 tanpa error |
| 2 | Architecture Guard | `go test ./packages/archcheck/...` | 0 import terlarang di `domain`/`application` |
| 3 | Linting & SAST | `golangci-lint run` + `gosec ./...` | 0 temuan lint/SAST blocking |
| 4 | Unit & Race Detector | `go test -v -race -count=1 ./...` | 100% test lulus tanpa data race |
| 5 | Phased Coverage Gate | `go test -coverprofile=...` | **≥60% total**, **≥80% pada `packages/domain` & `packages/application`** (wajib pre-pilot R1) |
| 6 | Migration & Seed Verification | `golang-migrate` `up` → `down` → `up` + `tests/fixtures/seed.sql` di Postgres container | Migrasi idempoten & seed sukses tanpa error |
| 7 | API Contract Check | `task check:contract` | 18/18 operasi cocok dengan `openapi.yaml` SSOT |
| 8 | A11y Regression Check | `task check:a11y` | 0 regresi aksesibilitas |
| 9 | Secret Scanning | `gitleaks` (+ `task check:secrets`) | 0 secret terdeteksi di working tree maupun history |
| 10 | Go Dependency Vuln | `govulncheck ./...` | 0 CVE reachable `HIGH`/`CRITICAL` |
| 11 | Container & FS CVE Scan | **Trivy** (`trivy fs` & `trivy image`) — **menggantikan Docker Scout advisory** | 0 CVE `HIGH`/`CRITICAL` tanpa waiver tertulis |

## 5. Tagged CD, Release & Rollback SOP (Q12)

1. **Tagging**: Setiap rilis memakai annotated tag semantik `vX.Y.Z` (mis. `v0.1.0-rc.1` untuk staging/pilot, `v1.0.0` untuk Go-Live R1) pada commit terverifikasi di `main`.
2. **Immutable Artifact**: Workflow release membangun image container bertag versi (`vX.Y.Z` + digest SHA256) — hindari deploy produksi dengan tag `:latest`.
3. **Promosi Staging → Produksi**:
   - Deploy otomatis/terkendali ke lingkungan **`staging`** terlebih dahulu.
   - Verifikasi `/healthz` dan `/readyz` (cek koneksi DB) bernilai `200 OK` + jalankan smoke test & backup uji.
   - Promosi ke produksi (`compose.prod.yml` + Caddy TLS 1.2+) memerlukan persetujuan manual (environment protection).
4. **Prosedur Rollback**:
   - Sebelum menerapkan migrasi DB baru di produksi, wajib mengambil snapshot `pg_dump` terenkripsi ke S3/R2.
   - Jika deploy gagal atau `/readyz` tidak sehat dalam 5 menit: hentikan rollout, kembalikan `IMAGE_TAG` di `compose.prod.yml` ke tag rilis stabil sebelumnya, lalu jalankan `docker compose -f compose.prod.yml up -d`.
   - Karena migrasi produksi bersifat **forward-only (`000010+`)**, rollback skema destruktif tidak dijalankan otomatis; gunakan migrasi kompensasi atau restore dari backup pra-deploy bila terjadi kerusakan data.
