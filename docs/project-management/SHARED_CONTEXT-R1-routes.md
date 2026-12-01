# SHARED CONTEXT: R1 empat rute yang hilang

Status: **IMPLEMENTED AND VERIFIED**. Dokumen ini adalah kontrak bersama untuk tim yang dibentuk dengan `agent-orchestrator`. Perubahan kontrak wajib diumumkan sebelum implementasi. Catatan tindak lanjut: flag `Saved`/`Duplicate` kini memakai flash token sekali pakai di cookie HttpOnly, bukan query string yang bisa dipalsukan; POST admin kini memeriksa role kanonik dari database (`platform_admin`/`staff`, absensi juga `teacher`) dan menolak dengan 403 bila peran tidak sesuai.

## GOAL

Menutup 4 rute R1 yang belum ada di aplikasi `templ` live sehingga 16 instance Playwright yang saat ini di-skip dapat dijalankan, dan `TASK-038` mendekati syarat 100% skenario R1.

## DELIVERABLES

- `/institutions`: daftar lembaga, buat lembaga, jabatan, tahun ajaran aktif tunggal.
- `/staff`: daftar dan pembuatan jabatan (bila tidak digabung ke `/institutions`).
- `/settings/privacy`: privacy notice wajib, consent opsional, tolak dengan dialog konfirmasi, jejak audit.
- `/attendance`: formulir absensi per lembaga, tanggal, siswa, state sukses/duplikat/kosong.
- Update 3 spec Playwright yang di-skip agar bisa berjalan dengan selector dan rute ini.
- Bukti verifikasi: `go test -count=1 ./...`, `go build ./...`, `templ generate`, Playwright 4 project.

## CONSTRAINTS

- Go 1.27.4, Fiber v3, templ v0.3.1118, PostgreSQL 17, HTMX self-hosted. Tanpa dependency baru.
- Semua penulisan data wajib memakai tenant dari konteks (`domain.WithTenant`, `app.foundation_id`), bukan body.
- Rute bertema memakai `sessionTenantContext`; halaman publik tetap `tenantContext`.
- UI mengikuti `DESIGN.md`: dial ENERGY 1 / RHYTHM 2 / MOTION 1, OKLCH AA, target ≥44 px, empty/loading/error states, 375/768/1440 px, focus ring `--ring` 100%, tanpa em dash pada teks baru.
- Branch protection aktif di `main` dan `develop`; semua perubahan masuk lewat PR + CI hijau.
- Tidak mengubah kontrak `openapi.yaml` tanpa persetujuan bersama.

## CURRENT STATE (dari inspeksi sebelumnya)

- 24 PASS / 16 SKIP / 0 FAIL Playwright di 4 browser.
- 16 SKIP berasal dari 4 definisi × 4 browser: `UAT-ADM-02`, `UAT-ADM-04`, `UAT-GRU-02`, dan klaim (klaim sudahaktif setelah `E2E_CLAIM_NIY`).
- Rute yang ada: `/`, `/login`, `/claim`, `/change-password`, `/dashboard`, `/students`, `/app/api-tokens`, `/app/tenant-switch`, `/healthz`, `/readyz`, `/api/v1/*`. `/siswa` sudah dihapus tanpa alias.
- Layanan yang sudah ada: `OrganizationService`, `AttendanceService`, `ConsentService`, `UserService`, `AuditService`, beserta repository Postgres.
- `000010` sudah terpasang di database dev lokal; tabel `classroom`, `subject`, `major`, `academic_year`, `attendance`, `consent` tersedia.

## CONTRACT: rute dan selector

| Rute | Metode | Field / aksi | Selector yang diharapkan spec |
|---|---|---|---|
| `/institutions` | GET | daftar lembaga + form jabatan + tahun ajaran | `institution-list`, `institution-create`, `institution-name`, `institution-submit`, `institution-saved`, `position-list`, `position-create`, `position-name`, `position-submit`, `position-saved`, `academic-year-create`, `academic-year-name`, `academic-year-active`, `academic-year-submit`, `academic-year-list`, `academic-year-active-row` |
| `/staff` | GET | daftar staf / jabatan (bila dipisah dari `/institutions`) | `position-list`, `position-create`, `position-name`, `position-submit`, `position-saved` |
| `/settings/privacy` | GET | privacy notice, consent opsional, tolak + dialog, audit | `privacy-notice`, `consent-purpose`, `consent-optional`, `consent-decline`, `consent-confirm-dialog`, `consent-confirm`, `consent-audit`, `consent-empty` |
| `/attendance` | GET/POST | lembaga, siswa, tanggal, hadir, simpan, duplikat, kosong | `attendance-form`, `attendance-institution`, `attendance-student`, `attendance-date`, `attendance-present`, `attendance-submit`, `attendance-saved`, `attendance-duplicate-error`, `attendance-empty` |

