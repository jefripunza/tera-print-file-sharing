---
description: Workflow standar pembuatan PLAN.md sebelum melakukan perubahan kode project, tanpa edit kode langsung dan tanpa auto-commit.
---

# Workflow Pembuatan `PLAN.md`

Gunakan workflow ini setiap kali pengguna meminta fitur baru, perbaikan bug, refactor, atau perubahan arsitektur pada proyek `tera-print-file-sharing`.

---

## Langkah 1 — Pahami Permintaan & Batasan Proyek

1. Baca `AGENTS.md`, `WALKTHROUGHS.md`, dan seluruh rule di `.agents/rules/`:
   - `plan-first-execution.md`
   - `walkthroughs-tracking.md` (pastikan hasil pekerjaan sebelumnya yang sudah selesai tidak menumpuk di `PLAN.md`, melainkan tercatat di `WALKTHROUGHS.md`)
   - `frontend-mvc.md` (FE wajib MVC / MCV)
   - `backend-solid.md` (BE wajib S.O.L.I.D)
   - `frontend-import-alias.md` (FE wajib import alias `@/`)
   - `frontend-styling-ui.md` (palet `#FFCB19`, `#211D1E`, `#E6E6E6` 90%, dark mode, hover cahaya tombol tanpa bergerak)
2. Baca file kode yang relevan (read-only) untuk memastikan kontrak API, struct Go, interface TS, dan struktur directory benar-benar akurat.
3. Pastikan rancangan mematuhi batasan inti:
   - **Tanpa database** dan **tanpa login/auth**.
   - **CORS `*`** terbuka penuh (khusus jaringan lokal).
   - **Upload puluhan GB & anti-timeout** (streaming/chunked langsung ke disk, tanpa buffering penuh di RAM).
   - **Build single binary** dengan embed `web/dist/` via `web/embed.go`.

## Langkah 2 — Rancang Arsitektur Sesuai MVC (FE) & S.O.L.I.D (BE)

1. **Rancangan Backend (`Go + Fiber v3`) — S.O.L.I.D**:
   - Petakan pembagian tanggung jawab (`config`, `routes`, `handler`, `service`, `storage`).
   - Tentukan interface kecil (ISP) dan dependency injection lewat constructor (DIP) agar mudah diuji dengan unit test.
2. **Rancangan Frontend (`Vue 3 + TS`) — MVC / MCV**:
   - Petakan **Model** (`src/types/`, `src/stores/`), **View** (`src/views/`, `src/components/`), dan **Controller** (`src/controllers/` atau `src/composables/` + `src/services/`).
   - Pastikan seluruh impor di `web/src/` memakai `@/`.

## Langkah 3 — Tulis / Perbarui `PLAN.md` di Root Proyek

Susun `PLAN.md` dengan struktur yang jelas dan dapat dieksekusi:

```markdown
# PLAN — <Judul Singkat Perubahan>

## 1. Tujuan & Ruang Lingkup
- Ringkasan masalah/fitur dan batasan yang dipatuhi (tanpa DB/login, CORS `*`, upload puluhan GB anti-timeout, embed `dist/`).

## 2. Kontrak API & Model Data
- Daftar endpoint (`method`, `path`, request/response JSON, status error).
- Struktur data Go dan TypeScript yang selaras.

## 3. Rencana Backend Go (S.O.L.I.D)
- Daftar file baru/diubah (`internal/...`, `main.go`) beserta interface, constructor DI, dan tanggung jawab masing-masing.

## 4. Rencana Frontend Vue (MVC / MCV + `@/` + Palet Resmi)
- Model (`src/types/`, `src/stores/`), Controller (`src/controllers/` / `src/composables/`, `src/services/`), View (`src/views/`, `src/components/`).

## 5. Rencana Pengujian & Verifikasi
- Unit test Go (`go test ./...`), Vitest (`npx vitest run`), `npm run type-check`, `npm run lint`, `npm run build`, dan `go build ./...`.
- Kriteria selesai sebelum auto-commit.
```

## Langkah 4 — Larangan Keras Saat Membuat `PLAN.md`

- **JANGAN mengedit file kode aplikasi** (`main.go`, `internal/`, `web/src/`, dll.).
- **JANGAN menjalankan `git commit` / auto-commit** saat membuat atau merevisi `PLAN.md`.

## Langkah 5 — Tunggu Persetujuan Eksplisit

- Sampaikan ringkasan `PLAN.md` kepada pengguna dalam Bahasa Indonesia.
- Beri tahu pengguna bahwa eksekusi kode baru akan dijalankan apabila pengguna mengirim perintah persis:

  `kerjakan PLAN.md`
