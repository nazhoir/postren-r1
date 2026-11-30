# Checklist Pra-UAT Pilot R1

Status: **TEMPLATE**. Checklist ini dijalankan sebelum peserta pertama masuk ke staging. Owner dan bukti wajib diisi. Satu item `TIDAK` pada bagian A sampai D menunda UAT.

## A. Lingkungan staging

| # | Item | Owner | Bukti | Status |
|---:|---|---|---|---|
| A1 | `compose.prod.yml` berjalan di host staging terpisah | `[TBD, DevOps]` | `[TBD, output docker ps]` | `[TBD]` |
| A2 | Caddy TLS 1.2 atau lebih aktif | `[TBD, DevOps]` | `[TBD, hasil ssltest]` | `[TBD]` |
| A3 | `/healthz` mengembalikan 200 | `[TBD, DevOps]` | `[TBD, curl]` | `[TBD]` |
| A4 | `/readyz` mengembalikan 200 dan menampilkan statistik pool | `[TBD, DevOps]` | `[TBD, curl]` | `[TBD]` |
| A5 | Host tenant `pilot.example` terselesaikan ke staging | `[TBD, DevOps]` | `[TBD, DNS lookup]` | `[TBD]` |
| A6 | Branch protection aktif di `main` dan `develop` | `[TBD, DevOps]` | `[TBD, output gh api]` | `[TBD]` |

## B. Database dan migrasi

| # | Item | Owner | Bukti | Status |
|---:|---|---|---|---|
| B1 | Migrasi `000001` sampai `000010` ter-apply | `[TBD, DBA]` | `[TBD, query schema_migrations]` | `[TBD]` |
| B2 | `migrate up`, `down -all`, `up` lulus di staging | `[TBD, DBA]` | `[TBD, log perintah]` | `[TBD]` |
| B3 | `seed.sql` dan `seed_tenant_b.sql` ter-load sesuai kebutuhan uji | `[TBD, DBA]` | `[TBD, log psql]` | `[TBD]` |
| B4 | Role `postren_app` tanpa `BYPASSRLS` dipakai `DATABASE_URL` | `[TBD, DBA]` | `[TBD, query pg_roles]` | `[TBD]` |
| B5 | Role `postren_platform_admin` hanya untuk operasi teraudit | `[TBD, DBA]` | `[TBD, konfigurasi env]` | `[TBD]` |
| B6 | Backup terenkripsi harian ke S3 atau R2 sudah dijalankan sekali | `[TBD, DevOps]` | `[TBD, log backup]` | `[TBD]` |
| B7 | Restore drill berhasil dan RPO tidak lebih dari 24 jam | `[TBD, DevOps]` | `[TBD, log restore]` | `[TBD]` |

## C. Akun dan kredensial

| # | Item | Owner | Bukti | Status |
|---:|---|---|---|---|
| C1 | Enam akun peserta sesuai `personas-and-participants.md` sudah dibuat | `[TBD, Admin Yayasan]` | `[TBD, daftar NIY tanpa PII]` | `[TBD]` |
| C2 | Kode aktivasi sekali pakai diterbitkan per akun | `[TBD, Admin Yayasan]` | `[TBD, log audit]` | `[TBD]` |
| C3 | Kode dan NIY diserahkan lewat kanal aman, bukan Git | `[TBD, PO]` | `[TBD, bukti pengiriman]` | `[TBD]` |
| C4 | SMTP relay internal atau Mailpit berfungsi | `[TBD, DevOps]` | `[TBD, email uji]` | `[TBD]` |
| C5 | Cloudflare Turnstile test key terpasang | `[TBD, DevOps]` | `[TBD, screenshot widget]` | `[TBD]` |
| C6 | Bucket S3 atau MinIO tersedia dengan pola `{foundation_id}/{category}/{uuid}` | `[TBD, DevOps]` | `[TBD, object uji]` | `[TBD]` |
| C7 | Peserta sudah mengganti password sementara saat login pertama | `[TBD, peserta]` | `[TBD, log audit]` | `[TBD]` |

BL-004 tetap OPEN bila C4, C5, atau C6 belum terpenuhi.

## D. Browser, perangkat, dan aksesibilitas

