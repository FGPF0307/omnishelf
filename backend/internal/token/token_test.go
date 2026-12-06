package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

const rahasia = "kunci-rahasia-untuk-tes-minimal-32-karakter"

func TestIssueParse_BolakBalik(t *testing.T) {
	m := NewManager(rahasia)

	raw, _, err := m.Issue(42, model.RoleCustomer)
	if err != nil {
		t.Fatalf("Issue gagal: %v", err)
	}
	id, err := m.Parse(raw)
	if err != nil || id != 42 {
		t.Fatalf("Parse = (%d, %v), seharusnya (42, nil)", id, err)
	}
}

func TestIssue_MasaBerlakuPerPeran(t *testing.T) {
	m := NewManager(rahasia)
	sekarang := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return sekarang }

	_, adminHabis, _ := m.Issue(1, model.RoleAdmin)
	_, pelangganHabis, _ := m.Issue(2, model.RoleCustomer)

	if got := adminHabis.Sub(sekarang); got != 4*time.Hour {
		t.Errorf("masa berlaku admin = %v, seharusnya 4 jam", got)
	}
	if got := pelangganHabis.Sub(sekarang); got != 7*24*time.Hour {
		t.Errorf("masa berlaku pelanggan = %v, seharusnya 7 hari", got)
	}
}

func TestParse_Kedaluwarsa(t *testing.T) {
	m := NewManager(rahasia)
	sekarang := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	m.now = func() time.Time { return sekarang }

	raw, _, _ := m.Issue(1, model.RoleAdmin)

	m.now = func() time.Time { return sekarang.Add(4*time.Hour + time.Minute) }
	if _, err := m.Parse(raw); err == nil {
		t.Fatal("token admin yang sudah lewat 4 jam seharusnya ditolak")
	}
}

func TestParse_KunciBeda(t *testing.T) {
	raw, _, _ := NewManager(rahasia).Issue(1, model.RoleAdmin)

	if _, err := NewManager("kunci-lain-yang-juga-cukup-panjang-123").Parse(raw); err == nil {
		t.Fatal("token yang ditandatangani kunci lain seharusnya ditolak")
	}
}

func TestParse_DiubahDitolak(t *testing.T) {
	m := NewManager(rahasia)
	raw, _, _ := m.Issue(1, model.RoleCustomer)

	diubah := raw[:len(raw)-2] + "xx"
	if _, err := m.Parse(diubah); err == nil {
		t.Fatal("token yang diubah seharusnya ditolak")
	}
}

func TestParse_AlgoritmaNoneDitolak(t *testing.T) {
	m := NewManager(rahasia)

	claims := jwt.RegisteredClaims{
		Subject:   "1",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
	raw, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Parse(raw); err == nil {
		t.Fatal("token tanpa tanda tangan (alg none) seharusnya ditolak")
	}
}

func TestParse_TanpaExpiryDitolak(t *testing.T) {
	m := NewManager(rahasia)

	claims := jwt.RegisteredClaims{Subject: "1"}
	raw, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(rahasia))
	if _, err := m.Parse(raw); err == nil {
		t.Fatal("token tanpa masa berlaku seharusnya ditolak")
	}
}

func TestParse_Sampah(t *testing.T) {
	m := NewManager(rahasia)
	for _, raw := range []string{"", "abc", "a.b.c"} {
		if _, err := m.Parse(raw); err == nil {
			t.Errorf("Parse(%q) seharusnya error", raw)
		}
	}
}
