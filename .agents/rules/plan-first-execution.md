---
description: Aturan wajib membuat PLAN.md terlebih dahulu, eksekusi hanya dengan perintah persis "kerjakan PLAN.md", dan larangan auto-commit sebelum seluruh PLAN.md selesai.
---

# Aturan Wajib Eksekusi Melalui `PLAN.md` & Aturan Auto-Commit

## 1. Dilarang Edit Kode Project Secara Langsung

- Saat pengguna meminta pembuatan fitur, modifikasi logika, perbaikan bug, atau perubahan arsitektur pada kode aplikasi (`main.go`, package Go, `web/src/`, konfigurasi build/server), **DILARANG langsung mengedit file project**.
- Buat atau perbarui `PLAN.md` di root repositori mengikuti workflow [.agents/workflows/create-plan.md](../workflows/create-plan.md), lalu sampaikan ringkasannya kepada pengguna untuk ditinjau.

## 2. Syarat Mutlak Memulai Eksekusi

- AI **HANYA BOLEH** mulai mengubah kode project sesuai `PLAN.md` **jika pengguna memberikan perintah yang 100% identik** (persis sama secara huruf besar/kecil dan susunan kata):

  `kerjakan PLAN.md`

- Jika pengguna menulis kalimat lain (misalnya `kerjakan plan.md`, `tolong kerjakan PLAN.md`, `lanjut`, `gas`, atau `ok`), **tetap jangan ubah kode project**. Minta pengguna mengirim tepat kalimat `kerjakan PLAN.md` bila sudah siap dieksekusi.

## 3. Aturan Git Auto-Commit

- **DILARANG keras melakukan auto-commit (`git commit`)** pada kondisi berikut:
  - Saat sedang membuat atau merevisi `PLAN.md`.
  - Saat sedang membuat atau merevisi `AGENTS.md` maupun file aturan/skill/workflow di `.agents/`.
  - Saat pengerjaan `PLAN.md` masih berlangsung (belum seluruh item selesai dan terverifikasi).
- **Auto-commit (`git add` + `git commit` lokal) HANYA BOLEH dilakukan** setelah:
  1. Perintah `kerjakan PLAN.md` telah diberikan,
  2. **Seluruh** tugas di dalam `PLAN.md` selesai 100%,
  3. Seluruh checklist verifikasi (FE type-check, lint, unit test, build `dist/` + Go `build` & `test`) lulus tanpa error, **dan**
  4. Item yang selesai di `PLAN.md` sudah dipindahkan/dicatat ke `WALKTHROUGHS.md` (lihat `walkthroughs-tracking.md`).
- Gunakan pesan commit yang jelas dan ringkas (Conventional Commits berbahasa Inggris/Indonesia), serta **jangan melakukan `git push`** kecuali diminta eksplisit oleh pengguna.

## 4. Pengecualian Edit Dokumen

- Revisi terhadap `PLAN.md` sendiri (sebelum eksekusi), pembaruan `WALKTHROUGHS.md` saat diminta pengguna, atau revisi dokumen panduan AI (`AGENTS.md`, `.agents/`) yang diminta langsung oleh pengguna boleh langsung dilakukan sesuai instruksi pengguna (tanpa auto-commit).
