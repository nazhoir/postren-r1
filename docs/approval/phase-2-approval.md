# Phase 2 Approval Record — Requirement Analysis

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Tanggal: 28 November 2026 (Addendum Remediasi: 29 November 2026)
Status: APPROVED — 28 November 2026
Disetujui oleh: Product Owner / Project Sponsor

## 1. Phase Summary

- **Objective**: memastikan User Stories, Use Case, dan Acceptance Criteria saling konsisten dengan PRD serta dapat diuji.
- **Dokumen**: User Stories, Use Case, Acceptance Criteria.
- **Aktivitas**: review oleh System Analyst/QA sub-agent, perbaikan temuan CRITICAL/HIGH, penambahan reverse traceability matrix.

## 2. Audit Results

- **CRITICAL ditemukan**: 2 (matrix story-indexed, "aturan paling aman" tidak terdefinisi). Keduanya diperbaiki.
- **HIGH ditemukan**: 6 (consent order, UC mapping, modul tanpa AC, tarif 0, AC keamanan, orphan prediktif). Semua diperbaiki.
- **MEDIUM/LOW**: dicatat di `docs/project-management/risk-register.md`, bukan blocker gate.

## 3. Perbaikan Utama

- **Reverse matrix**: 300 F-code unik; 190 Covered, 110 Deferred dengan owner Product Owner.
- **F-2.9**: deny-overrides, lalu cakupan paling sempit, dengan dua contoh di PRD dan AC.
- **UC-06**: consent dan retensi sebelum input data; AC-01-03-05 menolak pemrosesan tanpa consent.
- **UC-01**: cabang tarif 0 → kwitansi langsung dan lunas otomatis (AC-03-02-04).
- **UC mapping**: diperbaiki; UC-11…UC-14 ditambahkan.
- **AC keamanan**: cross-tenant API, token belum disetujui/rate limit, lockout/OTP/2FA, backup, retensi, log append-only.

> **Addendum Remediasi (29 November 2026 — Q4, Q5, Q6, Q7):**
> - **RBAC & `AC-01-03-01` (Q5)**: 5 peran dasar kanonik (`platform_admin`, `staff`, `teacher`, `guardian`, `student`) + tabel `position_permission` (`action + scope + allow/deny`), dengan urutan cakupan eksplisit **`Yayasan > Lembaga > Jurusan > Rombel > Mapel > Asrama > Toko > Self`**.
> - **UU PDP (Q4)**: membedakan dasar hukum layanan pendidikan wajib (pengakuan *privacy notice*) dari persetujuan granular (*opt-in*) untuk pemrosesan opsional; `Tolak` memblokir pemrosesan opsional.
> - **Klaim Akun & PPDB Publik (Q6)**: klaim akun mensyaratkan kode aktivasi sekali pakai dari admin (atau email OTP) + NIK/tanggal lahir + Turnstile; cek status PPDB publik mensyaratkan `X-Link-Token` ≥128-bit + verifikasi tanggal lahir; submit PPDB mensyaratkan `consent` & `captcha_token`.
> - **PPDB & Keuangan (Q7)**: 2 tahap pembayaran PPDB (`Biaya Pendaftaran` vs `Biaya Daftar Ulang`), `Check-in Asrama` opsional (kamar R5); pembayaran parsial mengikuti waterfall, denda hanya berjalan sebelum lunas, diskon maksimal 100%, serta over-limit dompet offline dicatat sebagai piutang + peringatan.

## 4. Cross-Agent Review

| Reviewer | Fokus | Status |
|---|---|---|
| System Analyst/QA sub-agent | PRD ↔ Stories ↔ UC ↔ AC | Selesai, temuan ditindaklanjuti |

## 5. Skill Utilization Report

| Sub-Agent / Peran | Skill | Purpose | Execution Status |
|---|---|---|---|
| Orchestrator | grilling | Keputusan perbaikan bertahap | USED |
| System Analyst/QA reviewer | tidak ada skill khusus requirement | Review silang manual | USED (sub-agent) |

## 6. Requirement Status

- **CONFIRMED**: 36 story, 14 use case, AC per story, matriks traceability dua arah (diperbarui dengan addendum Q4–Q7).
- **ASSUMPTION**: 110 F-code Deferred, bukan dihapus.
- **OPEN QUESTION**: validasi persona dan baseline KPI saat pilot nyata (`BL-006`).
- **CONFLICT**: tidak ada CRITICAL/HIGH tersisa.

## 7. Readiness

- **Quality gate**: PASS kriteria yang disepakati.
- **Remaining blockers**: tidak ada untuk GATE 2 (telah disetujui). Pengujian AC R1 dijalankan pada implementasi nyata dan UAT pilot (`BL-006`).
- **Approval status**: APPROVED oleh Product Owner / Project Sponsor (28 November 2026).
- **Next step**: GATE 2 selesai; rujuk `phase-5-approval.md` untuk re-baseline remediasi aktif.
