UI Design Specification
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.2
Tanggal: 29 November 2026
Status: Approved — 29 Nov 2026 (remediasi Q13; dasar Phase 3 di phase-3-approval.md)
Document ID: UI-001
Owner: UX/UI Designer
Last Updated: 29 November 2026
Objective: Menjabarkan token OKLCH (WCAG 2.1 AA), komponen `packages/ui`, pola interaksi HTMX v2 self-hosted, state, dan aturan responsif untuk seluruh layar R1–R3 (dan R5 terpilih).
Assumptions: Web responsif (Chrome, Firefox, Safari iOS/macOS, Edge); Tailwind v4, HTMX v2 self-hosted, dan shadcn-templ v2 preset base-sera/mist; DESIGN.md v1.2 menjadi sumber arah.
Open Questions: Verifikasi runtime browser (keyboard, focus trap, zoom 200%, kontras terukur) pada aplikasi `templ` langsung di `apps/web` (Tahap 4).
Dependencies: DESIGN.md v1.2, Screen Inventory v1.1, Wireframe Specification v1.1, state-patterns.md v1.1, `packages/ui/styles/globals.css`, `packages/ui/components.json`.
Change History: v1.2, 29 November 2026, remediasi Q13 — koreksi token OKLCH WCAG 2.1 AA (`--ring`, `--input`, `--muted-foreground`, tombol destruktif), penghapusan aturan aksen emas usang, larangan opacity fade `/50` dan `/30` pada focus ring, HTMX v2 self-hosted, wajib ikon Lucide pada status/error, cakupan layar SCR-01..19, dan pengarsipan prototype statis; v1.1.1, 29 November 2026, sinkronisasi logo glyph SVG Postren (PL-030); v1.1, 28 November 2026, penyelarasan preset base-sera/mist.

1. Design Token (CSS Variables)
Sumber target: `packages/ui/styles/globals.css` (disinkronkan dengan nilai WCAG 2.1 AA berikut pada Tahap 2 remediasi).

```css
:root {
  --font-sans: "Geist", ui-sans-serif, system-ui, sans-serif;
  --font-heading: "Inter", ui-sans-serif, system-ui, sans-serif;
  --background: oklch(1 0 0);
  --foreground: oklch(0.148 0.004 228.8);
  --card: oklch(1 0 0);
  --card-foreground: oklch(0.148 0.004 228.8);
  --popover: oklch(1 0 0);
  --popover-foreground: oklch(0.148 0.004 228.8);
  --primary: oklch(0.488 0.243 264.376);
  --primary-foreground: oklch(0.97 0.014 254.604);
  --secondary: oklch(0.967 0.001 286.375);
  --secondary-foreground: oklch(0.21 0.006 285.885);
  --muted: oklch(0.963 0.002 197.1);
  --muted-foreground: oklch(0.49 0.021 213.5);
  --accent: oklch(0.963 0.002 197.1);
  --accent-foreground: oklch(0.218 0.008 223.9);
  --destructive: oklch(0.577 0.245 27.325);
  --border: oklch(0.925 0.005 214.3);
  --input: oklch(0.60 0.015 214.3);
  --ring: oklch(0.488 0.243 264.376);
  --radius: 0;
}

.dark {
  --background: oklch(0.148 0.004 228.8);
  --foreground: oklch(0.987 0.002 197.1);
  --card: oklch(0.218 0.008 223.9);
  --card-foreground: oklch(0.987 0.002 197.1);
  --popover: oklch(0.218 0.008 223.9);
  --popover-foreground: oklch(0.987 0.002 197.1);
  --primary: oklch(0.424 0.199 265.638);
  --primary-foreground: oklch(0.97 0.014 254.604);
  --secondary: oklch(0.274 0.006 286.033);
  --secondary-foreground: oklch(0.985 0 0);
  --muted: oklch(0.275 0.011 216.9);
  --muted-foreground: oklch(0.723 0.014 214.4);
  --accent: oklch(0.275 0.011 216.9);
  --accent-foreground: oklch(0.987 0.002 197.1);
  --destructive: oklch(0.704 0.191 22.216);
  --border: oklch(1 0 0 / 10%);
  --input: oklch(1 0 0 / 40%);
  --ring: oklch(0.56 0.021 213.5);
}
```

