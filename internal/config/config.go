package config

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	defaultPort = ":8080"
	// 1 TiB batas aman agar upload puluhan GB lolos di Fiber v3 (nilai <= 0 jatuh ke default 4 MiB).
	maxBodyLimit64Bit = 1 << 40
)

// Config menyimpan konfigurasi runtime aplikasi server file sharing.
type Config struct {
	ListenAddr  string
	StorageRoot string
	BodyLimit   int
}

// Load memuat konfigurasi dari environment dan lokasi executable saat dijalankan.
func Load() (Config, error) {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = defaultPort
	} else if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}

	storageRoot, err := resolveStorageRoot()
	if err != nil {
		return Config{}, err
	}

	return Config{
		ListenAddr:  port,
		StorageRoot: storageRoot,
		BodyLimit:   resolveBodyLimit(),
	}, nil
}

func resolveBodyLimit() int {
	if strconv.IntSize == 32 {
		return math.MaxInt
	}
	return maxBodyLimit64Bit
}

func resolveStorageRoot() (string, error) {
	if custom := strings.TrimSpace(os.Getenv("STORAGE_DIR")); custom != "" {
		return filepath.Abs(filepath.Clean(custom))
	}

	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		if !isDevTempExecutableDir(exeDir) {
			return filepath.Join(exeDir, "storage"), nil
		}
	}

	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Join(wd, "storage"), nil
}

func isDevTempExecutableDir(dir string) bool {
	cleanDir := filepath.Clean(dir)
	cleanTemp := filepath.Clean(os.TempDir())
	if strings.HasPrefix(cleanDir, cleanTemp) || strings.Contains(cleanDir, "go-build") {
		return true
	}
	return filepath.Base(cleanDir) == "tmp"
}
