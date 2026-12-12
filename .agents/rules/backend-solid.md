---
description: Aturan wajib prinsip S.O.L.I.D pada pengembangan backend Go Fiber v3.
---

# Wajib Prinsip S.O.L.I.D di Backend Go

Seluruh kode backend Go (`main.go` dan `internal/`) **WAJIB** mengikuti prinsip **S.O.L.I.D** agar modular, mudah diuji, dan aman dikembangkan:

1. **S — Single Responsibility Principle (SRP)**:
   - Setiap package, struct, dan fungsi hanya memiliki satu alasan untuk berubah.
   - Pisahkan `internal/config` (konfigurasi), `internal/routes` (registrasi rute & middleware), `internal/handler` (parsing request HTTP & response Fiber), `internal/service` (logika bisnis file sharing), dan `internal/storage` (operasi filesystem/metadata in-memory).
2. **O — Open/Closed Principle (OCP)**:
   - Perluas perilaku (mis. mekanisme upload/storage/cleanup) melalui abstraksi interface atau strategy tanpa mengubah inti kode yang sudah stabil.
3. **L — Liskov Substitution Principle (LSP)**:
   - Setiap implementasi interface (mis. real disk storage vs mock storage untuk unit test) harus memenuhi kontrak perilaku, error, dan invariant yang sama tanpa mengejutkan pemanggil.
4. **I — Interface Segregation Principle (ISP)**:
   - Buat interface Go berukuran kecil dan spesifik sesuai kebutuhan pemanggil (mis. pisahkan `FileWriter` / `FileReader` / `MetadataStore`), jangan membuat satu interface besar yang memaksa implementasi method tidak terpakai.
5. **D — Dependency Inversion Principle (DIP)**:
   - Handler dan Service bergantung pada `interface` (abstraksi), bukan pada implementasi konkret secara langsung.
   - Suntikkan dependency melalui fungsi konstruktor (`NewUploadHandler(svc ...)`, `NewFileService(store ...)`), lalu rakit (*wire*) di `main.go` atau `internal/routes`.
