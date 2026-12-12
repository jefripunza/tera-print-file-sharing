package config

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DefaultPort adalah port default server yang dapat di-override saat build melalui -ldflags
// (mis. -X tera-print-file-sharing/internal/config.DefaultPort=80 pada rilis Windows .exe).
var DefaultPort = ":8080"

// 1 TiB batas aman agar upload puluhan GB lolos di Fiber v3 (nilai <= 0 jatuh ke default 4 MiB).
const maxBodyLimit64Bit = 1 << 40

// Config menyimpan konfigurasi runtime aplikasi server file sharing.
type Config struct {
	ListenAddr  string
	StorageRoot string
	BodyLimit   int
}

// Load memuat konfigurasi dari environment dan lokasi executable saat dijalankan.
func Load() (Config, error) {
	rawPort := strings.TrimSpace(os.Getenv("PORT"))
	if rawPort == "" {
		rawPort = DefaultPort
	}

	storageRoot, err := resolveStorageRoot()
	if err != nil {
		return Config{}, err
	}

	return Config{
		ListenAddr:  normalizePort(rawPort),
		StorageRoot: storageRoot,
		BodyLimit:   resolveBodyLimit(),
	}, nil
}

func normalizePort(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ":8080"
	}
	if strings.HasPrefix(trimmed, ":") {
		return trimmed
	}
	return ":" + trimmed
}

func resolveBodyLimit() int {
	if strconv.IntSize == 32 {
		return math.MaxInt
	}
	return maxBodyLimit64Bit
}

func resolveStorageRoot() (string, error) {
	for _, envKey := range []string{"CETAK_DIR", "STORAGE_DIR"} {
		if custom := strings.TrimSpace(os.Getenv(envKey)); custom != "" {
			return filepath.Abs(filepath.Clean(custom))
		}
	}

	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		if !isDevTempExecutableDir(exeDir) {
			return filepath.Join(exeDir, "cetak"), nil
		}
	}

	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Join(wd, "cetak"), nil
}

func isDevTempExecutableDir(dir string) bool {
	cleanDir := filepath.Clean(dir)
	cleanTemp := filepath.Clean(os.TempDir())
	if strings.HasPrefix(cleanDir, cleanTemp) || strings.Contains(cleanDir, "go-build") {
		return true
	}
	return filepath.Base(cleanDir) == "tmp"
}
