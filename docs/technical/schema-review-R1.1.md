# Schema Review Addendum R1.1 — Postren

- **Document ID**: SCHEMA-REVIEW-R1.1
- **Versi**: 1.1
- **Tanggal**: 29 November 2026
- **Status**: Draft sign-off siap, menunggu tanda tangan DBA dan Security/Lead Engineer (verifikasi teknis PASS 29 Nov 2026, `migrate up` produksi belum dijalankan)
- **Terkait**: [Schema Review R1](schema-review-R1.md) · [ERD](ERD.md) · [ADR](adr.md) · [Threat Model](threat-model.md) · `migrations/000001..000009`
- **Owner**: Database Engineer & DBA Reviewer
- **Objective**: Memberikan audit formal terhadap 22 tabel fisik yang sudah ada (`000001`–`000009`), menetapkan spesifikasi remediasi DDL `000010+`, serta mengunci estimasi kapasitas dan matriks retensi sebelum pilot produksi.

---

## 1. Ringkasan Eksekutif Audit 22 Tabel Eksisting (`000001`–`000009`)

Sign-off awal (`schema-review-R1.md`) menyetujui 14 entity logis R1. Pada implementasi `migrations/000001` hingga `000009`, skema berkembang menjadi **22 tabel fisik** (16 tabel di `000001` termasuk `session` & `verification`, ditambah 6 tabel di `000002`–`000009`: `payment_ledger`, `invoice`, `attendance`, `ppdb_application`, `grade`, `webhook_subscription`).

Audit teknis menemukan **12 celah skema** yang wajib diperbaiki pada gelombang migrasi **`000010+`** sebelum produksi:

| # | Kategori | Temuan pada `000001`–`000009` | Dampak |
|---:|---|---|---|
| 1 | Zona Waktu | Semua kolom waktu memakai `timestamp` (tanpa time zone) | Ambiguitas WIB/WITA/WIT vs UTC saat audit, expiry token, dan webhook ±5 menit |
| 2 | Outbox Worker Blocker | `outbox_event_append_only` memblokir **semua** `UPDATE`/`DELETE` | `OutboxWorker` **tidak bisa** memperbarui `status`, `attempts`, `next_attempt_at`, `processed_at`, dan cleanup retensi gagal |
| 3 | Blind Index & Key Rotation | `nik_blind_index` dan `kk_blind_index` belum memiliki index B-tree/hash, HMAC masih lintas-tenant, dan tidak ada `pii_key_version` | Sequential scan saat lookup NIK/KK, risiko korelasi lintas yayasan, dan tidak bisa rotasi kunci PII tanpa downtime |
| 4 | Isolasi FK Lintas Tenant | FK hanya merujuk `(id)`, bukan composite `(foundation_id, id)` | Secara teori bug/bypass dapat menautkan baris di foundation A ke entitas di foundation B |
| 5 | Keamanan Sesi | `session.token` dirancang untuk token mentah tanpa konvensi hash | Kebocoran SQL dump langsung membajak semua sesi web aktif |
| 6 | Tabel R1 Hilang | Belum ada tabel `position_permission`, `idempotency_key`, `guardian_student`, dan `classroom_enrollment` | RBAC deny-overrides belum persisten, idempotency hilang saat restart, relasi wali & rombel siswa belum tersimpan |
| 7 | Unik Yayasan | `foundation.name` belum memiliki constraint `UNIQUE` | Duplikasi nama yayasan yang membingungkan |
| 8 | Soft-Delete Unique | `UNIQUE (foundation_id, niy/email/username)` tidak memakai `WHERE deleted_at IS NULL` | NIY/email tidak dapat dipakai ulang setelah soft-delete atau anonymize UU PDP |
| 9 | Periode Nilai | `grade` tidak memiliki kolom `period` (hanya unique per `academic_year_id`) | Satu siswa hanya bisa punya 1 nilai per mapel per tahun ajaran (tidak bisa UTS/UAS/Semester 1 & 2) |
| 10 | Relasi Pembayaran & Enum | `payment_ledger` tidak memiliki `invoice_id`; enum `attendance.status` memakai `permit` (bukan `excused`), `ppdb_application.status` hanya 3 nilai (bukan 11), `payment_ledger.method` memakai `transfer` (bukan `transfer_manual`) | Ketidaksinkronan fatal dengan kontrak `openapi.yaml` v1.1.0 dan pembayaran tidak tertaut ke tagihan |
| 11 | Audit `updated_at` | `invoice`, `attendance`, `ppdb_application`, `grade`, `webhook_subscription` tidak memiliki kolom `updated_at` | Sulit melacak perubahan terakhir baris mutable |
| 12 | Role Super Admin RLS | Belum ada definisi role DB terpisah antara `postren_app` dan `postren_platform_admin` (`BYPASSRLS`) | Operasional lintas-yayasan Super Admin tidak terpisah jelas dari role aplikasi |

