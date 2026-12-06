package config

import (
	"errors"
	"os"
)

type Config struct {
	Port       string
	AppEnv     string
	DBURL      string
	JWTSecret  string
	SetupToken string
	UploadDir  string
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:       getEnv("PORT", "8080"),
		AppEnv:     getEnv("APP_ENV", "development"),
		DBURL:      os.Getenv("DB_URL"),
		JWTSecret:  os.Getenv("JWT_SECRET"),
		SetupToken: os.Getenv("SETUP_TOKEN"),
		UploadDir:  getEnv("UPLOAD_DIR", "/app/uploads"),
	}

	if cfg.DBURL == "" {
		return nil, errors.New("DB_URL belum diisi (cek file .env)")
	}
	if cfg.SetupToken == "" {
		return nil, errors.New("SETUP_TOKEN belum diisi (cek file .env)")
	}
	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET minimal 32 karakter (cek file .env)")
	}
	return cfg, nil
}
