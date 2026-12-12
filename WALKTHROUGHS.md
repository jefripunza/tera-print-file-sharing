# WALKTHROUGHS — Catatan Pekerjaan Selesai (`tera-print-file-sharing`)

Dokumen ini mencatat seluruh fitur, perubahan arsitektur, file terkait, dan hasil verifikasi dari `PLAN.md` yang sudah selesai dikerjakan.

---

## [2026-12-12] — Folder Output `cetak/` & Perbaikan Glitch Teks Speed Upload

- **Ringkasan**: Mengubah folder hasil upload default dari `storage/` menjadi `cetak/` (`cetak/YYYY-MM-DD/HH.MM-<NamaAsli>`), serta memperbaiki bug berkedip (*glitch*) pada teks kecepatan upload agar tampil stabil sepanjang upload dan baru disembunyikan saat mencapai `100%`.

### 1. Perubahan Folder `storage` → `cetak`

- [internal/config/config.go](internal/config/config.go) & [internal/config/config_test.go](internal/config/config_test.go): mengubah direktori default menjadi `cetak` (serta mendukung env `CETAK_DIR` dan fallback `STORAGE_DIR`).
- [internal/storage/disk_storage.go](internal/storage/disk_storage.go): mengubah `RelativePath` menjadi `cetak/YYYY-MM-DD/HH.MM-<NamaAsli>`.
- [.gitignore](.gitignore): menambahkan `/cetak/` agar hasil upload lokal tidak ikut ter-commit.

### 2. Perbaikan Tampilan Speed Upload

- [web/src/controllers/useUploadController.ts](web/src/controllers/useUploadController.ts): mempertahankan `currentSpeed` (dengan penghalusan EMA) saat `elapsedSec < 0.25` sehingga nilai speed tidak pernah ter-reset ke `0` di tengah transfer.
- [web/src/utils/formatters.ts](web/src/utils/formatters.ts) & [web/src/components/UploadItemCard.vue](web/src/components/UploadItemCard.vue): `formatSpeed` selalu mengembalikan teks kecepatan valid dan `UploadItemCard` menampilkan `[data-testid="upload-speed"]` terus-menerus selama `status === 'uploading' && displayedPercent < 100`, lalu menyembunyikannya saat `100%` / selesai.

### 3. Verifikasi yang Lulus

- **Frontend (`web/`)**: `npm run type-check`, `npm run lint`, `npx oxfmt --check src/`, `npx vitest run` (3 test di [App.spec.ts](web/src/__tests__/App.spec.ts) lulus termasuk skenario stabilitas speed), dan `npm run build` lulus.
- **Backend Go**: `go test -count=1 -v ./...` (seluruh package lulus termasuk `config_test.go`, `main_test.go`, `upload_handler_test.go`) dan `go build ./...` lulus.

---

## [2026-12-12] — Auto-Tag, Auto-Release GitHub pada Push `master`, & Nama `tera-print-<version>.exe`

- **Ringkasan**: Memperbarui workflow GitHub Actions agar setiap push ke branch `master` otomatis menentukan/menaikkan tag versi semver (`v1.0.0`, `v1.0.1`, dst.), membangun `tera-print-<version>.exe` dengan port default `80`, serta langsung membuat Git Tag dan memublikasikan GitHub Release beserta catatan daftar commit.

### 1. Perubahan & File Terkait

- [.github/workflows/release-windows.yml](.github/workflows/release-windows.yml):
  - Sinkronisasi tag remote (`git fetch --tags --force origin`), auto-bump versi dari tag `v*` terakhir (mulai `v1.0.0`, lalu patch bump otomatis atau `#minor`/`#major` via pesan commit).
  - Menamai binary `.exe` menjadi `tera-print-<version>.exe` (beserta `.sha256`).
  - Menghapus pembatas `if: startsWith(github.ref, 'refs/tags/')` dan memakai `gh release create ... --target "${GITHUB_SHA}"` agar GitHub Release langsung terbit pada setiap push `master` maupun tag `v*`.

