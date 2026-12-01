# Matriks Cakupan UAT Pilot R1

Status: **LATIHAN LOKAL DENGAN DATA FAKER — BUKAN UAT SAH**. Identitas yayasan dan 6 peserta di paket pilot adalah faker berlabel. Tidak ada peserta nyata, tidak ada staging, dan `BL-006` tetap **REOPENED**. Kolom `Hasil` memakai `PASS`/`FAIL`/`BLOCKED`; `BLOCKED` berarti tidak boleh dilaporkan PASS karena butuh peserta/staging nyata, walau bukti lokal tersedia.

## 1. Skenario manual, 11 kasus

| ID | Persona | Fitur | Rute UI | Kriteria lulus ringkas | Bukti wajib | Hasil |
|---|---|---|---|---|---|---|
| `UAT-ADM-01` | Admin Yayasan | Login, konteks yayasan, isolasi tenant | `/login`, `/dashboard` | Dashboard menampilkan metrik dari Postgres, tidak ada angka placeholder, akses lintas tenant ditolak dengan `request_id` | screenshot dashboard, `request_id` penolakan | `BLOCKED` — faker, bukan peserta nyata |
| `UAT-ADM-02` | Admin Yayasan | Multi lembaga, struktur akademik, RBAC | `/dashboard` | 2 tahun ajaran aktif ditolak, `deny-overrides` dan urutan cakupan berlaku | screenshot error per field, log audit | `BLOCKED` — faker |
| `UAT-ADM-03` | Admin Yayasan | Data orang, NIY otomatis, kode aktivasi | `/students` | NIY unik, duplikat NIK ditolak, NIK dan KK tersamar, kode aktivasi terkirim | screenshot daftar orang, log audit | `BLOCKED` — faker |
| `UAT-ADM-04` | Admin Yayasan | UU PDP dan audit log | `/dashboard`, halaman privasi | `Tolak` menghentikan pemrosesan opsional, ekspor bebas NIK mentah, anonimisasi tercatat | bukti ekspor, entri audit | `BLOCKED` — faker |
| `UAT-STF-01` | Staf / TU | Klaim akun dan ganti password pertama | `/claim`, `/login`, `/change-password` | Klaim pertama sukses, klaim ulang ditolak generik, 5 gagal memicu lockout 15 menit | screenshot klaim, log audit, bukti lockout | `BLOCKED` — faker |
| `UAT-STF-02` | Staf / TU | Daftar siswa, relasi wali, responsif | `/students` | ≤640 px berubah ke kartu tanpa scroll horizontal, riwayat lama tidak ditimpa, 1 wali beberapa anak lintas lembaga | screenshot 375 px dan 1440 px | `BLOCKED` — faker |
| `UAT-STF-03` | Staf / TU | PPDB publik, pembayaran manual dan tunai | rute PPDB publik | Tanpa consent atau Turnstile ditolak, cek status gagal bila DOB salah, pembayaran append-only | screenshot form, `request_id`, bukti ledger | `BLOCKED` — faker |
| `UAT-GRU-01` | Guru | Navigasi role aware dan Sheet mobile | `/dashboard` | Menu Admin tidak muncul, tanpa bottom navigation, tombol Menu ≥44 px, Escape menutup Sheet | screenshot mobile, rekaman keyboard | `BLOCKED` — faker |
| `UAT-GRU-02` | Guru | Absensi multi lembaga dan state UI | rute absensi | Absensi per lembaga dan hari, duplikat ditolak dengan `role="alert"`, state empty, loading, error konsisten | screenshot tiap state | `BLOCKED` — faker |
| `UAT-WLI-01` | Wali | Data anak lintas lembaga, self scope | `/students` | Hanya anak sendiri tampil, halaman admin menghasilkan 403 tanpa kebocoran data | screenshot, `request_id` 403 | `BLOCKED` — faker |
| `UAT-WLI-02` | Wali | Mobile, zoom 200%, privasi | seluruh layar wali | 0 horizontal overflow, target ≥44 px, kontras WCAG 2.1 AA di mode terang dan gelap | screenshot 200% zoom, dua tema | `BLOCKED` — faker |

## 2. Area teknis otomatis, 8 kelompok

Area ini diverifikasi oleh CI dan integration test, bukan oleh peserta UAT manual. `BLOCKED` di sini berarti bukti lokal tersedia tetapi belum dijalankan pada pipeline staging yang sama dengan UAT.

| # | Area | Lokasi verifikasi | Target bukti | Hasil |
|---:|---|---|---|---|
| 1 | Kontrak 18 operasi `openapi.yaml` dan error shape `{code,message,request_id}` | `task check:contract` | 18 dari 18 `operationId` cocok, 0 fallback HTML | `BLOCKED` — lokal 18/18 exit 0 |
| 2 | Pertukaran sesi ke token dan pencabutan token | `tests/integration/` | CSRF wajib, token revoked menghasilkan 401 | `BLOCKED` — lokal hijau |
| 3 | Penolakan cookie pada `/api/v1` | `tests/contract/`, `tests/integration/` | Cookie selalu menghasilkan 401 | `BLOCKED` — lokal hijau |
| 4 | Rate limit API 60 per menit dan PPDB 10 per menit per IP | `tests/integration/` | Request ke 61 dan ke 11 menghasilkan 429 dengan `request_id` | `BLOCKED` — lokal hijau |
| 5 | Webhook HMAC per tenant, grace 5 menit, 4 event kanonik, replay nonce | `tests/integration/` | Secret v1 berbeda v2, grace 5 menit, replay ditolak | `BLOCKED` — lokal E2E PASS |
| 6 | Isolasi tenant 100 percobaan via `postren_app` dan `postren_platform_admin` | `tests/integration/` | 0 kebocoran, 100 entri audit | `BLOCKED` — lokal PASS |
| 7 | Trigger append-only `payment_ledger` dan `audit_log` | `tests/integration/` | DB menolak UPDATE dan DELETE langsung | `BLOCKED` — lokal hijau |
| 8 | `Idempotency-Key` persisten lintas request | `tests/integration/` | Replay mengembalikan respons pertama tanpa duplikat | `BLOCKED` — lokal hijau |

