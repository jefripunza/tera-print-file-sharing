# PLAN — Penyesuaian Proyek untuk Hot Reload `air` (`.air.toml`)

## 1. Tujuan & Ruang Lingkup

Menyiapkan seluruh file dan script pendukung agar `air` dapat dijalankan langsung di root proyek `tera-print-file-sharing` menggunakan konfigurasi [`.air.toml`](.air.toml) yang sudah ada **tanpa mengubah isi `.air.toml` sedikit pun**.

### Batasan yang Dipatuhi

- **Dilarang mengubah `.air.toml`** (seluruh path script, `tmp_dir`, dan `entrypoint` mengikuti isi `.air.toml` apa adanya).
- **Kepatuhan `embed.go`**: `tera-print/embed.go` (`//go:embed all:dist`) mewajibkan direktori `tera-print/dist/` tersedia saat `go build`.
- **Pencegahan Loop Rebuild `air`**: Di `.air.toml`, `include_ext` memantau `.html`, `.css`, `.js`, `.json`, sedangkan `exclude_dir` mencantumkan `web` (bukan `tera-print`). Karena itu, script build server tidak boleh menulis ulang `tera-print/dist/` di setiap hot-reload `.go`, melainkan memastikan `tera-print/dist/` tersedia bila belum ada (atau saat diminta eksplisit via env flag).
- **Port Backend**: Mengikuti `main.go` saat ini di `:8080` (dapat di-override via env `PORT`).

---

## 2. Analisis Kebutuhan `.air.toml`

Berdasarkan [`.air.toml`](.air.toml):

- `tmp_dir = "tmp"` dan `entrypoint = ["./tmp/main"]` → binary hasil build harus berada di `./tmp/main`.
- `pre_cmd = ["bash .agents/scripts/cleanup_air_port.sh"]` → membersihkan proses yang masih memegang port backend sebelum build/restart.
- `cmd = "bash .agents/scripts/build_server.sh"` → membangun binary server Go ke `./tmp/main`.
- `post_cmd = ["bash .agents/scripts/cleanup_air_port.sh"]` → membersihkan proses/port setelah `air` berhenti.

---

## 3. Rencana Perubahan File

1. **Buat `.agents/scripts/cleanup_air_port.sh`** (set permission `chmod +x`):
   - Menggunakan `set -euo pipefail`.
   - Menentukan port target dari `${PORT:-8080}` (default `8080`).
   - Memeriksa PID proses yang sedang `LISTEN` di port tersebut menggunakan `lsof -ti "tcp:${PORT}" -sTCP:LISTEN` (tersedia bawaan di macOS/Unix).
   - Jika ada PID aktif: kirim `kill -TERM`, tunggu singkat agar proses tutup dengan rapi (`graceful`), lalu kirim `kill -KILL` hanya jika masih hidup.
   - Jika tidak ada PID aktif (atau `lsof` tidak menemukan proses), keluar bersih dengan status `0` agar `pre_cmd` / `post_cmd` `air` tidak gagal.

2. **Buat `.agents/scripts/build_server.sh`** (set permission `chmod +x`):
   - Menggunakan `set -euo pipefail`.
   - Memastikan `tera-print/dist/index.html` tersedia sebelum build Go:
     - Jika `! -f "tera-print/dist/index.html"` atau `${AIR_BUILD_FE:-0} = "1"`, jalankan `(cd tera-print && npm run build)` agar `tera-print/embed.go` tidak error.
     - Jika sudah ada, lewati rebuild FE supaya reload Go cepat dan tidak memicu loop watcher `.air.toml` terhadap file `.html`/`.js`/`.css` di `tera-print/dist/`.
   - Membuat direktori `tmp` (`mkdir -p tmp`).
   - Menjalankan `go build -o ./tmp/main .` untuk menghasilkan `./tmp/main` sesuai `entrypoint` di `.air.toml`.

3. **Buat `.gitignore` di root proyek** (saat ini belum ada):
   - Mengabaikan artefak sementara `air` dan build lokal:
     - `tmp/`
     - `*.log`
     - `.DS_Store`
     - `tera-print-server` (atau binary lokal)

4. **Perbarui `AGENTS.md` (dokumentasi perintah dev)**:
   - Menambahkan perintah `air` untuk menjalankan hot-reload backend Go di bagian **Perintah Penting** dan mencatat fungsi `.agents/scripts/` pada struktur direktori.

---

## 4. Rencana Pengujian & Verifikasi

Setelah mendapat persetujuan eksekusi (`kerjakan PLAN.md`):

1. Pastikan `.air.toml` tidak tersentuh (`git diff .air.toml` kosong).
2. Uji script secara langsung:
   - `bash .agents/scripts/cleanup_air_port.sh` (exit code `0`).
   - `bash .agents/scripts/build_server.sh` (terbentuk `./tmp/main`, exit code `0`).
3. Uji simulasi `air` secara singkat untuk memastikan `pre_cmd`, `cmd`, server listen di `:8080`, dan `post_cmd` + `clean_on_exit` berjalan mulus tanpa error `address already in use`.
4. Jalankan verifikasi proyek penuh:
   - `cd tera-print && npm run type-check && npm run lint && npx oxfmt --check src/ && npx vitest run && npm run build`
   - Dari root `/`: `go build ./... && go test ./...`
5. Setelah semua item di `PLAN.md` selesai dan seluruh verifikasi lulus, lakukan commit lokal (tanpa push).