### 2. Verifikasi yang Lulus

- Validasi sintaks YAML [.github/workflows/release-windows.yml](.github/workflows/release-windows.yml) (`YAML valid`).
- **Frontend (`web/`)**: `npm run type-check`, `npm run lint`, `npx oxfmt --check src/`, `npx vitest run` (2 test lulus), dan `npm run build` lulus.
- **Backend Go**: `go test -count=1 -v ./...` (seluruh package lulus) dan `go build ./...` lulus.

---

## [2026-12-12] — Perbaikan `.gitignore` agar `internal/storage/` Ter-track Git

- **Ringkasan**: Menjangkar pola folder `/tmp/`, `/dist-release/`, dan `/storage/` pada root di `.gitignore` agar `internal/storage/disk_storage.go` dan `internal/storage/disk_storage_test.go` tidak ter-ignore dan ikut ter-commit ke repositori untuk build GitHub Actions.

### 1. Perubahan & File Terkait

- [.gitignore](.gitignore): mengubah `tmp/`, `dist-release/`, dan `storage/` menjadi `/tmp/`, `/dist-release/`, dan `/storage/`.
- [internal/storage/disk_storage.go](internal/storage/disk_storage.go) & [internal/storage/disk_storage_test.go](internal/storage/disk_storage_test.go): ikut ter-track dan ter-commit ke Git.

### 2. Verifikasi yang Lulus

- `git status --ignored -s`: `internal/storage/` tidak lagi ignored, sementara `/storage/` dan `/tmp/` tetap ignored.
- **Frontend (`web/`)**: `npm run type-check`, `npm run lint`, `npx oxfmt --check src/`, `npx vitest run` (2 test lulus), dan `npm run build` lulus.
- **Backend Go**: `go test -count=1 -v ./...` (seluruh package lulus), `go build ./...`, serta cross-compile `GOOS=windows GOARCH=amd64 go build` lulus.

---

## [2026-12-12] — Format Jam Seragam `HH.MM-` & Trigger Push `master` di GitHub Actions

- **Ringkasan**: Menyeragamkan format prefix jam nama file hasil upload menjadi `HH.MM-` (mis. `11.24-...`) di seluruh OS agar aman di Windows NTFS dan seragam dengan macOS/Linux, serta memperbaiki trigger GitHub Actions agar berjalan otomatis saat `git push` ke branch `master`.

### 1. Format Jam Seragam (`HH.MM-`)

- [internal/storage/disk_storage.go](internal/storage/disk_storage.go): menyeragamkan `formatTimePrefix` menjadi `t.Format("15.04")` untuk seluruh OS (`storage/YYYY-MM-DD/HH.MM-<NamaAsli>`).
- [internal/storage/disk_storage_test.go](internal/storage/disk_storage_test.go), [main_test.go](main_test.go), [internal/handler/upload_handler_test.go](internal/handler/upload_handler_test.go), dan [web/src/__tests__/App.spec.ts](web/src/__tests__/App.spec.ts): diperbarui untuk memverifikasi prefix `22.04-`.

### 2. Perbaikan Trigger Push `master` di GitHub Actions

- [.github/workflows/release-windows.yml](.github/workflows/release-windows.yml): menambahkan `branches: [master]` di bawah `on.push` (bersama `tags: ['v*']`) dan menamai versi build non-tag menjadi `master-<short-sha>` saat push ke `master` (sementara GitHub Release tetap dipublikasikan khusus saat tag `v*` di-push).

### 3. Verifikasi yang Lulus

- **Frontend (`web/`)**: `npm run type-check`, `npm run lint`, `npx oxfmt --check src/`, `npx vitest run` (2 test lulus), dan `npm run build` lulus.
- **Backend Go & Workflow**: `go test -count=1 -v ./...` (seluruh package lulus), `go build ./...`, serta validasi YAML `.github/workflows/release-windows.yml` lulus (`YAML valid`).

