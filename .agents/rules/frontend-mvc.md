---
description: Aturan wajib arsitektur MVC (MCV) pada frontend Vue 3 di tera-print/src/.
---

# Wajib Arsitektur MVC (MCV) di Frontend (`tera-print/src/`)

Seluruh fitur baru dan pengembangan kode di `tera-print/src/` **WAJIB** menerapkan pola arsitektur **MVC / MCV (Model–View–Controller)** dengan pemisahan tanggung jawab yang tegas dan tetap menggunakan import alias `@/`.

## Pembagian Layer

1. **Model (`src/types/`, `src/stores/`)**:
   - Menyimpan definisi tipe/entitas data (`src/types/`) dan reactive state/domain model Pinia (`src/stores/`).
   - Tidak memanipulasi DOM secara langsung dan tidak merender UI.
2. **View (`src/views/`, `src/components/`)**:
   - Bertanggung jawab murni untuk tampilan UI (`<template>`), binding data, dan meneruskan event pengguna ke Controller.
   - **Dilarang** menaruh pemanggilan `fetch`/`XMLHttpRequest` langsung atau logika bisnis kompleks di dalam file `.vue`.
3. **Controller (`src/controllers/`, `src/composables/`, `src/services/`)**:
   - **Services (`src/services/`)**: Menangani komunikasi HTTP/API (mis. upload streaming/chunked puluhan GB ke `/api/...`).
   - **Controllers / Composables (`src/controllers/` atau `src/composables/`)**: Mengorkestrasi aksi dari View, menjalankan validasi input, memanggil Service, serta memperbarui Model/Store dan status error/progress untuk dikonsumsi View.

## Verifikasi

- Pastikan tidak ada logika HTTP/bisnis berat di dalam `.vue` View/Component.
- Pastikan seluruh impor antar layer (`@/types/...`, `@/stores/...`, `@/services/...`, `@/controllers/...`, `@/components/...`) menggunakan alias `@/`.
