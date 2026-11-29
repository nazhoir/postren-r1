# Accessibility (WCAG 2.1 AA) Audit — Postren

- **Tanggal**: 29 November 2026 · **Versi**: 1.1
- **Task**: TASK-039 · **Ref**: R-13, **`SRS-NFR-015` (WCAG 2.1 AA)**, `SRS-NFR-014`
- **Status**: **IN REVIEW — v1.1 (Audit Aktif Beralih ke Aplikasi `templ` Live; Remediasi Kontras OKLCH & Pengujian Browser Terbuka)**

> **Koreksi Status Jujur (v1.1)**: Klaim `"0 temuan CRITICAL/HIGH"` pada draf v1.0 **dicabut** karena draf tersebut hanya mengukur prototype HTML statis (`docs/design/prototype/*.html`, kini diarsipkan) dan belum mengukur kontras token OKLCH, zoom 200% asli, maupun layar aplikasi `templ` + `shadcn-templ v2` yang sebenarnya.

---

## 1. Pergeseran Ruang Lingkup Audit (Prototype Statis → Live `templ` App)

- **Arsip Historis (`docs/design/prototype/*.html`)**: 12 layar prototype statis yang diaudit pada 29 Nov 2026 (Lighthouse Accessibility `1.00`, regression test `tests/a11y/prototype_test.go`, serta verifikasi breakpoint 375/768/1440 px) hanya berlaku sebagai baseline desain awal dan **bukan** bukti kepatuhan WCAG 2.1 AA untuk aplikasi produksi.
- **Ruang Lingkup Aktif (R1.1)**: Seluruh verifikasi aksesibilitas aktif kini menargetkan **aplikasi web live Fiber v3 + `templ` + `shadcn-templ v2` + `packages/ui/styles/globals.css`** pada browser Chrome, Firefox, Safari (iOS/macOS), dan Edge terkini (`SRS-NFR-014`).

---

## 2. Audit & Remediasi Kontras Token OKLCH (`packages/ui/styles/globals.css`)

Pemeriksaan rasio kontras WCAG 2.1 AA (`≥ 4,5:1` teks normal, `≥ 3,0:1` komponen UI / border input / focus ring terhadap `--background: oklch(1 0 0)` di light mode dan `oklch(0.148 0.004 228.8)` di dark mode) mengidentifikasi 4 celah kontras pada preset default `shadcn-templ v2` yang menjadi target perbaikan wajib:

| ID | Severity | Token / Komponen | Temuan pada `globals.css` | Target Perbaikan Terverifikasi (WCAG 2.1 AA) |
|---|---|---|---|---|
| **A11Y-C1** | **HIGH** | `--ring` (`oklch(0.723 0.014 214.4)` light / `0.56` dark) | Focus ring pada light mode memiliki kontras < 3:1 terhadap putih (`#fff`), apalagi dengan `outline-ring/50` | Gelapkan `--ring` light ke `≤ oklch(0.50 ...)` (rasio ≥ 3:1 penuh tanpa opacity 50% yang menurunkan kontras) dan pastikan dark mode ≥ 3:1 terhadap `--background` & `--card` |
| **A11Y-C2** | **HIGH** | `--input` (`oklch(0.925 0.005 214.3)` light / `oklch(1 0 0 / 15%)` dark) | Border field input sangat tipis (kontras ~1,2:1 vs putih), gagal WCAG 1.4.11 (Non-text Contrast ≥ 3:1) | Naikkan kontras `--input` light ke `≤ oklch(0.55 ...)` dan dark mode ke `≥ oklch(1 0 0 / 38%)` agar batas kontrol input memenuhi ≥ 3:1 |
| **A11Y-C3** | **HIGH** | `--muted-foreground` (`oklch(0.56 0.021 213.5)` light) | Teks sekunder/helper berisiko di bawah 4,5:1 pada permukaan `--muted` (`oklch(0.963 ...)`) | Gelapkan `--muted-foreground` light ke `≤ oklch(0.45 0.02 213.5)` sehingga kontras ≥ 4,5:1 baik di atas `--background` maupun `--muted` |
| **A11Y-C4** | **HIGH** | Destructive button (`--destructive: oklch(0.577 0.245 27.325)` light / `0.704` dark) | Teks putih di atas `--destructive` light (~4,1:1) atau dark (~3,0:1) gagal syarat teks normal ≥ 4,5:1 | Definisikan `--destructive-foreground` eksplisit dan sesuaikan lightness `--destructive` (light `≤ oklch(0.50 0.22 27)` dengan teks putih ≥ 4,5:1; dark memakai teks gelap atau background lebih gelap ≥ 4,5:1) |

