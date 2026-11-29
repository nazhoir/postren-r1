# Accessibility Checklist — Postren

Produk: Postren · Versi: 1.1 · Tanggal: 29 November 2026 · Owner: UX/UI + QA · Ref: TASK-023, Q13, WCAG 2.1 AA, R-03/25/32/39
Status: Standar WCAG 2.1 AA diperbarui (Q13); verifikasi runtime aktif (keyboard, focus trap, zoom 200%, kontras terukur, Playwright + axe-core) dijalankan langsung pada aplikasi `templ` di `apps/web` (Tahap 4)

## 1. Kriteria Wajib WCAG 2.1 AA (Target Aktif: `apps/web`)

| # | Kriteria | Standar & Aturan Implementasi (`apps/web`) | Catatan Arsip Prototype (`docs/design/prototype/`) | Status Verifikasi Runtime (`apps/web`) |
|---|---|---|---|---|
| 1 | Target interaksi minimal 44×44 px | Semua tombol, tautan aksi, checkbox target, dan tombol `"Menu"` mobile minimal 44×44 px dengan jarak aman | Prototype memakai padding tombol 44 px, tidak menjadi target QA baru | TODO Tahap 4 — ukur di 375/768/1440 px |
| 2 | Tidak ada `outline: none` & larangan focus-ring fade | Fokus memakai `--ring` pada **100% opacity** (`ring-ring`, **dilarang** `ring-ring/50` atau `ring-ring/30`) | `globals.css` awal masih memakai `--ring` kontras rendah (`0.723`); wajib disinkronkan Tahap 2 | TODO Tahap 4 — cek light & dark |
| 3 | Tidak ada aksi hover-only | Seluruh aksi menggunakan tombol/kontrol berlabel yang bisa diakses lewat keyboard & sentuh | Terpenuhi secara konsep di arsip prototype | TODO Tahap 4 — traversal keyboard penuh |
| 4 | Tepat satu `<h1>` per layar | Setiap halaman `apps/web` memiliki tepat satu `<h1>` bermakna (terlihat atau `sr-only` pada form fokus) | 12 arsip HTML masing-masing 1 `<h1>` (`TestPrototypeAccessibilityInvariants`) | TODO Tahap 4 — cek semua route R1 |
| 5 | `<html lang="id">` & judul unik | `layouts/base.templ` menetapkan `lang="id"` dan `<title>` unik per layar | Terpenuhi di `layouts/base.templ` dan arsip HTML | OK statis; cek runtime semua route |
| 6 | Kontras WCAG 2.1 AA (SC 1.4.3 & SC 1.4.11) | Teks ≥ 4.5:1 (`--muted-foreground` `0.49`, tombol destruktif solid `0.577` + `0.985`); komponen & fokus ≥ 3:1 (`--ring` = `--primary`, `--input` `0.60` / dark `40%`). Bukti matematis di `DESIGN.md` v1.2 §2 | Token lama v1.1 gagal SC 1.4.11 pada `--input` & `--ring` | TODO Tahap 4 — audit axe-core di browser |
| 7 | Landmark `<header>`, `<nav>`, `<main>`, `<footer>` | **`<footer>` wajib berada di luar `<main>`** agar berperan benar sebagai landmark `contentinfo` (WAI-ARIA) | **Temuan historis arsip**: di 12 file prototype lama, `<footer>` keliru bersarang di dalam `<main>` | TODO Tahap 4 — cek pohon aksesibilitas |
| 8 | Sheet & Dialog: `aria-modal="true"`, focus trap, & `Escape` | Seluruh Sheet mobile, `Dialog`, dan `AlertDialog` wajib memakai `role="dialog"` / `role="alertdialog"`, `aria-modal="true"`, **focus trap aktif**, menutup dengan `Escape`, dan mengembalikan fokus ke pemicu | Arsip prototype memakai `Escape` + focus return di `app.js`, tetapi **belum** `aria-modal="true"` dan **belum** focus trap | TODO Tahap 4 — uji Tab siklik & Escape |
| 9 | Tombol pembuka Sheet mobile berlabel Bahasa Indonesia | Tombol pembuka Sheet mobile (`≤ 640 px`) wajib memiliki teks terlihat **`"Menu"`** (≥ 44×44 px), `aria-expanded`, dan `aria-controls` yang menunjuk ID Sheet | **Koreksi faktual v1.1**: di 12 arsip HTML, `#menuButton` memiliki teks terlihat `"Menu"`, `aria-expanded="false"`, dan `aria-controls="mobileMenu"`; atribut `aria-label="Navigasi seluler"` berada pada dialog **`#mobileMenu`**, **bukan** pada `#menuButton` (mengoreksi catatan keliru v1.0 baris 17) | TODO Tahap 4 — uji di viewport ≤ 640 px |
| 10 | Status & error tidak hanya warna + `aria-live="polite"` | Setiap badge status dan error wajib memakai **teks + ikon Lucide** (R-25); area feedback & target swap HTMX wajib memakai `aria-live="polite"` (`role="status"` untuk sukses/info, `role="alert"` untuk error) | Di arsip prototype, `#feedback` belum memiliki `aria-live` | TODO Tahap 4 — uji screen reader & HTMX swap |
| 11 | Validasi form aksesibel | Input tidak valid wajib memiliki `<label for>`, `aria-invalid="true"`, dan `aria-describedby="<id>-error"` menuju pesan teks + ikon | Arsip prototype tidak memiliki validasi form nyata | TODO Tahap 4 — uji submit kosong/salah |
| 12 | Zoom 200% & `prefers-reduced-motion` | Zoom browser 200% asli tidak memotong teks dan tidak menyebabkan horizontal scroll halaman; `prefers-reduced-motion: reduce` mematikan animasi non-esensial | Belum diverifikasi dengan zoom browser asli di arsip | TODO Tahap 4 — uji zoom 200% di Chrome/Safari/Firefox/Edge |

