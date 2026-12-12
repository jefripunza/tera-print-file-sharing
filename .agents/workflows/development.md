---
description: Alur pengerjaan berbasis PLAN.md, arsitektur FE MVC & BE S.O.L.I.D, auto-commit pasca-selesai, dan roadmap pengembangan tera-print-file-sharing.
---

# Alur Pengerjaan & Rencana Flow Kerja (`tera-print-file-sharing`)

Dokumen ini menjadi panduan alur pengerjaan (*development workflow*) untuk membangun aplikasi `tera-print-file-sharing` secara bertahap hingga single-binary build.

---

## Aturan Eksekusi Wajib (`PLAN.md` Gate & Auto-Commit)

1. **Tahap Perencanaan (Wajib — lihat [create-plan.md](create-plan.md))**:
   - Setiap permintaan fitur atau perubahan kode aplikasi **wajib dituangkan dulu ke `PLAN.md`** di root proyek.
   - AI **dilarang** mengubah file kode project dan **dilarang auto-commit** saat menyusun/merevisi `PLAN.md` maupun `AGENTS.md`.
2. **Tahap Eksekusi (Hanya dengan Perintah Identik)**:
   - Pengerjaan ke kode project **hanya dimulai** bila pengguna mengirim perintah persis (100% identik, case-sensitive):

     `kerjakan PLAN.md`

3. **Tahap Verifikasi & Auto-Commit (Setelah Semua Item `PLAN.md` Selesai)**:
   - Jalankan verifikasi FE (`type-check`, `lint`, `oxfmt --check`, `vitest run`, `npm run build`) lalu Go (`go build ./...`, `go test ./...`).
   - **Auto-commit hanya boleh dilakukan setelah seluruh item dalam `PLAN.md` selesai 100% dan semua verifikasi lulus.** Jangan auto-push kecuali diminta pengguna.

---

## SOP Harian Setiap Fitur

1. **Baca Konteks & Aturan**:
   - Periksa `AGENTS.md` dan seluruh rule di `.agents/rules/` (`plan-first-execution.md`, `frontend-mvc.md`, `backend-solid.md`, `frontend-import-alias.md`, `frontend-styling-ui.md`).
2. **Susun `PLAN.md`** mengikuti [create-plan.md](create-plan.md) dan tunggu perintah persis `kerjakan PLAN.md`.
3. **Eksekusi Backend (`Go + Fiber v3` — Wajib S.O.L.I.D)**:
   - Pisahkan `internal/config`, `internal/routes`, `internal/handler`, `internal/service`, dan `internal/storage` dengan interface kecil (ISP) dan dependency injection lewat constructor (DIP).
   - Pastikan streaming/chunked upload puluhan GB langsung ke disk dan tanpa timeout pemutus transfer.
   - Pastikan endpoint API dan embed static `web.Dist` (`tera-print/embed.go`) selaras, CORS `*`, tanpa DB/login.
4. **Eksekusi Frontend (`Vue 3 + TS + Tailwind v4` — Wajib MVC / MCV)**:
   - Pisahkan **Model** (`src/types/`, `src/stores/`), **Controller** (`src/controllers/` / `src/composables/` + `src/services/`), dan **View** (`src/views/`, `src/components/`).
   - Wajib gunakan import alias `@/` untuk semua impor internal di `tera-print/src/`.
   - Pertahankan dukungan light/dark mode (`#FFCB19`, `#211D1E`, `#E6E6E6`) dan animasi hover fade cahaya pada tombol (tanpa bergerak).
5. **Verifikasi Build Tunggal (`dist/` → Go Embed) & Auto-Commit**:
   - Jalankan `npm run type-check`, `npm run lint`, `npx vitest run`, dan `npm run build` di `tera-print/`.
   - Jalankan `go build ./...` dan `go test ./...` di root.
   - Setelah seluruh tugas di `PLAN.md` selesai dan lulus verifikasi, lakukan `git commit` lokal (jangan push kecuali diminta).

---

## Peta Jalan Pengerjaan (Roadmap Fase demi Fase)

### Fase 0 — Fondasi Proyek (Status: Selesai)

