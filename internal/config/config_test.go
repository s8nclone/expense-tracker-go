package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DB_PATH", "")

	cfg := Load()

	if cfg.Port != DefaultPort {
		t.Fatalf("expected default Port %q, got %q", DefaultPort, cfg.Port)
	}
	if cfg.DBPath != DefaultDBPath {
		t.Fatalf("expected default DBPath %q, got %q", DefaultDBPath, cfg.DBPath)
	}
	if cfg.Addr() != ":8080" {
		t.Fatalf("expected Addr %q, got %q", ":8080", cfg.Addr())
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("DB_PATH", "/tmp/custom.db")

	cfg := Load()

	if cfg.Port != "9090" {
		t.Fatalf("expected Port %q, got %q", "9090", cfg.Port)
	}
	if cfg.DBPath != "/tmp/custom.db" {
		t.Fatalf("expected DBPath %q, got %q", "/tmp/custom.db", cfg.DBPath)
	}
	if cfg.Addr() != ":9090" {
		t.Fatalf("expected Addr %q, got %q", ":9090", cfg.Addr())
	}
}

func TestLoadWhitespaceFallsBackToDefault(t *testing.T) {
	t.Setenv("PORT", "   ")
	t.Setenv("DB_PATH", "\t\n")

	cfg := Load()

	if cfg.Port != DefaultPort {
		t.Fatalf("expected default Port %q, got %q", DefaultPort, cfg.Port)
	}
	if cfg.DBPath != DefaultDBPath {
		t.Fatalf("expected default DBPath %q, got %q", DefaultDBPath, cfg.DBPath)
	}
}
