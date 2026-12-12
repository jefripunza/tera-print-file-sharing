---
name: vue-frontend-feature
description: >-
  Gunakan skill ini saat membuat halaman, komponen Vue 3 (arsitektur MVC/MCV), store Pinia,
  route, atau styling Tailwind CSS v4 (palet #FFCB19, #211D1E, putih 90%) di tera-print/.
---

# Frontend Vue 3 + TypeScript + Tailwind CSS v4 (`tera-print`)

Panduan pengembangan fitur frontend di direktori `tera-print/` (hanya dieksekusi setelah perintah persis `kerjakan PLAN.md`).

## Aturan Utama

1. **Wajib Arsitektur MVC / MCV (lihat `.agents/rules/frontend-mvc.md`)**:
   - **Model** (`src/types/`, `src/stores/`): tipe data & state Pinia.
   - **View** (`src/views/`, `src/components/`): render UI murni, tanpa fetch/logika bisnis berat langsung di `.vue`.
   - **Controller** (`src/controllers/` atau `src/composables/`, plus `src/services/`): orkestrasi event UI, validasi, pemanggilan API, dan pembaruan Model.
2. **Wajib Import Alias `@/`**:
   - Semua impor internal di `tera-print/src/` wajib diawali `@/` (mis. `@/components/...`, `@/controllers/...`, `@/stores/...`, `@/router`, `@/style.css`).
   - Dilarang memakai `./` atau `../` di dalam `tera-print/src/` (dijaga oleh `.agents/rules/frontend-import-alias.md` dan ESLint).
3. **Gaya Kode Vue & TypeScript**:
   - Selalu gunakan `<script setup lang="ts">` dengan Composition API.
   - Ikuti format `.oxfmtrc.json`: tanpa titik koma (`semi: false`) dan kutip tunggal (`singleQuote: true`).
   - Daftarkan halaman dari `src/views/` ke `src/router/index.ts`.
4. **Palet Warna, Dark Mode & Animasi Tombol**:
   - Gunakan token tema resmi di `src/style.css`:
     - Utama: `#FFCB19` (`bg-primary`, `text-primary-foreground`, `bg-accent`)
     - Kedua: `#211D1E` (`bg-secondary`, dasar dark mode)
     - Ketiga: `#E6E6E6` (putih 90%, dasar light mode & teks utama dark mode)
   - Jangan menambahkan animasi geser/skala (`translate`, `scale`) saat tombol di-hover; semua tombol sudah mendapat animasi fade cahaya global berbasis `#FFCB19` dari `src/style.css`.
5. **Tanpa Login & Siap File Puluhan GB**:
   - Tidak ada halaman login/register; alur upload harus aman terhadap file puluhan GB (indikator progres yang jelas, tanpa timeout request yang memutus transfer besar).

## Verifikasi

Jalankan dari direktori `tera-print/` setelah setiap perubahan frontend:

```sh
npm run type-check
npm run lint
npx vitest run
npm run build
```
