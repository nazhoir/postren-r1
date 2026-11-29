# State Pattern Sheet — Postren

Produk: Postren · Versi: 1.1 · Tanggal: 29 November 2026 · Owner: UX/UI · Ref: TASK-022, UI spec v1.2 §4, DESIGN.md v1.2, Q13, R-25/R-27
Status: Approved — 29 Nov 2026 (remediasi Q13; verifikasi runtime dieksekusi pada layar `templ` langsung di `apps/web`)

## 1. Kosakata State Lengkap

Seluruh state di bawah **wajib** memakai kombinasi **teks + ikon Lucide** (warna tidak pernah menjadi satu-satunya pembeda, R-25), menghormati `prefers-reduced-motion: reduce`, dan memenuhi kontras WCAG 2.1 AA (`≥ 4.5:1` teks; `≥ 3:1` komponen & focus ring 100% opacity tanpa fade `/50` atau `/30`).

| State | Arti | Komponen `packages/ui` | Aturan teks & aksesibilitas |
|---|---|---|---|
| **Empty** | Belum ada data yang cocok atau tersedia, bukan kegagalan sistem | `empty.Empty` / `card.Card` | Sebut penyebab + satu tindakan jelas. Dilarang "No data available". |
| **Loading** | Permintaan data atau proses kirim sedang berjalan | `skeleton.Skeleton` / `spinner.Spinner` | Sebut objek yang dimuat (mis. "Memuat daftar lembaga..."). `aria-busy="true"`; skeleton tidak boleh menjadi konten final. |
| **Error** | Permintaan gagal, jaringan terputus, atau server menolak | `alert.Alert` + `icon` (`AlertCircle`) | Sebut penyebab + langkah berikutnya. Wajib `role="alert"` + `aria-live="polite"`. |
| **Success Feedback** | Aksi simpan, ubah, atau kirim berhasil | `toast.Toast` / `alert.Alert` + `icon` (`CheckCircle2`) | Ringkas, sebut objek yang tersimpan. Wajib `role="status"` + `aria-live="polite"`. Tidak menghilangkan fokus pengguna. |
| **Permission Denied (403)** | Akses ditolak oleh RBAC atau aturan `deny-overrides` | `alert.Alert` / `empty.Empty` + `icon` (`ShieldAlert` / `Lock`) | Jelaskan bahwa peran/jabatan saat ini tidak memiliki izin tanpa membocorkan data sensitif; sediakan tombol kembali ke dashboard atau kontak admin. |
| **Session Expired (401) & Account Lockout** | Sesi berakhir/dicabut, atau akun terkunci (5× gagal → 15 menit) | `alert.Alert` + `dialog.Dialog` + `icon` (`Clock` / `Lock`) | Untuk `401`: arahkan ke `/login?reason=expired` dengan banner jelas; jangan hapus pesan error. Untuk lockout: tampilkan durasi tunggu 15 menit dan tautan `Lupa password?` tanpa membocorkan validitas akun. |
| **Offline / Queued / Syncing / Sync Conflict (R2/R5)** | Kondisi jaringan perangkat lapangan (presensi, kasir, asrama) | `badge.Badge` + `alert.Alert` + `spinner.Spinner` + `dialog.Dialog` + `icon` (`WifiOff`, `Clock`, `RefreshCw`, `AlertTriangle`) | Tampilkan status konektivitas di header layar kerja; tampilkan jumlah antrean lokal; untuk konflik tampilkan perbandingan versi lokal vs server agar petugas memilih resolusi eksplisit. |
| **Destructive Action Confirmation** | Pencegahan salah klik pada aksi berisiko tinggi (hapus, tolak, cabut consent, suspensi) | `alertdialog.AlertDialog` + `button.Button` (solid destructive) | Sebut objek spesifik dan dampak tindakan; tombol batal menjadi fokus aman awal; tombol konfirmasi memakai latar solid `--destructive` (`oklch(0.577 0.245 27.325)`) + teks `oklch(0.985 0 0)`; `Escape` membatalkan dan mengembalikan fokus. |
| **Inline Form Validation** | Input field tidak valid atau kosong saat pengiriman | `field.Field` + `field.Description` + `icon` (`AlertCircle`) | Wajib `aria-invalid="true"` dan `aria-describedby="<id>-error"` pada input; pesan menempel tepat di bawah field terkait dan diringkas di atas form jika > 1 field gagal. |
| **Pagination & Bulk Action** | Navigasi halaman data besar dan tindakan pada banyak baris | `pagination.Pagination` + `checkbox.Checkbox` + toolbar aksi massal + `alertdialog.AlertDialog` | Tampilkan rentang item (mis. "Menampilkan 1–20 dari 84 siswa"); saat ≥ 1 baris dipilih tampilkan toolbar jumlah pilihan + aksi + tombol "Batalkan pilihan"; aksi massal destruktif wajib lewat `alertdialog.AlertDialog`. |