---

## [2026-12-12] — Log IP Lokal LAN, Port `80` di GitHub Actions, & Pembatasan Branch `master`

- **Ringkasan**: Menambahkan informasi URL IP lokal jaringan (LAN) di bawah banner startup Fiber, menjadikan default port `80` saat build `.exe` di GitHub Actions (sementara dev tetap `:8080`), dan membatasi workflow rilis Windows agar hanya berjalan pada branch `master`.

### 1. Port Configurable & Deteksi IP Lokal (`Go + Fiber v3`)

- [internal/config/config.go](internal/config/config.go) & [internal/config/config_test.go](internal/config/config_test.go): mengubah `defaultPort` menjadi variabel `DefaultPort = ":8080"` dengan normalisasi `normalizePort` agar dapat di-override via `-ldflags` (seperti `-X tera-print-file-sharing/internal/config.DefaultPort=80`) dan tetap menghormati env `PORT`.
- [internal/network/local_ip.go](internal/network/local_ip.go) & [internal/network/local_ip_test.go](internal/network/local_ip_test.go): menambahkan `LocalIPv4Addresses()` (memprioritaskan IPv4 private LAN aktif, menyaring loopback dan link-local) serta `FormatAccessURL(ip, listenAddr)` (menghilangkan `:80` saat port `80`).
- [main.go](main.go): mendaftarkan hook `app.Hooks().OnPostStartupMessage(...)` untuk mencetak URL LAN (`INFO Local Network (LAN)`), versi, dan direktori storage tepat di bawah banner startup Fiber.

### 2. Pembatasan Branch `master` & Port `80` di GitHub Actions

- [.github/workflows/release-windows.yml](.github/workflows/release-windows.yml):
  - Membatasi `workflow_dispatch` khusus `refs/heads/master` dan memvalidasi tag `v*` via `git merge-base --is-ancestor "${GITHUB_SHA}" refs/remotes/origin/master` setelah checkout.
  - Menyuntikkan `-X 'tera-print-file-sharing/internal/config.DefaultPort=80'` saat build `.exe` dan mencatat port default `80` di `release-notes.md`.
- [AGENTS.md](AGENTS.md): mendokumentasikan pembatasan branch `master` dan default port `80` untuk build `.exe`.

### 3. Verifikasi yang Lulus

- **Frontend (`web/`)**: `npm run type-check`, `npm run lint`, `npx oxfmt --check src/`, `npx vitest run` (2 test lulus), dan `npm run build` lulus.
- **Backend Go & Workflow**: `go test -count=1 -v ./...` (seluruh package `root`, `config`, `handler`, `network`, `routes`, `storage`, `version` lulus), `go build ./...`, uji build `-ldflags DefaultPort=80` beserta output banner `OnPostStartupMessage`, dan validasi YAML `.github/workflows/release-windows.yml` lulus.

---

## [2026-12-12] — GitHub Actions Release Windows `.exe`, Version Control, & Logo Tera Print

- **Ringkasan**: Menambahkan mekanisme version control build-time (`-ldflags`), workflow GitHub Actions untuk build Windows `.exe` + rilis otomatis per tag lengkap dengan daftar commit, serta menyematkan logo resmi `logo-tera.svg` di frontend dan favicon.

### 1. Version Control Binary & Runtime Exposure

- [internal/version/version.go](internal/version/version.go) & [internal/version/version_test.go](internal/version/version_test.go): menyediakan `Version`, `Commit`, `BuildDate`, struct `Info`, `Get()`, dan `String()` dengan fallback aman.
- [main.go](main.go): menambahkan flag CLI `-version` (menampilkan info versi lalu keluar bersih), logging versi saat startup, serta menyuntikkan `version.Info` ke `UploadHandler`.
- [internal/handler/upload_handler.go](internal/handler/upload_handler.go) & [internal/handler/upload_handler_test.go](internal/handler/upload_handler_test.go): endpoint `GET /health` dan `GET /api/health` kini menyertakan `version`, `commit`, dan `buildDate`.

