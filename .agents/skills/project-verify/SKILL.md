---
name: project-verify
description: >-
  Gunakan skill ini untuk menjalankan pemeriksaan kualitas lengkap (build FE dist untuk embed.go,
  type-check Vue/TS, lint oxlint/eslint, unit test Vitest, lalu build dan test Go).
---

# Verifikasi Kualitas Proyek (`tera-print-file-sharing`)

Jalankan checklist ini dengan urutan **Frontend dulu → baru Backend Go**, karena `web/embed.go` membutuhkan direktori `web/dist/`.

## 1. Verifikasi & Build Frontend (`web/`)

```sh
cd web
npm run type-check
npm run lint
npx oxfmt --check src/
npx vitest run
npm run build
```

## 2. Verifikasi & Build Backend Go (root `/`)

```sh
go build ./...
go test ./...
```

## 3. Verifikasi End-to-End (opsional bila mengubah alur UI utama)

```sh
cd web
npm run test:e2e
```

## Kriteria Lulus

- `npm run type-check` (`vue-tsc --build`) tanpa error tipe.
- `npm run lint` (`oxlint` + `eslint`, termasuk `app/enforce-import-alias`) tanpa error.
- `npx oxfmt --check src/` sesuai format.
- `npx vitest run` seluruh unit test lulus tanpa skip.
- `npm run build` menghasilkan `web/dist/` terbaru.
- `go build ./...` dan `go test ./...` keluar dengan kode `0` (berhasil meng-embed `web/dist/`).
