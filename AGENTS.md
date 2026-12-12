# Panduan Agen AI — `tera-print-file-sharing`

Dokumen ini menjadi panduan utama bagi AI coding agent agar cepat memahami arsitektur, batasan desain, aturan eksekusi (`PLAN.md`), aturan auto-commit, palet warna, perintah, serta konvensi proyek `tera-print-file-sharing`.

---

## 1. Aturan Eksekusi Wajib (`PLAN.md`) & Auto-Commit

> **KRITIS — BACA SEBELUM MENGUBAH KODE ATAU MELAKUKAN COMMIT:**
>
> - **DILARANG mengedit kode aplikasi project secara langsung** saat pengguna meminta pembuatan fitur, perubahan arsitektur, atau implementasi baru.
> - Semua rencana perubahan **WAJIB** disusun dan ditulis ke dalam file `PLAN.md` terlebih dahulu di root proyek mengikuti workflow [.agents/workflows/create-plan.md](.agents/workflows/create-plan.md).
> - Eksekusi pengerjaan ke kode project **HANYA BOLEH dilakukan** apabila pengguna mengirimkan perintah yang **100% identik (persis sama, termasuk huruf besar dan kecil)**:
>
>   `kerjakan PLAN.md`
>
> - Jika pengguna menuliskan variasi lain (misalnya `kerjakan plan.md`, `lanjut kerjakan PLAN.md`, `eksekusi`, atau `ok`), **jangan langsung mengedit kode project** — konfirmasi kepada pengguna agar mengetik tepat `kerjakan PLAN.md`.
> - **LARANGAN AUTO-COMMIT**:
>   - **DILARANG melakukan `git commit` (auto-commit)** saat sedang membuat/merevisi `PLAN.md`, saat sedang merevisi `AGENTS.md`/`WALKTHROUGHS.md`/`.agents/`, atau saat tugas di `PLAN.md` masih berjalan.
>   - **Auto-commit hanya boleh dilakukan ketika seluruh item di `PLAN.md` sudah selesai 100% dikerjakan**, seluruh verifikasi lulus, **dan ringkasan hasil pekerjaan sudah dipindahkan/dicatat ke `WALKTHROUGHS.md`** (jangan `git push` kecuali diminta).
> - Pengecualian edit tanpa `PLAN.md` hanya berlaku bila pengguna secara eksplisit meminta revisi dokumen panduan/perencanaan (`AGENTS.md`, `PLAN.md`, `WALKTHROUGHS.md`, `.agents/`) atau tanya-jawab baca-saja (tetap tanpa auto-commit).

---

## 2. Ringkasan Proyek & Batasan Arsitektur

- **Nama proyek**: `tera-print-file-sharing`
- **Lingkup & Tujuan**: Aplikasi file sharing lokal dengan backend Go dan frontend Vue 3 yang dibundle ke dalam satu binary Go.
- **Arsitektur Wajib**:
  - **Frontend (`web/src/`) WAJIB MVC / MCV (Model–View–Controller)** (`.agents/rules/frontend-mvc.md`):
    - **Model**: `src/types/` (tipe/entitas) dan `src/stores/` (state Pinia).
    - **View**: `src/views/` dan `src/components/` (komponen UI murni tanpa logika bisnis/fetch langsung).
    - **Controller**: `src/controllers/` (atau `src/composables/`) dan `src/services/` (orkestrasi aksi pengguna, validasi, panggilan API, serta pembaruan Model).
  - **Backend (Go) WAJIB S.O.L.I.D** (`.agents/rules/backend-solid.md`):
    - Pisahkan tanggung jawab per package/struct (**SRP**), perluas perilaku lewat interface (**OCP**), jaga kontrak antar implementasi (**LSP**), gunakan interface kecil yang spesifik (**ISP**), dan terapkan dependency injection lewat constructor (**DIP**).
- **Tanpa Database & Tanpa Login**:
  - Aplikasi ini **TIDAK menggunakan database** (tidak ada SQL/NoSQL) dan **TIDAK memiliki sistem login/autentikasi/akun pengguna**.
  - AI **dilarang** menambahkan database atau fitur login/auth kecuali diminta secara eksplisit di masa depan.
- **CORS Terbuka Penuh (Lokal)**:
  - Karena aplikasi berjalan di jaringan lokal, **CORS origin dibuka untuk semua (`*`)** di backend Fiber v3 (mengizinkan seluruh origin, method, dan header yang diperlukan).
