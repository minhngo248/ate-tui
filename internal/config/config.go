package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	GatewayURL      string
	Token           string
	RefreshInterval time.Duration
}

func Load(path string) (Config, error) {
	_ = godotenv.Overload(path)

	cfg := Config{
		GatewayURL:      strings.TrimSpace(os.Getenv("ATE_API_URL")),
		Token:           strings.TrimSpace(os.Getenv("TOKEN")),
		RefreshInterval: 2 * time.Second,
	}
	if raw := strings.TrimSpace(os.Getenv("REFRESH_INTERVAL")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("parse REFRESH_INTERVAL: %w", err)
		}
		cfg.RefreshInterval = d
	}
	if cfg.GatewayURL == "" {
		return Config{}, fmt.Errorf("ATE_API_URL is required")
	}
	if cfg.Token == "" {
		return Config{}, fmt.Errorf("TOKEN is required")
	}
	return cfg, nil
}
