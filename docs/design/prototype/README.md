# Arsip Historis Prototype Statis — Postren (Phase 3 Baseline)

> **STATUS: ARSIP HISTORIS (FROZEN / READ-ONLY)** — Ditetapkan pada 29 November 2026 sesuai keputusan remediasi **Q13**.

## 1. Tujuan Pengarsipan

12 berkas HTML di direktori ini (`01-login.html` hingga `12-kpi.html`) beserta `app.js` dan `styles.css` adalah **baseline eksplorasi Phase 3** yang digunakan untuk memvalidasi arah visual awal sebelum implementasi `templ` di `apps/web`.

Berkas-berkas ini **sengaja dipertahankan utuh dan tidak dimodifikasi** agar rangkaian uji regresi lama di `tests/a11y/prototype_test.go` (`TestPrototypeAccessibilityInvariants`) tetap hijau pada CI.

## 2. Jangan Gunakan sebagai Acuan UI Aktif

Seluruh pekerjaan implementasi, QA aksesibilitas, pengujian breakpoint, dan UAT kini **diarahkan langsung ke aplikasi `templ` hidup di `apps/web`** dengan acuan dokumen desain versi terbaru:

- `docs/design/DESIGN.md` (v1.2 — token OKLCH WCAG 2.1 AA)
- `docs/design/UI-Design-Specification.md` (v1.2 — komponen `packages/ui`, HTMX v2 self-hosted, responsif)
- `docs/design/Information-Architecture.md` (v1.1 — 5 peran dasar kanonik + `position_permission`)
- `docs/design/User-Flow.md` (v1.2 — alur UU PDP, autentikasi, PPDB 2 tahap, keuangan/ZIS)
- `docs/design/Screen-Inventory.md` (v1.1 — `SCR-01` hingga `SCR-19`)
- `docs/design/Wireframe-Specification.md` (v1.1 — wireframe lengkap termasuk layar wajib R1 `SCR-13`–`SCR-17`)
- `docs/design/state-patterns.md` (v1.1 — pola state lengkap)
- `docs/design/design-handoff.md` (v1.1 — matriks handoff langsung ke `apps/web`)
- `docs/design/accessibility-checklist.md` (v1.1 — standar WCAG 2.1 AA aktif)

## 3. Daftar Drift Historis yang Diketahui pada Arsip Ini

Karena dibekukan pada baseline Phase 3, 12 berkas HTML di folder ini memiliki beberapa ketidaksesuaian yang **sudah dikoreksi di spesifikasi v1.1/v1.2** dan wajib diterapkan pada `apps/web` (bukan di folder arsip ini):

1. **Shell publik masih menampilkan sidebar admin**: `01-login.html` dan `04-ppdb-form.html` menampilkan sidebar navigasi semua modul. Pada `apps/web`, seluruh layar publik (`SCR-01`, `SCR-04`, sub-alur reset `SCR-13`, `SCR-19`) wajib memakai **shell standalone bersih tanpa sidebar administrasi** (Q6).
2. **Alur UU PDP & Keamanan belum dimodelkan penuh**: `01-login.html` belum memisahkan Pemberitahuan Privasi Pendidikan wajib vs Persetujuan Opsional Granular (Q4), belum memiliki kode aktivasi/OTP, Turnstile CAPTCHA, maupun tautan `Lupa password?` (Q6).
3. **CTA salah audiens pada `03-siswa.html`**: tombol `Tambah siswa` pada arsip `03-siswa.html` masih mengarah ke `04-ppdb-form.html` (form PPDB publik). Pada `apps/web` (`SCR-03`), manajemen siswa R1 fokus pada daftar/filter siswa aktif & relasi wali internal tanpa tautan ke form PPDB publik.
4. **Cacat aksesibilitas struktural**:
   - Elemen `<footer>` pada 12 berkas arsip keliru ditempatkan di dalam `<main>` (wajib di luar `<main>` pada `apps/web`).
   - `#mobileMenu` (`role="dialog"`) belum memakai `aria-modal="true"` dan belum memiliki focus trap.
   - `#feedback` belum memiliki `aria-live="polite"`.
   - Token CSS pra-remediasi (`--ring`, `--input`, `--muted-foreground`) pada baseline awal belum memenuhi rasio kontras WCAG 2.1 AA terbaru (`DESIGN.md` v1.2).
5. **Belum mencakup layar R1 wajib tambahan**: layar `SCR-13` (Sub-alur Autentikasi), `SCR-14` (Hak Subjek Data UU PDP), `SCR-15` (Manajemen Lembaga CRUD), `SCR-16` (SDM, Jabatan & Matriks RBAC), `SCR-17` (Konsol Tenant Super Admin), serta `SCR-18`–`SCR-19` hanya didesain langsung untuk aplikasi `templ` di `apps/web`.

## 4. Daftar Berkas Arsip

- `01-login.html` .. `12-kpi.html` (12 berkas HTML statis — wajib tetap utuh untuk `TestPrototypeAccessibilityInvariants`)
- `app.js` (skrip demo state & toggle sheet Phase 3)
- `styles.css` (stylesheet jembatan baseline Phase 3)
