# Skill Utilization Report — Postren Development Planning

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Terakhir diperbarui: 29 November 2026 (Catatan Supersesi `Q8` & `Q10`)

| Skill | Source | Assigned Agent | Purpose | Status |
|---|---|---|---|---|
| find-skills | Platform | Orchestrator | Discovery skill PM/scrum di project & marketplace | USED |
| grilling / grill-me | Project (`.agents/skills`) + Platform | Orchestrator | Interaktif grilling sebelum planning (sesi awal, 29 Nov & sesi remediasi `Q1–Q14`) | USED |
| golang-continuous-integration | Project | DevOps | CI/CD, quality gates, SHA-pinned Actions, Trivy/`golangci-lint`/`gosec` | READ |
| golang-documentation | Project | Orchestrator | Konvensi README/CHANGELOG | READ |
| golang-testing | Project | QA | Table-driven test, suites, coverage ≥60%/≥80% | READ |
| code-review | Project | QA / Engineer | Review diff Standards + Spec | READ |
| golang-security | Project | Security | STRIDE/DREAD threat modeling, anti-SSRF, PII | READ |
| golang-refactoring | Project | Architect | Sequencing & stacked PR | READ |
| codebase-design / clean-architecture | Project / Platform | Architect | Batas modul & struktur layer | READ |
| golang-database | Project | Database Engineer | Akses DB (`pgx/v5`), transaksi, NULL handling, migrasi (`golang-migrate`) | USED |
| golang-swagger | Project | Backend | Referensi OpenAPI 3 *(Catatan `Q8`: pendekatan code-first `swaggo/swag` disupersede oleh `openapi.yaml` OpenAPI 3.0.3 SSOT 18 operasi)* | USED (SUPERSEDED BY `Q8`) |
| golang-popular-libraries | Project | Architect / Backend | Pemilihan library inti (Fiber v3, `validator/v10`, `testify`, `testcontainers-go`, `excelize`, `Argon2id`; *Catatan `Q10`: `samber/hot` ditunda ke R2*) | USED |
| docker-compose | Project | DevOps | Compose spec sesuai ADR-006 & `compose.prod.yml` (`Q11`) | DISCOVERED |
| drawio-logical-diagrams | Project | Architect | Diagram logis | DISCOVERED |
| aj-geddes/claude-code-bmad-skills@scrum-master | Marketplace (453 installs) | Scrum Master | Sprint planning | DISCOVERED — tidak diinstal |
| WBS / Agile / Scrum / estimation / critical path skill | — | — | Tidak ada di project maupun platform yang terlihat | UNAVAILABLE |
| Jira / Linear / GitHub Projects tools | Tool catalog + MCP | Product Manager | Sync backlog (backlog tetap Markdown di `docs/07-*` & `08-*`) | UNAVAILABLE |

## Keterangan Jujur

- `find-skills` dipakai saat planning awal untuk mencari skill scrum/backlog; tidak ada skill marketplace baru yang diinstal tanpa izin user.
- Sub-agent paralel dipakai untuk sinkronisasi dokumen lintas domain pada Tahap 1 Remediasi (`Q1–Q14`) dengan batas kepemilikan file yang ketat.
- Tidak ada integrasi atau skill yang diklaim `USED` tanpa benar-benar dijalankan.
