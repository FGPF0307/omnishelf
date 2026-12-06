package config

import (
	"strings"
	"testing"
)

var kunciValid = strings.Repeat("k", 32)

func isiEnvValid(t *testing.T) {
	t.Helper()
	t.Setenv("DB_URL", "postgres://u:p@localhost:5432/x")
	t.Setenv("SETUP_TOKEN", "token")
	t.Setenv("JWT_SECRET", kunciValid)
}

func TestLoad_DBURLKosong(t *testing.T) {
	isiEnvValid(t)
	t.Setenv("DB_URL", "")

	if _, err := Load(); err == nil {
		t.Fatal("seharusnya error saat DB_URL kosong, tapi tidak ada error")
	}
}

func TestLoad_SetupTokenKosong(t *testing.T) {
	isiEnvValid(t)
	t.Setenv("SETUP_TOKEN", "")

	if _, err := Load(); err == nil {
		t.Fatal("seharusnya error saat SETUP_TOKEN kosong, tapi tidak ada error")
	}
}

func TestLoad_JWTSecretKosongAtauPendek(t *testing.T) {
	for _, nilai := range []string{"", "pendek", strings.Repeat("k", 31)} {
		isiEnvValid(t)
		t.Setenv("JWT_SECRET", nilai)

		if _, err := Load(); err == nil {
			t.Errorf("JWT_SECRET %q (panjang %d) seharusnya ditolak", nilai, len(nilai))
		}
	}
}

func TestLoad_NilaiBawaan(t *testing.T) {
	isiEnvValid(t)
	t.Setenv("PORT", "")
	t.Setenv("APP_ENV", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("tidak seharusnya error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port bawaan = %q, seharusnya 8080", cfg.Port)
	}
	if cfg.AppEnv != "development" {
		t.Errorf("AppEnv bawaan = %q, seharusnya development", cfg.AppEnv)
	}
}
