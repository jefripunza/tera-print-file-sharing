# PLAN — Integrasi `air` Hot Reload, Uploader Satu Halaman, dan Penyimpanan Terstruktur

Dokumen rencana ini mencakup dua bagian yang siap dieksekusi sekaligus:
1. Penyesuaian script pendukung [`.air.toml`](.air.toml) untuk hot-reload Go.
2. Implementasi penuh fitur utama **Single-Page File Uploader** (FE Vue 3 MVC + BE Go Fiber v3 S.O.L.I.D + embed `dist/`).

---

## 1. Tujuan & Batasan Wajib

- **Halaman Tunggal (Uploader Saja)**: hanya ada satu halaman utama (`/`) untuk upload file — tanpa halaman lain, tanpa login/auth, dan tanpa database.
- **CORS Terbuka Penuh (`*`)**: mengizinkan seluruh origin, method, dan header karena berjalan di jaringan lokal.
- **Upload Puluhan GB & Anti-Timeout**:
  - Frontend memakai `XMLHttpRequest` (`xhr.timeout = 0`) + event `upload.onprogress` sehingga tidak terkena timeout browser.
  - Backend Go Fiber v3 memakai `StreamRequestBody: true`, `DisablePreParseMultipartForm: true`, `BodyLimit: -1`, `ReadTimeout: 0`, `WriteTimeout: 0`, `IdleTimeout: 0`, dan membaca `multipart.NewReader` secara *streaming* (`io.CopyBuffer`) langsung ke disk (RAM konstan kecil meskipun file puluhan GB).
  - Vite dev proxy (`tera-print/vite.config.ts`) dipastikan memakai `timeout: 0` dan `proxyTimeout: 0` untuk `/api`.
- **Embed Frontend `dist/`**: hasil build `tera-print/dist/` disajikan langsung oleh Go melalui `tera-print/embed.go` (`web.Dist`).
- **`.air.toml` Tidak Diubah**: seluruh script menyesuaikan isi `.air.toml` apa adanya.
- **Aturan Arsitektur & Kode**:
  - FE wajib **MVC / MCV**, wajib **import alias `@/`**, menggunakan **palet `#FFCB19` / `#211D1E` / `#E6E6E6` (putih 90%)**, mendukung **dark mode**, dan semua tombol hanya memiliki **animasi fade cahaya saat hover** (tanpa pergerakan).
  - BE wajib **S.O.L.I.D** (SRP, OCP, LSP, ISP, DIP).

---

## 2. Format Penyimpanan Backend (`storage/YYYY-MM-DD/HH:MM-NamaAsli.ext`)

Sesuai permintaan struktur folder hasil upload:

```text
<direktori-executable-yang-dijalankan>/
└── storage/
    └── 2026-12-25/
        └── 22:04-Nama file Asli tanpa di format sama sekali.pdf
```

### Detail Teknis Penyusunan Path & Nama File

1. **Lokasi Root `storage`**:
   - Diselesaikan dari direktori executable yang sedang dijalankan (`os.Executable()` → `filepath.Dir(exePath)` + `/storage`), sehingga saat binary hasil build dijalankan di folder mana pun, folder `storage` otomatis muncul di samping binary tersebut.
   - *Catatan mode dev*: jika binary berjalan dari temp cache `go run` (`os.TempDir()` / `go-build`), fallback ke `os.Getwd()`; serta dukung env opsional `STORAGE_DIR` bila ingin diarahkan ke lokasi lain.
2. **Folder Tanggal**:
   - Format `time.Now().Format("2006-01-02")` (contoh: `2026-12-25`).
3. **Nama File (`HH:MM-NamaAsli.ext`)**:
   - Prefix jam lokal: `time.Now().Format("15:04") + "-"` (contoh: `22:04-`).
   - Nama file asli diambil hanya basename-nya (`filepath.Base`) untuk keamanan *path traversal* (`../`), **tanpa mengubah huruf besar/kecil, spasi, simbol, maupun ekstensi aslinya**.
   - Penulisan dilakukan ke file sementara `<target>.uploading` lalu di-*rename* atomik menjadi nama target setelah upload selesai 100%; bila gagal/batal di tengah jalan, file `.uploading` dihapus otomatis agar folder `storage` tetap bersih.
   - **Catatan kompatibilitas Windows (`.exe`)**: di macOS dan Linux karakter `:` pada `22:04-...` valid di filesystem; namun di **Windows (NTFS)** karakter `:` pada nama file ditolak oleh OS. Rencana default: gunakan tepat `15:04-` pada POSIX (macOS/Linux), dan tambahkan guard khusus Windows (`runtime.GOOS == "windows"`) atau diskusikan jika target utama benar-benar Windows `.exe` (di Windows format `15.04-` atau `15-04-` adalah pengganti terdekat yang sah di NTFS).