- **Upload File Besar (Puluhan GB & Anti-Timeout)**:
  - Upload file **WAJIB mendukung ukuran hingga puluhan GB** dan **harus lolos tanpa terkena timeout**.
  - Backend Go Fiber v3 harus menghindari buffering seluruh request body di RAM (gunakan streaming langsung ke disk / chunked upload, `StreamRequestBody`, `BodyLimit` yang memadai/tanpa batas ketat yang memutus file puluhan GB, serta `ReadTimeout` / `WriteTimeout` / `IdleTimeout` yang aman untuk transfer berdurasi lama).
  - Frontend harus mengirim file besar tanpa timeout request yang memutus proses upload puluhan GB.
- **Embed Frontend `dist/` ke Binary Go**:
  - Hasil build frontend (`web/dist/`) di-embed langsung ke dalam binary Go melalui [web/embed.go](web/embed.go) (`package web`, `//go:embed all:dist`, `var Dist embed.FS`).
  - Dari Go root, package tersebut diimpor sebagai `"tera-print-file-sharing/web"` untuk menyajikan aset frontend `web.Dist` bersama endpoint API.
  - **Syarat build**: Sebelum menjalankan `go build ./...` atau `go run .`, direktori `web/dist/` **wajib sudah terbentuk** (jalankan `npm run build` di `web/` terlebih dahulu).
- **Integrasi Development**:
  - Backend Go Fiber v3 (`github.com/gofiber/fiber/v3`) berjalan di `:8080`.
  - Frontend Vite dev server (`:5173`) mem-proxy `/api/*` ke `http://localhost:8080/*` dengan menghapus prefix `/api`.

---

## 3. Struktur Direktori

```text
tera-print-file-sharing/
├── AGENTS.md                       # Panduan utama AI agent (file ini)
├── PLAN.md                         # Rencana implementasi aktif (sebelum eksekusi kode)
├── WALKTHROUGHS.md                 # Log pekerjaan PLAN.md yang sudah selesai & terverifikasi
├── main.go                         # Entry point backend Go (Fiber v3, listen di :8080)
├── go.mod                          # Definisi module & dependency Go
├── go.sum                          # Checksum dependency Go
├── README.md                       # README utama repositori
├── .vscode/                        # Konfigurasi editor (oxc formatter & auto-fix on save)
├── .agents/                        # Konfigurasi kustomisasi AI agent
│   ├── rules/                      # Aturan wajib (PLAN.md & auto-commit, FE MVC, BE SOLID, alias @/, UI)
│   ├── scripts/                    # Script helper untuk air hot-reload (cleanup port & build server)
│   ├── skills/                     # Skill modular (go-fiber-backend, vue-frontend-feature, dll.)
│   └── workflows/
│       ├── create-plan.md          # Workflow pembuatan PLAN.md (tanpa edit kode & tanpa auto-commit)
│       └── development.md          # Rencana flow kerja & tahapan pengerjaan proyek
└── web/                     # Aplikasi frontend Vue 3 + TypeScript (package Go: web)
    ├── embed.go                    # //go:embed all:dist -> var Dist embed.FS (package web)
    ├── dist/                       # Hasil build Vite (dibutuhkan saat build Go)
    ├── index.html                  # Entry HTML Vite (mendeklarasikan color-scheme light dark)
    ├── package.json                # Script & dependency frontend (Node ^22.18.0 || >=24.12.0)
    ├── vite.config.ts              # Konfigurasi Vite, Tailwind v4, proxy /api -> :8080, alias '@'
    ├── vitest.config.ts            # Konfigurasi unit test Vitest (environment jsdom)
    ├── playwright.config.ts        # Konfigurasi E2E test Playwright (dev :5173 / preview :4173)
    ├── eslint.config.ts            # Konfigurasi ESLint + aturan wajib import alias '@/'
    ├── .oxlintrc.json              # Konfigurasi Oxlint
    ├── .oxfmtrc.json               # Konfigurasi Oxfmt (semi: false, singleQuote: true)
    ├── e2e/                        # Pengujian End-to-End (Playwright)
    └── src/
        ├── main.ts                 # Inisialisasi Vue app, Pinia, Vue Router, dan '@/style.css'
        ├── style.css               # Tailwind CSS v4, palet warna, dark mode, & hover cahaya tombol
        ├── App.vue                 # Komponen root
        ├── router/                 # Konfigurasi Vue Router (createWebHistory)
        ├── stores/                 # Model: Store Pinia
        ├── types/                  # Model: Definisi tipe/interface TypeScript
        ├── controllers/            # Controller: Orkestrasi logika UI & aksi pengguna
        ├── services/               # Controller/Data: Client API (/api/...) & upload streaming
        ├── views/                  # View: Halaman aplikasi
        ├── components/             # View: Komponen UI reusable
        └── __tests__/              # Unit test Vitest
```

---

## 4. Palet Warna & Standar UI Frontend

