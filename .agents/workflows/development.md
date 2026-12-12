---
description: Alur pengerjaan berbasis PLAN.md -> WALKTHROUGHS.md, arsitektur FE MVC & BE S.O.L.I.D, auto-commit pasca-selesai, dan roadmap pengembangan tera-print-file-sharing.
---

# Alur Pengerjaan & Rencana Flow Kerja (`tera-print-file-sharing`)

Dokumen ini menjadi panduan alur pengerjaan (*development workflow*) untuk membangun aplikasi `tera-print-file-sharing` secara bertahap hingga rilis produksi.

---

## Aturan Eksekusi Wajib (`PLAN.md` → `WALKTHROUGHS.md` → Auto-Commit)

1. **Tahap Perencanaan (Wajib — lihat [create-plan.md](create-plan.md))**:
   - Setiap permintaan fitur atau perubahan kode aplikasi **wajib dituangkan dulu ke `PLAN.md`** di root proyek.
   - AI **dilarang** mengubah file kode project dan **dilarang auto-commit** saat menyusun/merevisi `PLAN.md`, `WALKTHROUGHS.md`, maupun `AGENTS.md`.
2. **Tahap Eksekusi (Hanya dengan Perintah Identik)**:
   - Pengerjaan ke kode project **hanya dimulai** bila pengguna mengirim perintah persis (100% identik, case-sensitive):

     `kerjakan PLAN.md`

3. **Tahap Verifikasi, Pembaruan `WALKTHROUGHS.md`, & Auto-Commit**:
   - Jalankan verifikasi FE (`type-check`, `lint`, `oxfmt --check`, `vitest run`, `npm run build`) lalu Go (`go build ./...`, `go test ./...`).
   - Setelah **seluruh** item di `PLAN.md` selesai 100% dan seluruh verifikasi lulus:
     1. Pindahkan/catat ringkasan pekerjaan yang sudah selesai + hasil verifikasi dari `PLAN.md` ke `WALKTHROUGHS.md` (`.agents/rules/walkthroughs-tracking.md`), lalu bersihkan item selesai di `PLAN.md`.
     2. Baru lakukan **auto-commit lokal** (`git add` & `git commit`), tanpa `git push` kecuali diminta pengguna.

---

## SOP Harian Setiap Fitur

1. **Baca Konteks & Aturan**:
   - Periksa `AGENTS.md`, `WALKTHROUGHS.md`, dan seluruh rule di `.agents/rules/` (`plan-first-execution.md`, `walkthroughs-tracking.md`, `frontend-mvc.md`, `backend-solid.md`, `frontend-import-alias.md`, `frontend-styling-ui.md`).
2. **Susun `PLAN.md`** mengikuti [create-plan.md](create-plan.md) dan tunggu perintah persis `kerjakan PLAN.md`.
3. **Eksekusi Backend (`Go + Fiber v3` — Wajib S.O.L.I.D)**:
   - Pisahkan `internal/config`, `internal/routes`, `internal/handler`, `internal/service`, dan `internal/storage` dengan interface kecil (ISP) dan dependency injection lewat constructor (DIP).
   - Pastikan streaming upload puluhan GB langsung ke disk dan tanpa timeout pemutus transfer.
   - Pastikan endpoint API dan embed static `web.Dist` (`web/embed.go`) selaras, CORS `*`, tanpa DB/login.
4. **Eksekusi Frontend (`Vue 3 + TS + Tailwind v4` — Wajib MVC / MCV)**:
   - Pisahkan **Model** (`src/types/`, `src/stores/`), **Controller** (`src/controllers/` / `src/composables/` + `src/services/`), dan **View** (`src/views/`, `src/components/`).
   - Wajib gunakan import alias `@/` untuk semua impor internal di `web/src/`.
   - Pertahankan dukungan light/dark mode (`#FFCB19`, `#211D1E`, `#E6E6E6`) dan animasi hover fade cahaya pada tombol (tanpa bergerak).
5. **Verifikasi, Catat di `WALKTHROUGHS.md`, & Auto-Commit**:
   - Jalankan `npm run type-check`, `npm run lint`, `npx oxfmt --check src/`, `npx vitest run`, dan `npm run build` di `web/`.
   - Jalankan `go build ./...` dan `go test -count=1 -v ./...` di root.
   - Catat pekerjaan yang selesai dan hasil verifikasi ke `WALKTHROUGHS.md`, rapikan `PLAN.md`, lalu lakukan `git commit` lokal.

