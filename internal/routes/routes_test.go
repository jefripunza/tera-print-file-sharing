package routes

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/gofiber/fiber/v3"

	"tera-print-file-sharing/internal/handler"
	"tera-print-file-sharing/internal/storage"
	"tera-print-file-sharing/internal/version"
)

type noopService struct{}

func (noopService) Upload(context.Context, string, io.Reader) (storage.SavedFile, error) {
	return storage.SavedFile{}, nil
}

func TestRegisterCORSAndStaticAndAPIRoutes(t *testing.T) {
	app := fiber.New()
	h := handler.NewUploadHandler(noopService{}, version.Get())
	mockFS := fstest.MapFS{
		"index.html": {Data: []byte("<html><body>Uploader</body></html>")},
	}

	Register(app, h, mockFS)

	// Cek /api/health dan CORS *
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	req.Header.Set("Origin", "http://192.168.1.50:5173")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test /api/health gagal: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status /api/health = %d, ingin 200", resp.StatusCode)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q, ingin '*'", got)
	}

	// Cek static index.html
	rootReq := httptest.NewRequest(http.MethodGet, "/", nil)
	rootResp, err := app.Test(rootReq)
	if err != nil {
		t.Fatalf("app.Test / gagal: %v", err)
	}
	if rootResp.StatusCode != http.StatusOK {
		t.Fatalf("status / = %d, ingin 200", rootResp.StatusCode)
	}
}
