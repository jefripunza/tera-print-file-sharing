package main

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"tera-print-file-sharing/internal/handler"
	"tera-print-file-sharing/internal/routes"
	"tera-print-file-sharing/internal/service"
	"tera-print-file-sharing/internal/storage"
	"tera-print-file-sharing/internal/version"
	"tera-print-file-sharing/web"
)

func TestFullStackEmbeddedDistAndStructuredUpload(t *testing.T) {
	distFS, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		t.Fatalf("fs.Sub web.Dist gagal: %v", err)
	}

	storageRoot := t.TempDir()
	fixedNow := time.Date(2026, 12, 25, 22, 4, 0, 0, time.Local)
	disk := storage.NewDiskStorage(storageRoot, func() time.Time { return fixedNow })
	svc := service.NewUploadService(disk)
	h := handler.NewUploadHandler(svc, version.Get())

	app := fiber.New(fiber.Config{
		BodyLimit:                    1 << 40,
		StreamRequestBody:            true,
		DisablePreParseMultipartForm: true,
	})
	routes.Register(app, h, distFS)

	// Verifikasi frontend embedded tersaji di '/'
	indexResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatalf("GET / gagal: %v", err)
	}
	if indexResp.StatusCode != http.StatusOK {
		t.Fatalf("GET / status = %d, ingin 200", indexResp.StatusCode)
	}
	indexBody, _ := io.ReadAll(indexResp.Body)
	if !strings.Contains(string(indexBody), "Tera Print") {
		t.Fatalf("HTML tidak memuat judul Tera Print")
	}

	// Verifikasi upload ke /api/upload tersimpan ke folder tanggal & prefix jam
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("file", "Nama file Asli tanpa di format sama sekali.txt")
	if err != nil {
		t.Fatalf("CreateFormFile gagal: %v", err)
	}
	_, _ = part.Write([]byte("konten-streaming-test"))
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	uploadResp, err := app.Test(req)
	if err != nil {
		t.Fatalf("POST /api/upload gagal: %v", err)
	}
	if uploadResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/upload status = %d, ingin 201", uploadResp.StatusCode)
	}

	var saved storage.SavedFile
	if err := json.NewDecoder(uploadResp.Body).Decode(&saved); err != nil {
		t.Fatalf("decode response gagal: %v", err)
	}
	if !strings.HasPrefix(saved.RelativePath, "storage/2026-12-25/22.04-") {
		t.Fatalf("RelativePath = %q, ingin prefix storage/2026-12-25/22.04-", saved.RelativePath)
	}
	if !strings.HasPrefix(saved.FileName, "22.04-") || !strings.Contains(saved.FileName, "Nama file Asli tanpa di format sama sekali.txt") {
		t.Fatalf("FileName = %q tidak sesuai format 22.04-<NamaAsli>", saved.FileName)
	}

	if _, statErr := os.Stat(storageRoot + "/2026-12-25/" + saved.FileName); statErr != nil {
		t.Fatalf("file hasil upload tidak ditemukan di disk: %v", statErr)
	}
}