Bukti lokal: `docs/08-development-tracking/E2E-RUN-EVIDENCE-R1.md`, `docs/technical/OUTBOX-END-TO-END-EVIDENCE.md`, `docs/technical/GO-LIVE-LOCAL-EVIDENCE.md`, dan CI `main` 4/4 SUCCESS.

## 3. Pemetaan fitur R1 ke kasus uji

| Fitur | Skenario manual | Uji otomatis | Status implementasi | Catatan |
|---|---|---|---|---|
| Login NIY dan password | `UAT-ADM-01`, `UAT-STF-01` | butir 2, 3 | IN REVIEW | `/login` memakai `LoginWithMFA`; MFA untuk `platform_admin` |
| Klaim akun dan ganti password pertama | `UAT-STF-01` | butir 2 | IN REVIEW | `ClaimService`, kode aktivasi jadi password sementara |
| Dashboard SCR-02 data nyata | `UAT-ADM-01` | butir 1 | IN REVIEW | Angka dari Postgres, tanpa placeholder |
| Daftar siswa dan relasi wali SCR-03 | `UAT-STF-02`, `UAT-WLI-01` | butir 6 | IN REVIEW | `/students`, NIK dan KK tersamar |
| Konteks dan isolasi tenant | `UAT-ADM-01`, `UAT-WLI-01` | butir 6 | IN REVIEW | Isolasi terverifikasi lokal |
| RBAC dan `position_permission` | `UAT-ADM-02`, `UAT-GRU-01` | butir 1, 6 | IN REVIEW | Menu role aware; rute admin platform ber-guard peran |
| Struktur akademik multi lembaga | `UAT-ADM-02`, `UAT-GRU-02` | butir 1 | IN REVIEW | Tahun ajaran aktif, rombel, mapel, jurusan |
| Data orang, NIY, dan kode aktivasi | `UAT-ADM-03` | butir 1 | IN REVIEW | NIY otomatis dan unik per yayasan |
| UU PDP, consent, ekspor, anonimisasi | `UAT-ADM-04`, `UAT-STF-03`, `UAT-WLI-02` | butir 1, 6 | IN REVIEW | Dua dasar hukum, `Tolak` menghentikan pemrosesan opsional |
| PPDB publik dan pembayaran manual | `UAT-STF-03` | butir 4, 7 | IN REVIEW | Turnstile dummy lokal, consent, `X-Link-Token`, ledger append-only |
| Absensi lintas lembaga | `UAT-GRU-02` | butir 1, 7 | IN REVIEW | State empty, loading, error wajib ada |
| Aksesibilitas, responsif, 4 browser | `UAT-GRU-01`, `UAT-WLI-02` | `tests/a11y`, Playwright 4 project | IN REVIEW | WebKit bukan Safari asli |
| Webhook dan API token | tidak di UAT manual | butir 1, 2, 5 | IN REVIEW | Operasi teknis, bukan alur persona |
| Audit log append-only | `UAT-ADM-04` | butir 7 | IN REVIEW | Setiap mutasi sensitif tercatat |

## 4. Di luar cakupan R1, jangan dijadikan PASS

| Item | Alasan | Rilis |
|---|---|---|
| Impor nilai eksternal `F-23.3` | Ditunda `Q3` | R2 |
| Push dan email notifikasi `F-11.6` | SMS ditunda ke R7 | R2 dan R7 |
| Check-in asrama | Kamar masuk R5 | R5 |
| Absensi offline `US-11-05` | Dipindah R2 oleh `PL-032` dan `Q3` | R2 |
| Payment gateway | R1 memakai transfer manual dan tunai | Pasca R1 |
| Safari iOS dan macOS asli | WebKit Playwright bukan Safari, tetap UAT manual | Berjalan |

## 5. Rekap cakupan latihan faker

| Kategori | Jumlah | Terisi | PASS | FAIL | BLOCKED |
|---|---:|---:|---:|---:|---:|
| Skenario manual | 11 | 11 | 0 | 0 | 11 |
| Area teknis otomatis | 8 | 8 | 0 | 0 | 8 |
| Fitur R1 dipetakan | 14 | 14 | 0 | 0 | 14 (IN REVIEW) |
| Di luar cakupan | 6 | tidak diuji | tidak diuji | tidak diuji | tidak diuji |

Tidak ada satu pun skenario yang dilaporkan `PASS`: data faker dan lingkungan lokal tidak memenuhi syarat UAT sah menurut `uat-plan.md` §2 dan aturan paket pilot.
