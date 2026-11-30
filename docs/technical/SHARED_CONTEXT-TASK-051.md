# SHARED CONTEXT: TASK-051 sisa gap keamanan

Status: **CONTRACT LOCKED**. Kontrak bersama untuk tim `agent-orchestrator` yang menutup tiga gap TASK-051: nonce replay, anti-SSRF, dan outbox worker/retry. Perubahan kontrak wajib diumumkan sebelum implementasi.

## GOAL

Menutup gap keamanan yang masih tercatat di `task-status.md` baris TASK-020, TASK-043, dan TASK-051 tanpa menambah migrasi atau dependency baru, dan tanpa mengubah rute web yang sudah terverifikasi.

## DELIVERABLES

1. Webhook nonce replay protection yang menolak nonce yang sudah dipakai dalam grace window.
2. Anti-SSRF pada semua outbound HTTP yang URL-nya bisa dipengaruhi input eksternal.
3. Outbox worker/retry yang memakai tabel `outbox_event` dan menghormati trigger immutability dari `000010`.
4. Test unit/integrasi untuk masing-masing kemampuan.
5. Rekonsiliasi status TASK-020/043/051 hanya jika bukti nyata tersedia.

## CONSTRAINTS

- Go 1.27.4, Fiber v3, pgx/v5, arsitektur `domain → application → adapter → infrastructure`.
- Tenant selalu dari `domain.WithTenant(ctx, foundationID)`; tidak ada `foundation_id` dari body.
- Tidak ada migrasi baru. Gunakan tabel yang sudah ada.
- Tidak ada dependency baru.
- Tidak mengubah `apps/web/main.go` rute yang sudah ada; hanya seam startup/shutdown bila worker perlu dijalankan.
- Tidak mengubah `openapi.yaml` tanpa kesepakatan terpisah.
- Tidak mengubah kontrak rute dan selector `data-testid` yang sudah dikunci.
- Semua klaim harus disertai bukti perintah dan hasil nyata.

## BUKTI YANG SUDAH ADA

- `main` di `a1f9728`; PR #1–#12 MERGED; CI 4/4 SUCCESS.
- `000010` terpasang di database dev lokal; CI menjalankan `up/down/up` + seed dua kali.
- Webhook HMAC per tenant + rotasi + grace 5 menit sudah ada dan teruji.
- Tidak ada kode `OutboxWorker` yang ditemukan pada inspeksi awal.
- `task-status.md` masih menandai TASK-020/043/051 IN REVIEW dengan gap nonce/SSRF/outbox.

## KEPUTUSAN WAVE 0 (dari discovery, mengikat semua role)

