# API Documentation

- **Produk**: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
- **Versi**: 1.1
- **Tanggal**: 29 November 2026
- **Status**: In Review — v1.1 (Sinkronisasi Kontrak 18 Operasi & Keputusan Q1–Q14)
- **Document ID**: API-001
- **Owner**: API Designer
- **Last Updated**: 29 November 2026
- **Objective**: Mendokumentasikan kontrak REST API publik sesuai F-25, keputusan Q1–Q14 (29 Nov 2026), dan spesifikasi OpenAPI 3.0.3 (`openapi.yaml`).
- **Assumptions**: REST JSON di Fiber v3 (`v3.7.0`), validasi DTO `go-playground/validator/v10`, opaque Bearer token per `foundation_id`, OpenAPI 3.0.3 (`openapi.yaml`) sebagai Single Source of Truth (menggantikan `swaggo/swag` ADR-004).
- **Open Questions**: Provider dan format payload Dapodik/EMIS (R7), kalibrasi kuota rate limit pasca pilot.
- **Dependencies**: [SRS](SRS.md), [ERD](ERD.md), [ADR](adr.md), [openapi.yaml](openapi.yaml)
- **Change History**:
  - `v1.0`, 28 November 2026: Kontrak API awal (13 operasi).
  - `v1.1`, 29 November 2026: Sinkronisasi penuh dengan `openapi.yaml` v1.1.0 (18 operasi), OpenAPI 3.0.3 sebagai SSOT (supersede `swaggo/swag`), pemisahan web session→token ke `POST /app/api-tokens`, header `X-Link-Token` + `birth_date` untuk PPDB, standar list envelope `{ data, meta, request_id }`, enum English `snake_case`, webhook kanonik + aturan anti-SSRF, dan pemetaan cakupan Web SSR vs API.

---

## 1. Ringkasan & Sumber Kebenaran Kontrak

- **Single Source of Truth (SSOT)**: `docs/technical/openapi.yaml` (OpenAPI `3.0.3`, versi `1.1.0`, 18 operasi). Spesifikasi ini menggantikan pendekatan Swagger 2.0 `swaggo/swag` pada ADR-004 (lihat [ADR](adr.md)). Kesesuaian rute aplikasi terhadap `openapi.yaml` dijaga otomatis oleh `packages/adapter/api/contract_test.go`.
- **Base URL**: `https://{tenant}.{domain}`; seluruh endpoint bisnis API berada di bawah `/api/v1`.
- **Probe Infrastruktur**: `GET /healthz` (liveness, tanpa cek DB) dan `GET /readyz` (readiness, `pgxpool.Ping` timeout 2 detik + statistik pool DB) berada di root aplikasi, di luar konteks tenant.
- **Format**: `application/json` (validasi payload memakai `go-playground/validator/v10`).
- **Versi**: Path `/api/v1`; perubahan breaking dinaikkan ke `/api/v2`.
- **Identifier Tenant**: Seluruh lapisan internal dan dokumentasi memakai `foundation_id` (tidak pernah `yayasan_id`). Klien **dilarang** mengirim `foundation_id` di body; tenant ditetapkan server dari subdomain atau token terautentikasi.

### Cakupan Modul: Web SSR (`templ`) vs API (`/api/v1`) & Status Beta Freeze (Q1)

Postren menggunakan arsitektur satu binary (Fiber v3) dengan dua antarmuka:

| Kategori Modul SRS | Kanal Utama | Keterangan Cakupan |
|---|---|---|
| Manajemen Yayasan, Lembaga, SDM/Jabatan, Akademik, Kurikulum, Rapor, Pengumuman, Asrama, Inventaris, Perpustakaan, Surat (`SRS-FUNC-001`–`031`) | **Web SSR (`templ` + HTMX)** | Mayoritas operasional harian berjalan lewat halaman SSR berproteksi session cookie + CSRF. |
| Integrasi Pihak Ketiga, Siswa, PPDB, Keuangan (Tagihan/Pembayaran/Refund), Absensi, KPI, Webhook (`SRS-FUNC-004/008/009/012/023/025`) | **REST API (`/api/v1`) + Web SSR** | 16 operasi bisnis `/api/v1/*` + 2 probe infrastruktur (`/healthz`, `/readyz`). |
| Modul Lanjutan R2–R7 & Beta Freeze (Q1) | **Deferred / Frozen pada R1** | Modul di luar R1 Core (PWA offline sync R2/R5, Google OAuth R2, `samber/hot` R2, Gateway/Dapodik/EMIS R7) dibekukan pada R1 agar kontrak 18 operasi stabil selama pilot. |

---

## 2. Autentikasi dan Otorisasi

