# Bukti Layanan Lokal: Mailpit, MinIO, Turnstile Dummy

Status: konfigurasi dan verifikasi **lokal**. Bukan staging/produksi. Tanggal eksekusi: 30 November 2026.

## 1. Konfigurasi

| Layanan | Sumber | Nilai lokal |
|---|---|---|
| SMTP | `compose.yml` service `mailpit` + `.env.example` | `SMTP_HOST=localhost`, `SMTP_PORT=1026`, `SMTP_USER`/`SMTP_PASSWORD` kosong, web UI `127.0.0.1:8026` |
| Object storage | `compose.yml` service `minio` + `.env.example` | `S3_ENDPOINT=http://localhost:9000`, `S3_BUCKET=postren-dev-files`, `S3_REGION=us-east-1`, kredensial dev lokal |
| CAPTCHA | `.env.example` + `.env` | dummy key resmi Cloudflare: site `1x00000000000000000000AA`, secret `1x0000000000000000000000000000000AA` |

Dummy key diambil dari dokumentasi resmi Cloudflare <https://developers.cloudflare.com/turnstile/troubleshooting/testing/>. Keduanya berlaku di `localhost` tanpa pendaftaran hostname dan tidak memerlukan kode aplikasi baru: `packages/adapter/captcha/turnstile.go` sudah memakai endpoint `siteverify` default.

## 2. Eksekusi dan hasil

### Mailpit

```
Send-MailMessage -SmtpServer 127.0.0.1 -Port 1026 -From ... -To ... -Subject 'FAKER Mailpit check'
MAILPIT_COUNT=1
Subjek teratas: FAKER Mailpit check
```

### MinIO

```
docker compose up -d minio          -> COMPOSE_EXIT=0
MINIO_HEALTH=healthy
mc alias set local http://127.0.0.1:9000 <dev key> <dev secret>  -> Added `local` successfully.
mc mb --ignore-existing local/postren-dev-files                  -> Bucket created successfully
mc ls local                                                      -> 0B postren-dev-files/
MINIO_EXIT=0
```

### Turnstile

```
curl -X POST https://challenges.cloudflare.com/turnstile/v0/siteverify \
  --data-urlencode 'secret=1x0000000000000000000000000000000AA' \
  --data-urlencode 'response=XXXX.DUMMY.TOKEN.XXXX' \
  --data-urlencode 'remoteip=127.0.0.1'

{"challenge_ts":"2026-11-30T03:13:20.961Z","error-codes":[],"hostname":"example.com",
 "metadata":{"result_with_testing_key":true},"success":true}
CURL_EXIT=0
```

### Wiring aplikasi

```
APP_ENV=development, PORT=8091, .env dimuat ke environment
GET http://127.0.0.1:8091/claim  -> CLAIM_STATUS=200
HTML: data-sitekey="1x00000000000000000000AA"
```

Widget dirender dengan dummy site key dari `.env`, artinya konfigurasi sampai ke `templ` tanpa perubahan kode. Server dihentikan setelah pemeriksaan.

## 3. Batasan yang jujur

- Dummy key selalu lolos dan mengembalikan `hostname=example.com`. Pemeriksaan `hostname`/`action`/`cdata` terhadap nilai sendiri **tidak** bisa divalidasi dengan dummy key; harus memakai key nyata.
- Widget dan `siteverify` dummy key tetap memerlukan akses jaringan ke Cloudflare. Ini "lokal" dari sisi domain yang diizinkan, bukan offline penuh.
- Mailpit adalah relay tangkap lokal, bukan SMTP relay produksi. MinIO lokal bukan R2/S3 terenkripsi dengan lifecycle dan RPO. `BL-004` tetap **OPEN** untuk staging/produksi.
- Data yayasan dan peserta di paket pilot adalah faker berlabel, bukan bukti komitmen. `BL-006` tetap **REOPENED**.
