# Evidence Log — Design Handoff & Verifikasi Aksesibilitas

Produk: Postren · Versi: 1.1 · Tanggal pembaruan terakhir: 29 November 2026 · Owner: UX/UI + QA · Ref: TASK-021, TASK-023, TASK-031, Q13
Prinsip: setiap baris menyatakan secara jujur apa yang **diverifikasi** dan apa yang **tidak** diverifikasi. Jangan mengubah status menjadi PASS penuh tanpa bukti runtime pada aplikasi hidup.

---

## Pembaruan 29 Nov 2026 (Q13 — Pengarsipan Prototype Statis & Transisi Verifikasi ke Live `templ` App)

Sesuai keputusan **Q13** pada rencana remediasi Postren:

1. **Pengarsipan Prototype Statis (`docs/design/prototype/`)**: 12 berkas HTML prototipe Phase 3 beserta `app.js` dan `styles.css` resmi ditetapkan sebagai **ARSIP HISTORIS (Phase 3 Baseline)** (lihat `docs/design/prototype/README.md`). Seluruh 12 berkas HTML dipertahankan utuh (read-only/frozen) agar uji regresi lama `tests/a11y/prototype_test.go` (`TestPrototypeAccessibilityInvariants`) tetap hijau.
2. **Transisi Target Verifikasi Aktif**: Seluruh verifikasi aksesibilitas (WCAG 2.1 AA, axe-core, kontras terukur, `<footer>` di luar `<main>`, `aria-modal="true"` + focus trap, `aria-live="polite"`, browser zoom 200%, breakpoint Mobile/Tablet/Desktop di Chrome/Firefox/Safari/Edge, dan E2E Playwright) **berpindah sepenuhnya ke aplikasi `templ` langsung di `apps/web`** pada Tahap 2 & Tahap 4 (8 layar wajib R1: `SCR-01`, `SCR-02`, `SCR-03`, `SCR-13`, `SCR-14`, `SCR-15`, `SCR-16`, `SCR-17`).
3. **Koreksi Catatan Historis**:
   - Catatan lama pada `design-handoff.md` v1.0 mengenai penghapusan tautan `03-siswa.html -> 04-ppdb-form.html` telah dikoreksi; arsip `03-siswa.html` memang masih menyimpan tautan tersebut, sementara implementasi aktif `SCR-03` di `apps/web` memisahkan manajemen siswa internal dari PPDB publik.
   - Catatan lama pada `accessibility-checklist.md` v1.0 baris 17 telah dikoreksi: `aria-label="Navigasi seluler"` berada pada `#mobileMenu` (`role="dialog"`), sedangkan `#menuButton` memakai label teks terlihat `"Menu"`.
   - Bukti matematis kontras OKLCH terbaru (WCAG 2.1 AA SC 1.4.3 & SC 1.4.11) tercatat pada `DESIGN.md` v1.2 §2 (`EV-12` di bawah).

| ID | Lingkup Verifikasi Aktif (Tahap 1D–Tahap 4) | Metode | Hasil | Bukti | TIDAK diverifikasi |
|---|---|---|---|---|---|
| **EV-12** | Bukti matematis token OKLCH WCAG 2.1 AA (`DESIGN.md` v1.2 & `UI-Design-Specification.md` v1.2) | Konversi OKLab ke sRGB linier & rasio luminansi WCAG 2.1 untuk 15 pasangan Light/Dark | **PASS (matematis)** — Light `--ring`/white 6.82:1, `--muted-foreground`/`--card` 6.21:1, `--muted-foreground`/`--muted` 5.58:1, `--input`/`--card` 3.92:1, tombol destruktif `0.985`/`0.577` 4.56:1, Dark `--input(40%)`/`--card` 3.81:1, Dark `--ring`/`--card` 3.76:1 | Tabel bukti kontras `DESIGN.md` v1.2 §2 | Sinkronisasi `packages/ui/styles/globals.css` (Tahap 2) & pengukuran kontras render browser (Tahap 4) |
| **EV-13** | Uji regresi arsip prototipe (`tests/a11y/prototype_test.go`) | `go test ./tests/a11y/...` | **PASS (arsip terjaga)** — 12 berkas HTML utuh, semua tautan lokal valid, `lang="id"`, 1 `<h1>`, skip link, `#menuButton`, `#mobileMenu` | Output `go test ./tests/a11y/...` | Tidak mewakili kepatuhan UI aplikasi hidup `apps/web` |
| **EV-14** | Verifikasi runtime `apps/web` R1 (`SCR-01..03`, `SCR-13..17`): Playwright + axe-core + keyboard + zoom 200% + Safari/Edge/Chrome/Firefox | Pengujian browser nyata pada aplikasi `templ` hidup | **PENDING (Tahap 4)** — menunggu sinkronisasi token & implementasi layar R1 pada Tahap 2 | Akan dicatat pada log eksekusi Tahap 4 | Seluruh runtime check `apps/web` |

---

## Arsip Bukti Historis Phase 3 (29 November 2026 — Prototype Statis)

