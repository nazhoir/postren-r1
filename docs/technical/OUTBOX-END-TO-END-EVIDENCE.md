# Bukti End-to-End Outbox → Webhook

Tanggal eksekusi: 30 November 2026. Bukti dari mesin pengembangan memakai PostgreSQL 17 via `testcontainers-go`, bukan staging produksi.

## 1. Perubahan

- Producer transaksional: `packages/infrastructure/persistence/postgres/payment.go` menulis baris `payment_ledger` **dan** `outbox_event` (`payment.recorded`) dalam satu transaksi. Tidak ada event jika ledger gagal, dan sebaliknya.
- Fix mismatch receiver: worker sebelumnya meneruskan ID baris outbox sebagai ID subscription. `WebhookService.DeliverToFoundation` kini mencari subscription aktif berdasarkan tenant + event, lalu memanggil `Deliver` per subscription.
- Scheduler: `OutboxRepository.Cleanup` menghapus `outbox_event` dan `idempotency_key` yang `expires_at < now()`, dipanggil ticker 1 jam di `apps/web/main.go` selama worker aktif (butuh `PLATFORM_DATABASE_URL` dan `WEBHOOK_MASTER_SECRET`).

## 2. Eksekusi

```
go build ./...                  BUILD_EXIT=0
go vet ./...                    VET_EXIT=0
go test -count=1 ./packages/infrastructure/persistence/postgres/... \
  -run 'TestPaymentOutboxToSignedWebhook|TestOutboxCleanupPurgesExpiredRows|TestManualPaymentLedger'
ok  postren/packages/infrastructure/persistence/postgres  7.405s
go test ./...
ok  postren/tests/a11y ... (semua paket)  TEST_EXIT=0
```

### Skenario `TestPaymentOutboxToSignedWebhook`

1. Buat yayasan + 2 user (wali dan bendahara) di Postgres nyata.
2. Daftar subscription webhook aktif untuk `payment.recorded` dengan URL `httptest.NewTLSServer`.
3. `PaymentService.Record` → baris outbox diverifikasi ada dengan `event_type=payment.recorded` dan payload memuat `payment_id`.
4. Jalankan `OutboxWorker` nyata terhadap baris tersebut.
5. Receiver menerima POST, `WebhookService.Verify` menerima signature, timestamp, dan nonce → LOLOS.
6. Status outbox berubah menjadi `delivered`.

### Skenario `TestOutboxCleanupPurgesExpiredRows`

Baris outbox dengan `expires_at` 24 jam lalu dipurge oleh `Cleanup`, `n > 0`, dan baris tidak ditemukan lagi.

## 3. Batasan

- Fan-out mengirim ke semua subscription aktif yang mengizinkan event. Jika satu pengiriman gagal, worker retry seluruh event, sehingga subscription yang sudah sukses bisa menerima duplikat. Status per-subscription belum tersimpan; ini perlu tabel/ kolom baru bila duplikat tidak tolerable.
- Scheduler hanya berjalan bila worker aktif. Di dev tanpa `PLATFORM_DATABASE_URL`, log `outbox_worker_disabled` dan pembersihan tidak berjalan.
- Webhook receiver dalam test memakai TLS self-signed yang dipercaya lewat `WithWebhookHTTPClient`; pendaftaran produksi tetap memakai validasi HTTPS + DNS anti-SSRF.
- `DeleteExpired` untuk idempotency kini dipanggil dari `Cleanup` pada pool yang sama; tidak ada scheduler terpisah.