### 2. GitHub Actions Build Windows `.exe` & Tag Release

- [.github/workflows/release-windows.yml](.github/workflows/release-windows.yml):
  - Berjalan di `windows-latest` saat push tag `v*` (atau `workflow_dispatch`), dengan `fetch-depth: 0` dan `permissions: contents: write`.
  - Memverifikasi & membangun `web/dist/` (`npm ci`, `type-check`, `lint`, `oxfmt --check`, `vitest run`, `npm run build`), lalu menjalankan `go test -count=1 -v ./...` di Windows.
  - Membangun `tera-print-file-sharing-<tag>-windows-amd64.exe` + `.sha256` dengan `-ldflags` version injection dan smoke-check `.exe -version`.
  - Menyusun `release-notes.md` berisi daftar nama commit di versi tag tersebut (`git describe --tags --abbrev=0` + `git log`) dan memublikasikan GitHub Release via `gh release create` (atau update bila tag sudah ada).
- [.gitignore](.gitignore): menambahkan `dist-release/`.
- [AGENTS.md](AGENTS.md): mendokumentasikan perintah `-version` dan cara rilis tag `v*`.

### 3. Penambahan Logo Tera Print

- [web/src/views/UploadView.vue](web/src/views/UploadView.vue): menampilkan logo `@/assets/logo-tera.svg` (`alt="Logo Tera Print"`) di bagian header uploader.
- [web/public/logo-tera.svg](web/public/logo-tera.svg) & [web/index.html](web/index.html): memasang logo sebagai favicon tab browser (`<link rel="icon" type="image/svg+xml" href="/logo-tera.svg" />`).
- [web/src/__tests__/App.spec.ts](web/src/__tests__/App.spec.ts): memverifikasi elemen `img[alt="Logo Tera Print"]` terender dengan `src`.

### 4. Verifikasi yang Lulus

- **Frontend (`web/`)**: `npm run type-check`, `npm run lint`, `npx oxfmt --check src/`, `npx vitest run` (2 test lulus), dan `npm run build` lulus.
- **Backend Go**: `go test -count=1 -v ./...` (seluruh test pada root, `handler`, `routes`, `storage`, dan `version` lulus), `go build ./...`, uji injeksi `-ldflags` + `-version`, cross-compile `GOOS=windows GOARCH=amd64 go build`, serta validasi YAML `.github/workflows/release-windows.yml` lulus.

---

## [2026-12-12] — Integrasi `air` Hot Reload, Uploader Satu Halaman, dan Penyimpanan Terstruktur

- **Commit**: `a880884` (`feat: implement single-page file uploader, structured storage, and air hot reload`)
- **Ringkasan**: Menyelesaikan integrasi hot-reload `air` tanpa mengubah `.air.toml`, membangun backend Go Fiber v3 berarsitektur S.O.L.I.D untuk upload streaming puluhan GB anti-timeout, serta membangun frontend Vue 3 satu halaman berarsitektur MVC/MCV dengan dukungan dark mode dan palet resmi proyek.

### 1. Penyesuaian Hot Reload `air` (`.air.toml` Tetap Utuh)

- [.agents/scripts/cleanup_air_port.sh](.agents/scripts/cleanup_air_port.sh): membersihkan proses yang masih `LISTEN` di port `${PORT:-8080}` saat `pre_cmd` dan `post_cmd`.
- [.agents/scripts/build_server.sh](.agents/scripts/build_server.sh): memastikan `web/dist/index.html` tersedia untuk `web/embed.go` (hanya menjalankan `npm run build` di `web/` bila `dist/index.html` belum ada atau `AIR_BUILD_FE=1` agar tidak memicu loop watcher `.air.toml`), lalu membangun binary ke `./tmp/main`.
- [.gitignore](.gitignore): mengabaikan `tmp/`, `storage/`, log, dan binary build lokal.

