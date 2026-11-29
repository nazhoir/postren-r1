# Phase 5 Approval Record — Development Planning & Remediation Re-baseline (`Q1–Q14`)

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Tanggal: 29 November 2026
Status: APPROVED — 29 November 2026
Disetujui oleh: Product Owner / Project Sponsor

## 1. Phase Summary

- **Objective**: menyatukan persetujuan Development Planning (GATE 1–6, 28 Nov 2026) dengan **Remediation Re-baseline (`Q1–Q14`)** hasil audit menyeluruh lintas produk, desain, teknis, database, keamanan, CI/CD, dan tracking eksekusi pada 29 November 2026.
- **Lingkup Artefak**:
  - `docs/project-management/`: `decision-log.md`, `change-log.md`, `risk-register.md`, `git-policy.md`, `test-strategy.md`, `uat-plan.md`.
  - `docs/approval/`: `phase-1-approval.md` s.d. `phase-5-approval.md`.
  - `docs/07-development-planning/`: seluruh 17 artefak planning (diselaraskan ke model 1 dev + AI-assisted + human reviewer, 18 operasi `openapi.yaml`, GUC `app.foundation_id`, dan 49+4 task).
  - `docs/08-development-tracking/`: `task-status.md` (downgrade jujur + bersih UTF-8), `sprint-progress.md`, `blocker-log.md`, `change-log.md`, `retrospective.md`, `vulnerability-log.md`.

## 2. Keputusan Terkunci Remediasi (`Q1–Q14` / `D-053`–`D-066` / `PL-050`–`PL-063`)