1. **API Token (`Authorization: Bearer <token>`)**:
   - Opaque random token per `foundation_id`, disimpan sebagai SHA-256 hash di tabel `api_token` (token mentah hanya ditampilkan sekali).
   - **Penerbitan untuk klien mesin/API**: `POST /api/v1/auth/token` dengan `grant_type: "password"`, `niy`, dan `password`. Endpoint ini **TIDAK** menerima `session_exchange` dan **TIDAK** menerima cookie sesi.
   - **Penerbitan dari sesi browser Admin Yayasan**: dilakukan lewat rute web terproteksi CSRF **`POST /app/api-tokens`** (bukan di bawah `/api/v1`), sehingga seluruh prefix `/api/v1/*` menolak cookie 100% tanpa pengecualian.
   - **Pencabutan**: `DELETE /api/v1/auth/tokens/{id}` menandai `revoked_at` dan mencatat audit log.
2. **Akses PPDB Publik (Tanpa Akun)**:
   - `POST /api/v1/ppdb/applications`: tenant diambil dari subdomain. Wajib menyertakan `captcha_token` (Cloudflare Turnstile diverifikasi server-side) dan `consent` (`granted` atau `declined`). Bila `consent: "declined"`, sistem menolak pemrosesan data anak dengan `403 FORBIDDEN` (UU PDP / F-13.9).
   - `GET /api/v1/ppdb/applications/{id}`: memerlukan header **`X-Link-Token`** (entropi ≥ 128-bit, tidak boleh lewat query string agar tidak bocor ke access log/header `Referer`) **dan** query parameter wajib **`birth_date`** (`YYYY-MM-DD`) sebagai verifikasi kedua.
3. **Otorisasi RBAC + Jabatan**:
   - Evaluasi hak menggabungkan peran + jabatan (`position_permission`) dengan aturan **deny-overrides**, lalu cakupan paling sempit (`foundation` → `institution`).
   - Isolasi tenant ditegakkan berlapis: resolver aplikasi + PostgreSQL RLS (`FORCE ROW LEVEL SECURITY` dengan GUC `app.foundation_id`).

---

## 3. Konvensi Umum

- **Pagination & List Envelope**: Semua endpoint list (`listStudents`, `listInvoices`, `listAttendance`, `listWebhooks`) menggunakan query `?page=1&page_size=20` (`page >= 1`, `1 <= page_size <= 100`) dan mengembalikan amplop seragam:
  ```json
  {
    "data": [],
    "meta": {
      "page": 1,
      "page_size": 20,
      "total": 42,
      "has_next": true
    },
    "request_id": "req_0195c8b7a6..."
  }
  ```
- **Filter & Sort Allowlist**: Semua parameter `filter_*` dan `sort` mengikuti allowlist yang didefinisikan eksplisit pada `openapi.yaml`. Input kolom sort/filter di luar allowlist ditolak dengan `400 VALIDATION_ERROR`.
- **Enum Standar**: Seluruh enum API menggunakan bahasa Inggris `snake_case`:
  - `Attendance.status`: `present`, `sick`, `excused`, `absent`, `late`
  - `PPDBStatus`: `draft`, `submitted`, `verified`, `tested`, `interviewed`, `accepted`, `rejected`, `re_registered`, `paid`, `placed`, `checked_in`
  - `Payment.status`: `recorded`, `verified`, `rejected`, `refunded`
  - `Invoice.status`: `unpaid`, `paid`, `overdue`
- **Idempotency**: Header `Idempotency-Key` wajib untuk `POST /api/v1/payments` dan `POST /api/v1/payments/{id}/refund`. Rekam idempotency dipersist di tabel PostgreSQL `idempotency_key` (TTL 24 jam) agar tahan restart proses. Key sama + payload sama memutar ulang respons awal; key sama + payload berbeda menghasilkan `409 CONFLICT`.
- **Request ID**: `request_id` wajib hadir di header respons `X-Request-ID`, setiap baris log `slog` JSON, serta **semua** body respons sukses dan error.
- **Format Error Standar**:
  ```json
  {
    "code": "VALIDATION_ERROR",
    "message": "Field consent wajib diisi.",
    "request_id": "req_0195c8b7a6..."
  }
  ```
- **Kode Status HTTP & `Error.code`**:
  - Sukses: `200 OK`, `201 Created`.
  - Error: `400` (`VALIDATION_ERROR`), `401` (`UNAUTHORIZED`), `403` (`FORBIDDEN`), `404` (`NOT_FOUND`), `408` (`TIMEOUT`), `409` (`CONFLICT`), `422` (`UNPROCESSABLE_ENTITY`), `429` (`RATE_LIMITED`), `500` (`INTERNAL`), `503` (`SERVICE_UNAVAILABLE`).

---

## 4. Daftar Endpoint (18 Operasi Kanonik)