Aturan penggunaan token yang wajib dipatuhi di `packages/ui`:
- Nama token di `DESIGN.md`, dokumen ini, dan `globals.css` identik. Dark mode menimpa token di dalam `.dark`, bukan memakai suffix `--*-dark`.
- **Focus ring 100% opacity**: gunakan `focus-visible:ring-ring` atau `outline-ring` tanpa pengurang opasitas. Kelas `ring-ring/50`, `ring-ring/30`, atau sejenisnya **dilarang** karena menjatuhkan kontras di bawah 3:1.
- **Tombol destruktif**: memakai latar solid `oklch(0.577 0.245 27.325)` dengan teks `oklch(0.985 0 0)` (kontras 4.56:1 ≥ 4.5:1 di light maupun dark mode). Tidak ada token `--destructive-foreground`; gunakan kelas eksplisit atau utilitas warna teks putih `oklch(0.985 0 0)` pada varian destructive button, sedangkan alert/error teks inline memakai `text-destructive` di atas `--card`.

Tailwind bridge yang dipakai `globals.css`:
```css
@theme inline {
  --font-sans: var(--font-sans);
  --font-heading: var(--font-heading);
  --color-background: var(--background);
  --color-foreground: var(--foreground);
  --color-card: var(--card);
  --color-primary: var(--primary);
  --color-primary-foreground: var(--primary-foreground);
  --color-secondary: var(--secondary);
  --color-muted: var(--muted);
  --color-muted-foreground: var(--muted-foreground);
  --color-accent: var(--accent);
  --color-destructive: var(--destructive);
  --color-border: var(--border);
  --color-input: var(--input);
  --color-ring: var(--ring);
  --radius-sm: calc(var(--radius) * 0.6);
  --radius-md: calc(var(--radius) * 0.8);
  --radius-lg: var(--radius);
}
```

Ringkasan bukti kontras (rincian lengkap di `DESIGN.md` §2):
- **Light**: `foreground/background` 19.71:1, `primary-foreground/primary` 6.26:1, `ring/background` 6.82:1, `muted-foreground/card` 6.21:1, `muted-foreground/muted` 5.58:1, `input/card` 3.92:1, `oklch(0.985 0 0)/destructive` 4.56:1, `destructive/card` 4.76:1, `foreground/sidebar` 19.00:1.
- **Dark**: `foreground/background` 19.00:1, `primary-foreground/primary` 8.11:1, `muted-foreground/card` 7.11:1, `input(40%)/card` 3.81:1, `ring/card` 3.76:1, `destructive/card` 6.01:1.
Seluruh pasangan lolos WCAG 2.1 AA (SC 1.4.3 ≥ 4.5:1 untuk teks; SC 1.4.11 ≥ 3:1 untuk komponen antarmuka & focus ring).

2. Tipografi
• Font body: `--font-sans` (Geist). Font heading: `--font-heading` (Inter). Keduanya berasal dari CSS proyek dan dipetakan lewat `@theme inline`.
• Skala: 12/14/16/20/28/36 px; berat 400/500/600/700.
• Body line-height 1.5, heading 1.2, panjang narasi maksimal 80 karakter.
• Dilarang: monospace estetik dan label kecil di atas heading yang mengulang judul (R-06).

3. Komponen Inti & Interaksi HTMX
Seluruh interaksi dinamis parsial (filter, paginasi, validasi, pengajuan form) memakai **HTMX v2 yang di-host sendiri (self-hosted)** dari direktori aset lokal (`apps/web/assets/js/`), bukan CDN pihak ketiga atau rilis beta.