1. Tidak ada tabel nonce. Replay protection memakai `idempotency_key` yang sudah ada, dengan namespace `method="WEBHOOK"`, `path=subscriptionID`, dan `key` yang diawali prefix khusus agar tidak bertabrakan dengan `Idempotency-Key` API. `RowsAffected()==0` pada `ON CONFLICT DO NOTHING` berarti replay. Pembersihan memakai `DeleteExpired` yang sudah ada.
2. Nonce hanya diklaim **setelah** verifikasi HMAC berhasil, agar request tanpa signature tidak bisa membakar slot nonce. Error baru: `ErrWebhookNonceReplayed`.
3. `WebhookService.Verify` adalah satu-satunya seam untuk penolakan replay. Test integrasi `postgres/webhook_integration_test.go:56-76` memakai nonce yang sama dua kali dan wajib diperbarui ke nonce baru plus assertion replay ditolak. Fake store di `handlers_token_test.go` wajib mengimplementasikan method baru.
4. Anti-SSRF sudah punya primitive yang teruji: `ValidateWebhookURLWithLookup` dan `NewSafeHTTPClient` di `packages/infrastructure/security/webhook.go`. Keduanya belum dipakai di produksi. Saat pendaftaran webhook, naikkan `ValidateWebhookURL` ke `ValidateWebhookURLWithLookup` memakai resolver DNS nyata; ini menutup DNS rebinding. Jangan mengganti client global Turnstile/apiclient karena test `httptest` memakai loopback.
5. Belum ada delivery webhook dan belum ada penulis `outbox_event` di kode produksi. Worker tidak boleh mengklaim `delivered` tanpa deliverer nyata. Deliverer akan memakai `NewSafeHTTPClient` + `Sign`, sehingga SSRF dan outbox menjadi satu jalur keluar yang aman.
6. Worker memakai tabel `outbox_event` yang sudah ada; trigger `000010` hanya mengizinkan update pada `status`, `attempts`, `last_error`, `next_attempt_at`, `processed_at`, `expires_at`. Worker dilarang menulis kolom immutable.
7. Karena `outbox_event` FORCE RLS, worker harus memakai pool `PLATFORM_DATABASE_URL` (`postren_platform_admin`, BYPASSRLS) yang sudah ada di bootstrap DB. Jika `PLATFORM_DATABASE_URL` kosong, worker tidak dijalankan dan ini harus dicatat, bukan dijadikan silent zero-row poll.
8. Startup/shutdown worker hanya menyentuh `buildDeps` dan closure `cleanup` sebelum `pool.Close()`. Tidak ada perubahan rute atau `api.Deps`.
9. Tidak ada klaim `DONE` untuk TASK-051 sampai test nyata dijalankan dan CI hijau. TASK-020/043 hanya diperbarui bila bukti mencakup bagian mereka.

## OWNERSHIP RENCANA

| Artifact | Owner | Verifier |
|---|---|---|
| Nonce replay storage + service | Backend A | Reviewer |
| Anti-SSRF pendaftaran webhook | Backend B | Reviewer |
| Outbox repository + worker + deliverer | Backend C | Reviewer |
| Wiring startup/shutdown | Orchestrator | Reviewer |
| Test unit/integrasi untuk ketiga jalur | QA + masing-masing Backend | Reviewer |
| Kontrak dan seam ini | Orchestrator | semua |

## RISIKO

- Trigger `outbox_event` hanya mengizinkan UPDATE pada kolom status pengiriman; worker harus mematuhi batas ini.
- Grace window webhook berarti nonce harus disimpan minimal selama grace + toleransi clock skew.
- Daftar host yang diizinkan untuk webhook harus berasal dari konfigurasi, bukan dari request.
- Perubahan pada `apps/web/main.go` berisiko mengganggu rute yang sudah PASS; hanya menyentuh wiring background service.

## DEFINITION OF DONE

- Sembilan belas/dua puluh item yang diimplementasikan memiliki test yang dijalankan, bukan hanya ditulis.
- `go build ./...` dan `go test -count=1 ./...` exit 0.
- CI 4/4 job SUCCESS setelah PR.
- Tidak ada klaim `DONE` yang melampaui bukti; update status hanya untuk bagian yang terverifikasi.

## WAVE 1 (30 November 2026)

Melengkapi kontrak di atas tanpa migrasi atau dependency baru:

1. Producer transaksional berada di `PaymentRepository.Append`: `payment_ledger` dan `outbox_event` untuk `payment.recorded` ditulis dalam satu transaksi yang sama.
2. `OutboxEvent.ID` adalah ID baris outbox, **bukan** ID subscription. Deliverer tidak boleh meneruskannya ke `WebhookService.Deliver`. Seam baru `DeliverToFoundation(ctx, foundationID, eventType, payload)` mencari subscription aktif yang mengizinkan event.
3. `OutboxRepository.Cleanup` menghapus `outbox_event` dan `idempotency_key` yang sudah `expires_at < now()`, dijalankan ticker 1 jam oleh startup worker. Tetap tidak berjalan bila worker disabled.
4. Bukti eksekusi dan batasan fan-out/duplikat: `docs/technical/OUTBOX-END-TO-END-EVIDENCE.md`. TASK-020/051 tetap IN REVIEW.
