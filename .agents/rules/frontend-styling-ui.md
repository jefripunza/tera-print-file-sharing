---
description: Aturan styling Tailwind CSS v4, palet warna resmi (#FFCB19, #211D1E, putih 90%), dukungan dark mode, dan animasi hover cahaya tombol di frontend.
---

# Aturan Styling & UI Frontend (`tera-print`)

## 1. Sumber Styling Global & Palet Warna Resmi

- Styling global terpusat di `tera-print/src/style.css` dengan format Tailwind CSS v4 (`@import 'tailwindcss';`, `@theme inline`, `@layer base`).
- `tera-print/src/main.ts` wajib mengimpor `@/style.css`.
- Gunakan palet warna resmi proyek:
  - **Warna Utama (Primary / Accent)**: `#FFCB19`
  - **Warna Kedua (Secondary / Gelap)**: `#211D1E`
  - **Warna Ketiga (Putih 90% / Soft Off-White)**: `#E6E6E6` (`hsl(0 0% 90%)` — bukan `#FFFFFF` murni, agak redup tetapi tidak gelap)

## 2. Dukungan Dark Mode

- `tera-print/index.html` wajib memiliki `<meta name="color-scheme" content="light dark" />`.
- Token warna global menggunakan `color-scheme: light dark` dan `light-dark()` (disertai fallback `@media (prefers-color-scheme: dark)`), serta mendukung override class `.dark` / `.light` atau atribut `data-theme`.
- Komponen baru harus memanfaatkan token warna semantik (`bg-background`, `bg-surface`, `text-foreground`, `text-muted`, `border-border`, `bg-accent`, `text-accent-foreground`, `bg-secondary`, `text-secondary-foreground`) atau utility `dark:` agar tetap kontras di light mode (dasar `#E6E6E6`, teks `#211D1E`, aksen `#FFCB19`) maupun dark mode (dasar `#211D1E`, teks `#E6E6E6`, aksen `#FFCB19`).

## 3. Animasi Hover Tombol (Fade Cahaya Saja)

- **Semua tombol** (`button`, `[type='button']`, `[type='submit']`, `[type='reset']`, `[role='button']`, `.btn`) yang aktif memiliki animasi **fade cahaya** saat hover melalui transisi `box-shadow` dan `filter: brightness(...)` di `tera-print/src/style.css`.
- **DILARANG** menambahkan efek pergerakan posisi atau perubahan ukuran saat hover pada tombol (seperti `hover:-translate-y-*`, `hover:translate-*`, `hover:scale-*`, atau perubahan `margin`/`padding` saat hover).
- Pastikan state `:focus-visible` tetap jelas untuk aksesibilitas keyboard dan kompatibel dengan `@media (forced-colors: active)`.