| Komponen | Paket `packages/ui` & Aturan | Alasan |
|---|---|---|
| Button | `button.Button`, varian primary/secondary/ghost/outline/destructive. Varian destructive solid (`oklch(0.577 0.245 27.325)` + teks `oklch(0.985 0 0)`). Tinggi minimal 44 px. | Hierarki aksi jelas, kontras ≥ 4.5:1, target sentuh aman. |
| Input & Select | `field.Field` + `field.Label` + `input.Input` / `select.Select` / `inputotp.InputOTP`. Batas memakai `--input` (≥ 3:1), label terlihat di atas, error sebagai teks + ikon. | SC 1.4.11, R-25, R-27, R-39. |
| Card | `card.Card`, `card.Header`, `card.Title`, `card.Description`, `card.Content`. Radius mengikuti `--radius` (0), tanpa shadow berulang. | R-14, R-12. |
| Table | `table.Table` + `pagination.Pagination` untuk daftar berhalaman. Field penentu di awal; dibungkus container `overflow-x-auto` yang aksesibel. | R-05, bebas overflow di mobile. |
| Sidebar | `sidebar.Provider`, `AppSidebar`, `sidebar.Inset`, `sidebar.Trigger` di **sisi kiri**. Penuh di `> 1024 px`, rail collapsible di `641–1024 px`, Sheet dengan tombol `"Menu"` di `≤ 640 px`. Tidak dipakai di shell publik (`SCR-01`, `SCR-04`, `SCR-13`, `SCR-19`). | R-24, R-39, Q6. |
| Breadcrumb | `breadcrumb.Breadcrumb`, satu halaman aktif (`aria-current="page"`) tanpa `href="#"`. | R-26. |
| Badge | `badge.Badge` hanya untuk status nyata; **wajib menyertai ikon Lucide + teks** (tanpa dekorasi atau warna saja). | R-09, R-25. |
| Alert & Toast | `alert.Alert` untuk error/warning/info blok, `toast.Toast` untuk umpan balik sukses non-blocking. Wajib memakai teks + ikon Lucide serta `role="alert"` / `role="status"` + `aria-live="polite"`. | R-25, R-27. |
| AlertDialog | `alertdialog.AlertDialog` wajib untuk semua aksi destruktif (hapus, tolak bukti, cabut consent, blokir kartu, nonaktifkan lembaga/akun). | Keamanan operasional, mencegah salah klik. |
| Empty & Skeleton | `empty.Empty` untuk kondisi data kosong; `skeleton.Skeleton` hanya saat data benar-benar dimuat. | R-27, R-38. |
| Ikon | `icon` dari pustaka `lucide` (`components.json`), wajib hadir pada badge status, alert error, peringatan sesi/offline, dan tombol aksi kritis. | R-04, R-25. |

4. State dan Feedback
Rincian lengkap dan pemetaan komponen ada di `docs/design/state-patterns.md` v1.1. Setiap layar wajib menangani:
• Empty, Loading, Error, dan Success Feedback.
• Permission Denied (`403` / `deny-overrides`), Session Expired (`401`) & Account Lockout (5× gagal → 15 menit).
• Inline Form Validation (`aria-invalid="true"` + `aria-describedby` + ikon) dan Destructive Action Confirmation (`alertdialog.AlertDialog`).
• Pagination & Bulk Action untuk seluruh tabel data operasional.
• Offline / Queued / Syncing / Sync Conflict untuk modul lapangan R2/R5 (`SCR-06`, presensi, kasir, asrama).

5. Responsif dan Dukungan Browser
| State | Rentang | Perilaku |
|---|---|---|
| Mobile | `≤ 640 px` | Satu kolom. Konten sidebar pindah ke Sheet (`aria-modal="true"` + focus trap) yang dibuka lewat tombol `"Menu"` berlabel Bahasa Indonesia (minimal 44×44 px). Tidak ada bottom nav. |
| Tablet | `641–1024 px` | Tata letak 1–2 kolom untuk ringkasan dan formulir; tabel memakai gulir horizontal internal. Sidebar memakai rail collapsible di sisi kiri. |
| Desktop | `> 1024 px` | Sidebar penuh di sisi kiri, tabel multi-kolom, dashboard 2–3 kolom. |

