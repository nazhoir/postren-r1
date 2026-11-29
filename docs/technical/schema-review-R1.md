# Review Skema R1 — Postren

Document ID: SCHEMA-REVIEW-R1
Terkait: TASK-006 · ERD-001 · ADR-007 · ADR-011 · PL-011/018/026
Tanggal: 29 November 2026
Reviewer: user (DBA, ditunjuk 29 Nov 2026)
Status: SIGNED / APPROVED — 29 Nov 2026 (menutup BL-001)

Dokumen ini berisi desain skema logis untuk disetujui, bukan DDL. Tidak ada tipe kolom, index, partisi, atau migration SQL di sini; keputusan tersebut menjadi open question untuk reviewer.

Catatan PL-043/PL-044 (29 Nov 2026): nama entity pada tabel di bawah tetap memakai bahasa Indonesia sebagai rujukan logis. Nama fisik tabel/kolom di `migrations/` dan identifier kode memakai bahasa Inggris, dengan `jurusan` → `major` dan GUC `app.foundation_id`. Skema auth kini berbentuk better-auth: `ORANG` → `user`, `AKUN` → `account` + `session` + `verification`. Q1–Q7 tidak berubah.

## 1. Daftar entity R1

| Entity | Tenant-scoped | Relasi | Constraint logis |
|---|---|---|---|
| YAYASAN | induk tenant | memiliki LEMBAGA, ORANG, JABATAN, TA, API_TOKEN, OUTBOX_EVENT | Nama unik, subdomain unik |
| LEMBAGA | ya (`yayasan_id`) | milik YAYASAN; memiliki ROMBEL, MAPEL, JURUSAN | Satu jenjang per lembaga |
| ORANG | ya (`yayasan_id`) | milik YAYASAN; memiliki AKUN, PENEMPATAN, CONSENT | NIY unik per yayasan; NIK/KK tidak tampil mentah |
| AKUN | ya (`yayasan_id`) | satu per ORANG | username = NIY; status klaim; lockout; 2FA opsional |
| JABATAN | ya (`yayasan_id`) | hierarki induk; dipakai PENEMPATAN | Hak diwariskan; deny-overrides; multi-jabatan deterministik |
| PENEMPATAN | ya (`yayasan_id`) | ORANG → LEMBAGA + JABATAN | Periode berlaku; penempatan aktif deterministik |
| CONSENT | ya (`yayasan_id`) | ORANG → tujuan pemrosesan | Consent atau penolakan tercatat sebelum data anak diproses; pencabutan menghentikan pemrosesan |
| TA (Tahun Ajaran) | ya (`yayasan_id`) | milik LEMBAGA | Satu TA aktif per lembaga |
| ROMBEL | ya (`yayasan_id`) | milik LEMBAGA | Kapasitas tidak terlampaui; wali kelas |
| MAPEL | ya (`yayasan_id`) | milik LEMBAGA | KKM dan bobot tervalidasi |
| JURUSAN | ya (`yayasan_id`) | milik LEMBAGA | Opsional; kuota; satu siswa satu jurusan per lembaga |
| AUDIT_LOG | ya (`yayasan_id`) | actor dari AKUN | Actor, waktu, alasan, before/after ringkas; append-only |
| API_TOKEN | ya (`yayasan_id`) | milik YAYASAN | Dapat dicabut; expiry; rotasi; tidak ada `yayasan_id` dari body klien |
| OUTBOX_EVENT | ya (`yayasan_id`) | milik YAYASAN | Dibuat dalam transaksi yang sama dengan mutasi; retry tercatat |

Catatan: YAYASAN adalah root tenant. Semua entity lain di atas tenant-scoped dan wajib memiliki `yayasan_id` sesuai ADR-011. RLS menjadi pertahanan kedua setelah resolver dari konteks request.

## 2. Agenda review (S1 H1–H3, timebox 2 jam/hari)

| Hari | Agenda | Hasil yang diharapkan |
|---|---|---|
| H1 | Daftar 14 entity, kardinalitas, flag tenant-scoped | Daftar entity disepakati atau dikoreksi |
| H2 | Constraint logis, relasi lintas domain, aturan isolasi | Constraint logis disetujui; RLS vs resolver disepakati |
| H3 | Open question (partisi, index, retensi, soft delete), sign-off | Jawaban/open question tercatat; tanda tangan |

Jadwal ini tercatat di `../08-development-tracking/sprint-progress.md`.

## 3. Keputusan Open Question Reviewer (Terkunci 29 Nov 2026)

| # | Topik | Keputusan Terkunci | Dampak |
|---|---|---|---|
| Q1 | Partisi tenant | Shared schema + PostgreSQL RLS tanpa partisi tabel di R1 (skala pilot < 5 yayasan, < 5.000 siswa) | Strategi storage fisik R1 terkunci |
| Q2 | Index | Index wajib pada `(yayasan_id)`, `(yayasan_id, niy)`, `subdomain` unik, `(yayasan_id, status, created_at)` untuk `OUTBOX_EVENT` | Input DDL DBA via `golang-migrate` |
| Q3 | Retensi | `AUDIT_LOG`: 5 tahun; `OUTBOX_EVENT`: 30 hari (sukses) / 90 hari (dead-letter); `CONSENT`: selama akun aktif + 5 tahun | Mengunci TASK-016 |
| Q4 | Soft delete | `AUDIT_LOG`, `OUTBOX_EVENT`, dan mutasi keuangan = append-only; master entity (`ORANG`, `LEMBAGA`, `ROMBEL`, dll.) = soft-delete (`deleted_at`) + mekanisme anonymize/hapus UU PDP | Mengunci query dan riwayat PDP |
| Q5 | Volume | Pilot R1: < 5 yayasan, < 5.000 siswa aktif (1–2 tahun pertama) | Baseline index/kapasitas awal |
| Q6 | Kunci primer | UUIDv7 (time-sortable, opaque, aman untuk multi-tenant & URL) | Input DDL DBA |
| Q7 | Enkripsi | Field NIK/KK dienkripsi di layer aplikasi memakai AES-256-GCM + blind index HMAC untuk lookup | Mengunci implementasi TASK-015 |

## 4. Sign-off

| Peran | Nama | Tanggal | Tanda tangan |
|---|---|---|---|
| DBA reviewer | user | 29 November 2026 | Approved via grilling session |
| Database Engineer | AI / Engineering | 29 November 2026 | Ready for `golang-migrate` DDL |

Tanda tangan DBA terpenuhi (29 Nov 2026); `BL-001` ditutup sehingga TASK-007, TASK-008, TASK-011–013, TASK-034–035, dan TASK-037 dapat diproses sesuai dependensi.
