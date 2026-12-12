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

func TestLoad_JWTSecretKosongAtauPendek(t *testing.T) {
	for _, nilai := range []string{"", "pendek", strings.Repeat("k", 31)} {
		isiEnvValid(t)
		t.Setenv("JWT_SECRET", nilai)

		if _, err := Load(); err == nil {
			t.Errorf("JWT_SECRET %q (panjang %d) seharusnya ditolak", nilai, len(nilai))
		}
	}
}
