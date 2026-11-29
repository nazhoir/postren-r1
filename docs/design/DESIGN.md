DESIGN.md: Arah Visual
Produk: Postren — Sistem Manajemen Yayasan & Lembaga Pendidikan
Versi: 1.2
Tanggal: 29 November 2026
Status: Approved — 29 Nov 2026 (remediasi Q13; dasar Phase 3 di phase-3-approval.md)
Document ID: DSN-001
Owner: Product Owner
Last Updated: 29 November 2026
Objective: Memberikan arah visual yang disengaja sebagai filter antislop untuk seluruh UI, menetapkan token OKLCH yang lolos WCAG 2.1 AA secara matematis, dan menyatakannya sesuai implementasi aplikasi.
Assumptions: Web responsif saja (Chrome, Firefox, Safari iOS/macOS, Edge); Android tidak masuk desain Phase 3; nama produk `Postren` dan glyph SVG Postren sudah final (`PL-030`).
Open Questions: Tidak ada pertanyaan identitas terbuka untuk R1; detail komponen modul R4–R7 mengikuti evolusi rilis.
Dependencies: PRD, User Persona, `packages/ui/components.json` (shadcn-templ v2), `packages/ui/styles/globals.css`, antislop core dan skill UI.
Change History: v1.2, 29 November 2026, remediasi Q13 — token OKLCH lolos WCAG 2.1 AA (`--ring`, `--input`, `--muted-foreground`, tombol destruktif), larangan opacity fade `/50` dan `/30` pada focus ring, konsistensi breakpoint, HTMX v2 self-hosted, dan wajib ikon Lucide pada status/error; v1.1, 28 November 2026, token, tipografi, dan shell diselaraskan dengan preset shadcn-templ base-sera/mist; v1.0, 28 November 2026, arah visual disepakati melalui grilling Phase 3.

Design Read: "Reading this as: web app administrasi yayasan untuk staf, guru, dan wali, dengan bahasa visual institutional-calm memakai preset shadcn-templ base-sera/mist, dial ENERGY 1 / RHYTHM 2 / MOTION 1."

1. Dials
| Dial | Nilai | Alasan satu baris |
|---|---|---|
| ENERGY | 1 | Aplikasi administrasi dipakai untuk kerja, bukan promosi; kejelasan lebih penting daripada daya kejut. |
| RHYTHM | 2 | Modul berbeda tetapi perlu struktur yang tetap dikenali; variasi kecil mencegah halaman terasa identik. |
| MOTION | 1 | Pengguna menginput data sensitif; animasi hanya untuk feedback aksi, bukan dekorasi berulang. |

2. Palet dan Token
Sumber kebenaran target implementasi: `packages/ui/styles/globals.css` (disinkronkan pada Tahap 2 remediasi) dan `packages/ui/components.json`. Nilai OKLCH di bawah telah dikoreksi terhadap kontradiksi v1.1 (`--primary` vs `--ring`) agar seluruh pasangan teks dan komponen non-teks lolos **WCAG 2.1 AA** secara matematis.

