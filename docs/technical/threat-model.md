# Threat Model — Postren R1.2

- **Tanggal**: 30 November 2026 (verifikasi ulang terhadap kode dan test)
- **Versi**: 1.6
- **Task**: TASK-043 · Ref: SRS §10, SRS-NFR-005/006/008/016, R-07/R-08, ADR-005/011/012/015/019
- **Status**: **IN REVIEW — v1.6**. Seluruh sembilan temuan CRITICAL/HIGH kini memiliki implementasi dan bukti test nyata pada 30 November 2026. Status `VERIFIED` tetap terbatas pada mesin pengembangan; staging produksi, yayasan/peserta nyata, dan Safari/iOS manual belum tersedia.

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

Bukti eksekusi v1.6: `go test -count=1 ./packages/config/... ./packages/infrastructure/security/...` exit 0; `TestSessionRepositoryHashesTokenWithSHA256` PASS; `task check:contract` 18/18 exit 0; detail outbox/webhook di `docs/technical/OUTBOX-END-TO-END-EVIDENCE.md`; detail storage di `docs/technical/S3-STORAGE-EVIDENCE.md`; detail kontrol platform di `docs/technical/PLATFORM-ADM-CONTROLS-EVIDENCE.md`.

---

## 2. Alur: Autentikasi & Sesi (Login + API Token)

| STRIDE | Ancaman | Mitigasi | Status | Bukti / Rencana |
|---|---|---|---|---|
| Spoofing | Login memakai NIY + password bocor | Argon2id (`golang.org/x/crypto/argon2`), hash tidak pernah dikirim balik | `VERIFIED` | `packages/application/auth.go`, `auth_test.go` |
| Spoofing | Brute-force login | Lockout 5x gagal / 15 menit + OTP email + rate limit login per IP | `VERIFIED` | `TestFiveFailuresLockAccount`; `ratelimit.Login()` dipasang di `/login`, `/claim`, `/change-password` pada `apps/web/main.go`. Di belakang proxy, `c.IP()` memakai `X-Forwarded-For` hanya dari CIDR di `TRUSTED_PROXY_CIDR` (`CH-EXEC-103`); allowlist produksi wajib diisi sesuai subnet Caddy—jika kosong, semua klien berbagi IP proxy dan limit menjadi global |
| Spoofing | Session cookie dicuri via XSS/MITM | Cookie `HttpOnly` + `Secure` + `SameSite=Strict` + TLS 1.2+ wajib via Caddy | `VERIFIED` | `packages/adapter/webauth/csrf.go` (`NewSessionCookie`), ADR-020 |
| **Information disclosure / Spoofing** | **TM-06: Plaintext `session.token` di DB membajak semua sesi aktif bila backup/SQL dump bocor** | Hanya SHA-256 hex dari token yang disimpan di `session.token`; token mentah hanya dikirim sekali di cookie | **`VERIFIED`** | `postgres.HashSessionToken` (`auth.go:17`), pemakaian di `auth.go:187/203`, `TestSessionRepositoryHashesTokenWithSHA256` PASS 30 Nov 2026 |
| Tampering | Mutasi web tanpa CSRF | Double-submit CSRF token wajib pada seluruh mutasi web termasuk `POST /app/api-tokens` | `VERIFIED` | `IssueCSRF`/`RequireCSRF`, `csrf_test.go` |
| Tampering | Cookie sesi dipakai sebagai kredensial API | Middleware `RejectCookie` menolak cookie 100% di `/api/v1/*`; `session_exchange` dihapus dari `/api/v1/auth/token` | `VERIFIED` | `adapter/api.RejectCookie`, `TestRejectCookie`, `openapi.yaml` v1.1.0 |
| Information disclosure | Pesan error membocorkan NIY eksis/tidak | Error generik `invalid credentials` | `VERIFIED` | `TestLoginUnknownNIYIsGeneric` |

---

## 3. Alur: PPDB Publik