---

## 2. Inventaris & Status Audit 22 Tabel (`000001`–`000009`)

| # | Tabel | Migrasi | RLS `FORCE` | Append-Only | Temuan Utama yang Diremediasi di `000010+` |
|---:|---|---|---|---|---|
| 1 | `foundation` | `000001` | N/A (root) | Tidak | `timestamptz`, partial `UNIQUE (name) WHERE deleted_at IS NULL` |
| 2 | `"user"` | `000001` | Ya | Tidak | `timestamptz`, index `(foundation_id, nik_blind_index)` & `(foundation_id, kk_blind_index)`, `pii_key_version`, partial unique `WHERE deleted_at IS NULL`, `UNIQUE (foundation_id, id)` untuk composite FK |
| 3 | `account` | `000001` | Ya | Tidak | `timestamptz`, composite FK ke `"user"`, partial unique `WHERE deleted_at IS NULL` |
| 4 | `session` | `000001` | Ya | Tidak | `timestamptz`, `session.token` wajib simpan SHA-256 hash + index `(expires_at)`, composite FK |
| 5 | `verification` | `000001` | Ya | Tidak | `timestamptz`, index `(expires_at)` untuk cleanup scheduler |
| 6 | `institution` | `000001` | Ya | Tidak | `timestamptz`, `UNIQUE (foundation_id, id)` untuk composite FK |
| 7 | `position` | `000001` | Ya | Tidak | `timestamptz`, composite self-FK `(foundation_id, parent_id)` |
| 8 | `assignment` | `000001` | Ya | Tidak | `timestamptz`, composite FK ke `"user"`, `institution`, `position` |
| 9 | `consent` | `000001` | Ya | Tidak (revokable) | `timestamptz`, composite FK ke `"user"`, index `(foundation_id, user_id, purpose)` |
| 10 | `academic_year` | `000001` | Ya | Tidak | `timestamptz`, composite FK ke `institution`, `UNIQUE (foundation_id, id)` |
| 11 | `classroom` | `000001` | Ya | Tidak | `timestamptz`, composite FK ke `institution`, `academic_year`, `"user"` |
| 12 | `subject` | `000001` | Ya | Tidak | `timestamptz`, composite FK ke `institution`, `UNIQUE (foundation_id, id)` |
| 13 | `major` | `000001` | Ya | Tidak | `timestamptz`, composite FK ke `institution`, `UNIQUE (foundation_id, id)` |
| 14 | `audit_log` | `000001` | Ya | Ya (trigger) | `timestamptz`, index `(foundation_id, created_at DESC)` dan `(foundation_id, entity, entity_id)`, strategi partisi tahunan/retensi 5 tahun |
| 15 | `api_token` | `000001`, `000003` | Ya | Tidak | `timestamptz`, composite FK `(foundation_id, user_id)` |
| 16 | `outbox_event` | `000001` | Ya | **Salah trigger** | `timestamptz`, ganti trigger agar izinkan update kolom status pengiriman (payload tetap immutable), strategi partisi bulanan + retensi 30/90 hari |
| 17 | `payment_ledger` | `000002` | Ya | Ya (trigger) | `timestamptz`, tambah `invoice_id` + composite FK ke `invoice`, selaraskan `method IN ('cash','transfer_manual')` & `status IN ('recorded','verified','rejected','refunded')` |
| 18 | `invoice` | `000004` | Ya | Tidak | `timestamptz`, tambah `updated_at`, composite FK ke `"user"`, index `(foundation_id, status, due_date)` |
| 19 | `attendance` | `000005` | Ya | Tidak | `timestamptz`, tambah `updated_at`, ubah constraint `status IN ('present','sick','excused','absent','late')`, composite FK |
| 20 | `ppdb_application` | `000006` | Ya | Tidak | `timestamptz`, tambah `updated_at`, `link_token_hash`, perluas `status` ke 11 nilai kanonik `openapi.yaml`, composite FK |
| 21 | `grade` | `000007` | Ya | Tidak | `timestamptz`, tambah `period text NOT NULL` & `updated_at`, perbarui unique index ke `(foundation_id, user_id, subject_id, academic_year_id, period)`, composite FK |
| 22 | `webhook_subscription` | `000008`, `000009` | Ya | Tidak | `timestamptz`, tambah `updated_at` & `grace_until timestamptz`, composite FK ke `"user"` |

