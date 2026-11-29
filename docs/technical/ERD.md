# Entity Relationship Diagram (Model Logis & Pemetaan Fisik)

- **Produk**: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
- **Versi**: 1.1
- **Tanggal**: 29 November 2026
- **Status**: In Review — v1.1 (Sinkronisasi 22 Tabel `migrations/000001..000009` & Rencana `000010+`)
- **Document ID**: ERD-001
- **Owner**: Database Engineer
- **Last Updated**: 29 November 2026
- **Objective**: Menyediakan model data logis yang selaras 100% dengan skema fisik PostgreSQL `17.x`, penandaan fase rilis, serta rencana remediasi `000010+`.
- **Assumptions**: PostgreSQL `17.x`, shared schema + PostgreSQL RLS `FORCE` (`app.foundation_id`), UUIDv7 sebagai PK (`text`), penamaan fisik bahasa Inggris (`PL-043`), skema auth better-auth (`PL-044`), DDL diturunkan dari Q1–Q7 dengan review DBA manusia wajib sebelum `migrate up` (`PL-037`).
- **Open Questions**: Strategi partisi jangka panjang pasca 50.000 siswa (R4+), detail tabel domain asrama/POS/perpustakaan R5.
- **Dependencies**: [SRS](SRS.md), [Schema Review R1](schema-review-R1.md), [Schema Review R1.1](schema-review-R1.1.md), [ADR](adr.md)
- **Change History**:
  - `v1.0`, 28 November 2026: ERD logis awal.
  - `v1.1`, 29 November 2026: Penggantian `yayasan_id` → `foundation_id`, penandaan fase (`R1 Core`, `R1 Beta / R2–R7 Frozen`, `R2–R7 Planned`), pemetaan penuh 22 tabel fisik `migrations/000001..000009`, serta penambahan entitas `session`, `verification`, `position_permission`, `idempotency_key`, `guardian_student`, dan `classroom_enrollment`.

---

## 1. Prinsip & Konvensi Skema

- **Multi-Tenant Isolation**: Setiap entity tenant-scoped wajib memiliki kolom `foundation_id` (root tenant = `foundation`), `ENABLE` + `FORCE ROW LEVEL SECURITY` dengan GUC `app.foundation_id`, serta composite foreign key `(foundation_id, id)` pada remediasi `000010+`.
- **Primary Key**: UUIDv7 (disimpan sebagai `text` untuk kesesuaian `PL-044`, time-sortable, opaque).
- **Timestamp & Audit**: Seluruh kolom waktu memakai `timestamptz` (UTC; remediasi `000010+`). Master entity memiliki `created_at`, `updated_at`, `deleted_at` (soft-delete + partial unique `WHERE deleted_at IS NULL`); `audit_log` dan `payment_ledger` bersifat append-only.
- **Privasi PII (Q7 & ADR-015)**: NIK dan KK disimpan terenkripsi aplikasi (`AES-256-GCM`) + tenant-scoped blind index HMAC (`nik_blind_index`, `kk_blind_index`) + `pii_key_version`.
- **Tata Kelola DDL (`PL-037`)**: DDL di `migrations/` diturunkan dari keputusan Q1–Q7 dan [Schema Review R1.1](schema-review-R1.1.md); review DBA manusia wajib sebelum `golang-migrate up`.

### Penandaan Fase Entity
- **`R1 Core`**: Tabel aktif dan terimplementasi pada migrasi `000001`–`000009` + remediasi `000010+` untuk pilot R1.
- **`R1 Beta / R2–R7 Frozen`**: Tabel yang sudah dibuat di R1 untuk mendukung kontrak API/beta (mis. PPDB/keuangan/nilai dasar), tetapi cakupan fungsional penuhnya dibekukan di R1 (Q1) dan diperluas di R2–R3.
- **`R2–R7 Planned`**: Entity logis untuk rilis berikutnya (belum memiliki DDL di `migrations/`).

---

## 2. Diagram Entity-Relationship (R1 Core & R1 Beta)

```mermaid
erDiagram
  foundation ||--o{ user : owns
  foundation ||--o{ institution : owns
  foundation ||--o{ position : owns
  foundation ||--o{ api_token : owns
  foundation ||--o{ webhook_subscription : owns
  foundation ||--o{ outbox_event : owns
  foundation ||--o{ audit_log : owns
  foundation ||--o{ idempotency_key : owns

  user ||--o{ account : has
  user ||--o{ session : has
  user ||--o{ assignment : holds
  user ||--o{ consent : records
  user ||--o{ guardian_student : links_guardian
  user ||--o{ classroom_enrollment : enrolls
  user ||--o{ attendance : attends
  user ||--o{ grade : earns
  user ||--o{ ppdb_application : applies
  user ||--o{ invoice : billed
  user ||--o{ payment_ledger : pays

  institution ||--o{ academic_year : defines
  institution ||--o{ classroom : contains
  institution ||--o{ subject : offers
  institution ||--o{ major : offers
  institution ||--o{ assignment : scopes

  position ||--o{ position : parent_of
  position ||--o{ position_permission : grants_or_denies
  position ||--o{ assignment : assigned_to

  academic_year ||--o{ classroom : schedules
  academic_year ||--o{ grade : scopes
  classroom ||--o{ classroom_enrollment : rosters
  subject ||--o{ grade : graded_in
  invoice ||--o{ payment_ledger : settled_by
```

