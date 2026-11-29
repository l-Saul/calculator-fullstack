package config

import "testing"

func TestLoadUsesDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("STATIC_DIR", "")

	cfg := Load()

	if cfg.Addr() != ":7341" {
		t.Errorf("Addr() = %q, want %q", cfg.Addr(), ":7341")
	}
	if cfg.StaticDir != "" {
		t.Errorf("StaticDir = %q, want empty", cfg.StaticDir)
	}
}

func TestLoadReadsEnvironment(t *testing.T) {
	t.Setenv("PORT", "9000")
	t.Setenv("STATIC_DIR", "/app/web")

	cfg := Load()

	if cfg.Addr() != ":9000" {
		t.Errorf("Addr() = %q, want %q", cfg.Addr(), ":9000")
	}
	if cfg.StaticDir != "/app/web" {
		t.Errorf("StaticDir = %q, want %q", cfg.StaticDir, "/app/web")
	}
}
