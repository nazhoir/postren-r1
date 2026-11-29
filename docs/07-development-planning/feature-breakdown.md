# Feature Breakdown — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Remediasi `Q1–Q14` · 29 November 2026)

| ID | Feature | Epic | Target Rilis | Story / F-code | Acceptance Criteria | Prioritas | Status Gap / Catatan |
|---|---|---|---|---|---|---|---|
| FEAT-001 | Tenant yayasan & multi-lembaga | EPIC-01 | R1 | `US-01-01`; `F-1.1` | `AC-01-01-01` | P0 | `F-1.4` Deferred (`PL-028`) |
| FEAT-002 | 5 peran dasar + jabatan hierarki + `position_permission` deny-overrides (`Q5`) | EPIC-01 | R1 | `US-01-01/03`; `F-2.7–2.9`, `13.8` | `AC-01-01-02`, `AC-01-03-01/01b` | P0 | Skema `position_permission` masuk `000010+` (`TASK-050`) |
| FEAT-003 | UU PDP 2 dasar hukum, hak subjek, `Anonymize` & retensi (`Q4`) | EPIC-01 | R1 | `US-01-03`; `F-13.9/13.10` | `AC-01-03-02/04/05/08/09` | P0 | Penyelarasan 2 dasar hukum & SOP insiden 3×24 jam (`TASK-051`) |
| FEAT-004 | Isolasi tenant (`app.foundation_id`), lockout, backup S3/R2 & CI hard-gate (`Q9/11/12`) | EPIC-00 | R1 | `US-01-03`; `F-17.6`, `13.1` | `AC-01-03-03/06/07` | P0 | Isolasi 100× DONE (`TASK-037`); CI/prod hardening di `TASK-052` |
| FEAT-005 | NIY otomatis + klaim akun (kode aktivasi/OTP + NIK/DOB + Turnstile, `Q6`) | EPIC-11 | R1 | `US-11-04`; `F-18.1–18.24` | `AC-11-04-01/02` | P0 | Vendor R1 dipilih (`PL-039`: SMTP + Turnstile); implementasi di `TASK-046/027` |
| FEAT-006 | Data orang + relasi keluarga many-to-many + riwayat pendidikan | EPIC-11 | R1 | `US-11-06`; `F-4.6–4.12`, `19.x` | `AC-11-06-02` | P0 | `F-4.1` Deferred (`PL-028`); relasi keluarga di `TASK-047` + `000010+` |
| FEAT-007 | Master jenjang/rombel/mapel/jurusan/TA | EPIC-02 | R1 | `F-3.1` (inti R1) | Teruji di `TASK-017` | P0 | `F-3.2–3.9` Deferred (`PL-028`); pendaftaran jurusan di `000010+` |
| FEAT-008 | Absensi multi-lembaga (R1) + antrean offline PWA (`US-11-05` pindah ke **R2**, `Q3`/`Q10`) | EPIC-11 | R1 (online) / R2 (offline) | `US-11-06` (`F-8.1–8.7`) R1; `US-11-05` (`F-21.1–21.9`) R2 | `AC-11-06-01` (R1); `AC-11-05-01/02` (R2) | P0 (R1) / P2 (R2) | Offline `US-11-05` tidak menjadi gate pilot R1 |
| FEAT-009 | Penempatan tugas pegawai dasar | EPIC-08 | R4 | `F-20.1` | — | P2 | `F-20.1` berstatus **Deferred** (`PL-028`); masuk R4 (`WS-04`), bukan komitmen R1 |
| FEAT-010 | UI web `templ` live (`SCR-01–03` R1) + state + WCAG 2.1 AA OKLCH tanpa bottom nav (`Q13`) | EPIC-00 | R1 | `DESIGN.md` v1.1, `SCR-01–03` | 4 browser, WCAG 2.1 AA, ≥44 px | P0 | 12 prototype HTML statis diarsipkan; perbaikan OKLCH & live UI di `TASK-053/027/029/030` |
| FEAT-011 | Input nilai dasar, rapor & baseline KPI | EPIC-02 | **R2** | `US-02-01/03`; `F-5.3`, `6.5` | `AC-02-01-01`, `AC-02-03-01` | P2 | **Bukan komitmen R1 (`Q1`)**; tabel beta `grade` (`000007`) & agregat KPI dibekukan pasca-audit `TASK-050` |
| FEAT-012 | Tagihan & kuitansi manual | EPIC-04 | R3 | `F-9.1/9.2` | — | P2 | `F-9.1/9.2` Deferred (`PL-028`); `payment_ledger` (`TASK-049`) & `invoice` (`000004`) dibekukan (`Q1`) |
| FEAT-013 | PPDB 2 tahap bayar (`Q7`), `F-23.3` impor nilai eksternal (`Q3`), `X-Link-Token` + DOB (`Q6`) | EPIC-03 | R2 | `US-03-01/02/03`; `F-23.1–23.12` | `AC-03-01/02/03-*` | P2 | Endpoint beta `ppdb` dibekukan (`Q1`); `Check-in Asrama` opsional (kamar R5) |
| FEAT-014 | RPP/jurnal + pemetaan CP/TP | EPIC-02 | R2 | `US-02-01/02`; `F-8.8/8.9`, `3.10` | `AC-02-01-02`, `AC-02-02-01` | P3 | Dibekukan selama R1 (`Q1`) |
| FEAT-015 | Cicilan, waterfall parsial, denda sebelum lunas, diskon maks 100%, refund, donasi (`Q7`) | EPIC-04 | R3 | `US-04-01/02/03` | `AC-04-*` | P3 | Dibekukan selama R1 (`Q1`) |
| FEAT-016 | Portal Wali penuh | EPIC-11 | R3 | `US-11-01`; `F-10.1–10.6` | `AC-11-01-01/02` | P3 | Dibekukan selama R1 (`Q1`) |
| FEAT-017 | Asrama izin/kunjungan/tahfidz + UKS (R2) & manajemen kamar asrama (R5, `Q7`) | EPIC-05 | R2 / R5 | `US-05-01/02/03` | `AC-05-*` | P3 | Dibekukan selama R1 (`Q1`) |
| FEAT-018 | Website/blog/agenda + siaran (`F-11.6` push+email R2; SMS R7, `Q3`) | EPIC-06 | R2 / R7 | `US-06-01/03`; `F-11.6` | `AC-06-01/03-*` | P3 | Dibekukan selama R1 (`Q1`) |
| FEAT-019 | Ekstrakurikuler/organisasi | EPIC-06 | R2 | `US-06-02` | `AC-06-02-*` | P3 | Dibekukan selama R1 (`Q1`) |
| FEAT-020 | Kartu digital QR (terbit R2, akses/uang saku R5) | EPIC-07 | R2 / R5 | `US-07-01` | `AC-07-01-*` | P3 | Dibekukan selama R1 (`Q1`) |
| FEAT-021 | Tata usaha/surat + dokumen QR bernomor | EPIC-07 | R2 / R3 | `US-07-02/03` | `AC-07-02/03-*` | P3 | Dibekukan selama R1 (`Q1`) |
| FEAT-022 | Penugasan + guru pengganti | EPIC-08 | R4 | `US-08-01` | `AC-08-01-*` | P3 | Dibekukan selama R1 (`Q1`) |
| FEAT-023 | Inventaris/perpustakaan + kasir/dompet uang saku offline over-limit piutang (`Q7`) | EPIC-08/11 | R5 | `US-08-02/03`, `11-02/03` | `AC-08-02/03-*`, `11-02/03-*` | P3 | Dibekukan selama R1 (`Q1`) |
| FEAT-024 | KPI dashboard lanjutan + report builder | EPIC-09 | R7 | `US-09-01` | `AC-09-01-*` | P3 | Baseline KPI diukur saat pilot nyata (`R-09`) |
| FEAT-025 | Prestasi/poin/sertifikat | EPIC-09 | R7 | `US-09-02` | `AC-09-02-*` | P3 | Dibekukan selama R1 (`Q1`) |
| FEAT-026 | Fondasi REST API 18 operasi SSOT & webhook (`Q8`); integrasi penuh & Dapodik (R7) | EPIC-09 | R1 (fondasi) / R7 (penuh) | `US-09-03`; `F-25.1–25.4` | `AC-09-03-*`, `openapi.yaml` 18 ops | P1 (R1) / P3 (R7) | 4 event kanonik + `POST /app/api-tokens` CSRF; `TASK-048` Dapodik deferred |
| FEAT-027 | Rekrutmen/kontrak/kinerja (R4) + penggajian `F-22` (R6) | EPIC-10 | R4 / R6 | `US-10-01/02` | `AC-10-01/02-*` | P3 | Dibekukan selama R1 (`Q1`) |
| FEAT-028 | Super Admin tenant/langganan (`postren_platform_admin` teraudit) + alumni | EPIC-10/01 | R6 | `US-01-02`, `10-03` | `AC-01-02-*`, `AC-10-03-*` | P3 | Role DB `postren_platform_admin` disiapkan di `000010+` (`Q9`) |
| FEAT-029 | QA otomatis: domain ≥80%, integrasi, kontrak 18 ops, isolasi 100×, E2E 4 browser, `k6`, backup drill | EPIC-00 | R1 | `test-strategy.md` v2.0 | DoD & CI hard-gate `Q11–Q13` | P0 | Aktif pada seluruh milestone R1 |

## Aturan Masuk Eksekusi (`Q1`)

1. Hanya feature berlabel target rilis **R1** (`FEAT-001`–`008` online, `FEAT-010`, fondasi `FEAT-026`, `FEAT-029`) yang boleh dieksekusi sampai seluruh P0 R1 dan Tahap 2 tuntas.
2. Feature berstatus `Deferred` atau target rilis `R2–R7` dibekukan; perubahan cakupan wajib persetujuan Product Owner lewat change log.