---

## 3. Pemetaan Tabel Fisik (`migrations/000001`–`000010+`)

Seluruh **22 tabel fisik** yang sudah ada (`000001`–`000009`) ditambah **4 tabel remediasi** (`000010+`) = **26 tabel R1**:

| # | Tabel Fisik | Entity Logis | Migrasi | Fase | RLS | Ringkasan Constraint Kunci |
|---:|---|---|---|---|---|---|
| 1 | `foundation` | Yayasan (Root Tenant) | `000001`, `000010+` | `R1 Core` | Root | `subdomain UNIQUE`, `name UNIQUE` (`000010+`), soft-delete |
| 2 | `"user"` | Orang / Siswa / Pegawai / Wali | `000001`, `000010+` | `R1 Core` | FORCE | Unique `(foundation_id, niy/email/username)` partial `WHERE deleted_at IS NULL`; NIK/KK AES-GCM + tenant blind index + `pii_key_version` |
| 3 | `account` | Akun Kredensial / Provider | `000001`, `000010+` | `R1 Core` | FORCE | `password` Argon2id, lockout (`failed_attempts`, `locked_until`), 2FA flag, unique `(foundation_id, provider_id, account_id)` |
| 4 | `session` | Sesi Login Web | `000001`, `000010+` | `R1 Core` | FORCE | `token` disimpan sebagai SHA-256 hash (`000010+`), `expires_at`, `impersonated_by` |
| 5 | `verification` | OTP / Verifikasi Email / Klaim | `000001`, `000010+` | `R1 Core` | FORCE | Index `(foundation_id, identifier)`, `expires_at` |
| 6 | `institution` | Lembaga Pendidikan | `000001`, `000010+` | `R1 Core` | FORCE | Milik `foundation`, `type`, `education_level`, soft-delete |
| 7 | `position` | Jabatan Berhierarki | `000001`, `000010+` | `R1 Core` | FORCE | `parent_id` self-FK dalam `foundation_id`, soft-delete |
| 8 | `position_permission` | Matriks Hak Jabatan (RBAC) | **`000010+`** | `R1 Core` | FORCE | `position_id`, `permission_code`, `effect ('allow'/'deny')`, `scope` — fondasi deny-overrides F-2.9/F-13.8 |
| 9 | `assignment` | Penempatan Orang → Lembaga/Jabatan | `000001`, `000010+` | `R1 Core` | FORCE | `valid_from`, `valid_until`, composite FK `(foundation_id, ...)` |
| 10 | `consent` | Persetujuan UU PDP | `000001`, `000010+` | `R1 Core` | FORCE | `status IN ('granted','declined')`, `recorded_at`, `revoked_at`, retensi aktif + 5 tahun |
| 11 | `academic_year` | Tahun Ajaran | `000001`, `000010+` | `R1 Core` | FORCE | Partial unique 1 TA aktif per `institution_id` (`WHERE active AND deleted_at IS NULL`) |
| 12 | `classroom` | Rombel / Kelas | `000001`, `000010+` | `R1 Core` | FORCE | `capacity > 0`, `homeroom_teacher_id`, milik `institution` & `academic_year` |
| 13 | `classroom_enrollment` | Keanggotaan Siswa di Rombel | **`000010+`** | `R1 Core` | FORCE | Relasi `user_id` ↔ `classroom_id` ↔ `academic_year_id` (mendukung pendaftaran ganda lintas lembaga F-4.6) |
| 14 | `guardian_student` | Relasi Wali ↔ Siswa | **`000010+`** | `R1 Core` | FORCE | Many-to-many `guardian_user_id` ↔ `student_user_id` + `relationship` (`father`/`mother`/`guardian`) |
| 15 | `subject` | Mata Pelajaran | `000001`, `000010+` | `R1 Core` | FORCE | `passing_score` 0..100, `weight > 0` |
| 16 | `major` | Jurusan / Peminatan | `000001`, `000010+` | `R1 Core` | FORCE | `quota >= 0` (opsional), milik `institution` |
| 17 | `audit_log` | Log Audit Append-Only | `000001`, `000010+` | `R1 Core` | FORCE | Trigger `reject_mutation()`, `actor_id`, `action`, `entity`, `reason`, `before/after jsonb`, retensi 5 tahun |
| 18 | `api_token` | Token API Opaque | `000001`, `000003`, `000010+` | `R1 Core` | FORCE | `hash UNIQUE` (SHA-256), `user_id` pemilik (`000003`), `expires_at`, `revoked_at` |
| 19 | `outbox_event` | Outbox Notifikasi & Webhook | `000001`, `000010+` | `R1 Core` | FORCE | Index `(foundation_id, status, created_at)`, trigger diperbaiki (`000010+`) agar worker bisa update status pengiriman |
| 20 | `idempotency_key` | Rekam Idempotency API | **`000010+`** | `R1 Core` | FORCE | Unique `(foundation_id, key)`, `request_hash`, `status_code`, `response_body`, `expires_at` (TTL 24 jam) |
| 21 | `webhook_subscription` | Langganan Webhook Tenant | `000008`, `000009`, `000010+` | `R1 Core` | FORCE | `url` (HTTPS + anti-SSRF), `events`, `status`, `key_version` (`000009`), `rotated_at`, `updated_at` |
| 22 | `attendance` | Absensi Siswa | `000005`, `000010+` | `R1 Core` | FORCE | Unique `(foundation_id, user_id, attendance_date)`, status `present/sick/excused/absent/late` (`000010+`) |
| 23 | `ppdb_application` | Pendaftaran PPDB Publik | `000006`, `000010+` | `R1 Beta / R2–R7 Frozen` | FORCE | 11 status kanonik (`000010+`), `link_token_hash`, `decision_by`, `decision_reason`, `updated_at` |
| 24 | `invoice` | Tagihan Siswa | `000004`, `000010+` | `R1 Beta / R2–R7 Frozen` | FORCE | Unique `(foundation_id, number)`, `amount >= 0`, `status IN ('unpaid','paid','overdue')`, `updated_at` |
| 25 | `payment_ledger` | Buku Besar Pembayaran Manual | `000002`, `000010+` | `R1 Beta / R2–R7 Frozen` | FORCE | Append-only trigger, `invoice_id` FK (`000010+`), `method` (`cash`/`transfer_manual`), `status` (`recorded`/`verified`/`rejected`/`refunded`) |
| 26 | `grade` | Nilai Akademik | `000007`, `000010+` | `R1 Beta / R2–R7 Frozen` | FORCE | `score` 0..100, `period` (`000010+`), unique `(foundation_id, user_id, subject_id, academic_year_id, period)` |