---

## 3. Kontrak API & Model Data

### Endpoint Backend

Untuk menjamin konsistensi antara Vite dev proxy (`/api/*` → rewrite ke `/*` di `:8080`) dan single-binary Go (`:8080`), route API didaftarkan pada `/upload` & `/health` sekaligus di group `/api` (`/api/upload`, `/api/health`):

- **`GET /health` & `GET /api/health`**
  - Response `200 OK`: `{ "status": "ok" }`
- **`POST /upload` & `POST /api/upload`** (`multipart/form-data`, field `file`)
  - Menerima streaming file langsung ke disk ke `<storage>/YYYY-MM-DD/HH:MM-<NamaAsli>`.
  - Response `201 Created`:
    ```json
    {
      "fileName": "22:04-Nama file Asli.pdf",
      "originalName": "Nama file Asli.pdf",
      "relativePath": "storage/2026-12-25/22:04-Nama file Asli.pdf",
      "size": 12345678,
      "uploadedAt": "2026-12-25T22:04:10+07:00"
    }
    ```
  - Error JSON seragam (`400`, `500`): `{ "error": "pesan error yang jelas" }`.

---

## 4. Rencana Penyesuaian `.air.toml` & Tooling

1. **`.agents/scripts/cleanup_air_port.sh`** (executable):
   - Membersihkan proses yang masih `LISTEN` di port `${PORT:-8080}` menggunakan `lsof -ti "tcp:${PORT}" -sTCP:LISTEN` (`TERM`, tunggu singkat, lalu `KILL` bila perlu) dan selalu keluar `0` bila port kosong.
2. **`.agents/scripts/build_server.sh`** (executable):
   - Memastikan `tera-print/dist/index.html` tersedia (menjalankan `cd tera-print && npm run build` hanya jika `dist/index.html` belum ada atau `AIR_BUILD_FE=1`, sehingga tidak memicu loop watcher `.air.toml` pada file `.html`/`.js`/`.css`).
   - Menjalankan `mkdir -p tmp && go build -o ./tmp/main .`.
3. **`.gitignore`** (root proyek):
   - Mengabaikan `tmp/`, `storage/`, `*.log`, `.DS_Store`, dan binary hasil build lokal (`tera-print-server`).
4. **`AGENTS.md`**:
   - Menambahkan perintah `air` untuk hot-reload Go dan mencatat `.agents/scripts/` di struktur direktori.

---

## 5. Rencana Backend Go (S.O.L.I.D)

- **`internal/config/config.go`** (SRP):
  - Memuat konfigurasi `Port` (`:8080`), `StorageRoot` (resolusi direktori executable + `storage`), dan opsi `Clock` / timezone lokal.
- **`internal/storage/disk_storage.go`** (SRP, OCP, LSP, ISP):
  - Interface kecil:
    - `FileWriter`: `SaveStream(ctx context.Context, originalName string, src io.Reader) (SavedFile, error)`
  - Implementasi `DiskStorage` yang menyuntikkan `now func() time.Time` (mudah diuji secara deterministik!), membuat folder `YYYY-MM-DD`, menyusun nama `HH:MM-<NamaAsli>`, menulis via `.uploading` dengan `io.CopyBuffer` (buffer 4 MB), membersihkan file `.uploading` jika error/batal, dan melakukan atomic rename.
- **`internal/service/upload_service.go`** (SRP, DIP):
  - Interface `UploadService` & implementasi `uploadService` yang bergantung pada interface `storage.FileWriter` lewat constructor `NewUploadService(writer storage.FileWriter)`.
- **`internal/handler/upload_handler.go`** (SRP, DIP):
  - `UploadHandler` bergantung pada interface `service.UploadService` lewat `NewUploadHandler(svc service.UploadService)`.
  - Membaca `c.Request().BodyStream()` dengan `multipart.NewReader` tanpa mem-buffer seluruh file ke memori (`DisablePreParseMultipartForm: true` + `StreamRequestBody: true`).
  - Menyediakan endpoint `Health` dan `Upload`.
- **`internal/routes/routes.go`** (SRP):
  - Mendaftarkan middleware CORS terbuka penuh (`*`), route API (`/upload`, `/health` dan `/api/upload`, `/api/health`), serta static/SPA fallback dari `web.Dist` (`tera-print/embed.go`).
