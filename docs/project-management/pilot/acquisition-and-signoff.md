# Akuisisi Pilot dan Sign-Off Go / No-Go R1

Status: **TEMPLATE**. Gunakan bersama `pilot-profile.md`, `personas-and-participants.md`, `coverage-matrix.md`, dan `preflight-checklist.md`. Dokumen induk: `uat-plan.md` §6 dan §7.

## 1. Tracker akuisisi BL-006

| # | Langkah | Owner | Target | Bukti | Status |
|---:|---|---|---|---|---|
| 1 | PO menyusun daftar calon yayasan | `[TBD, PO]` | `[TBD]` | `[TBD, daftar internal]` | `[TBD]` |
| 2 | PO mengirim undangan pilot memakai template `pilot-profile.md` §5 | `[TBD, PO]` | `[TBD]` | `[TBD, email terkirim]` | `[TBD]` |
| 3 | Calon yayasan mengirim konfirmasi tertulis | `[TBD, PIC]` | `[TBD]` | `[TBD, surat atau email]` | `[TBD]` |
| 4 | PO memverifikasi skala `PL-036` | `[TBD, PO]` | `[TBD]` | `[TBD, data yayasan]` | `[TBD]` |
| 5 | PO mengumpulkan daftar 6 peserta minimal | `[TBD, PO]` | `[TBD]` | `[TBD, register peserta]` | `[TBD]` |
| 6 | PO menyepakati jadwal UAT dengan PIC | `[TBD, PO]` | `[TBD]` | `[TBD, notulen]` | `[TBD]` |
| 7 | Saya mengisi `uat-plan.md` §2 dan menutup BL-006 dengan bukti | `[TBD, Orchestrator]` | `[TBD]` | `[TBD, commit]` | `[TBD]` |

BL-006 baru boleh berstatus RESOLVED setelah langkah 3, 4, 5, dan 6 memiliki bukti nyata.

## 2. Jadwal UAT, isi setelah komitmen tertulis

| Tahap | Target waktu | Keluaran | Owner | Status |
|---|---|---|---|---|
| Persiapan staging dan seed pilot | `[TBD, H-3]` | Staging hijau, akun dan kode aktivasi siap | `[TBD, DevOps]` | `[TBD]` |
| Orientasi peserta 60 menit | `[TBD, H-1]` | Demo alur login dan klaim, pembagian akun, cara lapor temuan | `[TBD, QA]` | `[TBD]` |
| Eksekusi UAT berbasis persona | `[TBD, Hari 1 sampai 3]` | 11 skenario manual selesai | `[TBD, peserta]` | `[TBD]` |
| Triage, perbaikan, retest | `[TBD, Hari 4 sampai 5]` | 0 defect BLOCKER atau HIGH OPEN | `[TBD, Developer]` | `[TBD]` |
| Rapat Go / No-Go | `[TBD, Hari 6]` | Tabel sign-off terisi | `[TBD, PO]` | `[TBD]` |

## 3. Risiko akuisisi

| Risiko | Dampak | Mitigasi | Owner | Status |
|---|---|---|---|---|
| Yayasan tidak bersedia memberi data nyata | BL-006 tetap OPEN, UAT tidak sah | Cari calon lain, jangan mengarang nama | `[TBD, PO]` | `[TBD]` |
| Peserta tidak tersedia sesuai jadwal | Skenario tidak bisa PASS | Siapkan peserta cadangan per persona | `[TBD, PO]` | `[TBD]` |
| Kredensial staging belum siap, BL-004 | Klaim, email, Turnstile, storage gagal diuji | Selesaikan C4 sampai C6 di `preflight-checklist.md` | `[TBD, DevOps]` | `[TBD]` |
| E2E belum lulus, TASK-038 | UAT dan Go / No-Go tertunda | Selaraskan selector dan rute spec, jalankan terhadap staging | `[TBD, QA]` | `[TBD]` |
| Data PII peserta masuk ke Git | Pelanggaran UU PDP | Simpan di luar repo, jalankan gitleaks | `[TBD, QA]` | `[TBD]` |
| Yayasan memiliki lebih dari 2 lembaga atau 500 siswa | Menyimpang dari `PL-036` | Kembali ke PO untuk keputusan scope | `[TBD, PO]` | `[TBD]` |

