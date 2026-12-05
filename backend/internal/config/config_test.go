package config

import "testing"

// Tes: kalau DB_URL kosong, Load HARUS gagal (program tidak boleh jalan tanpa database).
func TestLoad_DBURLKosong(t *testing.T) {
	// t.Setenv mengatur env hanya selama tes ini, lalu mengembalikannya otomatis.
	t.Setenv("DB_URL", "")

	if _, err := Load(); err == nil {
		t.Fatal("seharusnya error saat DB_URL kosong, tapi tidak ada error")
	}
}

// Tes: nilai bawaan terpakai bila env opsional tidak diisi.
func TestLoad_NilaiBawaan(t *testing.T) {
	t.Setenv("DB_URL", "postgres://u:p@localhost:5432/x")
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
