# Project Execution Plan — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q1–Q14`)
Tanggal: 29 November 2026
Status: APPROVED — GATE 1–6 (28 Nov 2026) & Re-baseline Remediasi `Q1–Q14` (29 Nov 2026, lihat `docs/approval/phase-5-approval.md`)

## 1. Tujuan

Mengubah seluruh spesifikasi produk, desain, dan arsitektur yang telah disetujui menjadi eksekusi rekayasa yang disiplin menuju rilis pertama **R1 MVP (Fondasi & Pilot)** sesuai PRD §9 (roadmap tunggal `R1–R7`), sambil menuntaskan seluruh temuan audit remediasi (`Q1–Q14`) tanpa kontradiksi antar-dokumen maupun klaim status palsu.

## 2. Keputusan Planning & Remediasi yang Dipakai

| Aspek | Nilai Terkunci | Dasar Keputusan |
|---|---|---|
| Platform & Browser | Web responsif saja: Chrome, Firefox, Safari (iOS/macOS), Edge; 12 prototype HTML statis diarsipkan; uji langsung di aplikasi `templ` live | `D-042`, `D-044`, `D-065` (`Q13`) |
| Stack Inti R1 | Go `1.27.4`, Fiber v3, `pgx/v5` + `golang-migrate`, `validator/v10`, HTMX v2 self-host, S3/MinIO, in-process scheduler + advisory lock (`samber/hot` & Google OAuth ditunda R2) | `D-043`, `D-051`, `D-062` (`Q10`) |
| Kontrak API & Database | `openapi.yaml` (OpenAPI 3.0.3, **18 operasi**) sebagai SSOT; GUC RLS **`app.foundation_id`**; migrasi forward-only **`000010+`**; `postren_app` + `postren_platform_admin` (`BYPASSRLS`, teraudit) | `D-060` (`Q8`), `D-061` (`Q9`), `PL-043` |
| Model Eksekusi | **1 developer + AI-assisted + human reviewer**, dikendalikan melalui **milestone prioritas & quality gate** (simulasi 3,0 FTE / 180 jam dihapus) | `D-054` (`Q2` / `PL-051`) |
| Roadmap & Scope Freeze | Roadmap tunggal **`R1–R7`** (`Fase 1–3` dihapus); 6 tabel beta (`000002–000009`) & 18 ops dipertahankan dengan audit `schema-review-R1.1.md`; ekspansi R2/R3/R7 dibekukan sampai P0 R1 selesai | `D-053` (`Q1`), `D-055` (`Q3`) |
| Vendor R1 Nyata | SMTP Mailpit (dev) / relay internal (staging+prod), Cloudflare Turnstile, pembayaran transfer manual + tunai, S3/MinIO; Dapodik/EMIS deferred (`TASK-048`), SMS ke R7 | `PL-039`, `PL-040`, `PL-045`, `Q3`, `Q10` |
| Produksi & CI/CD | Single VPS (min 4 vCPU / 8 GB RAM / 100 GB SSD) + Caddy TLS 1.2+ + `compose.prod.yml` + `staging` + daily encrypted `pg_dump` S3/R2 + repo bersih/branch protection + Trivy/`golangci-lint`/`gosec`/`gitleaks`/coverage gate | `D-063` (`Q11`), `D-064` (`Q12`) |
| Penyimpanan Backlog | Markdown SSOT di `docs/07-development-planning/` dan `docs/08-development-tracking/` | `PL-005` |

## 3. Pendekatan Eksekusi Bertahap (`Q14`)