Aturan: breakpoint ditentukan saat konten berhenti bekerja, tidak ada horizontal scroll halaman, teks bisa dizoom 200% tanpa terpotong. Didukung penuh pada **Chrome, Firefox, Safari (iOS & macOS), dan Microsoft Edge**.

6. Aksesibilitas
• `<html lang="id">`, tepat satu `<h1>` per halaman, judul unik per halaman, dan landmark `<header>`, `<nav>`, `<main>`, serta `<footer>` (**`<footer>` wajib berada di luar `<main>`**).
• Urutan Tab mengikuti urutan visual; `Enter`/`Space` mengaktifkan kontrol; `Escape` menutup Dialog, AlertDialog, dan Sheet serta mengembalikan fokus ke tombol pemicu.
• Sheet dan Dialog wajib memakai `aria-modal="true"` dan **focus trap** aktif.
• Area umpan balik dinamis (termasuk swap HTMX) wajib memakai `aria-live="polite"` (`role="status"` untuk sukses/info, `role="alert"` untuk error).
• Focus indicator memakai `--ring` pada **100% opacity** (kontras ≥ 3:1; larangan `outline: none` dan larangan `/50` atau `/30` fade).
• Setiap input memiliki `<label for>` terlihat; tombol ikon saja wajib memiliki `aria-label`.
• `prefers-reduced-motion: reduce` mematikan transisi non-esensial.