- **Palet Warna Resmi** (diterapkan di `web/src/style.css`):
  - **Warna Utama (Primary / Accent)**: `#FFCB19`
  - **Warna Kedua (Secondary / Gelap)**: `#211D1E`
  - **Warna Ketiga (Putih 90% / Soft Off-White)**: `#E6E6E6` (`hsl(0 0% 90%)` — bukan putih murni `#FFFFFF`, sedikit redup tanpa menjadi gelap)
- **Dukungan Dark Mode**:
  - Mendukung mode terang dan gelap secara otomatis (`color-scheme: light dark`, `light-dark()`, fallback `@media (prefers-color-scheme: dark)`), serta `<meta name="color-scheme" content="light dark" />` di `web/index.html`.
- **Animasi Hover Tombol (Fade Cahaya Saja)**:
  - Semua tombol memiliki animasi **fade cahaya saat hover** (`box-shadow` glow berbasis `#FFCB19` + transisi luminance) dari `web/src/style.css`.
  - **DILARANG** menambahkan animasi pergerakan posisi atau skala (`translate`, `scale`, perubahan `margin`/`padding`) saat tombol di-hover.

---

## 5. Perintah Penting

### Build Lengkap (Frontend `dist/` + Backend Go)

1. Build frontend agar `web/dist/` tersedia untuk `embed.go`:
   - `cd web && npm run build`
2. Build atau jalankan backend Go dari root `/`:
   - `go build ./...`
   - `go run .` (berjalan di `http://localhost:8080`)

### Backend Go (jalankan dari root proyek `/`)

- **Jalankan server hot-reload (`air`)**: `air` (memakai `.air.toml` tanpa perlu diubah)
- **Jalankan server**: `go run .` (pastikan `web/dist/` sudah pernah di-build)
- **Cek versi binary**: `go run . -version` (atau `<binary>.exe -version`)
- **Build binary**: `go build ./...`
- **Jalankan unit test Go**: `go test ./...`
- **Rapikan dependency**: `go mod tidy`

### Rilis Binary Windows (`.exe`) via GitHub Actions Tag

- Workflow [.github/workflows/release-windows.yml](.github/workflows/release-windows.yml) **hanya dapat dijalankan dari branch `master`** di `windows-latest` setiap kali tag versi `v*` di-push:
  - `git tag v1.0.0 && git push origin v1.0.0`
- Build menanamkan `DefaultPort=80` (ke `internal/config`, sehingga rilis `.exe` langsung berjalan di port `80` tanpa perlu mengetik port di browser) serta `Version`, `Commit`, dan `BuildDate` ke `internal/version` via `-ldflags`, mempublikasikan file `.exe` + `.sha256`, dan menyusun deskripsi rilis berisi daftar commit di versi tersebut.

### Frontend Vue (jalankan dari direktori `web/`)

- **Install dependency**: `npm install`
- **Jalankan dev server**: `npm run dev` (berjalan di `http://localhost:5173`)
- **Type-check TypeScript/Vue**: `npm run type-check` (`vue-tsc --build`)
- **Build produksi**: `npm run build` (menjalankan `type-check` dan `build-only` secara paralel)
- **Preview hasil build**: `npm run preview` (port `4173`)
- **Linting (Oxlint + ESLint)**: `npm run lint`
- **Format kode `src/`**: `npm run format` (`oxfmt src/`)
- **Unit test (Vitest)**: `npm run test:unit` (sekali jalan tanpa watch: `npx vitest run`)
- **E2E test (Playwright)**: `npm run test:e2e`

---

## 6. Konvensi & Aturan Pengembangan

### Umum & Komunikasi

- Berkomunikasi dengan pengguna menggunakan **Bahasa Indonesia** yang jelas dan ringkas.
- Selalu baca file terkait sebelum mengubah kode; jangan menebak isi file, path, atau API.
- Ikuti alur pembuatan rencana di [.agents/workflows/create-plan.md](.agents/workflows/create-plan.md), alur pengembangan di [.agents/workflows/development.md](.agents/workflows/development.md), serta skill di `.agents/skills/`.
- Pertahankan komentar dan docstring yang sudah ada jika tidak terkait langsung dengan perubahan.
- Jangan memodifikasi isi `web/node_modules/` atau mengedit isi `web/dist/` secara manual.

### Backend (Go + Fiber v3 — S.O.L.I.D)

- Proyek ini menggunakan **Fiber v3** (`github.com/gofiber/fiber/v3`) dan listen di `:8080`. Signature handler adalah `func(c fiber.Ctx) error` (bukan `*fiber.Ctx`).
- Terapkan prinsip **S.O.L.I.D** (`.agents/rules/backend-solid.md`): pisahkan `internal/config`, `internal/routes`, `internal/handler`, `internal/service`, dan `internal/storage`, gunakan interface kecil (ISP) dan dependency injection lewat constructor (DIP).
- Tangani setiap `error` secara eksplisit.
- Gunakan `web.Dist` dari `web/embed.go` (`"tera-print-file-sharing/web"`) untuk menyajikan frontend build di Go.
- Pastikan CORS terbuka penuh (`*`), tanpa database, tanpa login, dan upload file puluhan GB ditangani secara streaming/chunked tanpa timeout.