Catatan di bawah ini dipertahankan sebagai jejak audit historis pemeriksaan pada 12 berkas arsip `docs/design/prototype/`.

### 1. Inspeksi Statis & Click-Through Awal (TASK-021)

| ID | AC / temuan | Metode | Hasil | Bukti | TIDAK diverifikasi |
|---|---|---|---|---|---|
| EV-01 | 12 layar arsip tercapai tanpa dead link | Python: kumpulkan semua `href="*.html"` dari 12 file, cek eksistensi target | **PASS (statis — arsip)** — 12 file, 12 target unik, 0 missing | Output: `html files: 12`, `unique html targets: 12`, `missing: []` | Render visual, klik native, CTA fungsional |
| EV-02 | 5 diagram `User-Flow.md` punya cabang sukses/alternatif/error | Inspeksi diagram Mermaid & tabel state (`User-Flow.md` v1.1 → diperbarui v1.2) | **PASS (statis)** — 5 flowchart dengan cabang eksplisit; telah diremediasi pada v1.2 (Q4/Q6/Q7) | `User-Flow.md` v1.2 | Render Mermaid interaktif di browser |
| EV-03 | Keyboard traversal (arsip) | Python: cek `class="skip"`, `<h1>`, dan handler di `app.js` pada 12 file | **PASS (statis — arsip)** — 12 skip link, 1 `<h1>` per layar; `menuButton`, `mobileMenu`, `Escape`, `setMenu`, `addEventListener`, `stateBox`, `feedback` ada di `app.js` | Output pemeriksaan atribut | Focus-trap penuh, `aria-modal`, `<footer>` di luar `<main>` |
| EV-04 | Pemetaan layar R1 di `design-handoff.md` | Baca `design-handoff.md` (diperluas v1.1 menjadi 8 layar R1) | **PASS** — 8 layar wajib R1 (`SCR-01..03`, `SCR-13..17`) dipetakan ke route `apps/web` | `design-handoff.md` v1.1 | Implementasi runtime Tahap 2 |
| EV-05 | Click-through 12 layar arsip (R-16) | Browser nyata 12 layar arsip + klik interaktif | **PASS (runtime — arsip)** — 12/12 layar diklik; "Lihat berkas" memberi feedback; portal wali memakai tombol feedback; 0 dead link | Bagian verifikasi browser historis di bawah | Navigasi nyata, validasi form, focus-trap dialog (berpindah ke `EV-14`) |

### 2. Verifikasi Browser Historis pada Arsip Prototype (29 November 2026)

Metode historis: 12 prototype disajikan lewat `python -m http.server` dari root repo di `127.0.0.1:8766` (`/docs/design/prototype/...`), dibuka di browser dengan CSS utama termuat.

| ID | AC / temuan | Metode | Hasil | TIDAK diverifikasi |
|---|---|---|---|---|
| EV-06 | Keyboard traversal arsip (R-32) | Tab berurutan + klik Menu + Escape di browser | **PASS (interaktif — arsip)** — urutan Tab sesuai DOM; klik Menu memindahkan fokus ke `#closeMenu`; Escape menutup sheet dan mengembalikan fokus ke `#menuButton`. | Focus-trap penuh & `aria-modal` (berpindah ke `EV-14`) |
| EV-07 | Breakpoint 375/768/1440 arsip (R-03) | `scrollWidth` vs `clientWidth` pada 12 layar di 3 lebar | **Awalnya FAIL pada `07-nilai.html`**, kemudian ditutup via `.table-scroll` (`A11Y-05`, terverifikasi `375/375` pada putaran PL-038/039) | Target 44 px & kontras terukur (berpindah ke `EV-14`) |
| EV-08 | Click-through 12 layar arsip (R-16) | Klik tombol/link sungguhan, baca `#feedback` dan URL | **BUKTI TERKOLEKSI (arsip)** — 0 `[REAL DATA]`, 0 "Coming soon"; catatan drift historis (`03-siswa.html` ke `04-ppdb-form.html`, `01-login.html` tanpa validasi nyata) kini didokumentasikan di `prototype/README.md` | Submit/validasi nyata (berpindah ke `EV-14`) |
| EV-09 | Zoom 200% (arsip) | Proxy CSS `zoom:2` di browser | **NOT VERIFIED** — bukan browser zoom asli | Browser zoom 200% asli & `prefers-reduced-motion` (berpindah ke `EV-14`) |
| EV-10 | Dark mode (arsip) | Klik toggle, baca class `html` & label tombol | **PASS (interaktif — arsip)** — `html` menjadi `dark`, label berubah "Mode terang", state bertahan lintas navigasi | Kontras render aktual di dark mode (berpindah ke `EV-14`) |
| EV-11 | QA breakpoint SCR-01–03 arsip (TASK-031) | Browser nyata 375/768/1440 px pada `01-login.html`, `02-dashboard.html`, `03-siswa.html` | **PASS (arsip)** — 9/9 kombinasi `scrollWidth == clientWidth`, tepat 1 `<h1>`, 0 entri console | Screenshot per breakpoint, browser zoom 200%, dan kontras aktual `apps/web` (berpindah ke `EV-14`) |
