# Checklist Pra-UAT Pilot R1

Status: **LATIHAN LOKAL DENGAN DATA FAKER — BUKAN PRA-UAT STAGING**. Item bertanda `YA (LOKAL)` hanya terverifikasi di mesin pengembangan; `TIDAK` beritem staging atau peserta nyata belum ada. Satu `TIDAK` pada A–D menunda UAT. `BL-006` tetap **REOPENED**.

## A. Lingkungan staging

| # | Item | Owner | Bukti | Status |
|---:|---|---|---|---|
| A1 | `compose.prod.yml` berjalan di host staging terpisah | DevOps | Tidak ada staging | `TIDAK` |
| A2 | Caddy TLS 1.2 atau lebih aktif | DevOps | Tidak ada staging | `TIDAK` |
| A3 | `/healthz` mengembalikan 200 | DevOps | k6 lokal 1501/1501 check PASS | `YA (LOKAL)` |
| A4 | `/readyz` mengembalikan 200 dan statistik pool | DevOps | implementasi ada; staging belum | `TIDAK` |
| A5 | Host tenant pilot terselesaikan ke staging | DevOps | hanya `pilot.localhost` lokal | `TIDAK` |
| A6 | Branch protection aktif di `main` dan `develop` | DevOps | PR #1–#28, admin override | `YA` |

## B. Database dan migrasi

| # | Item | Owner | Bukti | Status |
|---:|---|---|---|---|
| B1 | Migrasi `000001` sampai `000011` ter-apply | DBA | testcontainers menjalankan semua migrasi; CI `Migrations & Seed Idempotency` SUCCESS | `YA (LOKAL)` |
| B2 | `migrate up`, `down -all`, `up` lulus di staging | DBA | CI lokal hijau; staging belum | `TIDAK` |
| B3 | `seed.sql` dan `seed_tenant_b.sql` ter-load | DBA | CI `Migrations & Seed Idempotency` SUCCESS | `YA (LOKAL)` |
| B4 | Role `postren_app` tanpa `BYPASSRLS` dipakai `DATABASE_URL` | DBA | `docker/db/init/01-app-role.sh`, komposisi lokal | `YA (LOKAL)` |
| B5 | Role `postren_platform_admin` hanya untuk operasi teraudit | DBA | pool terpisah + rute ber-guard peran | `YA (LOKAL)` |
| B6 | Backup terenkripsi harian ke S3/R2 sudah dijalankan | DevOps | drill dump/restore lokal saja | `TIDAK` |
| B7 | Restore drill berhasil dan RPO ≤24 jam | DevOps | `GO-LIVE-LOCAL-EVIDENCE.md`, tanpa enkripsi/RPO staging | `TIDAK` |

## C. Akun dan kredensial

| # | Item | Owner | Bukti | Status |
|---:|---|---|---|---|
| C1 | Enam akun peserta sesuai register sudah dibuat | Admin Yayasan | hanya faker `FAKER-NIY-0001`–`0006` | `TIDAK` |
| C2 | Kode aktivasi sekali pakai diterbitkan per akun | Admin Yayasan | tidak ada akun nyata | `TIDAK` |
| C3 | Kode dan NIY diserahkan lewat kanal aman, bukan Git | PO | tidak ada pengiriman nyata | `TIDAK` |
| C4 | SMTP relay internal atau Mailpit berfungsi | DevOps | `LOCAL-DEV-SERVICES-EVIDENCE.md`, `MAILPIT_COUNT=1` | `YA (LOKAL)` |
| C5 | Cloudflare Turnstile test key terpasang | DevOps | dummy key lokal, `siteverify success:true`, widget di `/claim` | `YA (LOKAL)` |
| C6 | Bucket S3/MinIO dengan pola `{foundation_id}/{category}/{uuid}` | DevOps | `S3-STORAGE-EVIDENCE.md`, unggah/unduh lokal 200 | `YA (LOKAL)` |
| C7 | Peserta sudah mengganti password saat login pertama | peserta | tidak ada peserta nyata | `TIDAK` |

BL-004 tetap OPEN bila C4, C5, atau C6 belum terpenuhi **pada staging**.