| STRIDE | Ancaman | Mitigasi | Status | Bukti / Rencana |
|---|---|---|---|---|
| Spoofing | Bot spam pendaftaran PPDB | Cloudflare Turnstile diverifikasi server-side (`captcha_token` wajib di kontrak) | `PARTIAL` | `adapter/captcha.TurnstileVerifier` + `turnstile_test.go`; dummy key lokal terverifikasi, key produksi belum dipasang |
| Tampering | Klien mengirim `foundation_id` / `institution_id` palsu di body | Tenant hanya dari subdomain (`Host`), `institution_id`/`major_id` divalidasi server terhadap `foundation_id` | `VERIFIED` | `adapter/tenant.FromHost`, `SetTenant` memakai `$1` |
| Information disclosure | Kebocoran `link_token` lewat query string ke access log / header `Referer` | Token akses PPDB ≥ 128-bit via header **`X-Link-Token`** + verifikasi kedua **`birth_date`**; dilarang di query string | `VERIFIED` | `PPDBService.GetStatusVerified` (`ppdb.go:123`) dipanggil `handlers.go:449`; `TestPPDBConsentAndLinkTokenVerification` |
| Elevation of privilege | Data anak diproses tanpa persetujuan wali (UU PDP) | Consent `granted`/`declined` wajib sebelum pemrosesan; `declined` ditolak `403 FORBIDDEN` | `VERIFIED` | `ConsentService`, `PPDBService.Create`, `TASK-016` |
| Denial of service | Flood pendaftaran publik | Rate limit 10 req/menit/IP pada prefix `/api/v1/ppdb` | `VERIFIED` | `adapter/ratelimit.PPDB()`, `TestPPDBLimitWiredOnPublicPrefix` |
| Repudiation | Perubahan status pendaftaran tanpa jejak | Audit append-only (`audit_log`) | `VERIFIED` | `application.AuditService`, `TASK-041` |

---

## 4. Alur: Keuangan (Payment Manual & Refund)

| STRIDE | Ancaman | Mitigasi | Status | Bukti / Rencana |
|---|---|---|---|---|
| Tampering | Replay request payment/refund lintas restart proses | Header `Idempotency-Key` wajib; dipersist di tabel PostgreSQL `idempotency_key` (TTL 24 jam) | `VERIFIED` | `postgres.IdempotencyRepository` di-wire `main.go:319`; `adapter/api/middleware_test.go` menguji konflik kunci |
| Tampering / Repudiation | **TM-01**: Pencatatan transfer manual & tunai tanpa jejak tak terbantahkan | Tabel `payment_ledger` append-only (trigger `reject_mutation()`) + `invoice_id` FK (`000010+`) + `audit_log` actor & alasan | `VERIFIED` | `migrations/000002_payment_ledger.up.sql`, `invoice_id` composite FK di `000010_remediation_hardening.up.sql:263` |
| Repudiation | Refund tanpa actor atau alasan | `RefundRequest` mewajibkan `reason`; dicatat di `payment_ledger` & `audit_log` | `VERIFIED` | `application.AuditService.Record`, `openapi.yaml` |
| Information disclosure | Kebocoran bukti bayar / berkas unggahan lintas tenant | Simpan di S3/MinIO private bucket (`{foundation_id}/{category}/{uuid}`), validasi MIME + magic bytes, unduhan terautentikasi | `VERIFIED` (lokal) | Adapter terverifikasi terhadap MinIO lokal dan di-wire ke `POST /app/files` + `GET /app/files/*` dengan sesi + CSRF; upload PDF `201`, unduh `200` `application/pdf`, kunci lintas tenant ditolak (`S3-STORAGE-EVIDENCE.md`). Bukan bukti bucket produksi |

---

## 5. Alur: Webhook & Outbox