---

## 3. Spesifikasi Remediasi Migrasi `000010+`

Semua perubahan DDL di bawah disiapkan melalui `golang-migrate` dan **wajib lolos review DBA manusia + uji staging sebelum `migrate up` di produksi**:

1. **`timestamptz` Menyeluruh**:
   - Mengonversi seluruh kolom `timestamp` di 22 tabel menjadi `timestamptz` menggunakan `USING col AT TIME ZONE 'UTC'`.
2. **Perbaikan Trigger `outbox_event`**:
   - `outbox_event_append_only` diganti dengan fungsi `protect_outbox_event()` dan trigger `outbox_event_protect_immutable`. Fungsi menolak perubahan pada `id`, `foundation_id`, `event_type`, `payload`, `created_at`, namun mengizinkan `UPDATE` pada kolom status pengiriman oleh `OutboxWorker`.
   - `DELETE` diizinkan hanya untuk baris dengan `expires_at < now()`, sehingga cleanup retensi 30/90 hari dapat berjalan.
   - Range partitioning bulanan tidak diimplementasikan di `000010`. Strategi partisi dicatat sebagai rencana R3 pada komentar DDL, bukan sebagai DDL aktif.
3. **Blind Index & `pii_key_version`**:
   - Tambah `pii_key_version smallint NOT NULL DEFAULT 1` pada `"user"` dengan constraint `>= 1`.
   - Index aktual bernama `user_nik_blind_index_idx` dan `user_kk_blind_index_idx`, keduanya `(foundation_id, <col>) WHERE deleted_at IS NULL AND <col> IS NOT NULL`.
   - Rumus blind index di aplikasi dikunci menjadi **tenant-scoped HMAC-SHA256**: `HMAC(BLIND_INDEX_KEY[v], foundation_id || ":" || normalized_nik_or_kk)`. Re-key nilai lama menjadi tanggung jawab layer aplikasi saat rotasi kunci, bukan DDL migrasi.
4. **Composite Foreign Keys `(foundation_id, id)`**:
   - Menambahkan `UNIQUE (foundation_id, id)` pada tabel induk tenant-scoped (`"user"`, `institution`, `position`, `academic_year`, `classroom`, `subject`, `major`, `invoice`) dan mengubah 29 FK anak ke `FOREIGN KEY (foundation_id, <parent>_id) REFERENCES <parent>(foundation_id, id)`.
   - Dua FK single-column pada `session.impersonated_by` dan `audit_log.actor_id` sengaja tidak diubah karena tidak membawa konteks tenant yang sama.
5. **SHA-256 Hash `session.token`**:
   - `session.token` menyimpan hex SHA-256 (64 karakter huruf kecil) dari token cookie mentah. Constraint `session_token_sha256_check` memaksa `char_length(token) = 64` dan pola `^[0-9a-f]{64}$`, didampingi `session_expires_at_idx` dan komentar kolom.
