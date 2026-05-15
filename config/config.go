package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                         string
	ProjectID                    string
	GoogleApplicationCredentials string
	NoticeBucket                 string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:                         getEnv("PORT", "8080"),
		ProjectID:                    os.Getenv("PROJECT_ID"),
		GoogleApplicationCredentials: os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"),
		NoticeBucket:                 getEnv("NOTICE_BUCKET", "demo-notice-config"),
	}

	if cfg.ProjectID == "" {
		return nil, fmt.Errorf("missing required env: PROJECT_ID")
	}

	if cfg.GoogleApplicationCredentials == "" {
		return nil, fmt.Errorf("missing required env: GOOGLE_APPLICATION_CREDENTIALS")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
