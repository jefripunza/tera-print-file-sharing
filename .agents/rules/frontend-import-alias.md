---
description: Aturan wajib penggunaan import alias @/ pada seluruh source code frontend (tera-print/src).
---

# Wajib Import Alias Frontend (`@/`)

Seluruh file TypeScript, Vue, dan unit test di dalam `tera-print/src/` **WAJIB** menggunakan import alias `@/` (yang memetakan ke `tera-print/src/` melalui `vite.config.ts` dan `tsconfig.app.json`).

## Aturan Ketat

1. **DILARANG menggunakan path relatif** (`./` atau `../`) untuk mengimpor modul internal di dalam `tera-print/src/` (termasuk di `src/main.ts`, `src/router/`, `src/stores/`, `src/views/`, `src/components/`, `src/composables/`, `src/services/`, dan `src/__tests__/`).
2. **SELALU gunakan `@/`** untuk impor file internal, termasuk stylesheet (`import '@/style.css'`).
3. Aturan ini juga ditegakkan oleh ESLint (`app/enforce-import-alias` di `tera-print/eslint.config.ts`).

## Contoh

```ts
// SALAH — dilarang
import App from './App.vue'
import router from './router'
import { useCounterStore } from '../stores/counter'
import './style.css'

// BENAR — wajib
import App from '@/App.vue'
import router from '@/router'
import { useCounterStore } from '@/stores/counter'
import '@/style.css'
```

## Verifikasi

Setiap kali menambah atau mengubah impor di frontend, jalankan di dalam `tera-print/`:

- `npm run lint`
- `npm run type-check`