6. **4 Tabel Baru R1 (`000010`)**, semua wajib `foundation_id`, `timestamptz`, `ENABLE + FORCE ROW LEVEL SECURITY`, dan policy `tenant_isolation`. Spesifikasi mengikuti keputusan Q5/PL-054 yang sudah disetujui:
   - **`position_permission`**: `(id, foundation_id, position_id, action, effect CHECK IN ('allow','deny'), scope CHECK IN ('foundation','institution','major','classroom','subject','dormitory','store','self'), created_at, updated_at, deleted_at)` + partial unique `(foundation_id, position_id, action, scope) WHERE deleted_at IS NULL`. Kolom `action` memakai format `resource:operation` (contoh `academic:manage`) sesuai seed dan `PermissionEvaluator`, bukan nama `permission_code`.
   - **`idempotency_key`**: `(id, foundation_id, key, method, path, request_hash, status_code, response_body jsonb, created_at, expires_at)` + unique `(foundation_id, key, method, path)` + index `(expires_at)`. Unique mencakup `method` dan `path` agar satu kunci dapat dipakai ulang untuk operasi berbeda.
   - **`guardian_student`**: `(id, foundation_id, guardian_user_id, student_user_id, relationship CHECK IN ('father','mother','guardian','other'), is_primary boolean, created_at, updated_at, deleted_at)` + partial unique `(foundation_id, guardian_user_id, student_user_id) WHERE deleted_at IS NULL` + constraint agar wali dan siswa bukan user yang sama. Peran tambahan `emergency_contact` dan `cost_bearer` dari AC-11-07-03/04 belum terwakili kolom dan dicatat sebagai gap R1.
   - **`classroom_enrollment`**: `(id, foundation_id, classroom_id, student_user_id, academic_year_id, major_id, status CHECK IN ('active','transferred','graduated','withdrawn'), enrolled_at, left_at, created_at, updated_at, deleted_at)` + partial unique `(foundation_id, classroom_id, student_user_id) WHERE deleted_at IS NULL`. Baris bersifat append-only per tahun ajaran untuk memenuhi AC-11-07-04.
7. **Partial Unique Index `WHERE deleted_at IS NULL` & `foundation.name UNIQUE`**:
   - `CREATE UNIQUE INDEX foundation_name_active_idx ON foundation (lower(name)) WHERE deleted_at IS NULL;`
   - `user_foundation_niy_key`, `user_foundation_email_key`, `user_foundation_username_key`, dan `account_provider_account_key` diganti partial unique index `WHERE deleted_at IS NULL` (nama aktual: `user_foundation_niy_active_idx`, `user_foundation_email_active_idx`, `user_foundation_username_active_idx`, `account_provider_account_active_idx`).
8. **Penyelarasan Domain (`grade.period`, `payment_ledger.invoice_id`, `updated_at`, Enum)**:
   - `grade`: tambah `period text NOT NULL DEFAULT 'default'` + `updated_at timestamptz NOT NULL DEFAULT now()`; ganti `grade_unique_idx` ke `(foundation_id, user_id, subject_id, academic_year_id, period) WHERE deleted_at IS NULL`.
   - `payment_ledger`: tambah `invoice_id text` (composite FK ke `invoice`), migrasi nilai `transfer` menjadi `transfer_manual` dengan trigger append-only dinonaktifkan sementara, lalu `CHECK (method IN ('cash','transfer_manual'))` dan `CHECK (status IN ('recorded','verified','rejected','refunded'))`.
   - `attendance`: migrasi `permit` menjadi `excused`, `CHECK (status IN ('present','sick','excused','absent','late'))`, tambah `updated_at`.
   - `ppdb_application`: tambah `link_token_hash text`, `link_expires_at`, `updated_at`, perluas `status` ke 11 nilai kanonik `openapi.yaml` (`draft`, `submitted`, `verified`, `tested`, `interviewed`, `accepted`, `rejected`, `re_registered`, `paid`, `placed`, `checked_in`).
   - `invoice` dan `webhook_subscription`: tambah `updated_at timestamptz NOT NULL DEFAULT now()`; `webhook_subscription` juga mendapat `grace_until timestamptz`.
