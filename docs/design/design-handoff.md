# Design Handoff Matrix — Postren

Versi: 1.1 · Tanggal: 29 November 2026 · Scope: Seluruh Layar Wajib R1 (`SCR-01`, `SCR-02`, `SCR-03`, `SCR-13`, `SCR-14`, `SCR-15`, `SCR-16`, `SCR-17`) · Status: Approved (remediasi Q13)
Sumber: `Screen-Inventory.md` v1.1, `Wireframe-Specification.md` v1.1, `UI-Design-Specification.md` v1.2, `DESIGN.md` v1.2, `state-patterns.md` v1.1, `accessibility-checklist.md` v1.1

> **Status Arsip Prototype Statis (Q13):** 12 berkas HTML di `docs/design/prototype/` telah ditetapkan sebagai **ARSIP HISTORIS (Phase 3 Baseline)** (lihat `docs/design/prototype/README.md`). Berkas-berkas tersebut dibekukan utuh semata agar `tests/a11y/prototype_test.go` tetap lulus dan **bukan** lagi rujukan implementasi UI aktif. Seluruh handoff R1 di bawah ini mengarah langsung ke layar `templ` hidup pada `apps/web`.

> **Koreksi Catatan Lama (`03-siswa.html`):** Versi v1.0 dokumen ini sempat keliru menyatakan bahwa tautan `Tambah siswa -> 04-ppdb-form.html` pada `03-siswa.html` telah dihapus. Faktanya, arsip `03-siswa.html` tetap memiliki tautan historis tersebut. Pada implementasi aktif `apps/web` (`SCR-03`), tombol aksi R1 wajib diarahkan ke impor/manajemen internal siswa dan **tidak boleh** mengarah ke form PPDB publik `SCR-04`.

> **Aturan Route Akar `/` Produksi:** Route showcase komponen `/` yang dipakai saat pengembangan `packages/ui` **tidak boleh** terbuka di lingkungan produksi — route `/` wajib melakukan redirect `302/303` ke `/dashboard` apabila sesi valid, atau ke `/login` apabila belum terautentikasi.

## 1. Matriks Handoff Layar Wajib R1 (`apps/web`)

| SCR | Wireframe | Shell | Route & Target `templ` (`apps/web`) | Komponen `packages/ui` & Token WCAG 2.1 AA | State & Aksesibilitas Wajib | Status Handoff |
|---|---|---|---|---|---|---|
| **SCR-01** — Login & Klaim Akun | `WF-001` SCR-01 | Standalone Publik (tanpa sidebar admin) | `GET/POST /login`, `POST /claim` (`apps/web/pages/login.templ`, `blocks/login/login_form.templ`) | `card`, `tabs`, `field`, `input`, `inputotp`, `checkbox`, `radiogroup`, `button`, Turnstile widget; `--primary`, `--input` (≥3.9:1), `--ring` 100%, `--destructive` | Privasi wajib vs consent opsional (`Tolak` blokir ketat opsional), kode aktivasi/OTP + NIK + DOB + Turnstile, link `Lupa password?`, lockout 5×/15m, banner `401` session expired | **READY FOR BUILD (Tahap 2)** |
| **SCR-02** — Dashboard Yayasan / Lembaga | `WF-001` SCR-02 | AppSidebar Kiri (`<footer>` di luar `<main>`) | `GET /dashboard` (`apps/web/pages/dashboard.templ`) | `sidebar.Provider/Inset/Trigger`, `AppSidebar`, `breadcrumb`, `card`, `table`, `badge` + ikon Lucide; `--sidebar*`, `--card`, `--border` | Empty/loading/error/403; data dari DB/seed R1 (`PL-038`); link modul R3 (`/kpi`, keuangan) tidak dirender di R1 | **READY FOR BUILD (Tahap 2)** |
| **SCR-03** — Data Siswa & Wali (R1) | `WF-001` SCR-03 | AppSidebar Kiri | `GET /students` (`apps/web/pages/students.templ`) | `table`, `field`, `input`, `select`, `pagination`, `checkbox`, `button`, `empty`, `skeleton`; `--input`, `--ring` 100% | Filter HTMX v2 self-hosted, paginasi, empty/loading/error; **tanpa tautan ke form PPDB publik `SCR-04`** (`TASK-047`) | **READY FOR BUILD (Tahap 2)** |
| **SCR-13** — Sub-alur Autentikasi (Reset OTP, Ganti Password Pertama, 2FA & Perangkat) | `WF-001` SCR-13 | Standalone Publik (Reset / Login Pertama) & AppSidebar Kiri `IA-01` (2FA & Perangkat) | `GET/POST /forgot-password`, `/reset-password`, `/change-password`, `/settings/security` (`apps/web/pages/auth_*.templ`, `settings_security.templ`) | `card`, `field`, `input`, `inputotp`, `alert`, `alertdialog`, `table`, `badge` + ikon Lucide; tombol solid destructive | Forced password change login pertama, OTP kedaluwarsa, cabut sesi perangkat via `alertdialog.AlertDialog`, `role="status"` + `aria-live="polite"` | **READY FOR BUILD (Tahap 2)** |
| **SCR-14** — Hak Subjek Data & Pencabutan Consent UU PDP | `WF-001` SCR-14 | AppSidebar Kiri (`IA-01`) | `GET/POST /settings/privacy` (`apps/web/pages/settings_privacy.templ`) | `card`, `switch`, `alert`, `alertdialog`, `table`, `badge` + ikon Lucide | Pemisahan dasar pendidikan wajib vs opt-in opsional; pencabutan consent via `alertdialog.AlertDialog` + audit log | **READY FOR BUILD (Tahap 2)** |
| **SCR-15** — Manajemen Lembaga (CRUD) | `WF-001` SCR-15 | AppSidebar Kiri (`IA-02`) | `GET/POST /institutions`, `PUT/DELETE /institutions/{id}` (`apps/web/pages/institutions.templ`) | `table`, `dialog`/`sheet`, `field`, `input`, `select`, `alertdialog`, `pagination`, `empty` | Validasi inline kode unik per tenant, arsipkan lembaga via `alertdialog.AlertDialog`, umpan balik sukses `toast.Toast` | **READY FOR BUILD (Tahap 2)** |
| **SCR-16** — SDM, Jabatan & Matriks RBAC (`position_permission`) | `WF-001` SCR-16 | AppSidebar Kiri (`IA-10`) | `GET/POST /staff`, `GET/PUT /roles/permissions` (`apps/web/pages/staff.templ`, `rbac_matrix.templ`) | `tabs`, `table`, `checkbox`, `select`, `badge` + `ShieldAlert`, `alertdialog`, `pagination` | 5 peran dasar kanonik + jabatan operasional (pisah Bendahara/TU, Kepala/Admin), indikator `deny-overrides`, bulk action toolbar | **READY FOR BUILD (Tahap 2)** |
| **SCR-17** — Konsol Tenant Super Admin Platform | `WF-001` SCR-17 | AppSidebar Kiri (`IA-02`/`IA-11`) | `GET/POST /platform/tenants` (`apps/web/pages/platform_tenants.templ`) | `table`, `dialog`, `field`, `input`, `badge` + ikon Lucide, `alertdialog`, `pagination` | Hanya `platform_admin` (peran lain `403`); suspensi tenant wajib `alertdialog.AlertDialog` + konfirmasi slug | **READY FOR BUILD (Tahap 2)** |

