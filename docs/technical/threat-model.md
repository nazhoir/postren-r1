# Threat Model — Postren R1.1

- **Tanggal**: 29 November 2026
- **Versi**: 1.1
- **Task**: TASK-043 · Ref: SRS §10, SRS-NFR-005/006/008/016, R-07/R-08, ADR-005/011/012/015/019
- **Status**: **IN REVIEW — v1.1 (Remediating Open Gaps)** — seluruh temuan sebelumnya direkonsiliasi (0 kontradiksi internal antar bagian), dan 5 ancaman baru yang teridentifikasi dalam review menyeluruh telah ditambahkan dengan mitigasi & status yang jujur.

---

## 1. Metode & Ruang Lingkup

Analisis STRIDE pada enam permukaan serangan kritis Postren:
1. Autentikasi & sesi web/API (`login`, `session`, `api_token`)
2. Pendaftaran PPDB publik (`createPpdbApplication`, `getPpdbApplication`)
3. Keuangan: pembayaran manual & refund (`payment_ledger`, `idempotency_key`)
4. Webhook keluar & outbox (`webhook_subscription`, `outbox_event`, anti-SSRF)
5. Privasi & ekspor data anak (UU PDP, PII encryption, tenant isolation)
6. Operasi platform & konfigurasi produksi (`postren_platform_admin`, startup secrets)

Setiap status dibedakan secara jujur:
- **`VERIFIED`**: Terimplementasi dan terverifikasi oleh uji otomatis di repo.
- **`PARTIAL`**: Implementasi sebagian/unit ada, namun wiring produksi atau hardening lanjutan masih terbuka.
- **`OPEN (REMEDIATING)`**: Celah teridentifikasi; sedang diperbaiki pada rencana remediasi Tahap 2–3 sebelum produksi.

---

## 2. Alur: Autentikasi & Sesi (Login + API Token)

| STRIDE | Ancaman | Mitigasi | Status | Bukti / Rencana |
|---|---|---|---|---|
| Spoofing | Login memakai NIY + password bocor | Argon2id (`golang.org/x/crypto/argon2`), hash tidak pernah dikirim balik | `VERIFIED` | `packages/application/auth.go`, `auth_test.go` |
| Spoofing | Brute-force login | Lockout 5x gagal / 15 menit + OTP email + rate limit login per IP | `PARTIAL` | Lockout `TestFiveFailuresLockAccount` ada; wiring `ratelimit` ke rute login → Tahap 2 |
| Spoofing | Session cookie dicuri via XSS/MITM | Cookie `HttpOnly` + `Secure` + `SameSite=Strict` + TLS 1.2+ wajib via Caddy | `VERIFIED` | `packages/adapter/webauth/csrf.go` (`NewSessionCookie`), ADR-020 |
| **Information disclosure / Spoofing** | **TM-06: Plaintext `session.token` di DB membajak semua sesi aktif bila backup/SQL dump bocor** | **Simpan hanya SHA-256 hash pada kolom `session.token` (serupa `api_token.hash`); token mentah hanya dikirim sekali di cookie** | **`OPEN (REMEDIATING)`** | Schema remediasi `000010+` (`schema-review-R1.1.md`), ADR-005 |
| Tampering | Mutasi web tanpa CSRF | Double-submit CSRF token wajib pada seluruh mutasi web termasuk `POST /app/api-tokens` | `VERIFIED` | `IssueCSRF`/`RequireCSRF`, `csrf_test.go` |
| Tampering | Cookie sesi dipakai sebagai kredensial API | Middleware `RejectCookie` menolak cookie 100% di `/api/v1/*`; `session_exchange` dihapus dari `/api/v1/auth/token` | `VERIFIED` | `adapter/api.RejectCookie`, `TestRejectCookie`, `openapi.yaml` v1.1.0 |
| Information disclosure | Pesan error membocorkan NIY eksis/tidak | Error generik `invalid credentials` | `VERIFIED` | `TestLoginUnknownNIYIsGeneric` |

---

## 3. Alur: PPDB Publik