| Ref | ID Log | Keputusan Terkunci (29 November 2026) | Dampak Utama |
|---|---|---|---|
| Q1 | D-053 / PL-050 | Pertahankan `migrations/000002–000009` (6 tabel beta) & 18 operasi API (endpoint beta R2/R3/R7 dibekukan) dengan audit DBA formal (`schema-review-R1.1.md`); bekukan ekspansi R2/R3/R7; fokus 100% menuntaskan P0 R1 (`TASK-027, 029, 030, 038, 046, 047`) + perbaikan kritis DB/keamanan (`000010+`). | Menghentikan scope creep & menjamin kepatuhan audit DBA |
| Q2 | D-054 / PL-051 | Selaraskan seluruh dokumen planning ke model eksekusi nyata **1 developer + AI-assisted + human reviewer**; hapus simulasi jam fiktif 3,0/3,5 FTE; gunakan milestone prioritas & quality gate. | Menghilangkan overload semu 367% QA & 211% Backend |
| Q3 | D-055 / PL-052 | Roadmap tunggal **`R1–R7`** (hapus `Fase 1–3`); `F-23.3` impor nilai eksternal di R2; `F-11.6` push+email di R2 (SMS ke R7); **buka kembali `BL-006`** untuk akuisisi yayasan pilot nyata sebelum UAT Go-Live R1. | Konsistensi roadmap & jaminan validasi pengguna nyata |
| Q4 | D-056 / PL-053 | UU PDP 2 dasar hukum (dasar hukum pendidikan wajib dengan pengakuan *privacy notice* vs *opt-in* granular di mana `Tolak` memblokir pemrosesan opsional) + `Anonymize` penuh + SOP insiden 3×24 jam (Pasal 46 UU PDP). | Kepatuhan UU PDP yang operasional |
| Q5 | D-057 / PL-054 | 5 peran dasar kanonik (`platform_admin`, `staff`, `teacher`, `guardian`, `student`) + tabel `position_permission` (`action + scope + allow/deny`), urutan cakupan `Yayasan > Lembaga > Jurusan > Rombel > Mapel > Asrama > Toko > Self`, perbaikan `AC-01-03-01`. | RBAC deterministik & persisten di database |
| Q6 | D-058 / PL-055 | Klaim akun mewajibkan kode aktivasi sekali pakai dari admin (atau email OTP) + NIK/DOB + Turnstile; status PPDB publik mewajibkan `X-Link-Token` ≥128-bit + DOB; submit PPDB mewajibkan `consent` & `captcha_token`. | Penutupan risiko pengambilalihan akun & kebocoran PPDB |
| Q7 | D-059 / PL-056 | PPDB 2 tahap bayar (`Biaya Pendaftaran` vs `Biaya Daftar Ulang`) + `Check-in Asrama` opsional (kamar R5); keuangan waterfall parsial, denda sebelum lunas saja, diskon maks 100%, over-limit dompet offline jadi piutang/peringatan. | Kejelasan aturan transaksi R2/R3/R5 |
| Q8 | D-060 / PL-057 | `openapi.yaml` (OpenAPI 3.0.3, **18 operasi**) sebagai SSOT (menggantikan `swaggo/swag`); sesi→token pindah ke `POST /app/api-tokens` berproteksi CSRF; 4 event webhook kanonik (`student.created`, `ppdb.decided`, `payment.recorded`, `attendance.recorded`). | Kontrak API tunggal tanpa drift |
| Q9 | D-061 / PL-058 | Migrasi forward-only `000010+` (`timestamptz`, trigger `outbox_event` + partisi retensi, index `blind_index` + HMAC per-tenant + `pii_key_version`, composite FK, SHA-256 `session.token`, `position_permission`, `idempotency_key`, relasi keluarga/kelas); `postren_platform_admin` (`BYPASSRLS`, teraudit); GUC kanonik `app.foundation_id`. | Hardening skema, privasi, dan isolasi DB |
| Q10 | D-062 / PL-059 | `validator/v10` di R1, self-host HTMX v2 stabil, tunda `samber/hot` & Google OAuth ke R2; S3/MinIO (`{foundation_id}/{category}/{uuid}`); in-process scheduler + PostgreSQL advisory lock. | Stack R1 ringan & bebas ketergantungan eksternal |
| Q11 | D-063 / PL-060 | Baseline produksi: Single VPS (min 4 vCPU / 8 GB RAM / 100 GB SSD) + Caddy TLS 1.2+ wajib + `compose.prod.yml` + `staging` terpisah + `/healthz` & `/readyz` (cek DB, SLA 99,5%) + `pg_dump` terenkripsi harian ke S3/R2 (RPO ≤24 jam R1; WAL PITR RPO ≤15 menit di R3) + alerting + target 200 CCU / 50 RPS / API p95 < 300 ms. | Standar produksi, observability, dan uji beban |
| Q12 | D-064 / PL-061 | Repo Git bersih (atau arsip 2024 + hapus Vercel) + branch protection aktif; CI hard-gate **Trivy** (ganti Scout), `golangci-lint` + `gosec`, phased coverage gate (≥60% total, ≥80% `domain`/`application` pre-pilot), `golang-migrate up/down/up` + `seed.sql`, `gitleaks`, SHA-pinned Actions, tagged CD/release + rollback SOP. | Menutup gap merge-gate & supply-chain security |
| Q13 | D-065 / PL-062 | Perbaikan kontras OKLCH WCAG 2.1 AA, tambah Safari (iOS/macOS) & Edge ke SRS, lengkapi spek/state pattern R1, arsipkan 12 prototype HTML statis sebagai referensi historis, jalankan a11y/E2E/UAT persona langsung pada aplikasi `templ` live. | Validasi UI/a11y langsung pada aplikasi nyata |
| Q14 | D-066 / PL-063 | Urutan eksekusi bertahap sesuai `postren-remediation-plan.md`: **Tahap 1** Sinkronisasi Dokumen & Kontrak hingga nol kontradiksi, lalu **Tahap 2** Perbaikan Kode, Migrasi `000010+`, Keamanan (`fail-fast`, SHA-256 session, anti-SSRF, PII), CI/CD hard-gates & WCAG 2.1 AA sebelum menuntaskan sisa P0 R1 (`TASK-027, 029, 030, 038, 046, 047`). | Urutan kerja terkendali dan terverifikasi |

## 3. Audit Realitas Eksekusi & Koreksi Tracking

