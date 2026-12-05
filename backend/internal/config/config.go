// Package config membaca pengaturan aplikasi dari variabel lingkungan (env).
// Kenapa dipisah jadi paket sendiri? Supaya SEMUA pembacaan env ada di satu tempat:
// kalau ada pengaturan baru atau salah isi, kita tahu persis ke mana harus melihat.
package config

import (
	"errors"
	"os"
)

// Config menampung semua pengaturan yang dibutuhkan backend.
// Dibuat sekali saat program menyala, lalu dioper ke bagian yang membutuhkan
// (bukan dibaca ulang dari env di mana-mana).
type Config struct {
	Port       string // port server HTTP, contoh "8080"
	AppEnv     string // "development" atau "production"
	DBURL      string // alamat sambung ke PostgreSQL
	JWTSecret  string // kunci tanda tangan token login (dipakai mulai Step 5)
	SetupToken string // token wizard setup (dipakai mulai Step 4)
	UploadDir  string // folder penyimpanan file unggahan (dipakai mulai Step 8)
}

// getEnv membaca env bernama key, atau memakai fallback bila kosong.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Load membaca env dan mengembalikan Config.
// Mengembalikan error bila ada pengaturan WAJIB yang kosong, supaya program
// berhenti di awal dengan pesan jelas, bukan error aneh di tengah jalan.
func Load() (*Config, error) {
	cfg := &Config{
		Port:       getEnv("PORT", "8080"),
		AppEnv:     getEnv("APP_ENV", "development"),
		DBURL:      os.Getenv("DB_URL"),
		JWTSecret:  os.Getenv("JWT_SECRET"),
		SetupToken: os.Getenv("SETUP_TOKEN"),
		UploadDir:  getEnv("UPLOAD_DIR", "/app/uploads"),
	}

	// Untuk saat ini hanya DB_URL yang benar-benar wajib.
	// JWT_SECRET dan SETUP_TOKEN akan diwajibkan di Step 4-5, saat mulai dipakai.
	if cfg.DBURL == "" {
		return nil, errors.New("DB_URL belum diisi (cek file .env)")
	}
	return cfg, nil
}