| STRIDE | Ancaman | Mitigasi | Status | Bukti / Rencana |
|---|---|---|---|---|
| Spoofing | Bot spam pendaftaran PPDB | Cloudflare Turnstile diverifikasi server-side (`captcha_token` wajib di kontrak) | `PARTIAL` | `adapter/captcha.TurnstileVerifier` + `turnstile_test.go`; wiring wajib pada produksi |
| Tampering | Klien mengirim `foundation_id` / `institution_id` palsu di body | Tenant hanya dari subdomain (`Host`), `institution_id`/`major_id` divalidasi server terhadap `foundation_id` | `VERIFIED` | `adapter/tenant.FromHost`, `SetTenant` memakai `$1` |
| Information disclosure | Kebocoran `link_token` lewat query string ke access log / header `Referer` | Token akses PPDB ≥ 128-bit wajib via header **`X-Link-Token`** + verifikasi kedua **`birth_date`**; dilarang di query string | `OPEN (REMEDIATING)` | Kontrak terkunci di `openapi.yaml` v1.1.0 (`getPpdbApplication`); update handler di Tahap 2 |
| Elevation of privilege | Data anak diproses tanpa persetujuan wali (UU PDP) | Consent `granted`/`declined` wajib sebelum pemrosesan; `declined` ditolak `403 FORBIDDEN` | `VERIFIED` | `ConsentService`, `PPDBService.Create`, `TASK-016` |
| Denial of service | Flood pendaftaran publik | Rate limit 10 req/menit/IP pada prefix `/api/v1/ppdb` | `VERIFIED` | `adapter/ratelimit.PPDB()`, `TestPPDBLimitWiredOnPublicPrefix` |
| Repudiation | Perubahan status pendaftaran tanpa jejak | Audit append-only (`audit_log`) | `VERIFIED` | `application.AuditService`, `TASK-041` |

---

## 4. Alur: Keuangan (Payment Manual & Refund)

| STRIDE | Ancaman | Mitigasi | Status | Bukti / Rencana |
|---|---|---|---|---|
| Tampering | Replay request payment/refund lintas restart proses | Header `Idempotency-Key` wajib; dipersist di tabel PostgreSQL **`idempotency_key`** (TTL 24 jam, menggantikan store in-memory) | `PARTIAL` | Store in-memory `TestIdempotencyReplaysFirstResult` ada; migrasi ke tabel Postgres `idempotency_key` (`000010+`) di Tahap 2 |
| Tampering / Repudiation | **TM-01**: Pencatatan transfer manual & tunai tanpa jejak tak terbantahkan | Tabel `payment_ledger` append-only (trigger `reject_mutation()`) + `invoice_id` FK (`000010+`) + `audit_log` actor & alasan | `VERIFIED` (ledger) / `PARTIAL` (`invoice_id`) | `migrations/000002_payment_ledger.up.sql` (`TASK-049`), ditambah `invoice_id` di `000010+` |
| Repudiation | Refund tanpa actor atau alasan | `RefundRequest` mewajibkan `reason`; dicatat di `payment_ledger` & `audit_log` | `VERIFIED` | `application.AuditService.Record`, `openapi.yaml` |
| Information disclosure | Kebocoran bukti bayar / berkas unggahan lintas tenant | Simpan di S3/MinIO private bucket (`{foundation_id}/{category}/{uuid}`), validasi MIME + magic bytes, unduhan terautentikasi | `OPEN (REMEDIATING)` | ADR-017; implementasi storage adapter di Tahap 2 |

---

## 5. Alur: Webhook & Outbox