- **`main.go`**:
  - Merakit dependency (`config` → `storage` → `service` → `handler` → `fiber.New(...)` dengan timeout & streaming config puluhan GB → `routes.Register(...)`) dan menjalankan `app.Listen`.

---

## 6. Rencana Frontend Vue 3 (MVC / MCV + `@/` + Palet Resmi)

- **Model**:
  - `tera-print/src/types/upload.ts`: interface `UploadItem`, `UploadStatus`, `UploadedFileResult`, `UploadErrorResult`.
  - `tera-print/src/stores/uploadStore.ts`: Pinia store untuk daftar antrean/riwayat upload sesi (status, `progress` `0`–`100`, `loadedBytes`, `totalBytes`, `speedBytesPerSec`, `savedPath`, `errorMessage`).
- **Controller**:
  - `tera-print/src/services/uploadService.ts`: upload via `XMLHttpRequest` ke `POST /api/upload` dengan `xhr.timeout = 0`, callback `onProgress(loaded, total)`, serta fungsi `abort()`.
  - `tera-print/src/controllers/useUploadController.ts`:
    - Menangani drag-and-drop (`isDragging` dengan drag depth counter agar tidak berkedip saat cursor melewati elemen anak), pemilihan file dari input picker, validasi file kosong/direktori, menjalankan antrean upload ke `uploadService`, memperbarui `uploadStore`, serta aksi batal/hapus/ulang.
- **View**:
  - `tera-print/src/views/UploadView.vue`: satu-satunya halaman uploader yang bersih, fokus, responsif, mendukung light mode (`#E6E6E6` / teks `#211D1E`) dan dark mode (`#211D1E` / teks `#E6E6E6`) dengan aksen `#FFCB19`.
  - `tera-print/src/components/DropZone.vue`:
    - Area drag-and-drop dengan **animasi saat drag-and-drop** (border dashed/solid glow `#FFCB19`, aura cahaya lembut, dan animasi ikon upload melayang/berdenyut lembut saat file ditarik masuk).
    - Tombol **Pilih File** (memicu `<input type="file" multiple>` tersembunyi) yang menggunakan efek fade cahaya hover dari `src/style.css` tanpa bergeser.
  - `tera-print/src/components/UploadItemList.vue`:
    - Menampilkan setiap file yang diunggah beserta **progress bar animatif** (lebar mulus + efek kilau cahaya saat mengunggah aktif) dan **animasi angka persentase** (`0%` – `100%` dengan transisi angka halus & `tabular-nums`), info ukuran/kecepatan, lokasi hasil di `storage/...`, serta tombol batal/ulang.
  - `tera-print/src/router/index.ts` & `tera-print/src/App.vue`:
    - Route tunggal `/` ke `@/views/UploadView.vue` (plus catch-all redirect ke `/`), tanpa navbar multi-halaman atau login.
  - `tera-print/vite.config.ts`:
    - Pastikan proxy `/api` mengatur `timeout: 0` dan `proxyTimeout: 0` agar mode dev tidak memutus upload puluhan GB.

---

## 7. Rencana Pengujian & Verifikasi

1. **Unit Test Backend Go** (`internal/.../*_test.go`):
   - Uji `DiskStorage` menghasilkan folder `storage/YYYY-MM-DD/HH:MM-<Nama file Asli tanpa diubah>.ext` menggunakan `now` deterministik, menjaga nama file asli tetap utuh, mencegah *path traversal*, dan membersihkan `.uploading` jika stream error.
   - Uji `UploadHandler` dengan `app.Test` (upload multipart valid, CORS header `*`, error bila field `file` kosong, serta penyajian `index.html` dari `web.Dist`).
2. **Unit Test Frontend** (`tera-print/src/__tests__/`):
   - Uji `uploadStore`, `useUploadController`, dan render `UploadView.vue` (drag state, progress bar, persentase, dan tombol pilih file) menggunakan import alias `@/`.
3. **Verifikasi Script & Hot Reload `air`**:
   - Uji `bash .agents/scripts/cleanup_air_port.sh` dan `bash .agents/scripts/build_server.sh`, pastikan `.air.toml` tidak berubah, dan verifikasi `air` dapat start dan listen di `:8080`.
4. **Verifikasi Build Tunggal & Auto-Commit**:
   - `cd tera-print && npm run type-check && npm run lint && npx oxfmt --check src/ && npx vitest run && npm run build`
   - `go build ./... && go test ./...`
   - Setelah seluruh item selesai dan semua verifikasi lulus, lakukan `git commit` lokal (tanpa `git push`).