1. **Penurunan Status Jujur (`task-status.md`)**: 12+ task yang sebelumnya ditandai `DONE` padahal masih memiliki `TODO` nyata atau pelanggaran urutan FS (`TASK-007, 008, 009, 013, 017, 018, 021, 022, 023, 031, 032, 040`, ditambah catatan merge-gate pada `TASK-003/004`) diturunkan ke `IN REVIEW` / `IN PROGRESS` agar progres dan angka `sprint-progress.md` mencerminkan kondisi sebenarnya.
2. **Blocker Aktif yang Jujur**:
   - `BL-003` **RESOLVED** (29 Nov 2026): repo bersih `nazhoir/postren-r1` dan branch protection aktif di `main`/`develop` (`Q12`). Repo dibuat public atas keputusan PO karena branch protection tidak tersedia pada private plan Free. Integrasi Vercel lama belum dihapus.
   - `BL-004` tetap **OPEN** untuk kredensial produksi/staging nyata (`SMTP`, `Turnstile`, `S3/MinIO`).
   - `BL-006` **REOPENED** untuk akuisisi yayasan pilot nyata sebelum UAT Go-Live R1 (`Q3`).
3. **Pengakhiran Simulasi FTE Fiktif**: seluruh angka jam 3,0/3,5 FTE dihapus dari rencana kerja dan diganti dengan **milestone prioritas + quality gate** yang sesuai kapasitas nyata 1 developer + AI-assisted + human reviewer (`Q2`).

## 4. Quality Gates Tahap 1 & Tahap 2

| Gate | Kriteria Lulus | Status |
|---|---|---|
| **Gate Tahap 1 — Zero-Contradiction Documentation** | Seluruh dokumen produk, desain, teknis, planning, approval, dan tracking sinkron dengan `Q1–Q14`; tidak ada angka/kontrak bertabrakan; tidak ada mojibake UTF-8. | IN PROGRESS (Tahap 1) |
| **Gate Tahap 2 — Hardening & P0 R1 Completion** | `schema-review-R1.1.md` SIGNED; migrasi `000010+` lulus `up/down/up` + `seed.sql`; keamanan (`fail-fast`, SHA-256 session, anti-SSRF, PII per-tenant) lulus; CI hard-gates Q12 (Trivy, `golangci-lint`, `gosec`, `gitleaks`, coverage ≥60%/≥80%) hijau + branch protection aktif; WCAG 2.1 AA live `templ` lulus; `TASK-027, 029, 030, 038, 046, 047` DONE. | PLANNED (Tahap 2) |
| **Gate Go-Live R1 — Pilot UAT** | `BL-006` yayasan pilot nyata terkonfirmasi; UAT persona live `templ` (`uat-plan.md`) 100% PASS; 0 defect BLOCKER/HIGH; `k6` (200 CCU / 50 RPS / p95 <300ms) & backup/restore drill (RPO ≤24 jam) lulus; tabel Go/No-Go ditandatangani. | PLANNED (Tahap 3) |

## 5. Readiness & Persetujuan

- **Approval status**: status APPROVED tercatat pada dokumen ini sejak 29 November 2026. Bukti tanda tangan tertulis belum dilampirkan di repositori; PO/Sponsor bertanggung jawab melengkapinya. Bagian §6 hanya draft re-afirmasi, bukan persetujuan baru.
- **Recommended next step**: selesaikan seluruh pekerjaan Tahap 1 hingga lulus audit konsistensi dokumen, lalu lanjutkan eksekusi Tahap 2 sesuai urutan `Q14`.

## 6. Re-afirmasi PO (29 November 2026, draft)

Tinjauan ulang terhadap `Q1` sampai `Q14`, `schema-review-R1.1.md`, dan bukti verifikasi teknis `000010` tidak mengubah keputusan persetujuan pada §5. Gate Tahap 2 tetap mensyaratkan tanda tangan DBA pada `schema-review-R1.1.md` sebelum `migrate up` produksi.

| Peran | Nama | Tanggal | Tanda tangan |
|---|---|---|---|
| Product Owner / Project Sponsor | `[TBD, penandatangan manusia]` | `[TBD]` | `[TBD]` |

Bagian ini draft. Status APPROVED pada §5 adalah catatan persetujuan dalam dokumen, bukan bukti tanda tangan yang terverifikasi. Orchestrator tidak menandatangani atas nama PO.