---

## 2. Template Copy per Layar R1

### SCR-01 — Login & Klaim Akun (Shell Standalone)
| State | Copy | Catatan |
|---|---|---|
| Empty | "Masukkan NIY atau email beserta password untuk masuk, atau pilih tab Klaim Akun." | Form kosong bukan error. |
| Loading | "Memverifikasi kredensial, mohon tunggu..." | Tombol submit dinonaktifkan disertai status teks + `spinner.Spinner`; fokus tetap di form. |
| Error (Umum) | "Data tidak cocok. Periksa kembali masukan Anda atau hubungi admin lembaga." | Pesan umum — tidak membocorkan field mana yang salah (AC-01-03-04/05). |
| Error (Privasi Wajib) | "Centang Pemberitahuan Privasi Pendidikan terlebih dahulu untuk melanjutkan klaim akun." | Inline pada blok privasi wajib (Q4). |
| Session Expired (401) | "Sesi Anda telah berakhir. Silakan masuk kembali untuk melanjutkan pekerjaan." | Tampil sebagai banner `alert.Alert` saat redirect `/login?reason=expired`. |
| Account Lockout | "Terlalu banyak percobaan masuk yang gagal. Akun dikunci sementara selama 15 menit. Coba lagi nanti atau gunakan Lupa password." | Dipicu setelah 5× gagal (Q6). |
| Success (Klaim) | "Akun berhasil diklaim. Catat NIY Anda sekarang dan lanjutkan ganti password pada login pertama." | Diikuti redirect/tautan wajib ke `SCR-13`. |

### SCR-02 — Dashboard Yayasan / Lembaga
| State | Copy | Catatan |
|---|---|---|
| Empty | "Belum ada lembaga terdaftar untuk yayasan ini. Tambah lembaga untuk mulai." | Tombol CTA mengarah ke `SCR-15` bila berhak; tanpa angka palsu. |
| Loading | "Memuat ringkasan yayasan..." | Skeleton pada area metrik dan baris tabel. |
| Error | "Ringkasan gagal dimuat. Periksa koneksi lalu coba muat ulang." | Sertakan tombol "Muat ulang" (`hx-get`). |
| Permission Denied (403) | "Jabatan Anda tidak memiliki izin melihat konsolidasi yayasan. Kembali ke dashboard lembaga." | Sesuai aturan `deny-overrides` (Q5). |

### SCR-03 — Data Siswa & Wali (R1)
| State | Copy | Catatan |
|---|---|---|
| Empty (Filter) | "Tidak ada siswa yang cocok dengan filter ini. Ubah filter atau atur ulang pencarian." | Dilengkapi tombol "Atur ulang filter". |
| Empty (Data Kosong) | "Belum ada data siswa aktif pada lembaga ini. Impor data internal atau hubungkan data pendaftaran." | Tidak mengarahkan ke form PPDB publik `SCR-04`. |
| Loading | "Memuat daftar siswa..." | Baris skeleton mengikuti jumlah kolom tabel. |
| Error | "Daftar siswa gagal dimuat. Coba muat ulang atau hubungi admin lembaga." | Wajib ikon `AlertCircle` + teks. |
| Pagination | "Menampilkan 1–20 dari 120 siswa" | Memakai `pagination.Pagination` + `aria-label="Navigasi halaman"`. |

### SCR-13 — Sub-alur Autentikasi (Reset Password, Ganti Password Pertama, 2FA & Perangkat)
| State | Copy | Catatan |
|---|---|---|
| Loading | "Mengirim kode verifikasi ke email terdaftar..." | Tampilkan masa berlaku OTP. |
| Inline Validation | "Password minimal 12 karakter dan berbeda dari password sementara." | `aria-invalid="true"` + `aria-describedby`. |
| Destructive Confirmation | "Cabut sesi pada perangkat ini? Perangkat tersebut harus masuk ulang dengan password dan 2FA." | Memakai `alertdialog.AlertDialog`. |
| Success | "Password berhasil diperbarui. Seluruh sesi lama telah dicabut." | `role="status"` + `aria-live="polite"`. |

### SCR-14 — Hak Subjek Data & Pencabutan Consent UU PDP
| State | Copy | Catatan |
|---|---|---|
| Success (Simpan Preferensi) | "Preferensi persetujuan opsional diperbarui. Pemrosesan yang ditolak langsung diblokir." | Terekam ke audit log (Q4). |
| Destructive Confirmation | "Cabut persetujuan publikasi foto & media? Lembaga tidak akan menggunakan dokumentasi baru untuk publikasi." | Memakai `alertdialog.AlertDialog`. |
| Empty (Riwayat Permintaan) | "Belum ada permintaan ekspor atau penghapusan data pribadi." | Sertakan tombol "Ajukan permintaan data". |

