# Bukti Adapter Penyimpanan S3/MinIO

Tanggal eksekusi: 30 November 2026. Lingkungan: MinIO lokal dari `compose.yml` (`127.0.0.1:9000`), bucket `postren-dev-files`. Bukan R2/S3 produksi.

## 1. Implementasi

`packages/infrastructure/storage/s3.go`:

- `ConfigFromEnv()` membaca `S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_REGION`, `S3_USE_SSL`.
- Kunci objek: `{foundation_id}/{category}/{uuid v7}`. Segment divalidasi (tidak boleh kosong, `.`, `..`, `/`, `\`, `%`).
- `Put` memeriksa `Content-Type` yang dideklarasikan **dan** magic bytes aktual. Kategori yang diizinkan: `payment-proof`, `ppdb-document` dengan PDF/JPEG/PNG.
- `Get` menolak kunci di luar prefix tenant.
- `PresignGet` menghasilkan URL unduh berumur maksimal 1 jam, juga menolak kunci tenant lain.
- `EnsureBucket` membuat bucket privat bila belum ada.

Ketergantungan baru: `github.com/minio/minio-go/v7 v7.4.1`.

## 2. Eksekusi

```
go test -count=1 ./packages/infrastructure/storage/... -v
=== RUN   TestDetectMIMEAndValidation    --- PASS
=== RUN   TestPutRejectsMismatchBeforeUpload --- PASS
=== RUN   TestS3StoreRoundTripAgainstLocalMinIO --- PASS (bukan SKIP)
ok  	postren/packages/infrastructure/storage  1.646s
go test ./...  TEST_EXIT=0
```

Skenario integrasi: PDF di-`Put` → kunci diawali `foundation-e2e/payment-proof/` → `Get` mengembalikan byte dan `application/pdf` identik → `Get`/`PresignGet` dengan tenant lain ditolak `ErrInvalidKey` → URL presigned di-`GET` via HTTP mengembalikan 200 dan byte identik.

## 3. Rute HTTP

- `POST /app/files`: sesi + CSRF, multipart `file` dan `category`, validasi MIME + magic bytes oleh adapter, mengembalikan `{key}`.
- `GET /app/files/*`: sesi + tenant, `Get` menolak kunci di luar prefix tenant, mengembalikan byte dengan `Content-Type` asli.
- Eksekusi runtime lokal: upload PDF `201` dengan kunci `.../payment-proof/<uuid>`, unduh `200` `application/pdf`, byte identik.

## 4. Batasan

- MinIO lokal bukan bucket produksi terenkripsi dengan lifecycle/RPO. `BL-004` tetap OPEN.
- Status `VERIFIED` berlaku untuk mesin pengembangan, bukan staging/produksi.
- Tidak ada UI unggah/unduh; rute dipanggil langsung lewat HTTP.