Catatan implementasi: Perubahan token OKLCH pada `packages/ui/styles/globals.css` + rebuild `output.css` dilakukan pada Tahap 2 remediasi UI lalu diverifikasi ulang dengan contrast checker otomatis.

---

## 3. Daftar Temuan Aksesibilitas Keseluruhan

| ID | Severity | Cakupan | Temuan | Status & Tindakan |
|---|---|---|---|---|
| A11Y-C1..C4 | **HIGH** | Live `templ` UI | 4 celah kontras OKLCH (`--ring`, `--input`, `--muted-foreground`, destructive button) | **OPEN (REMEDIATING)** — perbaikan token OKLCH di `packages/ui/styles/globals.css` |
| A11Y-01 | MEDIUM | Live `templ` UI | Sheet/Dialog (`role="dialog"`) wajib menyertakan `aria-modal="true"` dan **focus-trap** penuh saat terbuka | **OPEN** — verifikasi keyboard Playwright pada komponen `shadcn-templ v2` |
| A11Y-02 | MEDIUM | Live `templ` UI | Ringkasan error validasi form wajib memakai `role="alert"` dan status sukses memakai `role="status"` / `aria-live="polite"` | **OPEN** — pastikan konsisten di semua form SSR + HTMX |
| A11Y-03 | LOW | Live `templ` UI | Verifikasi target sentuh `≥ 44 px` (rule `[data-slot="..."]` sudah ada di `globals.css:134-142`, perlu cek tombol aksi tabel/form) | **PARTIAL** — cek otomatis Playwright di 375/768/1440 px |
| A11Y-04 | MEDIUM | Live `templ` UI | Browser zoom **200%** asli dan preferensi **`prefers-reduced-motion`** belum teruji di browser pada aplikasi `templ` live | **OPEN** — masuk test E2E Playwright (`TASK-038`/`TASK-039`) |
| A11Y-05 | PASS (Arsip) | Prototype Statis | Overflow horizontal `07-nilai.html` di 375 px selesai dengan `.table-scroll`; 12 prototype Lighthouse Accessibility `1.00` | **ARCHIVED** — baseline historis; tabel live `templ` wajib mempertahankan scroll kontainer responsif |

---

## 4. Regression Test & Gate Penerimaan (`SRS-NFR-015`)

1. **Regression statis eksisting**: `go test ./tests/a11y -count=1` tetap hijau sebagai penjaga dasar.
2. **Gate wajib sebelum status `TASK-039` berubah menjadi `DONE`**:
   - Seluruh 4 temuan **HIGH** kontras OKLCH (`A11Y-C1`–`A11Y-C4`) terverifikasi ≥ 4,5:1 (teks) dan ≥ 3:1 (komponen UI/focus) pada light & dark mode.
   - Uji interaktif Playwright + axe-core pada rute live `templ` (login, dashboard, siswa, PPDB, absensi, tagihan) menghasilkan **0 pelanggaran `critical`/`serious`**.
   - Keyboard traversal, focus-trap pada Sheet/Dialog, zoom browser 200% tanpa horizontal overflow, dan `prefers-reduced-motion` terverifikasi pada aplikasi `templ` live.