## 2. Status Temuan Historis Prototype (Diarsipkan per Q13)

12 file di `docs/design/prototype/` telah dibekukan sebagai **Arsip Historis (Phase 3 Baseline)** sehingga temuan struktural di bawah **tidak diperbaiki di arsip**, melainkan wajib diterapkan dan diverifikasi pada aplikasi `templ` aktif (`apps/web`):

1. `<footer>` bersarang di dalam `<main>` pada arsip → wajib ditempatkan **di luar `<main>`** pada layout `apps/web`.
2. `#mobileMenu` belum memiliki `aria-modal="true"` dan focus trap → wajib aktif di Sheet/Dialog/AlertDialog `packages/ui`.
3. `#feedback` belum `aria-live="polite"` → wajib hadir di seluruh banner feedback dan swap HTMX `apps/web`.
4. Token lama (`--ring`, `--input`, `--muted-foreground`) & fade `/50`, `/30` → wajib diperbaiki sesuai `DESIGN.md` v1.2 di `packages/ui/styles/globals.css`.

## 3. Aturan Implementasi Ringkas untuk Developer (`apps/web`)

- Tempatkan `<footer>` sebagai sibling setelah `<main>` (bukan di dalam `<main>`).
- Gunakan `aria-invalid="true"` + `aria-describedby="<field>-error"` pada setiap input gagal validasi.
- Gunakan `role="alert"` + `aria-live="polite"` untuk error/peringatan, dan `role="status"` + `aria-live="polite"` untuk sukses/loading.
- Jangan menonaktifkan tombol saat loading tanpa status teks + indikator (`spinner.Spinner` / `aria-busy="true"`).
- Pastikan semua status, badge, dan error memiliki **ikon Lucide + teks** (R-25).
- Matriks lengkap token dan rasio kontras: `docs/design/DESIGN.md` v1.2 dan `docs/design/UI-Design-Specification.md` v1.2.

## 4. Batas Verifikasi

Dokumen ini menetapkan standar penerimaan dan perbaikan fakta dokumentasi; klaim kepatuhan penuh **"0 temuan CRITICAL/HIGH WCAG 2.1 AA"** baru boleh dicatat setelah rangkaian uji Playwright + axe-core + keyboard + zoom 200% selesai dijalankan pada aplikasi `templ` hidup di `apps/web` (Tahap 4) dan hasilnya dicatat di `docs/design/evidence-log.md`.
