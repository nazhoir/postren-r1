# Risk Register — Postren

Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 2.0 (Sinkronisasi Remediasi Q1–Q14)
Tanggal: 29 November 2026
Status: Active — Diselaraskan dengan `docs/07-development-planning/risk-register.md` dan `docs/08-development-tracking/blocker-log.md`

| ID | Risiko | Severity | Dampak | Mitigasi | Owner | Status | Last Reviewed |
|---|---|---|---|---|---|---|---|
| R-01 | Persona hipotetis dipakai sebagai bukti kebutuhan | HIGH | Prioritas dan desain berbasis asumsi | Penanda eksplisit di Persona/BRD; validasi wajib pada UAT pilot nyata (`BL-006` REOPENED, `uat-plan.md` v2.0) | Product Owner | OPEN | 29 Nov 2026 |
| R-02 | R2 dan R5 terlalu padat untuk 1 developer | HIGH | Keterlambatan dan penurunan kualitas | Pembekuan ekspansi R2/R3/R7 hingga R1 P0 tuntas (`Q1`); model eksekusi 1 dev + AI-assisted + human reviewer berbasis milestone & quality gate (`Q2`) | Product Owner | MITIGATED (MONITORED) | 29 Nov 2026 |
| R-03 | 110 F-code belum punya story/AC | HIGH | Cakupan tidak dapat diuji | Reverse matrix AC dengan status Deferred + owner PO; dikecualikan dari metrik kelulusan R1 (`test-strategy.md`) | QA Lead | MITIGATED | 29 Nov 2026 |
| R-04 | Konflik hak jabatan disalahartikan | MEDIUM | Cacat otorisasi (*authorization defect*) | 5 peran dasar kanonik + tabel `position_permission` (`action+scope+allow/deny`) + urutan cakupan eksplisit + deny-overrides (`Q5`) | System Analyst | MITIGATED (IN PROGRESS DB) | 29 Nov 2026 |
| R-05 | Denda melebihi batas atau berhenti tidak jelas | MEDIUM | Sengketa tagihan | Denda hanya berjalan sebelum lunas dan berhenti di cap maksimal; waterfall parsial & diskon maks 100% dikunci di `Q7` | Business Analyst | MITIGATED | 29 Nov 2026 |
| R-06 | Kartu R2 menjanjikan backend R5 | MEDIUM | Ekspektasi pilot keliru | Catatan batas R2 vs R5 di PRD `F-26.3`, Vision, dan roadmap tunggal `R1–R7` (`Q3`) | Product Manager | MITIGATED | 29 Nov 2026 |
| R-07 | Pemrosesan data anak tanpa dasar hukum / consent UU PDP | HIGH | Pelanggaran UU PDP & kebocoran PII | 2 dasar hukum UU PDP (`Q4`), enkripsi PII AES-256-GCM + HMAC per-tenant + `pii_key_version` (`Q9`), `Anonymize` penuh & SOP insiden 3×24 jam | Security Specialist | IN PROGRESS (`TASK-016/043`) | 29 Nov 2026 |
| R-08 | Token API lintas yayasan | HIGH | Kebocoran data antar-tenant | Terbukti 0 kebocoran pada 100× percobaan lintas tenant via `postren_app` RLS (`TASK-037`) + `POST /app/api-tokens` berproteksi CSRF (`Q8`) | Security Specialist | CLOSED (VERIFIED) | 29 Nov 2026 |
| R-09 | Baseline KPI belum terukur | MEDIUM | Gate tanpa bukti numerik | Endpoint KPI membaca baris Postgres nyata (`CH-EXEC-053`); baseline diukur pada pilot nyata R1/R3 sebelum target ditetapkan | Business Analyst | OPEN | 29 Nov 2026 |
| R-10 | Diagram Mermaid belum tervalidasi visual penuh | LOW | Diagram perlu penyesuaian minor | Validasi berkala saat pembaruan `User-Flow.md` & arsitektur Tahap 1 | UX/UI Designer | OPEN | 29 Nov 2026 |
| R-11 | Timeline absolut dan anggaran belum ditetapkan | MEDIUM | Penjadwalan komersial/pilot sulit | Jadwal menggunakan milestone & quality gate (`Q2`); tanggal pilot menunggu akuisisi yayasan nyata (`BL-006`) | Product Owner | OPEN | 29 Nov 2026 |
| R-12 | White-label/marketplace salah masuk R7 | LOW | Scope drift | Eksplisit di Non-Goals Vision & BRD; pembekuan R2/R3/R7 aktif (`Q1`) | Product Manager | CLOSED | 29 Nov 2026 |
| R-13 | Kontras tautan, teks, dan focus indicator gagal WCAG 2.1 AA (OKLCH light/dark) | HIGH | Pengguna keyboard & low-vision terhambat | Perbaikan token OKLCH `base-sera/mist` & uji kontras/zoom 200% langsung pada aplikasi `templ` live (`Q13`, `TASK-022/023/039`) | UX/UI Designer | IN PROGRESS | 29 Nov 2026 |
| R-14 | Kontrol prototype statis tidak mewakili aplikasi produksi | HIGH | Uji palsu pada HTML statis | 12 prototype HTML statis diarsipkan sebagai referensi historis; seluruh uji a11y/E2E/UAT dijalankan langsung pada aplikasi `templ` live (`Q13`) | UX/UI Designer | CLOSED (SUPERSEDED Q13) | 29 Nov 2026 |
| R-15 | Cabang state pada diagram Mermaid belum lengkap | MEDIUM | Cakupan state UI tidak utuh | `User-Flow.md` v1.1 menambah 19 node keputusan; kelengkapan spek layar R1 & state pattern live dituntaskan pada `Q13` | UX/UI Designer | IN PROGRESS (`TASK-021/022`) | 29 Nov 2026 |
| R-16 | Verifikasi lintas layar/browser pada UI live belum lengkap | MEDIUM | Regresi responsif/interaksi pada Safari/Edge/mobile | Click-through prototype selesai, namun target kini **aplikasi `templ` live** di Chrome, Firefox, Safari (iOS/macOS), dan Edge (`Q13`, `TASK-031/038/039`) | QA Lead | OPEN | 29 Nov 2026 |

> **Catatan Sinkronisasi**: Risiko tingkat rekayasa & delivery (`DR-01` s.d. `DR-18`) dipelihara di `docs/07-development-planning/risk-register.md`, sementara blocker aktif (`BL-003`, `BL-004`, `BL-006`) dipelihara di `docs/08-development-tracking/blocker-log.md`.