## DATA CONTRACT (Frontend defines these structs in `apps/web/pages/page_data.go`; Backend constructs them)

```go
type InstitutionView struct { ID, Name, Type, EducationLevel string }
type PositionView struct { ID, Name string }
type AcademicYearView struct { ID, InstitutionID, Name string; Active bool }
type InstitutionsData struct {
    Institutions []InstitutionView
    Positions []PositionView
    AcademicYears []AcademicYearView
    Teams []sidebarblock.Team
    FieldErrors login.FieldErrors // from apps/web/components/blocks/login
    Saved bool
    Loading bool
    ErrorMessage string
}
type AssignmentView struct { ID, UserID, UserName, InstitutionID, InstitutionName, PositionID, PositionName, ValidFrom string }
type StaffData struct {
    Positions []PositionView
    Assignments []AssignmentView
    Teams []sidebarblock.Team
    FieldErrors login.FieldErrors
    Saved bool
    ErrorMessage string
}
type ConsentPurposeView struct { Purpose, Label string; Granted, Optional bool }
type ConsentEntryView struct { Purpose, Status, RecordedAt string }
type PrivacyData struct {
    NoticeAcknowledged bool
    Purposes []ConsentPurposeView
    Audit []ConsentEntryView
    Teams []sidebarblock.Team
    Saved bool
    ErrorMessage string
}
type AttendanceStudent struct { ID, Name, InstitutionID, Status string }
type AttendanceData struct {
    Students []AttendanceStudent
    Institutions []InstitutionOption // existing type in page_data.go
    Teams []sidebarblock.Team
    Date string
    InstitutionID string
    FieldErrors login.FieldErrors
    Saved bool
    Duplicate bool
    Loading bool
    ErrorMessage string
}
```

Aturan: `Saved` dan `Duplicate` hanya boleh bernilai true bila benar-benar terjadi, bukan placeholder. `FieldErrors` memakai `login.FieldErrors` agar pola `AriaFor`existing bisa dipakai ulang.

## FILE OWNERSHIP

| Artifact | Owner | Others |
|---|---|---|
| Kontrak dan asumsi ini | Analyst / Orchestrator | C: semua |
| `apps/web/main.go` dan wiring service | Backend | C: Frontend, QA |
| Metode application/repository baru bila perlu | Backend | C: QA |
| `.templ` baru dan `*_templ.go` hasil generate | Frontend | C: Backend, QA |
| `tests/e2e/*.spec.ts` dan README E2E | QA | C: Frontend |
| Review seluruh perubahan | Reviewer | tidak menulis file |

## SKILLS YANG DIPAKAI

- Backend: `golang-context`, `golang-error-handling`, `golang-security`, `golang-testing`, `clean-architecture`.
- Frontend: `antislop`, `antislop-ui`, `antislop-human`, `antislop-layoutmobile`, `templ-syntax`, `templui`, `tailwind-css-patterns`.
- QA: `golang-testing` (untuk pola test dan evidence), `antislop` (R-35 click-through).
- Reviewer: `code-review`, `golang-security`.

## KEPUTUSAN WAVE 0 (berdasarkan discovery backend)

1. **Tidak ada migrasi baru** untuk empat rute ini. Tabel yang dibutuhkan sudah ada di `000001` dan `000005`, serta hardening `000010`.
2. Backend harus menambah tiga kemampuan kecil, bukan fitur baru besar:
   - `ListPositions(ctx)` di `FoundationRepository` + `OrganizationService` agar `/staff` bisa merender jabatan.
   - `SetActiveAcademicYear(ctx, yearID)` di `AcademicRepository` + `AcademicService` yang menonaktifkan tahun aktif lain dalam satu transaksi. Index parsial `academic_year_one_active_idx` sudah menjamin hanya satu aktif.
   - `ListForUser(ctx, userID)` di `ConsentService` memakai `ConsentRepository.ListByUser` yang sudah ada, untuk merender `consent-audit`.
3. `AcademicService` dan `ConsentService` wajib ditambahkan ke `api.Deps` dan di-wire di `buildDeps`. Saat ini keduanya belum tersedia untuk handler web.
4. Privacy notice tidak memakai tabel baru. Checkbox `privacy_notice` di `/claim` akan dipetakan menjadi `ConsentService.Record(ctx, actor, user, "privacy_notice", true, ...)` setelah klaim berhasil; consent opsional memakai purpose `optional_media` dan `optional_third_party`. Jika PO menolak pemetaan ini, itu perubahan kontrak dan harus diumumkan.
5. Absensi lintas lembaga tidak menambah kolom. Siswa dikelompokkan lewat `Users.ActiveAssignment(tctx, userID)`; filter lembaga memakai `institution_id` dari assignment. Status alias `hadir/sakit/izin/alpa/terlambat` memakai peta yang sudah ada di `handlers.go:657-668`.
6. `foundation_id` untuk create institution/position **selalu** berasal dari `domain.TenantFromContext(tctx)`, bukan field form.
7. Semua POST web memakai `webauth.RequireCSRF` dan `sessionTenantContext`, kecuali `/claim` yang tetap publik.

