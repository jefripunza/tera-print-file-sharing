---
name: go-fiber-backend
description: >-
  Gunakan skill ini saat membuat, mengubah, atau menguji endpoint API, arsitektur S.O.L.I.D,
  handler file-sharing, upload puluhan GB anti-timeout, CORS lokal, atau embed dist FE di backend Go Fiber v3.
---

# Go Fiber v3 Backend (`tera-print-file-sharing`)

Panduan praktis mengembangkan backend Go (`go 1.27.3`) dengan `github.com/gofiber/fiber/v3` di `:8080` (hanya dieksekusi setelah perintah persis `kerjakan PLAN.md`).

## Batasan & Prinsip Arsitektur

1. **Wajib S.O.L.I.D (lihat `.agents/rules/backend-solid.md`)**:
   - **SRP**: Pisahkan tanggung jawab ke `internal/config/`, `internal/routes/`, `internal/handler/`, `internal/service/`, dan `internal/storage/`.
   - **OCP & LSP**: Perluas perilaku melalui interface dengan kontrak perilaku yang konsisten.
   - **ISP**: Definisikan interface kecil dan terfokus sesuai kebutuhan consumer.
   - **DIP**: Handler & service bergantung pada interface, di-inject via constructor (`New...Handler(svc)`, `New...Service(store)`), dan dirakit di `main.go`/`internal/routes`.
2. **Tanpa Database & Tanpa Login**:
   - Jangan menambahkan database (SQL/NoSQL) atau sistem autentikasi/login.
   - Kelola state/metadata sementara di memori dan/atau filesystem lokal secara sederhana.
3. **Signature Handler Fiber v3**:
   - Selalu gunakan `func(c fiber.Ctx) error` (nilai `fiber.Ctx`, bukan pointer `*fiber.Ctx`).
4. **Upload Puluhan GB & Anti-Timeout**:
   - Konfigurasikan server Fiber agar mendukung upload puluhan GB tanpa buffering penuh di RAM (`StreamRequestBody: true` atau mekanisme chunked/streaming `io.Copy` langsung ke disk).
   - Atur `BodyLimit` agar lolos untuk ukuran puluhan GB (atau gunakan chunked upload), serta set timeout (`ReadTimeout`, `WriteTimeout`, `IdleTimeout`) agar tidak memutus transfer file besar berdurasi lama.
   - Hindari `c.Body()` / pembacaan seluruh payload ke slice byte di memori untuk file besar.
5. **CORS Terbuka Penuh (Lokal)**:
   - Aktifkan middleware CORS Fiber v3 dengan mengizinkan semua origin (`*`) beserta method dan header yang dibutuhkan karena aplikasi berjalan di lingkungan lokal.
6. **Embed Frontend `dist/` via `tera-print/embed.go`**:
   - Import `web "tera-print-file-sharing/tera-print"` untuk mengakses `web.Dist` (`//go:embed all:dist` di `tera-print/embed.go`).
   - Sajikan aset statis dan SPA fallback dari `fs.Sub(web.Dist, "dist")` pada binary produksi tanpa mengganggu route API.
7. **Keamanan Disk & Error Handling**:
   - Tangani setiap `error` secara eksplisit, sanitasi nama file (`filepath.Base`), dan cegah *path traversal*.

## Verifikasi

Pastikan `tera-print/dist/` sudah tersedia (`cd tera-print && npm run build`), lalu jalankan dari root `/`:

```sh
go build ./...
go test ./...
```