| Token | Nilai (Light) | Peran | Alasan satu baris |
|---|---|---|---|
| `--background` | `oklch(1 0 0)` | Latar aplikasi | Putih bersih dari preset mist, menjaga keterbacaan tabel dan formulir. |
| `--foreground` | `oklch(0.148 0.004 228.8)` | Teks utama | Kontras 19.71:1 terhadap `--background`, lolos WCAG AA normal. |
| `--card` | `oklch(1 0 0)` | Permukaan kartu | Sama dengan latar, dipisahkan oleh `--border`, bukan bayangan berulang. |
| `--muted` | `oklch(0.963 0.002 197.1)` | Permukaan redam / header tabel | Latar sekunder halus untuk area filter, skeleton, dan banner info. |
| `--muted-foreground` | `oklch(0.49 0.021 213.5)` | Teks sekunder & bantuan field | Dipergelap dari `0.56` agar lolos AA pada `--card` (6.21:1) maupun `--muted` (5.58:1). |
| `--primary` | `oklch(0.488 0.243 264.376)` | Aksi utama dan identitas | Biru institusional preset mist, dipakai pada tombol utama dan focus ring. |
| `--primary-foreground` | `oklch(0.97 0.014 254.604)` | Teks di atas `--primary` | Kontras 6.26:1, lolos WCAG AA normal. |
| `--secondary` | `oklch(0.967 0.001 286.375)` | Permukaan aksi sekunder | Menjaga hierarki aksi tanpa menambah warna inti baru. |
| `--border` | `oklch(0.925 0.005 214.3)` | Garis pemisah struktural | Netral untuk batas kartu, tabel, dan separator non-interaktif. |
| `--input` | `oklch(0.60 0.015 214.3)` | Garis batas kontrol input | Diperjelas dari `0.925` agar batas field/checkbox/select lolos SC 1.4.11 (3.92:1 ≥ 3:1). |
| `--ring` | `oklch(0.488 0.243 264.376)` | Focus indicator (100% opacity) | Disamakan dengan `--primary` (6.82:1 pada putih); **dilarang** memakai fade `/50` atau `/30` pada focus ring. |
| `--destructive` | `oklch(0.577 0.245 27.325)` | Error dan aksi berbahaya | Merah gelap solid; teks di atas tombol destruktif memakai `oklch(0.985 0 0)` (4.56:1 ≥ 4.5:1). |
| `--radius` | `0` | Sudut komponen | Mengikuti preset base-sera yang memakai sudut tajam. |

Dark mode memakai nama token yang sama, didefinisikan ulang di `.dark`:
- `--background`: `oklch(0.148 0.004 228.8)`
- `--foreground`: `oklch(0.987 0.002 197.1)`
- `--card`: `oklch(0.218 0.008 223.9)`
- `--muted`: `oklch(0.275 0.011 216.9)`
- `--muted-foreground`: `oklch(0.723 0.014 214.4)`
- `--primary`: `oklch(0.424 0.199 265.638)`
- `--primary-foreground`: `oklch(0.97 0.014 254.604)`
- `--border`: `oklch(1 0 0 / 10%)`
- `--input`: `oklch(1 0 0 / 40%)` (diperjelas dari `15%` agar batas kontrol input lolos SC 1.4.11 ≥ 3.2:1 pada `--card` gelap)
- `--ring`: `oklch(0.56 0.021 213.5)` pada 100% opacity (3.76:1 ≥ 3:1 pada `--card` gelap; dilarang fade `/50` atau `/30`)
- `--destructive`: `oklch(0.704 0.191 22.216)` untuk teks error/alert di atas `--card` gelap (6.01:1); tombol solid destruktif tetap memakai latar merah gelap `oklch(0.577 0.245 27.325)` dengan teks `oklch(0.985 0 0)` (4.56:1) agar kontras teks tombol selalu ≥ 4.5:1 di kedua tema.

Bukti kontras dihitung secara matematis dari nilai OKLCH di atas (konversi OKLab ke sRGB linier, WCAG 2.1 relative luminance):