| STRIDE | Ancaman | Mitigasi | Status | Bukti / Rencana |
|---|---|---|---|---|
| **Information disclosure / Elevation of privilege** | **TM-05 (CRITICAL): SSRF pada URL Webhook Tenant** — URL internal, RFC1918, metadata, IPv6 ULA/link-local, DNS rebinding, atau redirect ke jaringan internal | Validasi **HTTPS-only** + `ValidateWebhookURLWithLookup` saat registrasi + `NewSafeHTTPClient` yang memeriksa seluruh IP resolusi sebelum dial + redirect diblokir + timeout 10 detik | **`VERIFIED`** (jalur webhook keluar) | `packages/infrastructure/security/webhook.go:108/134/194`; `TestValidateWebhookURLWithLookupBlocksDNSRebinding`, `TestSafeHTTPClientBlocksLoopbackAndRedirects`, `TestWebhookLifecycleAndAntiSSRF` PASS |
| Spoofing / Tampering | **TM-02**: Webhook palsu atau payload dimodifikasi / di-replay | HMAC-SHA256 per-tenant (`key_version` + grace rotasi **5 menit**) + timestamp ±5 menit + nonce anti-replay di `idempotency_key` | `VERIFIED` | `TenantWebhookSigner`, `WebhookService.Verify`, `ErrWebhookNonceReplayed`; `TestPaymentOutboxToSignedWebhook` PASS 30 Nov 2026. Catatan: dokumen lama menyebut grace 24 jam; nilai aktual `domain.WebhookRotationGrace = 5m` |
| Denial of service | Webhook flood atau endpoint lambat memblokir transaksi | Rate limit `/api/v1` + pengiriman asinkron lewat `outbox_event` | `VERIFIED` | `ratelimit.API()` + `OutboxWorker` dengan `SKIP LOCKED`, worker nyata berjalan di E2E |
| Repudiation | Event bisnis hilang saat konsumen webhook down | Transaksi atomik menulis `outbox_event` + retry 1m/5m/25m + dead-letter | `VERIFIED` | `PaymentRepository.Append` menulis ledger + outbox dalam satu tx; `TestPaymentOutboxToSignedWebhook` dan `TestOutboxCleanupPurgesExpiredRows` PASS |

---

## 6. Alur: Privasi Data Anak, Isolasi Tenant, & Operasi Platform

| STRIDE | Ancaman | Mitigasi | Status | Bukti / Rencana |
|---|---|---|---|---|
| Information disclosure | **TM-03**: RLS bypass membocorkan data antar yayasan | `foundation_id` + RLS `FORCE` + `app.foundation_id` + role non-superuser `postren_app` + composite FK `(foundation_id, id)` (`000010+`) | `VERIFIED` | `TASK-037`: uji 100 percobaan 2 yayasan nyata, 0 kebocoran |
| Information disclosure | **TM-04**: NIK/KK mentah tersimpan di DB atau bocor ke respons | Enkripsi aplikasi AES-256-GCM + blind index HMAC | `VERIFIED` | `infrastructure/security.PIIProtector`, `pii_test.go` |
| **Information disclosure** | **TM-07: Cross-Tenant Blind Index Correlation** — blind index HMAC global tanpa `foundation_id` memungkinkan korelasi antar yayasan bila DB bocor | HMAC tenant-scoped `HMAC(key[v], foundation_id + ":" + field + ":" + normalized_value)` + `pii_key_version` | **`VERIFIED`** | `NewPIIProtectorWithVersion`, `BlindIndexForTenant` (`pii.go:89/110`); `pii_test.go` membuktikan dua tenant menghasilkan blind index berbeda |
| Elevation of privilege | Pengguna mengakses data lintas lembaga di yayasan sama | `PermissionEvaluator`: deny-overrides + cakupan paling sempit + `position_permission` persisten (`000010+`) | `PARTIAL` | Evaluator unit `domain/permission.go` VERIFIED; persistensi ada, pengujian RBAC lintas lembaga pada UAT nyata belum |
| **Elevation of privilege / Tampering** | **TM-08: Fail-Open Startup Secrets** — aplikasi menyala di produksi dengan secret kosong/placeholder | Validasi **fail-fast** di `packages/config`: proses gagal start bila secret wajib kosong/placeholder pada `production` | **`VERIFIED`** | `config.go:79-98`, `TestLoadProductionFailFastOnMissingOrPlaceholderSecrets` PASS. Lingkungan `staging` memakai profil `production` |
| **Elevation of privilege / Repudiation** | **TM-09: Penyalahgunaan Akses Super Admin Platform (`BYPASSRLS`)** — akses lintas-yayasan tanpa batas atau tanpa jejak audit | Pool terpisah `PLATFORM_DATABASE_URL` memakai role `postren_platform_admin`; TOTP terenkripsi; `session.impersonated_by` + audit `session.impersonate` wajib actor dan alasan | **`VERIFIED`** (lokal) | `AuthService.LoginWithMFA` dipakai `POST /login`. Rute `POST /app/mfa/enroll`, `/app/mfa/confirm`, dan `/app/platform/impersonate` ber-sesi + CSRF + guard peran; runtime: enroll → confirm → impersonate `200`, audit `session.impersonate` tercatat. Test `TestLoginEnforcesMFAForPlatformAdmin` PASS (`PLATFORM-ADM-CONTROLS-EVIDENCE.md`). Bukan bukti staging produksi |