## KEPUTUSAN WAVE 0 (final, dari discovery frontend)

1. Tiga spec yang di-skip **tidak punya test body**. QA wajib menulis assertion baru dari kontrak ini dan `uat-plan.md` §4 dan §5, bukan sekadar menghapus `test.skip`.
2. Jumlah SKIP sebenarnya: 12 instance untuk tiga rute (3 definisi × 4 browser). 4 instance klaim kini bisa ikut berjalan bila `E2E_CLAIM_*` diset, jadi angka 16 SKIP hanya berlaku tanpa kredensial klaim.
3. `/staff` tetap diimplementasikan sebagai rute tersendiri untuk daftar jabatan dan penugasan, walaupun sebagian selector (`position-*`) juga muncul di `/institutions`. Backend dan Frontend wajib memakai selector yang sama persis di kedua halaman bila keduanya menampilkan jabatan.
4. Frontend owns: 4 file `.templ` baru, `apps/web/pages/page_data.go`, generated `*_templ.go`, dan `apps/web/components/blocks/sidebar/app_sidebar.templ` untuk menambah tautan navigasi ke 4 rute tersebut.
5. Backend owns: `apps/web/main.go`, `packages/adapter/api/handlers.go` (hanya field `Deps`), dan method baru di `packages/application` + `packages/infrastructure/persistence/postgres` sesuai keputusan backend.
6. QA owns: `tests/e2e/context.spec.ts`, `privacy.spec.ts`, `attendance.spec.ts`, `tests/e2e/README.md`. QA tidak mengubah `.templ` atau `main.go`.
7. `consent-purpose` memakai purpose `privacy_notice` (wajib), `optional_media`, dan `optional_third_party` (opsional). Seed lama memakai `admission`; QA harus menoleransi keduanya.
8. Halaman mengikuti pola `layouts.Base` → `sidebar.Provider` → `AppSidebarWithTeams` → header → `sidebar.Inset`, dengan satu `h1`, `footer` di luar `main`, dan state empty/loading/error berbasis teks + ikon.
9. `alertdialog` wajib dipakai untuk konfirmasi `Tolak` consent. Belum ada pemakaian `alertdialog` di `apps/web`, jadi Frontend yang pertama kali memakainya.
10. Tidak ada perubahan `openapi.yaml` dalam gelombang ini karena ini rute web, bukan API publik.

## COVERAGE MATRIX

| Capability / Artifact | Analyst | Backend | Frontend | QA | Reviewer |
|---|---|---|---|---|---|
| Kontrak rute, selector, keputusan Wave 0 | **O** | C | C | C | V |
| Method application/repository + `Deps` | C | **O** | C | | V |
| GET/POST route di `main.go` | C | **O** | C | C | V |
| 4 halaman templ + view data + nav | C | C | **O** | C | V |
| Spec E2E yang dapat dijalankan | C | | C | **O** | V |
| Integrasi antar seam dan konsistensi kontrak | **O** (Orchestrator) | C | C | C | V |
| Eksekusi E2E 4 browser + CI | | | | **O** | V |

Setiap baris memiliki tepat satu owner dan minimal satu verifier yang bukan owner.

## WAVE PLAN

- Wave 0: kontrak ini, selesai.
- Wave 1: Backend dan Frontend paralel, non-colliding file ownership.
- Wave 2: Orchestrator mengintegrasikan, `templ generate`, `go build`, `go test`, menyelesaikan request antar role.
- Wave 3: QA menulis dan menjalankan spec; Reviewer melakukan review independen dan menjalankan CI.
- Wave 4: perbaikan bila ada temuan, maksimal 3 iterasi per isu.

## RISIKO

- Service yang ada mungkin belum punya metode create/activate yang dibutuhkan UI.
- Rute `/students` kini menjadi satu-satunya rute daftar siswa; `/siswa` sudah dihapus tanpa alias. Spec lama yang masih memakai `/siswa` harus diperbarui.
- Turnstile dan kredensial staging belum tersedia (`BL-004`), jadi verifikasi penuh hanya di lokal.
- Safari/iOS nyata tetap manual, WebKit bukan pengganti.

## STATUS

Discovery berjalan. Kontrak ini akan dikunci setelah hasil discovery masuk; perubahan kontrak wajib diumumkan ke semua role sebelum implementasi.
