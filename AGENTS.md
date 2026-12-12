# Panduan Agen AI — `tera-print-file-sharing`

Dokumen ini menjadi panduan utama bagi AI coding agent agar cepat memahami struktur, stack teknologi, perintah, serta konvensi proyek `tera-print-file-sharing`.

## 1. Ringkasan Proyek

- **Nama proyek**: `tera-print-file-sharing`
- **Status saat ini**: Tahap awal (inisialisasi backend Go + template frontend Vue 3).
- **Arsitektur**:
  - **Backend (Root `/`)**: Go (`go 1.27.3`) menggunakan framework **Fiber v3** (`github.com/gofiber/fiber/v3`).
  - **Frontend (`tera-print/`)**: **Vue 3** + **TypeScript** + **Vite**, dengan state management **Pinia** dan routing **Vue Router**.

## 2. Struktur Direktori

```text
tera-print-file-sharing/
├── main.go                 # Entry point backend Go (Fiber v3, listen di :3000)
├── go.mod                  # Definisi module & dependency Go
├── go.sum                  # Checksum dependency Go
├── README.md               # README utama repositori
├── .vscode/                # Konfigurasi editor (oxc formatter & auto-fix on save)
└── tera-print/             # Aplikasi frontend Vue 3 + TypeScript
    ├── index.html          # Entry HTML Vite
    ├── package.json        # Script & dependency frontend (Node ^22.18.0 || >=24.12.0)
    ├── vite.config.ts      # Konfigurasi Vite (alias '@' -> './src')
    ├── vitest.config.ts    # Konfigurasi unit test Vitest (environment jsdom)
    ├── playwright.config.ts# Konfigurasi E2E test Playwright (dev :5173 / preview :4173)
    ├── eslint.config.ts    # Konfigurasi ESLint (Vue, TS, Vitest, Playwright, Oxlint)
    ├── .oxlintrc.json      # Konfigurasi Oxlint
    ├── .oxfmtrc.json       # Konfigurasi Oxfmt (semi: false, singleQuote: true)
    ├── e2e/                # Pengujian End-to-End (Playwright)
    └── src/
        ├── main.ts         # Inisialisasi Vue app, Pinia, dan Vue Router
        ├── App.vue         # Komponen root
        ├── router/         # Konfigurasi Vue Router (createWebHistory)
        ├── stores/         # Store Pinia
        └── __tests__/      # Unit test Vitest
```

## 3. Perintah Penting

### Backend Go (jalankan dari root proyek `/`)

- **Jalankan server development**: `go run .` (berjalan di `http://localhost:3000`)
- **Build binary**: `go build ./...`
- **Jalankan unit test Go**: `go test ./...`
- **Rapikan dependency**: `go mod tidy`

### Frontend Vue (jalankan dari direktori `tera-print/`)

- **Install dependency**: `npm install`
- **Jalankan dev server**: `npm run dev` (berjalan di `http://localhost:5173`)
- **Type-check TypeScript/Vue**: `npm run type-check` (`vue-tsc --build`)
- **Build produksi**: `npm run build` (menjalankan `type-check` dan `build-only` secara paralel)
- **Preview hasil build**: `npm run preview` (port `4173`)
- **Linting (Oxlint + ESLint)**: `npm run lint`
- **Format kode `src/`**: `npm run format` (`oxfmt src/`)
- **Unit test (Vitest)**: `npm run test:unit` (untuk run sekali tanpa watch: `npx vitest run`)
- **E2E test (Playwright)**: `npm run test:e2e`

## 4. Konvensi & Aturan Pengembangan

### Umum & Komunikasi

- Berkomunikasi dengan pengguna menggunakan **Bahasa Indonesia** yang jelas dan ringkas.
- Selalu baca file terkait sebelum mengubah kode; jangan menebak isi file, path, atau API.
- Pertahankan komentar dan docstring yang sudah ada jika tidak terkait langsung dengan perubahan.
- Jangan memodifikasi isi `tera-print/node_modules/` atau direktori hasil build seperti `tera-print/dist/`.

### Backend (Go + Fiber v3)

- Proyek ini menggunakan **Fiber v3** (`github.com/gofiber/fiber/v3`). Perhatikan perubahan API v3, misalnya signature handler adalah `func(c fiber.Ctx) error` (bukan `*fiber.Ctx`).
- Tangani setiap `error` secara eksplisit.
- Saat endpoint dan logika bisnis bertambah, pisahkan kode ke dalam package/file terstruktur (misalnya handler, service, routes, config) agar `main.go` tetap ringkas.
- Jangan menaruh secret/kredensial secara hardcode di dalam kode.

### Frontend (Vue 3 + TypeScript)

- Gunakan `<script setup lang="ts">` dengan Composition API dan TypeScript yang ketat.
- Gunakan alias `@/` untuk mengimpor file di dalam `tera-print/src/`.
- Ikuti aturan formatting di `tera-print/.oxfmtrc.json`:
  - Tanpa titik koma (`semi: false`).
  - Gunakan kutip tunggal (`singleQuote: true`).
- Gunakan `npm run type-check` (`vue-tsc --build`) untuk validasi tipe file `.vue`, bukan `tsc` standar.
- Proyek ini memakai `typescript-native-bridge`; gunakan script npm di `tera-print/package.json` agar tooling berjalan konsisten.

## 5. Checklist Verifikasi Sebelum Selesai

Setelah melakukan perubahan kode, jalankan pemeriksaan yang relevan dan pastikan semuanya lulus:

1. **Jika mengubah kode Go**:
   - `go build ./...`
   - `go test ./...`
2. **Jika mengubah kode Frontend (`tera-print/`)**:
   - `npm run type-check`
   - `npm run lint`
   - `npx vitest run` (atau `npm run test:unit`)

## 6. Catatan Khusus Proyek

- Integrasi antara backend Fiber (`:3000`) dan frontend Vite (`:5173`) — seperti proxy API di `vite.config.ts`, CORS, atau penyajian file statis `dist/` dari Go — belum dikonfigurasi. Konfirmasikan pendekatan yang diinginkan pengguna sebelum menambahkan konfigurasi arsitektur besar atau dependency baru.