---

## Peta Jalan Pengerjaan (Roadmap Fase demi Fase)

### Fase 0 — Fondasi Proyek (Status: Selesai — tercatat di `WALKTHROUGHS.md`)

- [x] Inisialisasi backend Go (`go 1.27.3`) dengan Fiber v3 di `:8080` ([main.go](../../main.go)).
- [x] Embed frontend via [web/embed.go](../../web/embed.go) (`package web`, `var Dist embed.FS`).
- [x] Inisialisasi frontend Vue 3 + TypeScript + Pinia + Vue Router + Tailwind CSS v4 (`web/`).
- [x] Palet warna resmi (`#FFCB19`, `#211D1E`, `#E6E6E6` 90% white), dukungan dark mode (`color-scheme: light dark` & `light-dark()`), serta hover fade cahaya tombol ([web/src/style.css](../../web/src/style.css)).
- [x] Aturan lengkap `.agents/rules/`, workflow [create-plan.md](create-plan.md), [development.md](development.md), serta [WALKTHROUGHS.md](../../WALKTHROUGHS.md).
- [x] Penyesuaian script `air` hot-reload (`.agents/scripts/cleanup_air_port.sh` & `.agents/scripts/build_server.sh`) tanpa mengubah `.air.toml`.

### Fase 1 — Backend Core File Uploader (`Go + Fiber v3` — S.O.L.I.D, Status: Selesai — tercatat di `WALKTHROUGHS.md`)

- [x] **Modularisasi S.O.L.I.D**: `internal/config`, `internal/routes`, `internal/handler`, `internal/service`, dan `internal/storage`.
- [x] **Konfigurasi Fiber v3 lokal & file puluhan GB**: CORS `*`, streaming `multipart.NewReader` ke disk tanpa buffering penuh di RAM, `BodyLimit`, `StreamRequestBody`, `DisablePreParseMultipartForm`, timeout `0`, tanpa database & tanpa login.
- [x] **Penyimpanan Terstruktur**: `storage/YYYY-MM-DD/HH:MM-<NamaAsli>` di samping executable (dengan guard Windows NTFS).
- [x] **Embed & Penyajian Frontend (`web.Dist`)**: static asset + SPA fallback dari `web/embed.go`.
- [x] **Unit test & integrasi backend**: `disk_storage_test.go`, `upload_handler_test.go`, `routes_test.go`, `main_test.go`.

### Fase 2 — Frontend UI Uploader Satu Halaman (`Vue 3 + Tailwind v4` — MVC / MCV, Status: Selesai — tercatat di `WALKTHROUGHS.md`)

- [x] **Struktur MVC / MCV**: Model (`src/types/`, `src/stores/`), Controller (`src/controllers/`, `src/services/`), View (`src/views/`, `src/components/`), seluruh impor memakai alias `@/`.
- [x] **Single-Page Uploader (`UploadView.vue`)**: drag-and-drop dengan animasi aktif, tombol **Pilih File**, progress bar animatif + animasi angka persentase (`0%`–`100%`), serta dukungan light/dark mode.
- [x] **Unit test frontend**: Vitest di [App.spec.ts](../../web/src/__tests__/App.spec.ts).

### Fase 3 — Version Control & Rilis Otomatis Windows `.exe` (Status: Selesai — tercatat di `WALKTHROUGHS.md`)

- [x] **Version control binary (`internal/version`)**: inject `Version`, `Commit`, dan `BuildDate` via `-ldflags`, ekspos flag `-version` dan field versi pada `/health` (`/api/health`).
- [x] **GitHub Actions Windows Release (`.github/workflows/release-windows.yml`)**: build `web/dist/` + test + compile `.exe` di `windows-latest` saat tag `v*` di-push, serta publikasikan GitHub Release otomatis dengan catatan commit di versi tag tersebut.
- [x] **Branding logo resmi**: pasang `logo-tera.svg` di header `UploadView.vue` dan favicon `web/index.html`.

### Fase 4 — Pengujian Lintas Perangkat & Pemeliharaan Berkelanjutan

- [ ] **Pengujian E2E Playwright** (`web/e2e/`) pada alur browser nyata.
- [ ] **Uji lapangan jaringan lokal & file puluhan GB** di LAN/Wi-Fi serta rilis tag versi.