### 2. Backend Go Fiber v3 (S.O.L.I.D) & Penyimpanan Terstruktur

- [internal/config/config.go](internal/config/config.go): resolusi port (`:8080`), `BodyLimit` (`1 << 40` pada 64-bit), dan direktori `storage/` di sebelah executable yang dijalankan (fallback ke working directory saat `go run` / `air ./tmp/main`, atau override via `STORAGE_DIR`).
- [internal/storage/disk_storage.go](internal/storage/disk_storage.go): implementasi `FileWriter` yang menulis stream (`4 MiB` buffer ke `.uploading-*` lalu atomic rename) dengan struktur `storage/YYYY-MM-DD/HH:MM-<NamaAsli>` (menjaga nama asli tanpa format ulang, mencegah *path traversal*, membersihkan file sementara saat gagal/batal, dan guard `15.04-` pada `windows` karena pembatasan NTFS terhadap `:`).
- [internal/service/upload_service.go](internal/service/upload_service.go) & [internal/handler/upload_handler.go](internal/handler/upload_handler.go): dependency injection berbasis interface (`UploadService`, `FileWriter`) dan parsing streaming `multipart.NewReader` dari `c.Request().BodyStream()`.
- [internal/routes/routes.go](internal/routes/routes.go) & [main.go](main.go): mengaktifkan CORS `*` penuh untuk lokal, tanpa database & tanpa login, `StreamRequestBody: true`, `DisablePreParseMultipartForm: true`, timeout `0`, rute `/health` & `/upload` (serta `/api/health`, `/api/upload`), dan penyajian aset frontend dari `web.Dist` (`web/embed.go`).

### 3. Frontend Vue 3 Satu Halaman (MVC / MCV + `@/` + Palet Resmi)

- **Model**: [web/src/types/upload.ts](web/src/types/upload.ts) dan [web/src/stores/uploadStore.ts](web/src/stores/uploadStore.ts) (menggantikan `counter.ts` template).
- **Controller**: [web/src/services/uploadService.ts](web/src/services/uploadService.ts) (`XMLHttpRequest` dengan `xhr.timeout = 0`, `upload.onprogress`, `abort()`) dan [web/src/controllers/useUploadController.ts](web/src/controllers/useUploadController.ts).
- **View**: [web/src/views/UploadView.vue](web/src/views/UploadView.vue), [web/src/components/DropZone.vue](web/src/components/DropZone.vue) (animasi aktif saat drag-and-drop + tombol **Pilih File**), [web/src/components/UploadItemList.vue](web/src/components/UploadItemList.vue), [web/src/components/UploadItemCard.vue](web/src/components/UploadItemCard.vue) (animasi angka persentase `0%`–`100%` & progress bar shimmer), serta rute tunggal `/` di [web/src/router/index.ts](web/src/router/index.ts).
- **Konfigurasi Proxy & Gaya**: [web/vite.config.ts](web/vite.config.ts) (`timeout: 0`, `proxyTimeout: 0` pada `/api`) dan [web/src/style.css](web/src/style.css) (palet `#FFCB19`, `#211D1E`, `#E6E6E6` 90%, light/dark mode, hover fade cahaya tombol).

### 4. Verifikasi yang Lulus

- **Frontend (`web/`)**: `npm run type-check`, `npm run lint` (`oxlint` + `eslint`), `npx oxfmt --check src/`, `npx vitest run` (2 test di [web/src/__tests__/App.spec.ts](web/src/__tests__/App.spec.ts)), dan `npm run build` lulus.
- **Backend Go**: `go build ./...` dan `go test -count=1 -v ./...` ([main_test.go](main_test.go), [disk_storage_test.go](internal/storage/disk_storage_test.go), [upload_handler_test.go](internal/handler/upload_handler_test.go), [routes_test.go](internal/routes/routes_test.go)) seluruhnya lulus; `git diff .air.toml` kosong.