9. **Role PostgreSQL Terpisah (`postren_app` vs `postren_platform_admin`)**:
   - Role dibuat dan dikonfigurasi oleh `docker/db/init/01-app-role.sh` pada bootstrap database, bukan oleh `000010`. Migrasi hanya mencabut hak tulis pada tabel append-only dan `schema_migrations` bila role sudah ada.
   - `postren_app`: `NOSUPERUSER NOBYPASSRLS`, digunakan oleh `DATABASE_URL` (seluruh trafik tenant).
   - `postren_platform_admin`: `NOSUPERUSER BYPASSRLS`, digunakan hanya oleh `PLATFORM_DATABASE_URL` untuk operasi Super Admin Platform yang diaudit (lihat ADR-019).

---

## 4. Estimasi Volume & Pertumbuhan Data (Pilot 1–3 Tahun)

Baseline `SRS-NFR-003` & `SRS-NFR-001`: **5 yayasan**, **5.000 siswa aktif**, **500 pegawai**, **6.000 wali**, 200 hari belajar/tahun, 200 CCU / 50 RPS.

| Kelompok Tabel | Estimasi Baris Tahun 1 | Estimasi Baris Tahun 3 | Estimasi Ukuran (Data + Index) Tahun 3 | Strategi Skalabilitas |
|---|---:|---:|---:|---|
| Master (`foundation`, `"user"`, `account`, `institution`, `classroom`, dll.) | ~25.000 | ~60.000 | ~50 MB | B-tree standard, soft-delete + partial unique |
| `session`, `verification`, `idempotency_key` | ~50.000 (bergilir) | ~50.000 (terkontrol TTL) | ~35 MB | Cleanup harian via `InProcessScheduler` (`pg_try_advisory_lock`) |
| `attendance` (5.000 siswa × 200 hari/th) | ~1.000.000 | ~3.000.000 | ~650 MB | Composite index `(foundation_id, user_id, attendance_date)`; evaluasi partisi tahunan di R3+ |
| `grade` (5.000 siswa × 12 mapel × 4 periode/th) | ~240.000 | ~720.000 | ~160 MB | Unique index `(foundation_id, user_id, subject_id, academic_year_id, period)` |
| `invoice` & `payment_ledger` (5.000 siswa × 12 bln/th) | ~150.000 | ~450.000 | ~130 MB | Index `(foundation_id, status, due_date)` & `(foundation_id, invoice_id)` |
| `audit_log` (append-only, retensi 5 tahun) | ~500.000 | ~1.500.000 | ~800 MB | Index `(foundation_id, created_at DESC)`; arsip/partisi tahunan menjelang tahun ke-3 |
| `outbox_event` (terkontrol retensi 30/90 hari) | ~300.000/th (aktif ~30.000) | ~30.000 aktif | ~40 MB | Partisi bulanan / cleanup berkala via scheduler |
| **Total Estimasi Database PostgreSQL 17.x** | **~1,9 Juta** | **~5,8 Juta** | **~1,9 GB** (jauh di bawah SSD 100 GB) | Shared schema + RLS cukup sangat lega untuk 3 tahun pertama |

---

## 5. Matriks Kebijakan Retensi & Pemusnahan (UU PDP & Q3)

