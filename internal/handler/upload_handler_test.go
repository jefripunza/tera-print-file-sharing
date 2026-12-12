package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"tera-print-file-sharing/internal/storage"
	"tera-print-file-sharing/internal/version"
)

type stubUploadService struct {
	saved storage.SavedFile
	err   error
	got   []byte
}

func (s *stubUploadService) Upload(_ context.Context, originalName string, src io.Reader) (storage.SavedFile, error) {
	if s.err != nil {
		return storage.SavedFile{}, s.err
	}
	data, err := io.ReadAll(src)
	if err != nil {
		return storage.SavedFile{}, err
	}
	s.got = data
	out := s.saved
	out.OriginalName = originalName
	out.Size = int64(len(data))
	return out, nil
}

func TestUploadHandlerHealthAndUpload(t *testing.T) {
	svc := &stubUploadService{
		saved: storage.SavedFile{
			FileName:     "22:04-Dokumen Uji.pdf",
			RelativePath: "storage/2026-12-25/22:04-Dokumen Uji.pdf",
			UploadedAt:   time.Date(2026, 12, 25, 22, 4, 0, 0, time.Local),
		},
	}
	ver := version.Info{Version: "v1.0.0", Commit: "a880884", BuildDate: "2026-12-12T04:10:00Z"}
	h := NewUploadHandler(svc, ver)

	app := fiber.New(fiber.Config{
		StreamRequestBody:            true,
		DisablePreParseMultipartForm: true,
	})
	app.Get("/health", h.Health)
	app.Post("/upload", h.Upload)

	// Health check
	healthReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	healthResp, err := app.Test(healthReq)
	if err != nil {
		t.Fatalf("app.Test health gagal: %v", err)
	}
	if healthResp.StatusCode != http.StatusOK {
		t.Fatalf("status health = %d, ingin 200", healthResp.StatusCode)
	}
	var healthBody map[string]string
	if err := json.NewDecoder(healthResp.Body).Decode(&healthBody); err != nil {
		t.Fatalf("decode health json gagal: %v", err)
	}
	if healthBody["version"] != "v1.0.0" || healthBody["commit"] != "a880884" {
		t.Fatalf("payload health versi tidak sesuai: %+v", healthBody)
	}

	// Multipart upload
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "Dokumen Uji.pdf")
	if err != nil {
		t.Fatalf("CreateFormFile gagal: %v", err)
	}
	_, _ = part.Write([]byte("konten pdf"))
	_ = writer.Close()

	uploadReq := httptest.NewRequest(http.MethodPost, "/upload", &body)
	uploadReq.Header.Set("Content-Type", writer.FormDataContentType())

	uploadResp, err := app.Test(uploadReq)
	if err != nil {
		t.Fatalf("app.Test upload gagal: %v", err)
	}
	if uploadResp.StatusCode != http.StatusCreated {
		t.Fatalf("status upload = %d, ingin 201", uploadResp.StatusCode)
	}

	var decoded storage.SavedFile
	if err := json.NewDecoder(uploadResp.Body).Decode(&decoded); err != nil {
		t.Fatalf("decode json gagal: %v", err)
	}
	if decoded.OriginalName != "Dokumen Uji.pdf" {
		t.Fatalf("OriginalName = %q, ingin %q", decoded.OriginalName, "Dokumen Uji.pdf")
	}
	if string(svc.got) != "konten pdf" {
		t.Fatalf("stream terbaca = %q, ingin %q", string(svc.got), "konten pdf")
	}
}

func TestUploadHandlerRejectsInvalidContentType(t *testing.T) {
	h := NewUploadHandler(&stubUploadService{}, version.Get())
	app := fiber.New()
	app.Post("/upload", h.Upload)

	req := httptest.NewRequest(http.MethodPost, "/upload", bytes.NewBufferString("plain"))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test gagal: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, ingin 400", resp.StatusCode)
	}
}
