# Phase 4 Approval Record — Technical Planning

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Tanggal: 28 November 2026 (Addendum Supersesi: 29 November 2026)
Status: APPROVED — 28 November 2026 (Diperbarui oleh Addendum Teknis 29 Nov 2026)
Disetujui oleh: Product Owner / Project Sponsor

## 1. Phase Summary (Baseline 28 November 2026)

- **Objective**: menghasilkan spesifikasi teknis yang konsisten dengan PRD, UC, AC, dan desain Phase 3.
- **Artefak**: SRS, Software Architecture, ERD logis, API Documentation, `openapi.yaml`, ADR, `architecture.drawio`.
- **Baseline 28 Nov 2026**: clean architecture penuh, manual DI, PostgreSQL, REST/OpenAPI 3, session cookie + Bearer, Docker Compose, observability minimal. *(Beberapa keputusan teknis awal telah dimutakhirkan — lihat §2 Addendum Supersesi.)*

## 2. Addendum Supersesi Teknis (29 November 2026 — `D-051..D-066` / `Q1–Q14`)

> [!IMPORTANT]
> Keputusan arsitektur yang disetujui pada 29 November 2026 **menggantikan (supersede)** butir-butir baseline Phase 4 (28 Nov 2026) berikut:
> 1. **Akses Database (`sqlx` → `pgx/v5`)**: Penggunaan `sqlx` digantikan penuh oleh **`pgx/v5`** (`pgxpool` + `pgx.RowToStructByName`) bersama **`golang-migrate`** (`D-051`, `ADR-003`).
> 2. **Kebijakan DDL & Migrasi (`AI-no-DDL` → Migrasi Forward-Only Teraudit DBA)**: Larangan awal "tidak ada DDL/migration buatan AI" digantikan oleh `PL-037`, `Q1`, dan `Q9`. AI diperbolehkan menulis file migrasi `golang-migrate` dengan syarat audit & sign-off DBA manusia (`schema-review-R1.md` telah SIGNED; `schema-review-R1.1.md` untuk 6 tabel beta `000002–000009`). Seluruh perbaikan skema/keamanan pasca-audit menggunakan **migrasi forward-only `000010+`** (`timestamptz`, perbaikan trigger `outbox_event` + partisi retensi, index `blind_index` + HMAC per-tenant + `pii_key_version`, composite FK, SHA-256 `session.token`, `position_permission`, `idempotency_key`, relasi keluarga/kelas).
> 3. **Kontrak API (`12 path / 13 operasi` & `swaggo/swag` → `openapi.yaml` SSOT 18 Operasi)**: Kontrak API diperluas dan dikunci pada **`openapi.yaml` (OpenAPI 3.0.3, 18 operasi)** sebagai satu-satunya *Single Source of Truth* (menggantikan `swaggo/swag` code-first, `Q8`). Operasi mencakup `/healthz`, `/readyz`, `POST /api/v1/auth/token`, `DELETE /api/v1/auth/tokens/{id}`, students, ppdb (×3), invoices, payments (×2), attendance (×2), kpi, dan webhooks (`GET/POST/DELETE/rotate`). Pertukaran sesi web→token dipindah ke endpoint berproteksi CSRF `POST /app/api-tokens`, dengan 4 event webhook kanonik (`student.created`, `ppdb.decided`, `payment.recorded`, `attendance.recorded`). Endpoint beta R2/R3/R7 dibekukan sementara R1 P0 diselesaikan (`Q1`).
> 4. **Jumlah ADR & Status RLS (`12 ADR` & `Proposed RLS` → `ADR-001..015+ Accepted` + Multi-Role RLS)**: Daftar ADR bertambah melewati 12 keputusan (termasuk Fiber v3 tunggal, testing stack, PWA offline R2/R5, dan pembaruan Q8–Q12), seluruh ADR inti berstatus **Accepted**. Shared schema + RLS telah terverifikasi aktif menggunakan GUC kanonik **`app.foundation_id`** (menggantikan `app.yayasan_id`) dengan role DB `postren_app` (non-superuser) dan `postren_platform_admin` (`BYPASSRLS`, teraudit) untuk Super Admin (`Q9`).
> 5. **Stack, Penyimpanan, Scheduler & Infrastruktur Produksi (Q10–Q12)**: `validator/v10` dipakai di R1; HTMX v2 stabil di-self-host; `samber/hot` dan Google OAuth ditunda ke R2; penyimpanan objek memakai S3/MinIO (`{foundation_id}/{category}/{uuid}`); scheduler memakai in-process scheduler + PostgreSQL advisory lock; baseline produksi adalah Single VPS (min 4 vCPU / 8 GB RAM / 100 GB SSD) + Caddy TLS 1.2+ + `compose.prod.yml` + lingkungan `staging` terpisah + `/healthz` & `/readyz` + backup `pg_dump` terenkripsi harian ke S3/R2 (RPO ≤24 jam R1; WAL PITR RPO ≤15 menit di R3) + target beban 200 CCU / 50 RPS / API p95 < 300 ms.