| Tabel | Retensi Minimum / Maksimum | Mekanisme Pembersihan / Pemusnahan | Dasar Aturan |
|---|---|---|---|
| `audit_log` | **5 tahun** | Append-only; arsip terenkripsi ke S3/R2 setelah 5 tahun lalu drop partisi tahunan | Q3, SRS-NFR-006/009 |
| `outbox_event` | **30 hari** (status `delivered`) / **90 hari** (status `dead_letter`) | Cleanup terjadwal / drop partisi bulanan setelah melewati `expires_at`; baris dengan `expires_at IS NULL` belum bisa dihapus dan menjadi utang R1 karena writer belum ada | Q3, ADR-012 |
| `consent` | **Selama akun aktif + 5 tahun** | Disimpan sebagai bukti hukum UU PDP; tidak dihapus sebelum masa retensi berakhir | Q3, F-13.9/13.10 |
| `idempotency_key` | **24 jam** | `DELETE WHERE expires_at < now()` oleh `InProcessScheduler` setiap jam | ADR-009 |
| `session` & `verification` | **Sesuai `expires_at` + grace 7 hari** | `DELETE WHERE expires_at < now() - interval '7 days'` harian | ADR-005 |
| `payment_ledger` & `invoice` | **5 tahun** (kepatuhan keuangan yayasan) | `payment_ledger` append-only; tidak pernah dihapus sepihak | SRS-NFR-009, Q4 |
| `"user"` (PII: NIK, KK, nama, email) | **Selama aktif + hak hapus/anonymize UU PDP** | Soft-delete (`deleted_at`) + prosedur anonymize menimpa `nik_ciphertext`, `nik_blind_index`, `kk_ciphertext`, `kk_blind_index`, dan field PII menjadi `NULL`/redacted sambil menjaga integritas FK ledger & audit | Q4, Q7, UU PDP |
| `ppdb_application` (ditolak / tidak daftar ulang) | **1 tahun** pasca penutupan gelombang PPDB | Anonymize PII pendaftar yang ditolak setelah 1 tahun; `link_token_hash` kedaluwarsa 60 hari | SRS-NFR-006, F-23.2 |

---

## 6. Gate Sign-Off Sebelum `migrate up` (`000010`)

Verifikasi teknis dijalankan 29 November 2026 pada container Postgres 17 sementara, bukan pada staging produksi. Bukti: `go test -count=1 ./...` exit 0; `migrate up` versi 1 sampai 10, `down -all`, `up` ulang, dan `seed.sql` dua kali (idempoten) seluruhnya exit 0; data legacy `transfer` dan `permit` ter-backfill menjadi `transfer_manual` dan `excused` saat `up`, lalu kembali saat `down 1`; `TestTenantIsolation100Attempts` PASS dengan 0 kebocoran.

Rollback bersifat **data-conditional**. `down.sql` kini melakukan preflight dan menolak rollback dengan pesan eksplisit bila terdapat multi-periode `grade` atau kunci yang dipakai ulang setelah soft-delete, karena constraint lama akan menolak data tersebut. Bukti `down` di atas hanya membuktikan rollback pada data bersih, bukan pada state produksi pasca-deploy. Arsipkan baris yang bertabrakan sebelum rollback. Setelah rollback ditolak, `golang-migrate` meninggalkan `schema_migrations` pada `version=9, dirty=true` meski DDL v10 masih utuh; operator wajib menyelesaikan data lalu menjalankan `migrate force 10` sebelum `migrate up`.

| Peran | Status | Kriteria Persetujuan |
|---|---|---|
| DBA Reviewer | Draft siap, menunggu tanda tangan | Seluruh 12 temuan §1 dan 9 item §3 terverifikasi statis dan runtime; rollback `down 1` dan `down -all` terverifikasi; utang R1 (partisi R3, re-key HMAC di aplikasi, peran `emergency_contact` dan `cost_bearer`) dicatat eksplisit pada §3 |
| Security / Lead Engineer | Draft siap, menunggu tanda tangan | `TASK-037` (100 percobaan isolasi RLS) PASS, 0 kebocoran dengan `postren_app` dan `postren_platform_admin` |

### Blok Tanda Tangan (belum ditandatangani)

| Peran | Nama | Tanggal | Tanda tangan |
|---|---|---|---|
| DBA Reviewer | `[TBD, penandatangan manusia]` | `[TBD]` | `[TBD]` |
| Security / Lead Engineer | `[TBD, penandatangan manusia]` | `[TBD]` | `[TBD]` |

Tanda tangan manusia belum dicantumkan. Orchestrator menyiapkan draft dan bukti verifikasi, tidak bertindak sebagai DBA maupun Security/Lead Engineer.
