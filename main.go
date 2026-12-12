package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"time"

	"github.com/gofiber/fiber/v3"

	"tera-print-file-sharing/internal/config"
	"tera-print-file-sharing/internal/handler"
	"tera-print-file-sharing/internal/routes"
	"tera-print-file-sharing/internal/service"
	"tera-print-file-sharing/internal/storage"
	"tera-print-file-sharing/internal/version"
	"tera-print-file-sharing/web"
)

func main() {
	showVersion := flag.Bool("version", false, "tampilkan versi aplikasi")
	flag.Parse()

	ver := version.Get()
	if *showVersion {
		fmt.Println(ver.String())
		return
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("gagal memuat konfigurasi: %v", err)
	}

	distFS, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		log.Fatalf("gagal membaca embed frontend dist: %v", err)
	}

	diskStorage := storage.NewDiskStorage(cfg.StorageRoot, time.Now)
	uploadSvc := service.NewUploadService(diskStorage)
	uploadHandler := handler.NewUploadHandler(uploadSvc, ver)

	app := fiber.New(fiber.Config{
		AppName:                      "tera-print-file-sharing",
		BodyLimit:                    cfg.BodyLimit,
		StreamRequestBody:            true,
		DisablePreParseMultipartForm: true,
		ReadTimeout:                  0,
		WriteTimeout:                 0,
		IdleTimeout:                  0,
	})

	routes.Register(app, uploadHandler, distFS)

	log.Printf("tera-print-file-sharing %s (commit: %s) berjalan di %s (storage: %s)", ver.Version, ver.Commit, cfg.ListenAddr, cfg.StorageRoot)
	log.Fatal(app.Listen(cfg.ListenAddr))
}