## 3. Audit Results & Perbaikan Awal (28 November 2026)

- **CRITICAL ditemukan**: 2 (dependency rule terbalik di diagram, OpenAPI hanya 4 dari 13 operasi awal). Keduanya diperbaiki.
- **HIGH ditemukan**: 8 (tenant PPDB, sumber approval, traceability range, ADR tenant/outbox, error contract, NFR, keamanan, layer placement/drawio). Semua diperbaiki.
- **Perbaikan yang tetap berlaku**:
  - Panah dependency Clean Architecture: `Infrastructure → Application port/out`; `TenantResolver` berada di adapter; edge SMTP/webhook terpetakan di `architecture.drawio`.
  - PPDB publik: tenant berasal dari subdomain/link token (bukan body client), validasi `institution_id`/`major_id` di server, rate limit 429 & CAPTCHA Turnstile.
  - SRS §12 memuat reverse traceability 300 F-code (190 Covered, 110 Deferred).
  - Error contract `{code, message, request_id}` untuk seluruh status error API, CSRF untuk web, HMAC-SHA256 + timestamp/nonce untuk webhook, dan rotasi token.

## 4. Verification Summary

| Pemeriksaan | Baseline 28 Nov 2026 | Status Mutakhir (29 Nov 2026) |
|---|---|---|
| `architecture.drawio` | XML well-formed; relasi valid | Valid; perlu sinkronisasi berkala dengan `Q8–Q11` |
| `openapi.yaml` | 12 path / 13 operasi (belum tervalidasi mesin) | **SSOT OpenAPI 3.0.3 — 18 operasi** (`Q8`); divalidasi otomatis via `task check:contract` |
| Skema & Migrasi DB | ERD logis saja (tanpa DDL AI) | `schema-review-R1.md` SIGNED; `000001–000009` ter-apply; audit `schema-review-R1.1.md` + migrasi forward-only `000010+` (`Q1`, `Q9`) |
| SRS Traceability | 300 F-code (190 Covered / 110 Deferred) | Tetap berlaku; browser matrix ditambah Safari iOS/macOS & Edge (`Q13`) |
| ADR | 12 keputusan (sebagian Proposed) | ADR-001..015+ **Accepted** (termasuk `pgx/v5`, Fiber v3, RLS aktif `app.foundation_id`, `Q8–Q12`) |

## 5. Skill Utilization Report

| Peran | Skill | Purpose | Execution Status |
|---|---|---|---|
| Orchestrator | clean-architecture | Konsep layer, bukan implementasi Java/Spring | READ, PARTIALLY USED |
| Orchestrator | codebase-design | Deep module, seam, testability | READ, USED |
| Orchestrator | golang-project-layout | Struktur modul dan aturan arsitektur/DI | READ, USED |
| Orchestrator | golang-database | Query, context, transaction | READ, USED |
| Orchestrator | golang-dependency-management | `go.mod`, tool directive, ask-before-go-get | READ, USED |
| Orchestrator | golang-swagger | Referensi OpenAPI 3 (code-first `swaggo/swag` disupersede oleh `openapi.yaml` SSOT per Q8) | READ, USED |
| Orchestrator | drawio-logical-diagrams | Diagram arsitektur XML | READ, USED |
| Software Architect/QA/Security reviewer | tidak ada skill khusus | Review silang artefak teknis | USED (sub-agent) |

## 6. Requirement Status

- **CONFIRMED**: arsitektur Clean Architecture + Fiber v3 + `pgx/v5`, manual DI, SRS, ERD + migrasi teraudit, `openapi.yaml` SSOT 18 operasi, ADR Accepted, dan baseline infrastruktur produksi (`Q8–Q12`).
- **ASSUMPTION**: persona hipotetis dan data contoh hingga pilot nyata berjalan (`BL-006`).
- **OPEN QUESTION**: pemilihan payment gateway komersial pasca-R1 dan vendor SMS/WA untuk R7.
- **CONFLICT**: seluruh konflik antara baseline 28 Nov dan implementasi 29 Nov telah diselesaikan melalui Addendum §2 dan `phase-5-approval.md`.

## 7. Readiness

- **Quality gate**: PASS untuk GATE 4; addendum teknis 29 Nov 2026 diselaraskan dalam GATE 5 / Re-baseline Remediasi.
- **Remaining blockers**: tidak ada untuk GATE 4 (telah disetujui). Pelaksanaan audit formal `schema-review-R1.1.md`, migrasi `000010+`, dan hardening CI/CD dilacak di `docs/08-development-tracking/task-status.md`.
- **Approval status**: APPROVED oleh Product Owner / Project Sponsor (28 November 2026; Addendum 29 November 2026).
- **Next step**: lanjutkan eksekusi remediasi & penyelesaian P0 R1 sesuai `phase-5-approval.md`.