| STRIDE | Ancaman | Mitigasi | Status | Bukti / Rencana |
|---|---|---|---|---|
| **Information disclosure / Elevation of privilege** | **TM-05 (CRITICAL): SSRF pada URL Webhook Tenant** — tenant mendaftarkan URL internal (`http://169.254.169.254/latest/meta-data`, `127.0.0.1`, RFC1918 `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, IPv6 ULA/link-local) atau DNS rebinding / redirect ke jaringan internal VPS/Docker | Validasi skema **HTTPS-only** saat registrasi + custom `net.Dialer` `DialContext` pada `http.Client` yang memverifikasi seluruh IP hasil resolusi DNS sebelum dial (blokir loopback, private CIDR, link-local/metadata, CGNAT, ULA) + blokir/validasi ulang redirect + timeout ≤ 10 detik | **`OPEN (REMEDIATING)`** | Terkunci di `openapi.yaml`, `API-Documentation.md`, ADR-012; implementasi `OutboxWorker` di Tahap 2 |
| Spoofing / Tampering | **TM-02**: Webhook palsu atau payload dimodifikasi / di-replay | Penandatanganan HMAC-SHA256 kunci per-tenant (`key_version` + rotasi grace window 24 jam) + timestamp ±5 menit + nonce anti-replay | `PARTIAL` | Verifier & `key_version` (`migrations/000008-000009`) ada (`TASK-020`); `OutboxWorker` pengirim + nonce store → Tahap 2 |
| Denial of service | Webhook flood atau endpoint lambat memblokir transaksi | Rate limit `/api/v1` + pengiriman asinkron lewat `outbox_event` | `PARTIAL` | `ratelimit.API()` ada; trigger `outbox_event` diperbaiki di `000010+` agar worker bisa update status & retry |
| Repudiation | Event bisnis hilang saat konsumen webhook down | Transaksi atomik menulis `outbox_event` + retry backoff + dead-letter 90 hari | `OPEN (REMEDIATING)` | Tabel `outbox_event` ada; perbaikan trigger (`000010+`) & `OutboxWorker` di Tahap 2 |

---

## 6. Alur: Privasi Data Anak, Isolasi Tenant, & Operasi Platform

| STRIDE | Ancaman | Mitigasi | Status | Bukti / Rencana |
|---|---|---|---|---|
| Information disclosure | **TM-03**: RLS bypass membocorkan data antar yayasan | `foundation_id` + RLS `FORCE` + `app.foundation_id` + role non-superuser `postren_app` + composite FK `(foundation_id, id)` (`000010+`) | `VERIFIED` | `TASK-037`: uji 100 percobaan 2 yayasan nyata, 0 kebocoran, token A ditolak di tenant B, 100 audit entries |
| Information disclosure | **TM-04**: NIK/KK mentah tersimpan di DB atau bocor ke respons | Enkripsi aplikasi AES-256-GCM + blind index HMAC (`TASK-015`) | `VERIFIED` | `infrastructure/security.PIIProtector`, `pii_test.go` |
| **Information disclosure** | **TM-07: Cross-Tenant Blind Index Correlation** — blind index HMAC global tanpa `foundation_id` memungkinkan korelasi identitas NIK/KK anak yang sama antar dua yayasan berbeda bila DB bocor | Gunakan **tenant-scoped HMAC** (`HMAC(key[v], foundation_id || ":" || normalized_value)`) + kolom `pii_key_version` + index `(foundation_id, nik_blind_index)` | **`OPEN (REMEDIATING)`** | ADR-015, `schema-review-R1.1.md` (`000010+`), Tahap 2 |
| Elevation of privilege | Pengguna mengakses data lintas lembaga di yayasan sama | `PermissionEvaluator`: deny-overrides + cakupan paling sempit + `position_permission` persisten (`000010+`) | `PARTIAL` | Evaluator unit `domain/permission.go` `VERIFIED`; persistensi `position_permission` di `000010+` |
| **Elevation of privilege / Tampering** | **TM-08: Fail-Open Startup Secrets** — aplikasi menyala di staging/produksi dengan `SESSION_SECRET`, `ENCRYPTION_KEY`, `BLIND_INDEX_KEY`, atau `WEBHOOK_MASTER_SECRET` kosong/lemah | Validasi **fail-fast** di `packages/config` (`SRS-NFR-016`): proses wajib gagal start (exit non-zero) jika secret wajib kosong atau di bawah panjang minimum pada `staging`/`production` | **`OPEN (REMEDIATING)`** | `SRS-NFR-016`, `runbook.md` v1.1; implementasi `packages/config` di Tahap 2 |
| **Elevation of privilege / Repudiation** | **TM-09: Penyalahgunaan Akses Super Admin Platform (`BYPASSRLS`)** — akses lintas-yayasan tanpa batas atau tanpa jejak audit | Koneksi pool terpisah (`PLATFORM_DATABASE_URL`) memakai role `postren_platform_admin` (`BYPASSRLS` terbatas), tidak pernah disuntikkan ke handler tenant biasa; wajib MFA/hak platform + `session.impersonated_by` + entri `audit_log` wajib `actor_id` & `reason` | **`OPEN (REMEDIATING)`** | ADR-019, `schema-review-R1.1.md`, `runbook.md` v1.1 |

---

## 7. Status Risiko R-07 (Privasi) & R-08 (Isolasi Tenant)

- **R-07 (Privasi UU PDP)**: **PARTIAL / REMEDIATING**. Enkripsi AES-256-GCM (TASK-015) dan gerbang consent `granted`/`declined` (TASK-016) sudah `VERIFIED` di kode & test. Tiga penguatan wajib sebelum produksi masih dalam remediasi: tenant-scoped blind index + `pii_key_version` (`TM-07`), header `X-Link-Token` + `birth_date` pada PPDB, dan SOP notifikasi kebocoran data 3×24 jam (Pasal 46 UU PDP) yang kini terdokumentasi di `runbook.md`.
- **R-08 (Isolasi Tenant)**: **VERIFIED** pada runtime oleh `TASK-037` (100 percobaan lintas 2 yayasan nyata, 0 kebocoran dengan `postren_app` + RLS `FORCE`). Diperkuat di level schema dengan composite FK `(foundation_id, id)` pada `000010+` dan pemisahan role `postren_platform_admin` (`TM-09`).

---

## 8. Ringkasan Konsolidasi Temuan CRITICAL & HIGH (Tersinkronisasi 100%)

| ID | Severity | Temuan | Mitigasi | Status Aktual |
|---|---|---|---|---|
| TM-01 | HIGH | Payment ledger tidak ada di R1 awal | Tabel `payment_ledger` append-only (`TASK-049`) + `invoice_id` FK (`000010+`) | `VERIFIED` (ledger) / `PARTIAL` (`invoice_id`) |
| TM-02 | HIGH | Verifikasi & pengiriman webhook + outbox worker belum lengkap | HMAC per-tenant + timestamp ±5m + nonce + `OutboxWorker` + perbaikan trigger `outbox_event` | `PARTIAL` (verifier `VERIFIED`; worker & trigger `000010+` terbuka) |
| TM-03 | HIGH | Isolasi tenant belum terbukti di runtime | Uji 100 percobaan lintas yayasan (`TASK-037`) + composite FK (`000010+`) | `VERIFIED` (runtime) |
| TM-04 | HIGH | NIK/KK mentah belum terenkripsi | AES-256-GCM + blind index (`TASK-015`) | `VERIFIED` |
| **TM-05** | **CRITICAL** | **SSRF pada URL webhook tenant** | HTTPS-only + validasi registrasi + custom `DialContext` blokir private/loopback/metadata CIDR | **`OPEN (REMEDIATING)`** |
| **TM-06** | **HIGH** | **Plaintext `session.token` di DB** | Simpan hanya SHA-256 hash di `session.token` (`000010+`) | **`OPEN (REMEDIATING)`** |
| **TM-07** | **HIGH** | **Cross-tenant blind index correlation** | Tenant-scoped HMAC (`foundation_id:value`) + `pii_key_version` (`000010+`) | **`OPEN (REMEDIATING)`** |
| **TM-08** | **HIGH** | **Fail-open startup secrets** | Fail-fast config validation (`SRS-NFR-016`) saat `staging`/`production` | **`OPEN (REMEDIATING)`** |
| **TM-09** | **HIGH** | **Super Admin `BYPASSRLS` access abuse** | Role `postren_platform_admin` terpisah (`PLATFORM_DATABASE_URL`), MFA, mandatory `audit_log` | **`OPEN (REMEDIATING)`** |
