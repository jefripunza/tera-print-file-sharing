---
name: fullstack-api-integration
description: >-
  Gunakan skill ini saat menghubungkan frontend Vue (web) ke backend Go Fiber (:8080),
  menangani upload puluhan GB anti-timeout, CORS lokal, proxy /api, dan embed dist Go.
---

# Integrasi Full-Stack (`tera-print` ↔ Go Fiber v3 + `embed.go`)

Panduan menyambungkan frontend `tera-print` dengan backend Go Fiber v3 baik di mode development maupun single-binary build (hanya dieksekusi setelah perintah persis `kerjakan PLAN.md`).

## Mekanisme Dev vs Build Tunggal (`embed.go`)

- **Mode Development**:
  - Backend Go berjalan di `:8080`, Vite dev server berjalan di `:5173`.
  - `web/vite.config.ts` mem-proxy `/api/*` → `http://localhost:8080/*` dengan menghapus prefix `/api`.
  - CORS pada backend dibuka penuh (`*`) untuk jaringan lokal.
- **Mode Build Tunggal (`web/embed.go`)**:
  - `web/embed.go` (`package web`) meng-embed `all:dist` ke `var Dist embed.FS`.
  - Binary Go mengimpor `"tera-print-file-sharing/web"` untuk menyajikan aset `dist/` sekaligus melayani endpoint API di `:8080`.
  - Pastikan jalur pemanggilan API di frontend konsisten antara mode dev (lewat proxy `/api`) dan mode produksi yang disajikan Go (misalnya dengan mendaftarkan grup `/api` di Go atau menyelaraskan prefix proxy).

## Langkah Implementasi

1. **Kontrak Data Tanpa DB & Login**:
   - Selaraskan struct JSON Go (`json:"..."`) dengan interface TypeScript di `web/src/types/` tanpa entitas user/auth/database.
2. **Upload Puluhan GB Anti-Timeout**:
   - Gunakan `XMLHttpRequest` / streaming / chunked upload di `web/src/services/` (`timeout = 0` untuk upload besar + event `upload.onprogress`), serta streaming/chunk assembly di Go tanpa memuat seluruh file ke RAM dan tanpa timeout pemutus transfer.
3. **Build Order**:
   - Selalu build frontend dulu (`cd web && npm run build`) agar `web/dist/` mutakhir sebelum `go build ./...`.

## Verifikasi

1. `cd web && npm run type-check && npm run lint && npx vitest run && npm run build`
2. Dari root `/`: `go build ./... && go test ./...`
3. Uji end-to-end lokal: jalankan `go run .` (`:8080`) dan `cd web && npm run dev` (`:5173`).