## D. Browser, perangkat, dan aksesibilitas

| # | Item | Owner | Bukti | Status |
|---:|---|---|---|---|
| D1 | Chrome stabil tersedia | QA | E2E lokal Chromium PASS | `YA (LOKAL)` |
| D2 | Firefox stabil tersedia | QA | E2E lokal Firefox PASS | `YA (LOKAL)` |
| D3 | Safari iOS dan macOS tersedia untuk UAT manual | QA | WebKit Playwright bukan Safari asli | `TIDAK` |
| D4 | Microsoft Edge tersedia | QA | E2E lokal Edge PASS | `YA (LOKAL)` |
| D5 | Viewport 375 px, 768 px, 1440 px diuji | QA | `E2E-RUN-EVIDENCE-R1.md` | `YA (LOKAL)` |
| D6 | Zoom 200% tanpa horizontal overflow | QA | `E2E-RUN-EVIDENCE-R1.md` | `YA (LOKAL)` |
| D7 | Navigasi keyboard Tab, Enter, Space, Escape | QA | bukti browser lokal | `YA (LOKAL)` |
| D8 | Focus ring terlihat dengan `--ring` 100% | QA | bukti browser lokal | `YA (LOKAL)` |
| D9 | Kontras teks 4.5:1 dan komponen 3:1 | QA | `go test ./tests/a11y/...` hijau | `YA (LOKAL)` |
| D10 | State empty, loading, error di setiap layar data | QA | E2E lokal sebagian; belum menyeluruh | `TIDAK` |

## E. Privasi dan kepatuhan

| # | Item | Owner | Bukti | Status |
|---:|---|---|---|---|
| E1 | Persetujuan penggunaan data uji dan screenshot | PO | tidak ada surat pilot nyata | `TIDAK` |
| E2 | Tidak ada NIK, KK, password, atau email asli di repo | QA | gitleaks CI SUCCESS | `YA` |
| E3 | Privacy notice tampil di alur klaim | QA | implementasi & test lokal | `YA (LOKAL)` |
| E4 | Consent opsional bisa ditolak | QA | test integrasi consent | `YA (LOKAL)` |
| E5 | Prosedur anonimisasi dan ekspor diuji | DBA | test integrasi `ConsentService` | `YA (LOKAL)` |
| E6 | SOP insiden 3×24 jam Pasal 46 UU PDP | PO | `runbook.md` | `YA` |

## F. Operasi dan pengujian otomatis

| # | Item | Owner | Bukti | Status |
|---:|---|---|---|---|
| F1 | CI 4 hard gate hijau pada commit yang di-UAT | DevOps | PR #28 `main` 4/4 SUCCESS | `YA (LOKAL)` |
| F2 | `go test -race` dan coverage gate hijau | QA | `go test ./...` hijau; `-race`/gate belum diverifikasi ulang | `TIDAK` |
| F3 | E2E Playwright lulus di 4 project terhadap staging | QA | bukti lokal, bukan staging | `TIDAK` |
| F4 | k6 200 CCU, 50 RPS, p95 <300 ms | DevOps | `GO-LIVE-LOCAL-EVIDENCE.md`: 50 RPS, p95 1.27 ms, bukan 200 CCU nyata | `TIDAK` |
| F5 | Prosedur rollback rilis terverifikasi | DevOps | belum ada drill | `TIDAK` |

## G. Keputusan mulai UAT

| Kriteria | Status |
|---|---|
| Bagian A sampai D seluruhnya `YA` | `TIDAK` |
| Bagian E seluruhnya `YA` | `TIDAK` |
| Bagian F1 dan F2 `YA`, F3 boleh menyusul dengan catatan PO | `TIDAK` |
| BL-006 berstatus RESOLVED | `TIDAK` — masih REOPENED |
| Jadwal UAT disepakati PIC yayasan | `TIDAK` — data faker |

UAT **tidak dimulai**. Latihan faker hanya menyiapkan artefak dan membuktikan jalur teknis lokal; tidak menggantikan peserta, staging, atau perangkat nyata.