## 4. Form lapor temuan, salinan kosong

Salinan dari `uat-plan.md` §6.1. Isi satu form per temuan.

```text
ID ticket        : UAT-[TBD]
Tanggal / jam    : [TBD]
Nama / persona   : [TBD, Admin Yayasan | Staf/TU | Guru | Wali]
Skenario (ID)    : [TBD, UAT-ADM-01 s.d. UAT-WLI-02]
Lingkungan       : [TBD, staging / commit / tag, browser + OS + viewport]
Langkah repro    : 1. [TBD]  2. [TBD]  3. [TBD]
Expected         : [TBD]
Actual           : [TBD]
request_id       : [TBD, dari pesan UI atau header X-Request-ID]
Bukti            : [TBD, path screenshot atau log]
Severity         : [TBD, BLOCKER | HIGH | MEDIUM | LOW]
Status           : OPEN
PIC / due date   : [TBD]
```

## 5. Register temuan

| ID | Skenario | Severity | Status | PIC | PR perbaikan | Test regresi | Retest oleh |
|---|---|---|---|---|---|---|---|
| `[TBD]` | `[TBD]` | `[TBD]` | OPEN | `[TBD]` | `[TBD]` | `[TBD]` | `[TBD]` |

Aturan: temuan BLOCKER atau HIGH wajib masuk `blocker-log.md` dan ditutup sebelum rapat Go / No-Go. Status `VERIFIED` hanya setelah pelapor mengonfirmasi.

## 6. Kriteria Go / No-Go, salinan ringkas

| # | Kriteria | Status | Bukti |
|---:|---|---|---|
| 1 | BL-006 CLOSED dan 11 skenario manual PASS atau VERIFIED | `[TBD]` | `[TBD]` |
| 2 | 0 defect BLOCKER atau HIGH OPEN | `[TBD]` | `[TBD]` |
| 3 | CI 4 hard gate hijau, coverage ≥60% total dan ≥80% domain atau application | `[TBD]` | `[TBD]` |
| 4 | E2E Playwright hijau di Chrome, Firefox, WebKit, dan Edge | `[TBD]` | `[TBD]` |
| 5 | k6 200 CCU, 50 RPS, p95 kurang dari 300 ms | `[TBD]` | `[TBD]` |
| 6 | Backup dan restore drill lulus, RPO tidak lebih dari 24 jam | `[TBD]` | `[TBD]` |
| 7 | Branch protection aktif dan rollback rilis terverifikasi | `[TBD]` | `[TBD]` |

## 7. Tabel keputusan akhir

| Peran | Nama | Keputusan, GO / NO-GO / CONDITIONAL | Tanggal | Catatan dan tanda tangan |
|---|---|---|---|---|
| Product Owner / Project Sponsor | `[TBD]` | `[PENDING]` | `[TBD]` | `[TBD]` |
| PIC Yayasan Pilot | `[TBD]` | `[PENDING]` | `[TBD]` | `[TBD]` |
| Developer / Tech Lead | `[TBD]` | `[PENDING]` | `[TBD]` | `[TBD]` |
| Human Reviewer / QA Lead | `[TBD]` | `[PENDING]` | `[TBD]` | `[TBD]` |
| DBA / Security Reviewer | `[TBD]` | `[PENDING]` | `[TBD]` | `[TBD]` |

Tabel ini **tidak boleh diisi sebelum** kriteria 1 sampai 7 selesai. Mengisi `GO` lebih awal adalah klaim palsu.

## 8. Ringkasan status paket

| Artefak | Status |
|---|---|
| `pilot-profile.md` | TEMPLATE, belum terisi |
| `personas-and-participants.md` | TEMPLATE, belum terisi |
| `coverage-matrix.md` | TEMPLATE, belum dieksekusi |
| `preflight-checklist.md` | TEMPLATE, belum diverifikasi |
| `acquisition-and-signoff.md` | TEMPLATE, akuisisi belum dimulai |
| `BL-006` di `blocker-log.md` | REOPENED |
