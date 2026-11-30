# Bukti Kontrol Super Admin Platform (TM-09)

Tanggal eksekusi: 30 November 2026. Bukti dari testcontainers PostgreSQL 17 di mesin pengembangan, bukan staging produksi.

## 1. Implementasi

- `migrations/000011_platform_admin_controls.{up,down}.sql`: menambah `account.mfa_secret` (nullable). `account.two_fa_enabled` dan `session.impersonated_by` sudah ada sejak `000001` dan kini benar-benar dipakai.
- `packages/application/mfa.go`: `MFAService.Enroll` dan `.Verify` dengan port `MFASecretStore` dan `TOTPVerifier`.
- `packages/infrastructure/security/totp.go`: RFC 6238 SHA-1, 6 digit, periode 30 detik, skew satu langkah. Dependensi `github.com/pquerna/otp v1.5.0`.
- `packages/infrastructure/persistence/postgres/mfa.go`: secret dienkripsi AES-256-GCM memakai `ENCRYPTION_KEY` yang sudah ada, disimpan base64 di `account.mfa_secret`, dan `two_fa_enabled` dinyalakan saat enroll.
- `SessionRepository.CreateImpersonated` menolak actor/reason kosong, menulis `session.impersonated_by`, dan membuat entri `audit_log` (`session.impersonate`) dalam transaksi yang sama.

## 2. Eksekusi

```
go build ./...  exit 0
go vet ./...    exit 0
go test -count=1 ./packages/application/... ./packages/infrastructure/security/...  exit 0
go test -count=1 ./packages/infrastructure/persistence/postgres/... \
  -run 'TestMFAEnrollmentEncryptsSecretAndVerifiesCode|TestImpersonatedSessionRecordsActorAndReason|TestSessionRepositoryHashesTokenWithSHA256'
--- PASS: TestSessionRepositoryHashesTokenWithSHA256
--- PASS: TestMFAEnrollmentEncryptsSecretAndVerifiesCode
--- PASS: TestImpersonatedSessionRecordsActorAndReason
go test ./...  exit 0
```

Skenario MFA: enroll → secret tidak muncul plaintext di DB dan `two_fa_enabled=true` → kode TOTP aktual diterima → kode salah ditolak.

Skenario impersonasi: reason kosong ditolak → sesi dibuat dengan `impersonated_by=actor` → `audit_log` berisi `actor_id=actor`, `action=session.impersonate`, dan `reason=triage UAT`.

## 3. Enforcement pada login web

- `AuthService.WithMFA()` dipasang di `apps/web/main.go`; `FindByNIY` kini membaca `u.role` dan `a.two_fa_enabled`.
- `AuthService.LoginWithMFA(ctx, niy, password, code)` dipakai handler `POST /login`. Untuk akun `platform_admin` dengan `two_fa_enabled=true`, kode kosong ditolak `ErrMFARequired`, kode salah menjadi `ErrInvalidCredentials` (generik), kode benar menghasilkan sesi.
- `AuthService.Login` (dipakai endpoint token) tetap gagal tertutup untuk akun tersebut karena tidak membawa kode.
- Form login menambah input opsional `mfa_code` (`data-testid="login-mfa-code"`, `autocomplete="one-time-code"`, `inputmode="numeric"`, `maxlength="6"`) dengan label.
- Test: `TestLoginEnforcesMFAForPlatformAdmin` PASS; `go build`, `go vet`, `go test ./...` exit 0.
- Runtime lokal: `GET /login` 200 dan keempat `data-testid` (`login-niy`, `login-password`, `login-mfa-code`, `login-submit`) hadir.

## 4. Batasan

- Belum ada rute enrollment MFA atau UI console super admin. Tanpa `two_fa_enabled=true`, gate MFA tidak aktif—jadi enforcement saat ini siap pakai tetapi belum bisa diaktifkan pengguna.
- Belum ada endpoint impersonasi yang memanggil `CreateImpersonated`.
- Status TM-09 tetap `PARTIAL`, bukan `VERIFIED`.
- `PLATFORM_DATABASE_URL` sudah memisahkan pool/role; keduanya belum tersedia lewat antarmuka pengguna.
- Migrasi `000011` perlu di-`up` ke staging/produksi oleh DBA; di container test terpasang lewat glob migrasi.