| Pasangan | Mode | Rasio | Standar WCAG 2.1 AA | Hasil |
|---|---|---|---|---|
| `--foreground` di atas `--background` | Light | 19.71:1 | ≥ 4.5:1 (SC 1.4.3) | PASS |
| `--primary-foreground` di atas `--primary` | Light | 6.26:1 | ≥ 4.5:1 (SC 1.4.3) | PASS |
| `--ring` (= `--primary`, 100% opacity) di atas `--background` | Light | 6.82:1 | ≥ 3.0:1 (SC 1.4.11) | PASS |
| `--muted-foreground` di atas `--card` | Light | 6.21:1 | ≥ 4.5:1 (SC 1.4.3) | PASS |
| `--muted-foreground` di atas `--muted` | Light | 5.58:1 | ≥ 4.5:1 (SC 1.4.3) | PASS |
| `--input` di atas `--card` / `--background` | Light | 3.92:1 | ≥ 3.0:1 (SC 1.4.11) | PASS |
| `oklch(0.985 0 0)` di atas `--destructive` (tombol destruktif) | Light / Dark | 4.56:1 | ≥ 4.5:1 (SC 1.4.3) | PASS |
| `--destructive` di atas `--card` (teks error & alert) | Light | 4.76:1 | ≥ 4.5:1 (SC 1.4.3) | PASS |
| `--foreground` di atas `--sidebar` | Light | 19.00:1 | ≥ 4.5:1 (SC 1.4.3) | PASS |
| `--foreground` di atas `--background` | Dark | 19.00:1 | ≥ 4.5:1 (SC 1.4.3) | PASS |
| `--primary-foreground` di atas `--primary` | Dark | 8.11:1 | ≥ 4.5:1 (SC 1.4.3) | PASS |
| `--muted-foreground` di atas `--card` | Dark | 7.11:1 | ≥ 4.5:1 (SC 1.4.3) | PASS |
| `--input` (`1 0 0 / 40%`) di atas `--card` | Dark | 3.81:1 | ≥ 3.0:1 (SC 1.4.11) | PASS |
| `--ring` (100% opacity) di atas `--card` | Dark | 3.76:1 | ≥ 3.0:1 (SC 1.4.11) | PASS |
| `--destructive` di atas `--card` (teks error & alert) | Dark | 6.01:1 | ≥ 4.5:1 (SC 1.4.3) | PASS |

Aturan palet dan fokus:
- Maksimal dua warna inti dari preset plus satu netral dan satu status destruktif. Jangan menambah palet baru atau warna aksen dekoratif (tidak ada aksen emas v1.0).
- **Larangan focus-ring fade**: seluruh komponen interaktif (`button`, `input`, `select`, `checkbox`, `a`, tab) wajib memakai `--ring` pada **100% opacity** (`ring-ring`, bukan `ring-ring/50` atau `ring-ring/30`).
- **Status & error wajib teks + ikon Lucide** (R-25): warna tidak pernah menjadi satu-satunya pembeda status, badge, atau pesan error.

3. Tipografi
• `--font-sans: "Geist", ui-sans-serif, system-ui, sans-serif`. Alasan: variabel ini sudah terpasang di `globals.css` dan dipetakan ke `@theme inline`, sehingga dokumen dan aplikasi konsisten.
• `--font-heading: "Inter", ui-sans-serif, system-ui, sans-serif`. Alasan: pasangan heading sudah ditentukan oleh CSS proyek.
• Skala: 12/14/16/20/28/36 px, line-height 1.5 untuk body dan 1.2 untuk heading.
• Panjang baris: maksimal 80 karakter untuk narasi; tabel diformat per kolom, bukan paragraf panjang.
• Dilarang: monospace sebagai estetika, label kecil di atas heading yang mengulang heading (R-06, R-09).

4. Layout, Interaksi, dan Komponen
• **Dua jenis shell**:
  1. **Shell Aplikasi Terautentikasi**: sidebar shadcn-templ di **sisi kiri** memakai `sidebar.Provider`, `AppSidebar`, dan `sidebar.Inset`. Di desktop (`> 1024 px`) sidebar penuh; di tablet (`641–1024 px`) rail collapsible; di mobile (`≤ 640 px`) konten sidebar pindah ke Sheet yang dibuka lewat tombol `"Menu"` berlabel minimal 44×44 px (tanpa bottom navigation, R-24).
  2. **Shell Standalone Publik**: dipakai untuk Login & Klaim Akun (`SCR-01`), Sub-alur Autentikasi (`SCR-13`), Form PPDB Publik (`SCR-04`), dan Cek Status PPDB Publik (`SCR-19`). Tidak menampilkan sidebar administrasi agar publik tidak melihat struktur menu internal.