7. Spesifikasi per Layar
| ID | Rilis | Shell | Layout utama | Komponen kunci | State khusus | Mobile (`≤ 640 px`) |
|---|---|---|---|---|---|---|
| SCR-01 | R1 | Standalone Publik | Dua tab/bagian (Masuk + Klaim Akun) | `card`, `field`, `input`, `inputotp`, `checkbox`, widget Turnstile, `button` | Pemberitahuan privasi wajib vs consent opsional (`Tolak` memblokir opsional), lockout 5×/15m | Satu kolom penuh, tanpa sidebar admin |
| SCR-02 | R1/R3 | AppSidebar Kiri | Ringkasan + tabel lembaga | Stat dari seed/DB nyata, `table`, `badge` + ikon | Belum ada lembaga; 403 sebagian modul | Ringkasan di atas tabel, tombol `"Menu"` |
| SCR-03 | R1 | AppSidebar Kiri | Tabel + filter + paginasi | `table`, `select`, `input`, `pagination`, `button` | Belum ada siswa / hasil filter kosong | Filter collapse, tabel gulir internal |
| SCR-04 | R2 | Standalone Publik | Form pendaftaran bertahap / satu kolom | `field`, `input`, `select`, upload berkas, `checkbox` consent, Turnstile | Berkas belum lengkap, consent wajib belum dicentang, CAPTCHA gagal | Satu kolom, label selalu terlihat |
| SCR-05 | R2 | AppSidebar Kiri | Tabel seleksi + drawer/detail verifikasi | `table`, `badge` + ikon, `alertdialog`, `button` | Bukti ditolak, 2 tahap bayar (Pendaftaran vs Daftar Ulang), warisi tarif yayasan | Baris/tabel gulir internal, aksi utama jelas |
| SCR-06 | R2 | AppSidebar Kiri | Grid absensi + status sinkron | `radiogroup`/`select`, `badge` + ikon offline, `button` | Offline, Queued, Syncing, Sync Conflict | Daftar vertikal per siswa |
| SCR-07 | R2 | AppSidebar Kiri | Grid nilai + upload RPP | `input`, upload file, `button` | Nilai di luar rentang | Baris per siswa, validasi inline |
| SCR-08 | R3 | AppSidebar Kiri | Tabel tagihan + rincian faktur gabungan | `table`, `badge` + ikon, `pagination` | Periode kosong, denda berhenti pada batas atas | Ringkasan faktur di atas daftar |
| SCR-09 | R3 | AppSidebar Kiri | Detail pembayaran + pratinjau bukti | Pratinjau berkas, `button`, `alertdialog` tolak/refund | Bukti ditolak, kelebihan bayar (refund) | Detail satu kolom |
| SCR-10 | R3 | AppSidebar Kiri | Ringkasan semua anak | `card` ringan, `badge` + ikon, tautan aksi | Belum ada anak terhubung | Satu kartu per anak |
| SCR-11 | R3 | AppSidebar Kiri | Surat masuk/keluar + disposisi jabatan | `input`, `select` jabatan, `table` | Nomor surat duplikat | Panel disposisi di bawah detail |
| SCR-12 | R3 | AppSidebar Kiri | KPI pimpinan + ekspor laporan | Metrik nyata, `select` periode, `button` ekspor | Periode kosong | Satu metrik per baris |
| SCR-13 | R1 | Standalone / IA-01 | Lupa password, reset OTP, ganti password pertama, 2FA & perangkat | `card`, `input`, `inputotp`, `alert`, `alertdialog` cabut sesi | OTP kedaluwarsa, wajib ganti password pertama, lockout | Satu kolom fokus penuh |
| SCR-14 | R1 | AppSidebar Kiri | Hak subjek data & pencabutan consent UU PDP | `card`, `switch`/`checkbox`, `alertdialog` cabut consent, `table` riwayat | Pencabutan consent opsional, permintaan ekspor/hapus data | Kartu preferensi satu kolom |
| SCR-15 | R1 | AppSidebar Kiri | Manajemen lembaga (CRUD & konfigurasi) | `table`, `dialog`/`sheet` form, `alertdialog` arsipkan | Kode lembaga duplikat, belum ada lembaga | Daftar ringkas + form sheet |
| SCR-16 | R1 | AppSidebar Kiri | SDM, jabatan & matriks RBAC `position_permission` | `tabs`, `table`, `checkbox` matriks izin, `badge` deny-overrides | Konflik hak (indikator `deny-overrides`), perubahan sensitif butuh konfirmasi | Tabs vertikal + tabel izin gulir internal |
| SCR-17 | R1 | AppSidebar Kiri | Konsol tenant Super Admin Platform | `table` tenant, `dialog` provisi tenant, `badge` status, `alertdialog` suspensi | Tenant belum tersedia, isolasi tenant | Ringkasan status di atas tabel |
| SCR-18 | R2/R5 | AppSidebar Kiri | Izin keluar santri & buku kunjungan asrama | `tabs`, `table`, `dialog` pengajuan/catat tamu, `badge` eskalasi | Penyetuju tidak tersedia (eskalasi), santri belum kembali | Kartu izin/kunjungan satu kolom |
| SCR-19 | R2 | Standalone Publik | Cek status PPDB & daftar ulang publik | `card`, `input` DOB, `badge` tahap bayar, unggah bukti, `button` | Token kedaluwarsa (`X-Link-Token`), DOB tidak cocok, tahap Daftar Ulang | Satu kolom bersih tanpa sidebar admin |

8. Status Prototype Statis & Target Implementasi Aktif
12 berkas HTML di `docs/design/prototype/` berstatus **ARSIP HISTORIS (Phase 3 Baseline)** sesuai keputusan `Q13` (lihat `docs/design/prototype/README.md`). Berkas tersebut dipertahankan utuh semata agar uji regresi lama `tests/a11y/prototype_test.go` tetap hijau, tetapi **bukan** lagi sumber acuan UI aktif. Seluruh implementasi R1, verifikasi WCAG 2.1 AA, uji breakpoint, dan Playwright E2E dijalankan langsung pada layar `templ` di `apps/web` (lihat `docs/design/design-handoff.md` v1.1).