### Frontend (Vue 3 + TypeScript + Tailwind CSS v4 — MVC / MCV)

- Terapkan arsitektur **MVC / MCV** (`.agents/rules/frontend-mvc.md`): pisahkan Model (`src/types/`, `src/stores/`), View (`src/views/`, `src/components/`), dan Controller (`src/controllers/` atau `src/composables/` + `src/services/`).
- **WAJIB Import Alias `@/`**: Seluruh impor file internal di dalam `web/src/` (termasuk test di `src/__tests__/`) **wajib** memakai alias `@/` (contoh: `import App from '@/App.vue'`, `import '@/style.css'`). Dilarang menggunakan path relatif (`./` atau `../`), sebagaimana diatur di `.agents/rules/frontend-import-alias.md` dan ditegakkan oleh ESLint.
- Gunakan `<script setup lang="ts">` dengan Composition API dan TypeScript yang ketat.
- Ikuti aturan formatting di `web/.oxfmtrc.json`: tanpa titik koma (`semi: false`) dan kutip tunggal (`singleQuote: true`).
- Gunakan `npm run type-check` (`vue-tsc --build`) untuk validasi tipe file `.vue`, bukan `tsc` standar.
- Proyek ini memakai `typescript-native-bridge`; gunakan script npm di `web/package.json`.

---

## 7. Aturan, Skills & Workflow (`.agents/`)

- **Rules (`.agents/rules/`)**:
  - `plan-first-execution.md` — kewajiban membuat `PLAN.md`, menunggu perintah identik `kerjakan PLAN.md`, serta larangan auto-commit sebelum seluruh `PLAN.md` selesai.
  - `walkthroughs-tracking.md` — kewajiban memindahkan/mencatat item `PLAN.md` yang sudah selesai & terverifikasi ke `WALKTHROUGHS.md` sebelum auto-commit.
  - `frontend-mvc.md` — kewajiban arsitektur MVC / MCV pada frontend.
  - `backend-solid.md` — kewajiban prinsip S.O.L.I.D pada backend Go.
  - `frontend-import-alias.md` — kewajiban penggunaan import alias `@/` di frontend.
  - `frontend-styling-ui.md` — standar Tailwind CSS v4, palet warna (`#FFCB19`, `#211D1E`, `#E6E6E6`), dark mode, dan animasi hover cahaya tombol.
- **Skills (`.agents/skills/`)**:
  - `go-fiber-backend` — pengembangan endpoint S.O.L.I.D, embed `web/embed.go`, upload puluhan GB anti-timeout, CORS `*`, tanpa DB/login.
  - `vue-frontend-feature` — pembuatan komponen/view/controller/model (MVC), palet warna, dan styling Vue 3.
  - `fullstack-api-integration` — integrasi API `/api` (dev) & embed `web.Dist` (build) + upload file besar.
  - `project-verify` — prosedur lengkap build FE (`dist/`) + build Go + lint + type-check + test.
- **Workflows (`.agents/workflows/`)**:
  - `create-plan.md` — alur khusus pembuatan `PLAN.md` (tanpa edit kode project dan tanpa auto-commit).
  - `development.md` — alur pengerjaan lewat `PLAN.md` dan roadmap fase pengembangan proyek.

---

## 8. Checklist Verifikasi & Auto-Commit Sebelum Selesai

Setelah mengeksekusi perubahan kode (hanya sesudah perintah `kerjakan PLAN.md`):

1. **Frontend (`web/`)**:
   - `npm run type-check`
   - `npm run lint`
   - `npx oxfmt --check src/`
   - `npx vitest run`
   - `npm run build` (wajib dijalankan bila ada perubahan FE sebelum build Go karena `embed.go` membaca `web/dist/`)
2. **Backend Go (root `/`)**:
   - `go build ./...`
   - `go test ./...`
3. **Perbarui `WALKTHROUGHS.md` & Auto-Commit Lokal (Hanya Setelah Semua Item `PLAN.md` Selesai & Verifikasi Lulus)**:
   - Pindahkan/catat pekerjaan yang sudah selesai beserta hasil verifikasinya ke `WALKTHROUGHS.md` (`.agents/rules/walkthroughs-tracking.md`) dan bersihkan item selesai di `PLAN.md`.
   - Setelah itu baru jalankan `git add` & `git commit` lokal (jangan auto-commit saat menyusun `PLAN.md` atau merevisi `AGENTS.md`/`WALKTHROUGHS.md`).