### SCR-15, SCR-16, SCR-17 — Manajemen Lembaga, SDM & RBAC, Konsol Tenant
| State | Copy | Catatan |
|---|---|---|
| Inline Validation (`SCR-15`) | "Kode lembaga sudah digunakan pada yayasan ini. Gunakan kode unik lain." | Menempel pada input kode lembaga. |
| Permission / Deny-Overrides (`SCR-16`) | "Izin ini ditolak secara eksplisit oleh kebijakan deny-overrides pada jabatan aktif." | Badge `ShieldAlert` + teks penjelasan. |
| Destructive Confirmation (`SCR-16`/`SCR-17`) | "Nonaktifkan tenant / cabut jabatan ini? Pengguna terkait akan segera kehilangan akses sesuai kebijakan baru." | Wajib `alertdialog.AlertDialog` dengan tombol solid destructive. |
| Bulk Action (`SCR-16`) | "3 staf dipilih — Tetapkan jabatan atau Batalkan pilihan." | Toolbar muncul di atas tabel saat checkbox aktif. |

---

## 3. Detail Pola Offline & Sinkronisasi (R2/R5 — `SCR-06` & Modul Lapangan)

| Sub-state | Ikon Lucide | Indikator & Copy | Tindakan pengguna |
|---|---|---|---|
| **Offline** | `WifiOff` | Badge: "Offline — perubahan disimpan di perangkat" | Tetap bisa mencatat presensi/kunjungan; tombol kirim berubah menjadi "Simpan ke antrean". |
| **Queued** | `Clock` | Badge: "3 catatan menunggu sinkronisasi" | Tampilkan tombol "Sinkronkan sekarang" saat koneksi kembali. |
| **Syncing** | `RefreshCw` | Banner `aria-live="polite"`: "Menyinkronkan 3 catatan ke server..." | Hindari penutupan tab; tampilkan progres (`progress.Progress`). |
| **Sync Conflict** | `AlertTriangle` | Dialog `aria-modal="true"`: "Konflik data pada absensi Ahmad (Kelas 7A): catatan perangkat vs pembaruan server." | Pengguna wajib memilih "Gunakan data perangkat" atau "Gunakan data server" sebelum antrean ditandai selesai. |

---

## 4. Pemetaan Komponen `packages/ui` & Token WCAG 2.1 AA

Tidak ada token `--destructive-foreground` di `packages/ui/styles/globals.css`. Gunakan pemetaan token aktual berikut:

| Kebutuhan | Komponen `packages/ui` | Token & Aturan Warna |
|---|---|---|
| Placeholder loading | `skeleton.Skeleton`, `spinner.Spinner`, `progress.Progress` | `--muted`, `--card`, `--primary` |
| Alert error / 403 / 401 | `alert.Alert` + `icon` (`AlertCircle` / `ShieldAlert`) | Teks & ikon `--destructive` di atas `--card` (4.76:1 light / 6.01:1 dark), border `--destructive` |
| Tombol aksi destruktif | `button.Button` (varian destructive) | Latar solid `oklch(0.577 0.245 27.325)` + teks `oklch(0.985 0 0)` (4.56:1 ≥ 4.5:1 di light & dark) |
| Konfirmasi destruktif | `alertdialog.AlertDialog` | Latar `--card`, batas `--border`, tombol konfirmasi solid destructive di atas |
| Validasi inline per field | `field.Field`, `field.Description`, `input.Input` + `icon` | Batas input `--destructive`, teks `--destructive` di atas `--card`, `aria-invalid="true"` |
| Umpan balik sukses | `toast.Toast` / `alert.Alert` + `icon` (`CheckCircle2`) | Latar `--card`, border `--primary`, teks `--foreground` (`role="status"`, `aria-live="polite"`) |
| Empty state | `empty.Empty` / `card.Card` + `icon` | Teks `--foreground` + penjelasan `--muted-foreground` (6.21:1 pada `--card`, 5.58:1 pada `--muted`) |
| Badge status & offline | `badge.Badge` + `icon` Lucide wajib | `--primary` / `--secondary` / `--destructive` + teks eksplisit (R-25) |
| Paginasi & aksi massal | `pagination.Pagination`, `checkbox.Checkbox`, `button.Button` | Batas kontrol `--input` (≥ 3.8:1), focus ring `--ring` 100% opacity (tanpa `/50` atau `/30`) |

---

## 5. Batas Verifikasi

- Dokumen ini adalah spesifikasi pola resmi untuk implementasi `templ` di `apps/web` (`TASK-024..029` dan remediasi Tahap 2).
- Seluruh state di atas diverifikasi secara runtime (keyboard, screen reader live region, kontras terukur, zoom 200%, dan E2E Playwright) langsung pada aplikasi `templ` di `apps/web` (Tahap 4), bukan pada prototype HTML statis yang telah diarsipkan (Q13).