- [x] Inisialisasi backend Go (`go 1.27.3`) dengan Fiber v3 di `:8080` ([main.go](../../main.go)).
- [x] Embed frontend via [tera-print/embed.go](../../tera-print/embed.go) (`package web`, `var Dist embed.FS`).
- [x] Inisialisasi frontend Vue 3 + TypeScript + Pinia + Vue Router + Tailwind CSS v4 (`tera-print/`).
- [x] Palet warna resmi (`#FFCB19`, `#211D1E`, `#E6E6E6` 90% white), dukungan dark mode (`color-scheme: light dark` & `light-dark()`), serta hover fade cahaya tombol ([tera-print/src/style.css](../../tera-print/src/style.css)).
- [x] Aturan lengkap `.agents/rules/` (`plan-first-execution.md`, `frontend-mvc.md`, `backend-solid.md`, `frontend-import-alias.md`, `frontend-styling-ui.md`) serta workflow [create-plan.md](create-plan.md).

### Fase 1 — Backend Core File Sharing (`Go + Fiber v3` — S.O.L.I.D)

- [ ] **Modularisasi S.O.L.I.D**: pisahkan menjadi `internal/config`, `internal/routes`, `internal/handler`, `internal/service`, dan `internal/storage` (interface kecil + DI constructor).
- [ ] **Konfigurasi Fiber v3 untuk lokal & file raksasa**:
  - CORS dibuka penuh (`*`) untuk jaringan lokal.
  - Streaming/chunked upload hingga **puluhan GB** tanpa buffering RAM dan tanpa timeout (`BodyLimit`, `StreamRequestBody`, timeout aman untuk transfer panjang).
  - Tanpa database & tanpa login: simpan metadata di memori/filesystem lokal.
- [ ] **Embed & Penyajian Frontend (`web.Dist`)**:
  - Sajikan `tera-print/dist/` dari `web.Dist` (`tera-print/embed.go`) lengkap dengan SPA fallback tanpa menabrak endpoint API.
- [ ] **Endpoint utama file sharing**:
  - `GET /health` — status server & kapasitas/direktori storage.
  - Upload file (`POST` streaming atau chunked upload session: init/chunk/complete) — validasi nama file aman, tanpa *path traversal*.
  - Info & daftar file lokal sementara + download (`GET` dengan `Content-Disposition` dan streaming file besar).
  - Hapus file / pembersihan otomatis (opsional sesuai kebutuhan).
- [ ] **Unit test backend**: uji mock storage/service (LSP/DIP), upload/download streaming, sanitasi path, header CORS `*`, dan fallback static `web.Dist`.

### Fase 2 — Frontend UI & Pengalaman Pengguna (`Vue 3 + Tailwind v4` — MVC / MCV)

- [ ] **Struktur MVC / MCV**:
  - Model (`src/types/`, `src/stores/`), Controller (`src/controllers/` / `src/composables/` + `src/services/`), View (`src/views/`, `src/components/`).
- [ ] **Layout & Branding**:
  - Terapkan palet `#FFCB19`, `#211D1E`, dan `#E6E6E6` (putih 90%) dalam light & dark mode tanpa tombol login.
  - Pastikan semua tombol mewarisi animasi fade cahaya hover tanpa pergerakan posisi.
- [ ] **Halaman Upload / Berbagi File**:
  - Drag-and-drop dan pemilih file ukuran besar (puluhan GB).
  - Upload progresif (persentase, kecepatan/bytes terunggah, cancel/retry) tanpa timeout request.
  - Tampilkan share link lokal (mudah diakses perangkat lain di jaringan LAN/Wi-Fi yang sama) + tombol salin tautan.
- [ ] **Halaman Unduh / Daftar File**:
  - Tampilkan metadata file (nama, ukuran, waktu) dan tombol unduh langsung.
- [ ] **Unit test frontend**: uji Model, Controller, dan View utama di `tera-print/src/__tests__/` (wajib memakai alias `@/`).

### Fase 3 — Integrasi Full-Stack & Verifikasi Single Binary

- [ ] **Keselarasan rute dev & produksi**: pastikan panggilan API frontend bekerja baik saat dev (`:5173` proxy `/api` → `:8080`) maupun saat dijalankan langsung dari binary Go hasil `go build` (`:8080`).
- [ ] **Uji skenario file besar & LAN lokal**: uji upload/download file besar tanpa putus koneksi/timeout dan akses lintas perangkat lokal (CORS `*`).
- [ ] **Pengujian E2E Playwright** (`tera-print/e2e/`).

### Fase 4 — Build Rilis Tunggal (Single Binary)

- [ ] Build frontend: `cd tera-print && npm run build` (menghasilkan `tera-print/dist/`).
- [ ] Build binary Go: `go build -o tera-print-server .` (otomatis membawa aset FE via `tera-print/embed.go`).
- [ ] Verifikasi seluruh test (`go test ./...`, `npm run type-check`, `npm run lint`, `npx vitest run`).
