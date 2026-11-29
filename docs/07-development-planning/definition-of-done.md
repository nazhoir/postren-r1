# Definition of Done (DoD) — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q1`, `Q8`, `Q9`, `Q12`, `Q13` · 29 November 2026)

Sebuah task berstatus **`DONE`** hanya jika **seluruh** kriteria relevan di bawah terpenuhi dengan bukti nyata. "Coding selesai", "test lokal lewat", atau "ada `TODO` kecil tersisa" **tidak** memenuhi DoD.

| # | Kriteria | Bukti Wajib |
|---:|---|---|
| 1 | Implementasi sesuai requirement & keputusan terkunci | Kolom `Ref` & `AC` pada `task-breakdown.md` terpenuhi penuh tanpa `TODO` tersisa |
| 2 | Automated tests & race detector hijau di CI | `go test -v -race -count=1 ./...` hijau pada runner Linux CI (`TASK-004`/`TASK-052`) |
| 3 | Phased coverage gate terpenuhi (`PL-035`, `Q12`) | **≥80%** pada `packages/domain` & `packages/application`, serta **≥60%** total repository (gate wajib pra-pilot R1) |
| 4 | Static analysis, SAST & supply-chain gate hijau (`Q12`) | `golangci-lint`, `gosec`, `packages/archcheck`, `gitleaks`, `govulncheck`, dan **Trivy** (`trivy fs`/`image`) bebas temuan `HIGH`/`CRITICAL` |
| 5 | Integration & migration test hijau (bila menyentuh DB) | Test `testcontainers-go` hijau + verifikasi `golang-migrate up/down/up` & `tests/fixtures/seed.sql` |
| 6 | Human code review selesai | Review terdokumentasi di PR/tracking; **0 defect CRITICAL/HIGH** terbuka |
| 7 | Dokumentasi & tracking sinkron | `README.md`, `openapi.yaml`, `adr.md`, `task-status.md`, `sprint-progress.md`, dan `change-log.md` diperbarui serentak |
| 8 | Kode masuk branch integrasi via PR | Merge ke branch integrasi (`develop` / `postren-2026`) dengan required check `ci` hijau dan branch protection aktif (`Q12`) |
| 9 | Tidak ada pelanggaran FS dependency | Seluruh task prasyarat (`task-dependencies.md`) telah memenuhi kondisi yang disyaratkan |

## DoD Tambahan per Tipe Task

- **DATABASE / MIGRASI (`000010+`) & SECURITY RLS (`Q1`, `Q9`)**:
  - Wajib **sign-off DBA manusia** (`schema-review-R1.1.md` untuk tabel beta & review tertulis untuk setiap migrasi forward-only `000010+`).
  - Wajib memakai GUC kanonik **`app.foundation_id`**, diuji dengan role non-superuser `postren_app` (dan audit `postren_platform_admin` bila relevan).
- **API (`Q8`)**:
  - Error shape wajib `{code, message, request_id}` (0 fallback HTML).
  - Kontrak **`openapi.yaml` (OpenAPI 3.0.3, 18 operasi SSOT)** cocok 100% lewat `task check:contract`, termasuk `POST /app/api-tokens` berproteksi CSRF dan 4 event webhook kanonik (`student.created`, `ppdb.decided`, `payment.recorded`, `attendance.recorded`).
- **FRONTEND / UI (`Q13`)**:
  - Diverifikasi langsung pada **aplikasi `templ` live** (bukan 12 prototype HTML statis yang telah diarsipkan).
  - Lolos viewport `375 / 768 / 1440 px` pada **Chrome, Firefox, Safari (iOS/macOS), dan Edge** tanpa horizontal scroll.
  - Memenuhi **WCAG 2.1 AA** (kontras OKLCH, target sentuh ≥44 px, keyboard-only + `Escape`, zoom 200%, `prefers-reduced-motion`, status teks+ikon, tanpa bottom navigation).
- **QA / UAT**:
  - Setiap bug memiliki `request_id`, langkah reproduksi, perbaikan dengan regression test, dan bukti verifikasi ulang oleh pelapor.
- **DOCUMENTATION**:
  - Pure UTF-8 (0 mojibake), angka/status 100% sinkron dengan `task-status.md` dan kode aktual.

## Pemeriksaan Akhir Milestone

Quality gate milestone tercapai · 0 task berstatus `DONE` palsu · regression & CI hard-gate hijau · review manusia selesai · `task-status.md`, `sprint-progress.md`, `blocker-log.md`, dan `change-log.md` sinkron.