Selaras 100% dengan `docs/technical/openapi.yaml` (`v1.1.0`):

| # | Method | Path | `operationId` | F-code / NFR | Autentikasi & Hak |
|---:|---|---|---|---|---|
| 1 | `GET` | `/healthz` | `healthz` | SRS-NFR-010 | Publik (liveness, tanpa DB) |
| 2 | `GET` | `/readyz` | `readyz` | SRS-NFR-002/010 | Publik (readiness, `pgxpool.Ping` 2s + stats) |
| 3 | `POST` | `/api/v1/auth/token` | `issueApiToken` | F-25.1 | Kredensial NIY+password (machine only; tolak cookie) |
| 4 | `DELETE` | `/api/v1/auth/tokens/{id}` | `revokeApiToken` | F-25.1 | Bearer (Admin Yayasan / pemilik token) |
| 5 | `GET` | `/api/v1/students` | `listStudents` | F-4.x | Bearer (Admin / Guru) |
| 6 | `POST` | `/api/v1/ppdb/applications` | `createPpdbApplication` | F-23.1, F-13.9 | Publik + Turnstile + consent (`403` jika `declined`) |
| 7 | `GET` | `/api/v1/ppdb/applications/{id}` | `getPpdbApplication` | F-23.2 | `X-Link-Token` header (≥128-bit) + `?birth_date=` |
| 8 | `POST` | `/api/v1/ppdb/applications/{id}/decision` | `decidePpdbApplication` | F-23.6 | Bearer (Admin Lembaga) |
| 9 | `GET` | `/api/v1/invoices` | `listInvoices` | F-9.3 | Bearer (Bendahara / Wali) |
| 10 | `POST` | `/api/v1/payments` | `recordPayment` | F-9.4 | Bearer (Bendahara / Wali) + `Idempotency-Key` |
| 11 | `POST` | `/api/v1/payments/{id}/refund` | `refundPayment` | F-9.12 | Bearer (Bendahara) + `Idempotency-Key` |
| 12 | `GET` | `/api/v1/attendance` | `listAttendance` | F-8.7 | Bearer (Guru / Admin) |
| 13 | `POST` | `/api/v1/attendance` | `recordAttendance` | F-8.1 | Bearer (Guru) |
| 14 | `GET` | `/api/v1/reports/kpi` | `getKpiReport` | F-12.4 | Bearer (Pimpinan / Admin Yayasan) |
| 15 | `GET` | `/api/v1/webhooks` | `listWebhooks` | F-25.3 | Bearer (Admin Yayasan) |
| 16 | `POST` | `/api/v1/webhooks` | `createWebhook` | F-25.3 | Bearer (Admin Yayasan; HTTPS + anti-SSRF) |
| 17 | `DELETE` | `/api/v1/webhooks/{id}` | `deleteWebhook` | F-25.3 | Bearer (Admin Yayasan) |
| 18 | `POST` | `/api/v1/webhooks/{id}/rotate` | `rotateWebhook` | F-25.3 | Bearer (Admin Yayasan; grace window 24 jam) |

### Rute Web Pendamping (Di Luar `/api/v1`)

| Method | Path | Fungsi | Proteksi |
|---|---|---|---|
| `POST` | `/app/api-tokens` | Admin Yayasan menerbitkan API token baru dari sesi browser | Session Cookie (`HttpOnly/Secure/SameSite=Strict`) + CSRF double-submit token |

---

## 5. Contoh Request dan Response

### Catat Pembayaran Idempoten (`recordPayment`)

```http
POST /api/v1/payments HTTP/1.1
Host: demo.example.com
Authorization: Bearer <opaque-token>
Idempotency-Key: 7f3a1c92-4d1e-4b9a-9c71-2a8e5f10c311
Content-Type: application/json

{
  "invoice_id": "0195c8b7-a600-7000-8000-000000000123",
  "amount": 150000,
  "currency": "IDR",
  "method": "transfer_manual",
  "proof_url": "https://demo.example.com/app/files/proofs/0195c8b7.jpg"
}
```

Response `201 Created`:

```json
{
  "id": "0195c8b7-a611-7000-8000-000000000456",
  "invoice_id": "0195c8b7-a600-7000-8000-000000000123",
  "amount": 150000,
  "currency": "IDR",
  "method": "transfer_manual",
  "status": "recorded",
  "created_at": "2026-11-29T07:30:00Z",
  "request_id": "req_0195c8b7a622"
}
```

### Cek Status PPDB (`getPpdbApplication`)

```http
GET /api/v1/ppdb/applications/0195c8b7-a633-7000-8000-000000000789?birth_date=2013-05-14 HTTP/1.1
Host: demo.example.com
X-Link-Token: 9f4c2b81e7a03d6c5f8a1b2e4d7c90a1
```

Response `200 OK`:

```json
{
  "id": "0195c8b7-a633-7000-8000-000000000789",
  "status": "submitted",
  "institution_id": "0195c8b7-a500-7000-8000-000000000010",
  "major_id": null,
  "decision_reason": null,
  "decided_at": null,
  "request_id": "req_0195c8b7a644"
}
```

---

## 6. Webhook & Proteksi Anti-SSRF

- **Event Kanonik**: `student.created`, `ppdb.decided`, `payment.recorded`, `attendance.recorded` (sinkron 100% dengan `openapi.yaml`).
- **Penandatanganan & Anti-Replay**:
  - Setiap payload ditandatangani dengan kunci per-tenant yang diturunkan dari `WEBHOOK_MASTER_SECRET` + `foundation_id` + `key_version`.
  - Header wajib pada pengiriman: `X-Webhook-Signature: sha256=<HMAC-SHA256(timestamp + "." + nonce + "." + body, secret)>`, `X-Webhook-Timestamp` (Unix seconds), `X-Webhook-Nonce` (UUIDv7/random unik), dan `X-Webhook-Key-Version`.
  - Penerima wajib menolak timestamp di luar jendela ±5 menit dan menyimpan nonce selama minimal 10 menit untuk mencegah replay.
- **Rotasi Kunci (`rotateWebhook`)**: menaikkan `key_version`, mengembalikan secret baru sekali, dan membuka grace window 24 jam (`grace_until`).
- **Aturan Anti-SSRF Wajib**:
  - URL webhook wajib memakai skema **`https://`** (HTTP ditolak dengan `400`/`422`).
  - Saat registrasi **dan** saat koneksi keluar (`net.Dialer` custom `DialContext` pada `http.Client`), server melakukan resolusi DNS lalu menolak koneksi ke `localhost`, loopback (`127.0.0.0/8`, `::1`), RFC1918 (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`), link-local/cloud metadata (`169.254.0.0/16`, `fe80::/10`), CGNAT (`100.64.0.0/10`), serta IPv6 ULA (`fc00::/7`).
  - HTTP redirect keluar dinonaktifkan atau divalidasi ulang melalui `DialContext` yang sama; timeout permintaan keluar ≤ 10 detik.
- **Pengiriman & Retry**: event ditulis ke `outbox_event` dalam transaksi DB yang sama, lalu dikirim oleh `OutboxWorker` dengan exponential backoff; kegagalan pengiriman tidak membatalkan transaksi bisnis utama.

---

## 7. Error dan Edge Cases

- Token tidak valid, dicabut, atau kedaluwarsa → `401 UNAUTHORIZED`.
- Cookie dikirim ke `/api/v1/*` → ditolak middleware `RejectCookie` (`401`/`403`, tidak pernah diproses sebagai kredensial API).
- Data lintas `foundation_id`, hak kurang, atau `consent == "declined"` → `403 FORBIDDEN` (`AC-09-03-03`).
- `pgx.ErrNoRows` / resource tidak ada pada foundation aktif → `404 NOT_FOUND`, bukan `500`.
- Context timeout/deadline → `408 TIMEOUT`, transaksi dibatalkan.
- `Idempotency-Key` sama dengan hash payload berbeda → `409 CONFLICT`.
- Validasi domain gagal (mis. nominal melebihi pembayaran, URL SSRF) → `422 UNPROCESSABLE_ENTITY`.
- Rate limit terlampaui → `429 RATE_LIMITED`.
- Database tidak siap (`/readyz`) atau `WEBHOOK_MASTER_SECRET` belum terkonfigurasi → `503 SERVICE_UNAVAILABLE`.

---

## 8. Keamanan

- Tidak ada Swagger UI publik; dokumentasi mesin dikelola via `docs/technical/openapi.yaml` (OpenAPI 3.0.3).
- Token, password, NIK, KK, dan `X-Link-Token` tidak pernah ditulis ke log (`c.Path()` dicatat tanpa query string; `X-Link-Token` dilarang di query string).
- Semua mutasi web (termasuk `POST /app/api-tokens`) wajib lolos validasi CSRF token.
- Rate limit aktif per token (`/api/v1`) dan per IP (`/api/v1/ppdb` dan endpoint login); Cloudflare Turnstile wajib pada form PPDB publik.
- Seluruh pembuatan, rotasi, dan pencabutan API token serta webhook tercatat di `audit_log` append-only.

---

## 9. Traceability

Lihat [SRS](SRS.md) (`SRS-FUNC-025`, `SRS-NFR-002/005/008/010/016`), [ERD](ERD.md), [ADR](adr.md) (`ADR-004`, `ADR-005`, `ADR-009`, `ADR-011`, `ADR-012`), dan spesifikasi mesin kanonik [openapi.yaml](openapi.yaml).
