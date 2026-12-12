package handler

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"strings"

	"github.com/gofiber/fiber/v3"

	"tera-print-file-sharing/internal/service"
	"tera-print-file-sharing/internal/storage"
)

// UploadHandler menangani request HTTP untuk status server dan upload file streaming.
type UploadHandler struct {
	svc service.UploadService
}

// NewUploadHandler membuat UploadHandler dengan dependency UploadService (DIP).
func NewUploadHandler(svc service.UploadService) *UploadHandler {
	return &UploadHandler{svc: svc}
}

// Health mengembalikan status kesehatan server backend.
func (h *UploadHandler) Health(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "ok",
	})
}

// Upload membaca multipart/form-data secara streaming agar file puluhan GB tidak membebani RAM.
func (h *UploadHandler) Upload(c fiber.Ctx) error {
	mediaType, params, err := mime.ParseMediaType(c.Get(fiber.HeaderContentType))
	if err != nil || !strings.HasPrefix(strings.ToLower(mediaType), "multipart/") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Content-Type harus multipart/form-data",
		})
	}

	boundary := params["boundary"]
	if boundary == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "boundary multipart tidak ditemukan",
		})
	}

	bodyStream := c.Request().BodyStream()
	if bodyStream == nil {
		// Fallback aman untuk request in-memory (mis. unit test app.Test).
		bodyStream = bytes.NewReader(c.Body())
	}

	mr := multipart.NewReader(bodyStream, boundary)
	for {
		part, nextErr := mr.NextPart()
		if errors.Is(nextErr, io.EOF) {
			break
		}
		if nextErr != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "gagal membaca stream multipart upload",
			})
		}

		if part.FormName() != "file" || part.FileName() == "" {
			_ = part.Close()
			continue
		}

		saved, saveErr := h.svc.Upload(c.Context(), part.FileName(), part)
		_ = part.Close()
		if saveErr != nil {
			status := fiber.StatusInternalServerError
			if errors.Is(saveErr, storage.ErrInvalidFileName) {
				status = fiber.StatusBadRequest
			}
			return c.Status(status).JSON(fiber.Map{
				"error": saveErr.Error(),
			})
		}

		return c.Status(fiber.StatusCreated).JSON(saved)
	}

	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
		"error": "field file tidak ditemukan pada form upload",
	})
}
