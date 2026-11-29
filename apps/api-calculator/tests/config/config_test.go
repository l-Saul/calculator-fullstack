package config_test

import (
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/config"
)

func TestLoadUsesDefaultPort(t *testing.T) {
	t.Setenv("PORT", "")

	if got := config.Load().Addr(); got != ":7341" {
		t.Errorf("Addr() = %q, want %q", got, ":7341")
	}
}

func TestLoadReadsPort(t *testing.T) {
	t.Setenv("PORT", "9000")

	if got := config.Load().Addr(); got != ":9000" {
		t.Errorf("Addr() = %q, want %q", got, ":9000")
	}
}
