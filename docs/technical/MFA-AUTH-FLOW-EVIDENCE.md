# Bukti Implementasi Alur MFA

Tanggal: 30 November 2026. Bukti dari mesin pengembangan (PostgreSQL 17 testcontainers + MinIO/Mailpit lokal), bukan staging produksi.

## 1. Penyebab masalah sebelumnya

- Field `mfa_code` berada langsung di form `/login`, tampil sebelum kredensial diverifikasi.
- Gate MFA hanya berlaku untuk `platform_admin` dengan `two_fa_enabled`; pengguna umum dengan MFA aktif lolos.
- Admin tanpa MFA masuk langsung; tidak ada OTP email fallback, walaupun `Notifier.SendOTP` dan tabel `verification` sudah ada.
- Tidak ada status auth sementara: session penuh dibuat di `AuthService.login`, sehingga tidak mungkin ada resend, attempt limit, cooldown, atau pengikatan kode ke challenge.
- `verification` menyimpan nilai plaintext dan tidak punya hash/attempt/cooldown khusus OTP login.

## 2. Alur baru

1. `POST /login` memverifikasi kredensial (lockout + Argon2id) dulu.
2. Keputusan metode:
   - `two_fa_enabled=true` → `totp` (semua role, termasuk pengguna umum);
   - `platform_admin` tanpa MFA → `email_otp`, butuh `email_verified=true`;
   - selain itu → session penuh langsung.
3. Challenge token acak disimpan di cookie HttpOnly `mfa_challenge` (5 menit); hash SHA-256-nya di tabel `auth_challenge`. Tidak ada session cookie pada tahap ini.
4. `GET /mfa/verify` menampilkan "Verifikasi Keamanan" sesuai metode; `POST /mfa/verify` memverifikasi; `POST /mfa/resend` memutar OTP dengan cooldown 60 detik.
5. Session penuh hanya dibuat setelah verifikasi berhasil via `AuthService.CompleteLogin`. Cookie challenge dihapus.
6. `/dashboard` dan rute lain tetap menolak bila hanya ada `mfa_challenge`.

## 3. Perubahan utama

| Lapisan | Perubahan |
|---|---|
| Frontend | `apps/web/components/blocks/login/login_form.templ` — field `mfa_code` dihapus; `apps/web/pages/mfa_verify.templ` dan `apps/web/pages/security_settings.templ` baru |
| Backend | `packages/application/auth_challenge.go`, `packages/application/auth.go` (`LoginWithChallenge`, `CompleteLogin`, `verifyCredentials`), `packages/application/mfa.go` (`Confirm`), `packages/infrastructure/persistence/postgres/auth_challenge.go` |
| Database | `migrations/000012_auth_challenge.{up,down}.sql` — tabel challenge dengan RLS `FORCE`, hash OTP, attempt, resend_at, consumed_at |
| Endpoint | `GET/POST /mfa/verify`, `POST /mfa/resend`, `GET /settings/security`, `POST /settings/security/enroll`, `/confirm`, `POST /app/mfa/*` (existing), `POST /app/platform/impersonate` |
| Notifikasi | `packages/adapter/notification/smtp.go` — pesan OTP tidak lagi menyebut "15 menit" |

## 4. Keamanan OTP

- `crypto/rand` CSPRNG; `randomCode()` sekarang dimodulo 1.000.000 (6 digit pasti).
- Hash OTP: HMAC tenant-scoped `PIIProtector.BlindIndexForTenant` dengan field `auth-otp:<challengeID>`; plaintext tidak disimpan dan tidak di-log.
- TTL 5 menit, sekali pakai (`consumed_at` + transaksi `FOR UPDATE`), maks 5 percobaan, cooldown resend 60 detik, OTP lama diinvalidasi saat resend/issue baru.
- Email OTP hanya dikirim ke `u.email` dengan `email_verified=true`; alamat tidak diambil dari request.
- Error generik; `/api/v1/auth/token` tetap fail-closed (`ErrMFARequired`) dan kontrak 18 operasi tidak diubah.

## 5. Hasil pengujian

```
go build ./...  exit 0
go vet ./...    exit 0
go test ./...   exit 0
```

Unit:
- `TestLoginChallengeDependsOnRoleAndMFAState`: admin TOTP → `totp`; admin tanpa MFA → `email_otp`; staff dengan MFA → `totp`; staff tanpa MFA → session langsung; token endpoint menolak ketiganya.
- `TestAdminWithoutVerifiedEmailIsBlocked`: `ErrChallengeEmailUnverified`.
- `TestEmailOTPChallengeLifecycle`: kode salah ditolak, resend kena cooldown, kode lama tidak berlaku setelah rotate, kode benar sukses, replay ditolak.
- `TestChallengeExpiryAndAttemptLimit`: expired dan 5 attempt ditolak.

Integrasi testcontainers:
- `TestAuthChallengeRepositoryIssueVerifyAndReplay` PASS: OTP tersimpan sebagai hash (bukan plaintext), kode salah ditolak, kode benar mengembalikan `userID`, replay ditolak.

Runtime lokal (admin sementara `99999998`, email terverifikasi, tanpa TOTP):
- `POST /login` → `303 /mfa/verify`, cookie `mfa_challenge` HttpOnly; Mailpit menerima 1 email OTP 6 digit.
- `GET /mfa/verify` 200, `data-testid="mfa-title"` dan `mfa-email-notice` hadir.
- `GET /dashboard` hanya dengan challenge cookie → `303 /login`.
- `POST /mfa/verify` kode salah → 200 dengan `mfa-error`.
- `POST /mfa/verify` kode benar → `303 /dashboard` + cookie `session_id`.
- `GET /dashboard` dengan session cookie → 200.
- Akun uji dihapus dari DB setelah verifikasi.

## 6. Risiko yang masih ada

- Alur TOTP pengguna umum sudah diuji click-through di chromium, firefox, webkit, dan msedge (`tests/e2e/mfa.spec.ts`), tetapi bukan Safari/iOS asli.
- UI tombol resend selalu tampil; server yang menegakkan cooldown, bukan disabled state di klien.
- `POST /mfa/verify` memakai `ratelimit.Login()` (10/menit/IP), bukan limiter khusus per challenge; attempt cap ada di DB.
- Migrasi `000012` belum di-`up` di staging; `BL-004`/`BL-006` tetap terbuka.
- `mfa.spec.ts` memakai akun khusus `E2E_MFA_*`; akun harus di-reset sebelum tiap run karena TOTP bersifat permanen.