• **Interaksi parsial**: memakai **HTMX v2 yang di-host sendiri (self-hosted)** di aset statis aplikasi (bukan CDN beta) untuk pembaruan parsial, filter tabel, dan validasi form; seluruh respons HTMX wajib tetap mendukung fallback/pengumuman `aria-live="polite"`.
• Current marker: kombinasi warna, berat, dan bentuk dari state bawaan komponen sidebar, bukan kelas buatan sendiri.
• Kartu: `card.Card` hanya untuk data yang memang perlu dikelompokkan; jangan menyamakan semua modul menjadi kartu identik (R-14).
• Tabel: `table.Table` dengan kolom dari keputusan pengguna; field penentu di awal; menu tiga titik hanya berisi aksi yang benar-benar ada (R-26).
• Field: `field.Field`, `field.Label`, dan `input.Input` dengan label terlihat di atas input dan batas `--input` berkontras ≥ 3:1.
• Ikon: pustaka `lucide` sesuai `components.json`, **wajib** menyertai teks pada badge status dan alert error (R-04, R-25).
• Menu: `menuColor: inverted-translucent` dan `menuAccent: subtle` mengikuti preset. Efek translucen dibatasi pada menu, bukan pada seluruh kartu dan panel.
• Empty state: sebut penyebab dan satu tindakan, misal "Belum ada pendaftar. Buka PPDB untuk mulai menerima pendaftaran." (R-27).
• Loading state: sebut apa yang dimuat; error state: sebut apa yang gagal dan langkah berikutnya.
• Aksi destruktif: wajib memakai `alertdialog.AlertDialog` dengan tombol konfirmasi solid `--destructive` + teks putih `oklch(0.985 0 0)`.

5. Motion
• Hanya transisi untuk aksi pengguna: membuka menu, menyimpan, mengubah status.
• Tidak ada pulse, float, atau auto-play. `prefers-reduced-motion: reduce` dihormati (R-19, R-39).

6. Responsif, Dukungan Browser, dan Aksesibilitas
• Web responsif dengan tiga rentang konsisten di seluruh dokumen:
  - **Mobile (`≤ 640 px`)**: satu kolom, sidebar berpindah ke Sheet dengan tombol `"Menu"` terlihat berlabel Bahasa Indonesia (minimal 44×44 px), tanpa bottom navigation.
  - **Tablet (`641–1024 px`)**: sidebar rail collapsible, tata letak 1–2 kolom sesuai konten.
  - **Desktop (`> 1024 px`)**: sidebar penuh di sisi kiri, tabel multi-kolom, dashboard 2–3 kolom.
• **Browser yang didukung**: Chrome, Firefox, **Safari (iOS & macOS)**, dan **Microsoft Edge** (dua versi stabil terbaru).
• Target interaksi minimal 44×44 px dengan jarak antar target; tidak ada hover-only interaction (R-03).
• Kontras teks minimal 4.5:1 (SC 1.4.3), komponen antarmuka dan focus indicator minimal 3:1 (SC 1.4.11); seluruh bukti ada pada tabel kontras §2.
• Focus indicator memakai `--ring` 100% opacity, keyboard Tab/Enter/Space/Escape berfungsi, dialog dan Sheet memakai `aria-modal="true"` + focus trap serta mengembalikan fokus saat ditutup (R-32).
• `<html lang="id">`, satu `<h1>` per halaman, landmark `<header>`, `<nav>`, `<main>`, dan `<footer>` (wajib berada **di luar** `<main>`), serta judul unik per halaman (R-39).
• Teks bisa dizoom 200% tanpa terpotong atau horizontal scroll; keyboard virtual tidak menutup input yang sedang diisi (antislop-human).

7. Identitas dan Placeholder
• Nama produk: `Postren` (ditetapkan pemilik produk).
• Logo: Glyph SVG Postren + wordmark `Postren` (`PL-030`).
• Tidak ada testimoni, statistik, atau klaim kepatuhan yang belum nyata (R-17, R-36).

8. Delivery Gate & Target Verifikasi Aktif
DESIGN.md ini adalah sumber kebenaran arah visual dan standar WCAG 2.1 AA. Prototype HTML di `docs/design/prototype/` berstatus **Arsip Historis (Phase 3 Baseline)** sesuai Q13; verifikasi aktif aksesibilitas, kontras aktual, zoom 200%, dan E2E dijalankan langsung pada aplikasi `templ` di `apps/web`.
