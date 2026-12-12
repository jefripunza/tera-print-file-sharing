package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const streamBufferSize = 4 * 1024 * 1024 // 4 MiB buffer untuk streaming file puluhan GB

var ErrInvalidFileName = errors.New("nama file tidak valid")

// SavedFile merepresentasikan metadata file yang berhasil disimpan di disk.
type SavedFile struct {
	FileName     string    `json:"fileName"`
	OriginalName string    `json:"originalName"`
	RelativePath string    `json:"relativePath"`
	FullPath     string    `json:"-"`
	Size         int64     `json:"size"`
	UploadedAt   time.Time `json:"uploadedAt"`
}

// FileWriter adalah kontrak kecil (ISP) untuk menyimpan stream upload ke storage.
type FileWriter interface {
	SaveStream(ctx context.Context, originalName string, src io.Reader) (SavedFile, error)
}

// DiskStorage menyimpan file upload ke disk dengan struktur storage/YYYY-MM-DD/HH.MM-NamaAsli.
type DiskStorage struct {
	rootDir string
	now     func() time.Time
}

// NewDiskStorage membuat instance DiskStorage dengan direktori root dan clock yang dapat di-inject.
func NewDiskStorage(rootDir string, now func() time.Time) *DiskStorage {
	if now == nil {
		now = time.Now
	}
	return &DiskStorage{
		rootDir: rootDir,
		now:     now,
	}
}

// SaveStream menulis stream upload secara bertahap ke file sementara sebelum rename atomik.
func (s *DiskStorage) SaveStream(ctx context.Context, originalName string, src io.Reader) (SavedFile, error) {
	if src == nil {
		return SavedFile{}, errors.New("stream sumber kosong")
	}

	cleanOriginal, err := sanitizeOriginalFileName(originalName)
	if err != nil {
		return SavedFile{}, err
	}

	now := s.now()
	dateFolder := now.Format("2006-01-02")
	targetDir := filepath.Join(s.rootDir, dateFolder)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return SavedFile{}, fmt.Errorf("gagal membuat folder tanggal: %w", err)
	}

	timePrefix := formatTimePrefix(now)
	baseTargetName := fmt.Sprintf("%s-%s", timePrefix, cleanOriginal)
	finalName, finalPath, err := resolveUniqueTargetPath(targetDir, baseTargetName)
	if err != nil {
		return SavedFile{}, err
	}

	tempFile, err := os.CreateTemp(targetDir, ".uploading-*")
	if err != nil {
		return SavedFile{}, fmt.Errorf("gagal membuat file sementara: %w", err)
	}
	tempPath := tempFile.Name()

	cleanupTemp := true
	defer func() {
		if cleanupTemp {
			_ = tempFile.Close()
			_ = os.Remove(tempPath)
		}
	}()

	buf := make([]byte, streamBufferSize)
	written, err := copyWithContext(ctx, tempFile, src, buf)
	if err != nil {
		return SavedFile{}, fmt.Errorf("gagal menulis stream file: %w", err)
	}

	if err := tempFile.Close(); err != nil {
		return SavedFile{}, fmt.Errorf("gagal menutup file sementara: %w", err)
	}

	if err := os.Rename(tempPath, finalPath); err != nil {
		return SavedFile{}, fmt.Errorf("gagal memindahkan file hasil upload: %w", err)
	}
	cleanupTemp = false

	return SavedFile{
		FileName:     finalName,
		OriginalName: cleanOriginal,
		RelativePath: filepath.ToSlash(filepath.Join("storage", dateFolder, finalName)),
		FullPath:     finalPath,
		Size:         written,
		UploadedAt:   now,
	}, nil
}

func formatTimePrefix(t time.Time) string {
	// Format HH.MM dipakai seragam di semua OS agar aman di Windows NTFS maupun POSIX.
	return t.Format("15.04")
}

func sanitizeOriginalFileName(raw string) (string, error) {
	trimmed := strings.TrimRight(raw, "\x00")
	// Ambil segmen terakhir untuk mencegah path traversal tanpa mengubah format nama asli.
	normalized := strings.ReplaceAll(trimmed, "\\", "/")
	parts := strings.Split(normalized, "/")
	base := parts[len(parts)-1]
	base = strings.ReplaceAll(base, "\x00", "")

	if base == "" || base == "." || base == ".." {
		return "", ErrInvalidFileName
	}
	return base, nil
}

func resolveUniqueTargetPath(dir, candidateName string) (string, string, error) {
	candidatePath := filepath.Join(dir, candidateName)
	_, err := os.Stat(candidatePath)
	if errors.Is(err, os.ErrNotExist) {
		return candidateName, candidatePath, nil
	}
	if err != nil {
		return "", "", fmt.Errorf("gagal memeriksa file tujuan: %w", err)
	}

	ext := filepath.Ext(candidateName)
	stem := strings.TrimSuffix(candidateName, ext)
	for i := 1; i < 10000; i++ {
		altName := fmt.Sprintf("%s (%d)%s", stem, i, ext)
		altPath := filepath.Join(dir, altName)
		_, statErr := os.Stat(altPath)
		if errors.Is(statErr, os.ErrNotExist) {
			return altName, altPath, nil
		}
		if statErr != nil {
			return "", "", fmt.Errorf("gagal memeriksa file tujuan: %w", statErr)
		}
	}
	return "", "", errors.New("terlalu banyak tabrakan nama file di menit yang sama")
}

func copyWithContext(ctx context.Context, dst io.Writer, src io.Reader, buf []byte) (int64, error) {
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}

		n, readErr := src.Read(buf)
		if n > 0 {
			written, writeErr := dst.Write(buf[:n])
			total += int64(written)
			if writeErr != nil {
				return total, writeErr
			}
			if written != n {
				return total, io.ErrShortWrite
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return total, nil
			}
			return total, readErr
		}
	}
}