1. **Tahap 1 — Sinkronisasi Dokumen & Kontrak (Sedang Berjalan)**: Menyelaraskan seluruh dokumen (`BRD/PRD/AC/SRS/ADR/OpenAPI/ERD/UI/Planning/Approval/Tracking`) terhadap `Q1–Q14` hingga nol kontradiksi dan nol mojibake UTF-8.
2. **Tahap 2A–2D — Hardening Fondasi (`TASK-050`–`TASK-053`)**:
   - `2A` (`TASK-050`): Audit DBA formal `schema-review-R1.1.md` + migrasi forward-only `000010+` + role DB `postren_platform_admin`.
   - `2B` (`TASK-051`): Hardening keamanan (`fail-fast`, SHA-256 `session.token`, anti-SSRF, PII per-tenant HMAC + `pii_key_version`), kontrak 18 operasi SSOT, outbox worker, 2 dasar hukum UU PDP, `validator/v10`, HTMX v2 self-host.
   - `2C` (`TASK-052`): Repo bersih + branch protection aktif (`BL-003`), CI hard-gate Q12 (Trivy, `golangci-lint`, `gosec`, `gitleaks`, coverage ≥60%/≥80%, `migrate up/down/up`), `compose.prod.yml` + Caddy TLS 1.2+ + `staging` + encrypted `pg_dump` + `k6`.
   - `2D` (`TASK-053`): Perbaikan kontras OKLCH WCAG 2.1 AA, kelengkapan spek/state pattern R1, pengarsipan 12 prototype HTML statis.
3. **Tahap 2E — Penuntasan P0 R1 & Penutupan Task `IN REVIEW`**: Implementasi `TASK-046`, `TASK-047`, `TASK-027`, `TASK-029`, `TASK-030`, `TASK-038` (Playwright 4 browser pada `templ` live) serta penutupan gap pada 21 task `IN REVIEW`.
4. **Tahap 3 — Pilot UAT & Go-Live R1 (`TASK-040`)**: Akuisisi yayasan pilot nyata (`BL-006` REOPENED), eksekusi UAT berbasis persona (`uat-plan.md` v2.0), uji beban `k6`, backup/restore drill, dan penandatanganan Go/No-Go R1.

## 4. Approval Gates

| Gate | Status | Keterangan |
|---|---|---|
| GATE 1–4 — Product, Requirement, Design, Technical | APPROVED (28 Nov 2026) + Addendum (29 Nov 2026) | Lihat `docs/approval/phase-1-approval.md` s.d. `phase-4-approval.md` |
| GATE 5–6 — Development Planning & Remediation Re-baseline (`Q1–Q14`) | APPROVED (29 Nov 2026) | Lihat `docs/approval/phase-5-approval.md` |
| GATE Tahap 1 — Zero-Contradiction Documentation | IN PROGRESS | Prasyarat memulai implementasi Tahap 2 (`Q14`) |
| GATE Tahap 2 — Hardening & P0 R1 Ready | PLANNED | Wajib lulus seluruh CI hard-gate Q12 & E2E 4 browser |
| GATE Go-Live R1 — Pilot UAT Sign-Off | PLANNED | Wajib `BL-006` tertutup & 0 defect BLOCKER/HIGH |

## 5. Daftar Artefak Planning & Tracking

`work-breakdown-structure.md`, `epic-breakdown.md`, `feature-breakdown.md`, `task-breakdown.md`, `task-dependencies.md`, `effort-estimation.md`, `resource-allocation.md`, `sprint-capacity-plan.md`, `sprint-backlog.md`, `sprint-goals.md`, `definition-of-ready.md`, `definition-of-done.md`, `release-plan.md`, `risk-register.md`, `planning-decision-log.md`, `skill-utilization-report.md`, dan `../08-development-tracking/`.

## 6. Batasan yang Jujur

- Hingga snapshot 29 November 2026, baru **20 dari 53 task (109/274 SP)** yang benar-benar `DONE`; 21 task masih `IN REVIEW`, 1 `IN PROGRESS`, 9 `READY`, 1 `BLOCKED`, dan 1 `BACKLOG` deferred (lihat `../08-development-tracking/task-status.md`).
- 110 dari 300 F-code berstatus **Deferred** dan **tidak boleh** masuk milestone/sprint tanpa user story + AC baru serta persetujuan Product Owner.
- Tidak ada tanggal absolut yang dikarang sebelum yayasan pilot nyata (`BL-006`) terkonfirmasi; kemajuan diukur dari penyelesaian milestone dan quality gate.
