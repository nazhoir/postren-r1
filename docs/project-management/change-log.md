# Change Log — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0
Tanggal: 29 November 2026
Status: Approved — 29 November 2026 (lihat `docs/approval/phase-5-approval.md`)

| ID | Dokumen | Perubahan | Alasan | Status |
|---|---|---|---|---|
| CH-001 | 1 PRD.md | F-5.28 → F-28.1/F-28.3 | Kode tidak ada | APPROVED |
| CH-002 | 1 PRD.md | Urutan pembayaran sebelum status diterima di UC-01 dicatat | Kontradiksi alur | APPROVED |
| CH-003 | 1 PRD.md | F-22 ditetapkan R6 | R4/R6 conflict | APPROVED |
| CH-004 | 1 PRD.md | Prediktif R7, Fase 4 dihapus | Kontradiksi roadmap | APPROVED |
| CH-005 | 1 PRD.md | Definisi "aturan paling aman" → deny-overrides + narrowest scope | AC tidak teruji | APPROVED |
| CH-006 | 1 PRD.md | Denda berhenti di batas maksimal | Sengketa tagihan | APPROVED |
| CH-007 | 1 PRD.md | Portal Wali dihapus dari MVP, F-10.2 tambah status PPDB | Konflik rilis dan janji tujuan | APPROVED |
| CH-008 | 1 PRD.md | Kartu R2 dengan catatan backend R5 | Ekspektasi pilot | APPROVED |
| CH-009 | 3 User Persona.md | Status hypothetical + 13 persona + KPI + ownership F-code | Temuan CRITICAL/HIGH reviewer | APPROVED |
| CH-010 | 1 BRD.md | KPI PDP dan KPI terhitung, KPI baru, predictive scope | Temuan CRITICAL/HIGH reviewer | APPROVED |
| CH-011 | 2 Product Vision.md | Beachhead hypothetical, highlight KPI bukan KPI kanonik, kartu R2/R5 | Temuan HIGH reviewer | APPROVED |
| CH-012 | 3 Use Case.md | Consent lebih dulu, tarif 0, remap UC, UC-11…UC-14 | Temuan HIGH reviewer | APPROVED |
| CH-013 | 4 Acceptance Criteria.md | AC keamanan, tarif 0, reverse matrix 300 F-code | Temuan CRITICAL/HIGH reviewer | APPROVED |
| CH-014 | Semua dokumen | Header standar ditambahkan | Dokumentasi sesuai master prompt | APPROVED |
| CH-015 | docs/project-management, docs/approval | Folder dan file pendukung dibuat | Keputusan D-004, D-005 | APPROVED |
| CH-016 | docs/design | DESIGN, IA, User Flow, Screen Inventory, Wireframe, UI spec dibuat | Phase 3 disetujui | APPROVED |
| CH-017 | docs/design/prototype | 12 layar HTML + CSS + JS dibuat dan dirender di browser | Prototype Phase 3 | APPROVED |
| CH-018 | styles.css, app.js | Dark link, focus, form submit, Menu, state, role nav diperbaiki | Temuan CRITICAL/HIGH reviewer Phase 3 | APPROVED |
| CH-019 | DESIGN.md, UI spec, Screen Inventory | Token, bukti kontras, AC column, pemetaan UC diperbaiki | Temuan reviewer Phase 3 | APPROVED |
| CH-020 | docs/technical | SRS, arsitektur, ERD, API doc, OpenAPI, ADR, drawio dibuat | Phase 4 disetujui dan selesai 28 Nov 2026 | APPROVED |
| CH-021 | Software-Architecture.md, architecture.drawio | Dependency rule dibalik, TenantResolver ke adapter, edge SMTP/webhook ditambah | Temuan CRITICAL/HIGH reviewer Phase 4 | APPROVED |
| CH-022 | openapi.yaml, API-Documentation.md | 13 operasi (12 path), tenant binding, token flow, error contract, security | Temuan CRITICAL/HIGH reviewer Phase 4 | APPROVED |
| CH-023 | SRS.md | NFR terukur, matrix per F-code, sumber draft, R-27 diganti | Temuan HIGH reviewer Phase 4 | APPROVED |
| CH-024 | adr.md | ADR-011/012, Status per ADR, Document ID ADR-COLLECTION-001 | Temuan HIGH reviewer Phase 4 | APPROVED |
| CH-025 | docs/approval/phase-4-approval.md | Approval record Phase 4 dibuat dan disetujui | Gate 4 APPROVED 28 Nov 2026 | APPROVED |
| CH-026 | go.mod, Dockerfile, Software-Architecture.md | Go 1.26 → 1.27.4 | Keputusan D-043 | APPROVED |
| CH-027 | 1 BRD.md, 3 User Persona.md, 1 PRD.md | Android/iOS ditandai deferred | Keputusan D-044 | APPROVED |
| CH-028 | phase-4-approval.md, decision-log.md, change-log.md | "13 path" → 12 path / 13 operasi | Keputusan D-045 | APPROVED |
| CH-029 | User-Flow.md, Wireframe-Specification.md | Baris prototype stale → pointer + R-16 | Keputusan D-046 | APPROVED |
| CH-030 | 21 dokumen | Status Draft → Approved 28 Nov 2026 + pointer phase | Keputusan D-047 | APPROVED |
| CH-031 | User-Flow.md, 4 Acceptance Criteria.md, BRD, Use Case, SRS | BOM dihapus; tautan → `%20` | Keputusan D-048 | APPROVED |
| CH-032 | decision-log.md, change-log.md, risk-register.md | Fakta PM log diperbarui; open item tetap | Keputusan D-049 | APPROVED |
| CH-033 | 25 dokumen | Header produk → Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan | Keputusan D-050 | APPROVED |
| CH-034 | `docs/technical/*`, `docs/design/*`, `docs/07-*`, `docs/08-*` | Stack Fiber v3 + `pgx/v5` + `golang-migrate`, DBA sign-off `schema-review-R1.md` (`BL-001` RESOLVED), `DESIGN.md` v1.1 OKLCH tanpa bottom nav, standar bahasa Inggris + GUC `app.foundation_id` | Keputusan D-051, D-052, PL-034..PL-049 | APPROVED |
| CH-035 | Seluruh `docs/project-management/`, `docs/approval/`, `docs/07-development-planning/`, `docs/08-development-tracking/` (dan sinkronisasi Tahap 1) | **Remediation Re-baseline (`Q1–Q14` / `D-053`–`D-066` / `PL-050`–`PL-063`)**: sinkronisasi `PL-035`–`PL-049` (dengan `PL-047` reserved); pembuatan `phase-5-approval.md` & addendum supersesi `phase-1..4-approval.md`; penyesuaian planning ke model **1 dev + AI-assisted + human reviewer**; re-baseline `openapi.yaml` SSOT **18 operasi** & GUC `app.foundation_id`; downgrade jujur 12+ task dengan TODO/gap di `task-status.md` + pembersihan mojibake UTF-8; sinkronisasi `sprint-progress.md` & urutan kronologis `08-development-tracking/change-log.md`; reopen `BL-006` (pilot nyata) & jaga `BL-003` OPEN (branch protection Q12); penulisan ulang `uat-plan.md` (persona live `templ`), `test-strategy.md` (k6/SAST/DAST/backup drill/4 browser/US-11-05 ke R2), dan `git-policy.md` (Trivy/gosec/gitleaks/coverage/clean repo) | Audit menyeluruh & persetujuan rencana remediasi `postren-remediation-plan.md` (29 November 2026) | APPROVED |
