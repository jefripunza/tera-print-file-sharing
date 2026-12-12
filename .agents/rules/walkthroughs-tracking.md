---
description: Aturan wajib memindahkan atau mencatat hasil pekerjaan PLAN.md yang sudah selesai dan terverifikasi ke dalam WALKTHROUGHS.md sebelum auto-commit.
---

# Aturan Pelacakan Hasil Pekerjaan (`WALKTHROUGHS.md`)

## 1. Peran `PLAN.md` vs `WALKTHROUGHS.md`

- **`PLAN.md`**: Hanya memuat rencana pekerjaan yang **akan** atau **sedang** dikerjakan.
- **`WALKTHROUGHS.md`**: Memuat catatan riwayat pekerjaan yang **sudah 100% selesai dikerjakan dan lulus verifikasi** (ringkasan implementasi, daftar file utama yang dibuat/diubah, serta hasil verifikasi).

## 2. Kewajiban Setelah Selesai `kerjakan PLAN.md`

Setiap kali seluruh item di `PLAN.md` selesai dikerjakan dan seluruh checklist verifikasi lulus:

1. **Pindahkan / perbarui ringkasan pekerjaan yang telah selesai ke `WALKTHROUGHS.md`** (tambahkan entri terbaru di bagian atas dengan tanggal, ringkasan perubahan, file terdampak, dan hasil tes/build yang benar-benar dijalankan).
2. **Bersihkan item yang sudah selesai dari `PLAN.md`** (atau tandai/siapkan `PLAN.md` agar tidak menumpuk tugas lama yang sudah rampung).
3. **Baru lakukan auto-commit lokal** (`git add` & `git commit`) setelah `WALKTHROUGHS.md` dan `PLAN.md` ikut ter-update (tetap tanpa `git push` kecuali diminta).

## 3. Pengecualian Revisi Dokumen

- Jika pengguna secara eksplisit meminta pemindahan/pembaruan `WALKTHROUGHS.md` di luar perintah `kerjakan PLAN.md` (seperti sinkronisasi dokumen), perubahan pada `WALKTHROUGHS.md` dapat langsung dilakukan **tanpa auto-commit**.
