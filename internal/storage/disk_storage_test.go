package storage

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("simulasi putus jaringan")
}

func TestDiskStorageSaveStreamFormatsDateFolderAndTimePrefix(t *testing.T) {
	root := t.TempDir()
	fixedTime := time.Date(2026, 12, 25, 22, 4, 30, 0, time.Local)
	ds := NewDiskStorage(root, func() time.Time { return fixedTime })

	originalName := "Nama file Asli tanpa di format sama sekali.PDF"
	payload := []byte("isi file uji coba")

	saved, err := ds.SaveStream(context.Background(), originalName, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("SaveStream gagal: %v", err)
	}

	expectedPrefix := "22.04-"
	expectedName := expectedPrefix + originalName
	if saved.FileName != expectedName {
		t.Fatalf("FileName = %q, ingin %q", saved.FileName, expectedName)
	}
	if saved.OriginalName != originalName {
		t.Fatalf("OriginalName = %q, ingin %q", saved.OriginalName, originalName)
	}
	if saved.Size != int64(len(payload)) {
		t.Fatalf("Size = %d, ingin %d", saved.Size, len(payload))
	}

	expectedPath := filepath.Join(root, "2026-12-25", expectedName)
	if saved.FullPath != expectedPath {
		t.Fatalf("FullPath = %q, ingin %q", saved.FullPath, expectedPath)
	}

	gotBytes, err := os.ReadFile(expectedPath)
	if err != nil {
		t.Fatalf("gagal membaca file tersimpan: %v", err)
	}
	if !bytes.Equal(gotBytes, payload) {
		t.Fatalf("isi file = %q, ingin %q", string(gotBytes), string(payload))
	}
}

func TestDiskStoragePreventsPathTraversal(t *testing.T) {
	root := t.TempDir()
	fixedTime := time.Date(2026, 12, 25, 9, 5, 0, 0, time.Local)
	ds := NewDiskStorage(root, func() time.Time { return fixedTime })

	saved, err := ds.SaveStream(context.Background(), "../../rahasia/Laporan Akhir.txt", strings.NewReader("ok"))
	if err != nil {
		t.Fatalf("SaveStream gagal: %v", err)
	}

	if !strings.HasPrefix(saved.FullPath, filepath.Join(root, "2026-12-25")) {
		t.Fatalf("file keluar dari direktori tanggal: %s", saved.FullPath)
	}
	if saved.OriginalName != "Laporan Akhir.txt" {
		t.Fatalf("OriginalName = %q, ingin %q", saved.OriginalName, "Laporan Akhir.txt")
	}
}

func TestDiskStorageCleansTempFileOnReadError(t *testing.T) {
	root := t.TempDir()
	fixedTime := time.Date(2026, 12, 25, 22, 4, 0, 0, time.Local)
	ds := NewDiskStorage(root, func() time.Time { return fixedTime })

	_, err := ds.SaveStream(context.Background(), "rusak.bin", failingReader{})
	if err == nil {
		t.Fatal("seharusnya mengembalikan error saat reader gagal")
	}

	entries, readErr := os.ReadDir(filepath.Join(root, "2026-12-25"))
	if readErr != nil {
		t.Fatalf("gagal membaca direktori tanggal: %v", readErr)
	}
	if len(entries) != 0 {
		t.Fatalf("file sementara seharusnya sudah dibersihkan, ditemukan %d file", len(entries))
	}
}
