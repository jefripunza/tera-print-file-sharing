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
	"tera-print-file-sharing/internal/network"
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

	app.Hooks().OnPostStartupMessage(func(_ *fiber.PostStartupMessageData) error {
		printLocalAccessBanner(cfg, ver)
		return nil
	})

	routes.Register(app, uploadHandler, distFS)

	log.Fatal(app.Listen(cfg.ListenAddr))
}

func printLocalAccessBanner(cfg config.Config, ver version.Info) {
	lanIPs := network.LocalIPv4Addresses()
	if len(lanIPs) == 0 {
		fmt.Printf("%-32s%s\n", "INFO Local Network (LAN):", "tidak terdeteksi (periksa koneksi Wi-Fi/LAN)")
	} else {
		for i, ip := range lanIPs {
			label := "INFO Local Network (LAN):"
			if i > 0 {
				label = "INFO Local Network (LAN Alt):"
			}
			fmt.Printf("%-32s%s\n", label, network.FormatAccessURL(ip, cfg.ListenAddr))
		}
	}
	fmt.Printf("%-32s%s (commit: %s)\n", "INFO Version:", ver.Version, ver.Commit)
	fmt.Printf("%-32s%s\n", "INFO Storage directory:", cfg.StorageRoot)
	fmt.Println("--------------------------------------------------")
}
