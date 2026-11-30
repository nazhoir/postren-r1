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

## 3. Batasan

- Belum ada rute/UI console super admin. `MFAService` dan `CreateImpersonated` adalah kapabilitas yang siap dipanggil, belum diwiring ke `AuthService.Login` atau handler.
- MFA belum diwajibkan pada login; status TM-09 tetap `PARTIAL`, bukan `VERIFIED`.
- `PLATFORM_DATABASE_URL` sudah memisahkan pool/role, tetapi MFA onboarding dan audit impersonation belum tersedia lewat antarmuka pengguna.
- Migrasi `000011` perlu di-`up` ke staging/produksi oleh DBA; hanya ter-verify di container test.
