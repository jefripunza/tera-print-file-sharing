package routes

import (
	"io/fs"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/static"

	"tera-print-file-sharing/internal/handler"
)

// Register mendaftarkan CORS lokal terbuka, endpoint API, dan static frontend dari embed FS.
func Register(app *fiber.App, h *handler.UploadHandler, distFS fs.FS) {
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "HEAD", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders: []string{"*"},
	}))

	// Daftarkan pada root dan grup /api agar konsisten antara Vite proxy (/api -> /*) dan binary produksi.
	registerAPI(app, h)
	api := app.Group("/api")
	registerAPI(api, h)

	if distFS != nil {
		app.Use("/*", static.New("", static.Config{
			FS:        distFS,
			ByteRange: true,
			NotFoundHandler: func(c fiber.Ctx) error {
				if strings.HasPrefix(c.Path(), "/api") {
					return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
						"error": "endpoint tidak ditemukan",
					})
				}
				indexBytes, err := fs.ReadFile(distFS, "index.html")
				if err != nil {
					return c.Status(fiber.StatusNotFound).SendString("Not Found")
				}
				c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
				return c.Send(indexBytes)
			},
		}))
	}
}

func registerAPI(router fiber.Router, h *handler.UploadHandler) {
	router.Get("/health", h.Health)
	router.Post("/upload", h.Upload)
}
