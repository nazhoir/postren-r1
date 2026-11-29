# Dependency & Image Vulnerability Baseline — Postren

- **Snapshot**: 29 November 2026 · **Versi**: 1.1
- **Commit Baseline**: `3b14cee`
- **Status**: **0 temuan HIGH/CRITICAL pada `govulncheck`**; image scan dialihkan ke **Trivy** (menggantikan Docker Scout yang membutuhkan autentikasi Docker Hub).

---

## 1. Baseline `govulncheck` (Go Module & Symbol Reachability)

| Item | Nilai |
|---|---|
| Perintah | `go run golang.org/x/vuln/cmd/govulncheck@v1.10.0 ./...` |
| Tool | `govulncheck v1.10.0` (source/symbol reachability mode) |
| Go Toolchain | `go1.27.4` |
| Database Advisory | `https://vuln.go.dev` (snapshot 2026-11-24T15:56:00Z) |
| Exit Code | `0` |
| Temuan Reachable | `0` |
| Bukti CI | GitHub Actions job `ci`, run `46171670914` (PR #3, commit `956e1c4`) — step `govulncheck` **PASS** (hard gate) |

Karena baseline menghasilkan 0 temuan, belum ada entri MEDIUM yang perlu dicatat pada `docs/08-development-tracking/vulnerability-log.md`.

---

## 2. Container Image Scan (Migrasi Docker Scout → Trivy)

- Dockerfile menghasilkan image final minimal **`alpine:3.20.2`** berisi satu binary Go statis + aset yang di-embed.
- **Keputusan Remediasi (v1.1 / ADR-014)**: Langkah sebelumnya (`docker/scout-action@v1`) gagal terautentikasi di CI (`user githubactions not entitled to use Docker Scout`) dan terpaksa bersifat advisory. CI dialihkan ke **Trivy** (`aquasecurity/trivy-action`, Apache-2.0, tanpa ketergantungan akun/entitlement Docker Hub) untuk memindai `postren/web:$SHA` pada severitas `CRITICAL,HIGH` dengan `--ignore-unfixed`.
- Status gate image scan menjadi **HARD GATE** setelah workflow Trivy aktif pada pipeline CI Tahap 3; hingga workflow tersebut selesai dijalankan dan tercatat run ID-nya, status historis baseline ini tetap dinyatakan jujur sebagai **PENDING TRIVY CI VERIFICATION** (bukan diklaim bersih tanpa bukti run).

---

## 3. Cakupan Dependency R1 & Aset Non-`go.mod`

| Kategori | Komponen | Mekanisme Pemantauan Kerentanan |
|---|---|---|
| Go runtime & direct deps (`go.mod`) | Fiber v3 (`v3.7.0`), `pgx/v5` (`v5.13.0`), `templ`, `shadcn-templ v2`, `x/crypto`, **`go-playground/validator/v10`** (R1) | `govulncheck` di CI (hard gate) + Dependabot mingguan (`gomod`) |
| Build tools di Dockerfile | **`tailwindcss v4.3.3`**, **`Task v3.52.0`** (`go-task/task`) | Pin versi eksplisit + verifikasi checksum saat build; update berkala via PR |
| Frontend asset self-hosted | **HTMX v2 stable** (self-hosted di `apps/web/assets/`, tanpa CDN publik) | Pin versi eksplisit di repo; bebas risiko supply-chain CDN eksternal |
| Base image & OS packages | `alpine:3.20.2` (runtime), `postgres:17-alpine`, `caddy:2-alpine` | Trivy image scan di CI + Dependabot mingguan (`dockerfile`) |
| Ditunda ke R2+ | `samber/hot`, Google OAuth, PWA offline sync | Tidak masuk `go.mod` R1 sehingga tidak menambah attack surface R1 |

---

## 4. Auto-Update Dependency

`.github/dependabot.yml` mengaktifkan pembaruan mingguan untuk `gomod` dan `dockerfile` (maksimal 5 PR terbuka). Dependabot berfungsi sebagai mekanisme pembaruan otomatis, bukan satu-satunya sumber deteksi; sumber kebenaran gate keamanan adalah **`govulncheck`** (Go symbols) dan **Trivy** (OS/image CVE).

---

## 5. Batas yang Jujur

- `govulncheck` hanya melaporkan kerentanan pada simbol yang **reachable** dari kode aplikasi, bukan seluruh paket tak terpakai di `go.sum`.
- Binary build-time (`tailwindcss v4.3.3`, `Task v3.52.0`) dan aset JS self-hosted (`htmx v2`) berada di luar `go.mod`/`go.sum`, sehingga versinya wajib dipin eksplisit dan diperbarui secara terkendali.
- Database advisory diperbarui setiap hari; PR lama dapat gagal di CI meskipun tanpa perubahan kode jika CVE baru terbit.

---

## 6. Kriteria Penerimaan (`TASK-042`)

1. `govulncheck` di CI exit `0` (0 temuan reachable), atau setiap temuan `HIGH`/`CRITICAL` memiliki status `FIXED`/`NOT_APPLICABLE`/`WAIVED` dengan approver bernama.
2. Trivy image scan pada `postren/web:$SHA` exit `0` untuk `CRITICAL,HIGH` (unfixed dicatat di `vulnerability-log.md` dengan owner dan tanggal tinjau).
3. Setiap temuan `MEDIUM`/`LOW` di `vulnerability-log.md` memiliki owner bernama dan due date konkret.
4. Seluruh keterbatasan scan dinyatakan secara jujur tanpa klaim hijau palsu.
