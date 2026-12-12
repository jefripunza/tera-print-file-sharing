package service

import (
	"context"
	"errors"
	"io"

	"tera-print-file-sharing/internal/storage"
)

// UploadService mendefinisikan kontrak bisnis proses upload file.
type UploadService interface {
	Upload(ctx context.Context, originalName string, src io.Reader) (storage.SavedFile, error)
}

type uploadService struct {
	writer storage.FileWriter
}

// NewUploadService membuat UploadService dengan dependency FileWriter yang di-inject (DIP).
func NewUploadService(writer storage.FileWriter) UploadService {
	return &uploadService{writer: writer}
}

func (s *uploadService) Upload(ctx context.Context, originalName string, src io.Reader) (storage.SavedFile, error) {
	if s.writer == nil {
		return storage.SavedFile{}, errors.New("storage writer belum diinisialisasi")
	}
	if src == nil {
		return storage.SavedFile{}, errors.New("data file tidak boleh kosong")
	}
	return s.writer.SaveStream(ctx, originalName, src)
}