---

## 7. Status Risiko R-07 (Privasi) & R-08 (Isolasi Tenant)

- **R-07 (Privasi UU PDP)**: **PARTIAL / REMEDIATING**. Enkripsi AES-256-GCM, gerbang consent, tenant-scoped blind index + `pii_key_version`, dan verifikasi `X-Link-Token` + `birth_date` sudah `VERIFIED` di kode & test. Adapter penyimpanan S3/MinIO dengan MIME/magic-byte check sudah diimplementasikan, diuji, dan di-wire ke rute unggah/unduh ber-sesi + CSRF. Yang tersisa: pembuktian alur privasi pada UAT peserta nyata dan bucket produksi terenkripsi. SOP notifikasi kebocoran 3×24 jam (Pasal 46 UU PDP) sudah didokumentasi di `runbook.md`.
- **R-08 (Isolasi Tenant)**: **VERIFIED** pada runtime oleh `TASK-037` (100 percobaan lintas 2 yayasan nyata, 0 kebocoran dengan `postren_app` + RLS `FORCE`). Diperkuat di level schema dengan composite FK `(foundation_id, id)` pada `000010+` dan pemisahan role `postren_platform_admin` (`TM-09`).

---

## 8. Ringkasan Konsolidasi Temuan CRITICAL & HIGH

| ID | Severity | Temuan | Mitigasi | Status Aktual |
|---|---|---|---|---|
| TM-01 | HIGH | Payment ledger tidak ada di R1 awal | `payment_ledger` append-only + `invoice_id` FK (`000010+`) | `VERIFIED` |
| TM-02 | HIGH | Verifikasi & pengiriman webhook + outbox worker belum lengkap | HMAC per-tenant + timestamp ±5m + nonce + `OutboxWorker` + producer transaksional | `VERIFIED` |
| TM-03 | HIGH | Isolasi tenant belum terbukti di runtime | Uji 100 percobaan lintas yayasan (`TASK-037`) | `VERIFIED` |
| TM-04 | HIGH | NIK/KK mentah belum terenkripsi | AES-256-GCM + blind index (`TASK-015`) | `VERIFIED` |
| TM-05 | CRITICAL | SSRF pada URL webhook tenant | HTTPS-only + DNS-validated registration + safe client + redirect diblokir | `VERIFIED` (jalur keluar) |
| TM-06 | HIGH | Plaintext `session.token` di DB | Hanya SHA-256 hash di `session.token` | `VERIFIED` |
| TM-07 | HIGH | Cross-tenant blind index correlation | HMAC tenant-scoped + `pii_key_version` | `VERIFIED` |
| TM-08 | HIGH | Fail-open startup secrets | Fail-fast config validation (`production`) | `VERIFIED` |
| TM-09 | HIGH | Super Admin `BYPASSRLS` access abuse | Pool/role terpisah, TOTP terenkripsi, MFA enforcement, rute enrollment/confirm/impersonasi ber-guard peran + audit | `VERIFIED` (lokal) |

Sembilan dari sembilan temuan CRITICAL/HIGH memiliki implementasi dan bukti test nyata per 30 November 2026. Semua status `VERIFIED` di atas **hanya berlaku untuk mesin pengembangan**: tidak ada klaim untuk staging/produksi, yayasan/peserta nyata, atau Safari/iOS asli. `BL-004` dan `BL-006` tetap terbuka.
