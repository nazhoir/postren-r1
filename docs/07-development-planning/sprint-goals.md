# Milestone & Sprint Goals — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q1–Q14` · 29 November 2026)

Setiap goal berorientasi pada **outcome terverifikasi dan quality gate**, bukan sekadar daftar aktivitas atau jumlah story points.

| Milestone / Kelompok | Goal | Bukti Tercapai (Verification Gate) |
|---|---|---|
| **M0 / S1** | Aplikasi dapat dibangun, diuji, dan dijalankan dengan konfigurasi aman serta desain skema R1 yang ditandatangani DBA manusia. | `go build ./...`, `go test -race` di CI, `/healthz` 200, `schema-review-R1.md` SIGNED, fixture 2 tenant deterministik, branch protection aktif (`TASK-052`). |
| **M1 / S2** | Satu yayasan dengan banyak lembaga dapat diakses aman oleh pengguna yang haknya mengikuti 5 peran dasar & `position_permission`. | Yayasan A tidak melihat data B (GUC `app.foundation_id`), RBAC `deny-overrides` + urutan cakupan teruji di DB, login + CSRF + `Idempotency-Key` persisten lolos. |
| **M2 / S3** | Data orang, NIY, klaim akun, relasi keluarga, kepatuhan 2 dasar hukum UU PDP, dan struktur akademik inti berjalan nyata terhadap Postgres. | Klaim akun sekali (kode aktivasi/OTP + NIK/DOB + Turnstile), `Tolak` consent opsional memblokir pemrosesan opsional tanpa merusak pendidikan wajib, 2 TA aktif ditolak, kontrak **18 operasi** `openapi.yaml` SSOT cocok. |
| **M3–M4 / S4** | Layar R1 (`SCR-01–03`) berjalan di aplikasi **`templ` live** sesuai WCAG 2.1 AA dengan isolasi tenant & coverage terverifikasi. | `SCR-01–03` lolos 375/768/1440 px di Chrome, Firefox, Safari (iOS/macOS), Edge; 0 temuan a11y CRITICAL/HIGH (kontras OKLCH + zoom 200%); 0 kebocoran / 100× uji RLS; coverage ≥80% `domain`/`application` & ≥60% total. |
| **Tahap 2 (`TASK-050..053`)** | Seluruh temuan audit DB, keamanan, CI/CD, infrastruktur, dan aksesibilitas tertutup tuntas sebelum penuntasan P0 R1 & UAT. | `schema-review-R1.1.md` SIGNED + `000010+` lolos `up/down/up`; `fail-fast`, SHA-256 session, anti-SSRF, PII per-tenant, outbox worker aktif; repo bersih + branch protection + Trivy/`golangci-lint`/`gosec`/`gitleaks` hard-gate hijau; `staging` + Caddy TLS 1.2+ + `pg_dump` S3/R2 teruji. |
| **M5 / S5 (Tahap 3)** | Alur kritis R1 lulus E2E 4 browser, target beban & backup tercapai, dan pilot UAT bersama yayasan nyata disetujui Go-Live. | Playwright E2E lulus di Chrome, Firefox, Safari (WebKit), Edge; `k6` lolos 200 CCU / 50 RPS / API p95 < 300 ms; backup/restore drill RPO ≤24 jam lulus; `BL-006` yayasan pilot nyata selesai UAT persona 100% PASS & Go/No-Go ditandatangani. |

## Kondisi Gate Aktif (29 November 2026)

- **Tahap 1 (`Q14`)**: Seluruh dokumen harus mencapai **nol kontradiksi** sebelum implementasi Tahap 2 dijalankan.
- **Branch Protection (`BL-003` / `Q12`)**: Tetap `OPEN` sampai repo bersih & required status check `ci` benar-benar mengunci merge di server.
- **Pilot Yayasan Nyata (`BL-006` / `Q3`)**: Dibuka kembali; UAT `TASK-040` tidak dapat ditutup sebelum yayasan pilot nyata mengeksekusi `uat-plan.md` v2.0.
- **Pembekuan Fitur (`Q1`)**: Ekspansi fitur R2/R3/R7 dibekukan sepenuhnya sampai seluruh P0 R1 tuntas.

## Anti-Pattern yang Dihindari

- "Menyelesaikan task backend dan frontend" — bukan goal, hanya aktivitas.
- "Mencapai N story points" atau "menghabiskan 180 jam" — bukan ukuran outcome.
- "Menandai DONE padahal masih ada `TODO` atau coverage <80%" — melanggar DoD dan merusak keandalan tracking.
- "Mengerjakan fitur baru R2/R5 sebelum P0 R1 lulus" — melanggar pembekuan scope `Q1`.

## Aturan Perubahan Goal

Setiap perubahan scope/goal wajib disertai impact analysis, evaluasi prioritas pada model 1 developer + AI-assisted + human reviewer (`Q2`), persetujuan Product Owner / Project Sponsor, dan pencatatan pada `../08-development-tracking/change-log.md`.
