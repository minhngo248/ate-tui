package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadReadsDotEnvAndDefaults(t *testing.T) {
	t.Setenv("ATE_API_URL", "")
	t.Setenv("TOKEN", "")
	t.Setenv("REFRESH_INTERVAL", "")

	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte("ATE_API_URL=172.18.0.6:80\nTOKEN=test-token\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(envPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.GatewayURL != "172.18.0.6:80" {
		t.Fatalf("GatewayURL = %q", cfg.GatewayURL)
	}
	if cfg.Token != "test-token" {
		t.Fatalf("Token = %q", cfg.Token)
	}
	if cfg.RefreshInterval != 2*time.Second {
		t.Fatalf("RefreshInterval = %s", cfg.RefreshInterval)
	}
}

func TestLoadRequiresGatewayURLAndToken(t *testing.T) {
	t.Setenv("ATE_API_URL", "")
	t.Setenv("TOKEN", "")
	t.Setenv("REFRESH_INTERVAL", "")

	_, err := Load(filepath.Join(t.TempDir(), ".env"))
	if err == nil {
		t.Fatal("Load() error = nil, want missing config error")
	}
}