---

## 4. Entity Logis Lanjutan (`R2–R7 Planned`)

Entity berikut belum memiliki DDL pada R1 dan direncanakan bertahap sesuai roadmap PRD/SRS:

| Domain | Entity Logis | Fase Target | Constraint Logis Utama |
|---|---|---|---|
| Akademik & Rapor | `curriculum_cp_tp`, `report_card`, `achievement_point` | `R2–R7 Planned` (R2) | Pemetaan CP/TP, alur validasi rapor guru → wali → kepala + QR verifikasi, poin prestasi/pelanggaran berlapis |
| PPDB Lanjutan | `ppdb_selection_score`, `ppdb_placement` | `R2–R7 Planned` (R2) | Kuis, tes, wawancara, override admin, penempatan rombel & kamar sementara |
| Keuangan Penuh | `fee_type`, `scholarship`, `donation_campaign`, `donation`, `cash_advance`, `payroll` | `R2–R7 Planned` (R3/R4/R6) | Tarif berlapis, cicilan, denda maksimal, faktur gabungan, pembukuan donasi terpisah, kasbon & penggajian |
| Komunikasi & Surat | `announcement`, `agenda`, `letter`, `letter_disposition`, `archive_document` | `R2–R7 Planned` (R2/R3) | Nomor seri otomatis per jenis/lembaga/tahun, disposisi jabatan, arsip terenkripsi di S3/MinIO |
| Asrama & Kesehatan | `dormitory`, `room`, `room_placement`, `student_leave`, `visit_log`, `tahfidz_record`, `health_record` | `R2–R7 Planned` (R2/R5) | Kapasitas kamar, izin 3 alur, kunjungan, hafalan per marhalah, data UKS sensitif |
| Dompet, POS & Aset | `pocket_wallet`, `store`, `product`, `pos_transaction`, `inventory_item`, `library_book`, `loan_record` | `R2–R7 Planned` (R5) | Satu dompet per orang, kasir offline-sync, stok, peminjaman aset/buku & denda masuk tagihan |
| Alumni & SaaS | `education_history`, `diploma`, `subscription_plan`, `tenant_billing` | `R2–R7 Planned` (R5/R6/R7) | Riwayat pendidikan append-only, ijazah + QR, penagihan SaaS per siswa unik |

---

## 5. Rujukan Review Skema

Detail audit DBA terhadap 22 tabel eksisting (`000001`–`000009`), daftar lengkap remediasi DDL `000010+`, estimasi volume pertumbuhan 3 tahun, serta matriks retensi UU PDP terdokumentasi di [Schema Review R1.1](schema-review-R1.1.md) (melengkapi sign-off awal [Schema Review R1](schema-review-R1.md)).