## 2. Catatan Teknis Lintas-Layar untuk Implementasi `apps/web`

1. **Sinkronisasi Token WCAG 2.1 AA (`DESIGN.md` v1.2)**: perbarui `packages/ui/styles/globals.css` agar `--ring` (Light `oklch(0.488 0.243 264.376)`), `--input` (Light `oklch(0.60 0.015 214.3)`, Dark `oklch(1 0 0 / 40%)`), dan `--muted-foreground` (Light `oklch(0.49 0.021 213.5)`) sinkron; hapus seluruh kelas `ring-ring/50` dan `ring-ring/30` di `packages/ui`; pastikan tombol destruktif memakai latar solid `oklch(0.577 0.245 27.325)` + teks `oklch(0.985 0 0)`.
2. **HTMX v2 Self-Hosted**: bundel berkas JS HTMX v2 secara lokal di aset aplikasi (jangan muat dari CDN beta). Seluruh target swap feedback wajib memakai `aria-live="polite"`.
3. **Aksesibilitas Struktural Wajib**:
   - Landmark `<footer>` wajib ditempatkan **di luar** `<main>`.
   - Sheet mobile (`≤ 640 px`) dan seluruh `Dialog`/`AlertDialog` wajib memakai `aria-modal="true"`, focus trap aktif, penutupan via `Escape`, dan pengembalian fokus ke elemen pemicu.
   - Tombol pembuka Sheet mobile memakai teks terlihat Bahasa Indonesia `"Menu"` berukuran minimal 44×44 px.
   - Seluruh badge status dan pesan error wajib memakai **teks + ikon Lucide** (R-25).
4. **Dukungan Browser & Breakpoint**: uji pada Chrome, Firefox, Safari (iOS/macOS), dan Edge pada rentang Mobile `≤ 640 px`, Tablet `641–1024 px`, Desktop `> 1024 px`, serta browser zoom 200% nyata.

## 3. Aturan Pemakaian

1. Tim Frontend/Backend (Tahap 2) memakai matriks ini bersama `UI-Design-Specification.md` v1.2 dan `state-patterns.md` v1.1 sebagai satu-satunya source of truth.
2. Jangan merujuk markup atau CSS dari arsip `docs/design/prototype/` untuk fitur baru.
3. Setiap pembaruan layar wajib memperbarui matriks ini dan mencatat bukti verifikasi runtime di `evidence-log.md` v1.1.
