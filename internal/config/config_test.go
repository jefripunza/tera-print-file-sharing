package config

import "testing"

func TestLoadNormalizesDefaultPortAndEnvOverride(t *testing.T) {
	origDefault := DefaultPort
	t.Cleanup(func() {
		DefaultPort = origDefault
	})

	t.Setenv("PORT", "")
	DefaultPort = "80"
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() gagal: %v", err)
	}
	if cfg.ListenAddr != ":80" {
		t.Fatalf("ListenAddr = %q, ingin ':80'", cfg.ListenAddr)
	}

	DefaultPort = ":8080"
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load() gagal: %v", err)
	}
	if cfg.ListenAddr != ":8080" {
		t.Fatalf("ListenAddr = %q, ingin ':8080'", cfg.ListenAddr)
	}

	t.Setenv("PORT", "9090")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load() gagal: %v", err)
	}
	if cfg.ListenAddr != ":9090" {
		t.Fatalf("ListenAddr = %q, ingin ':9090'", cfg.ListenAddr)
	}
}