| # | Item | Owner | Bukti | Status |
|---:|---|---|---|---|
| D1 | Chrome versi stabil terbaru tersedia | `[TBD, QA]` | `[TBD, versi browser]` | `[TBD]` |
| D2 | Firefox versi stabil terbaru tersedia | `[TBD, QA]` | `[TBD, versi browser]` | `[TBD]` |
| D3 | Safari iOS dan macOS tersedia untuk UAT manual | `[TBD, QA]` | `[TBD, versi dan perangkat]` | `[TBD]` |
| D4 | Microsoft Edge tersedia | `[TBD, QA]` | `[TBD, versi browser]` | `[TBD]` |
| D5 | Viewport 375 px, 768 px, dan 1440 px diuji | `[TBD, QA]` | `[TBD, screenshot]` | `[TBD]` |
| D6 | Zoom 200% tanpa horizontal overflow | `[TBD, QA]` | `[TBD, screenshot]` | `[TBD]` |
| D7 | Navigasi keyboard Tab, Enter, Space, Escape berfungsi | `[TBD, QA]` | `[TBD, rekaman]` | `[TBD]` |
| D8 | Focus ring terlihat dengan `--ring` 100% opacity | `[TBD, QA]` | `[TBD, screenshot fokus]` | `[TBD]` |
| D9 | Kontras teks minimal 4.5:1 dan komponen 3:1 | `[TBD, QA]` | `[TBD, hasil a11y audit]` | `[TBD]` |
| D10 | State empty, loading, error tersedia di setiap layar data | `[TBD, QA]` | `[TBD, screenshot]` | `[TBD]` |

Playwright `msedge` memakai Edge sistem. WebKit Playwright bukan Safari asli, jadi D3 tetap wajib dicek manual.

## E. Privasi dan kepatuhan

| # | Item | Owner | Bukti | Status |
|---:|---|---|---|---|
| E1 | Persetujuan penggunaan data uji dan screenshot ada | `[TBD, PO]` | `[TBD, surat pilot]` | `[TBD]` |
| E2 | Tidak ada NIK, KK, password, atau email asli di repositori | `[TBD, QA]` | `[TBD, hasil gitleaks]` | `[TBD]` |
| E3 | Privacy notice tampil di alur klaim | `[TBD, QA]` | `[TBD, screenshot]` | `[TBD]` |
| E4 | Consent opsional bisa ditolak dan menghentikan pemrosesan | `[TBD, QA]` | `[TBD, record consent]` | `[TBD]` |
| E5 | Prosedur anonimisasi dan ekspor data sudah diuji | `[TBD, DBA]` | `[TBD, log ekspor]` | `[TBD]` |
| E6 | SOP insiden 3 kali 24 jam sesuai Pasal 46 UU PDP tersedia | `[TBD, PO]` | `[TBD, dokumen SOP]` | `[TBD]` |

## F. Operasi dan pengujian otomatis

| # | Item | Owner | Bukti | Status |
|---:|---|---|---|---|
| F1 | CI 4 hard gate hijau pada commit yang di-UAT | `[TBD, DevOps]` | `[TBD, tautan run]` | `[TBD]` |
| F2 | `go test -race` dan coverage gate hijau | `[TBD, QA]` | `[TBD, log CI]` | `[TBD]` |
| F3 | E2E Playwright lulus di 4 project terhadap staging | `[TBD, QA]` | `[TBD, laporan Playwright]` | `[TBD]` |
| F4 | Uji beban k6 200 CCU, 50 RPS, p95 kurang dari 300 ms | `[TBD, DevOps]` | `[TBD, laporan k6]` | `[TBD]` |
| F5 | Prosedur rollback rilis terverifikasi | `[TBD, DevOps]` | `[TBD, log drill]` | `[TBD]` |

F3 merupakan syarat penyelesaian `TASK-038`. Sampai selector dan rute E2E diselaraskan, item ini belum boleh ditandai `YA`.

## G. Keputusan mulai UAT

| Kriteria | Status |
|---|---|
| Bagian A sampai D seluruhnya `YA` | `[TBD]` |
| Bagian E seluruhnya `YA` | `[TBD]` |
| Bagian F1 dan F2 `YA`, F3 boleh menyusul dengan catatan PO | `[TBD]` |
| BL-006 berstatus RESOLVED | `[TBD]` |
| Jadwal UAT disepakati PIC yayasan | `[TBD]` |

Jika baris pertama atau kedua berstatus `TIDAK`, UAT **tidak dimulai**.
