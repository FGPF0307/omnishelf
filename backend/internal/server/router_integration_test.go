package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/FGPF0307/omnishelf/backend/internal/config"
	"github.com/FGPF0307/omnishelf/backend/internal/httpx"
	"github.com/FGPF0307/omnishelf/backend/internal/testutil"
)

type klien struct {
	t    *testing.T
	base string
	http *http.Client
}

func klienBaru(t *testing.T, base string) *klien {
	jar, _ := cookiejar.New(nil)
	return &klien{t: t, base: base, http: &http.Client{Jar: jar}}
}

func (k *klien) kirim(method, path string, body any) (int, string) {
	k.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, k.base+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	resp, err := k.http.Do(req)
	if err != nil {
		k.t.Fatalf("%s %s gagal: %v", method, path, err)
	}
	defer resp.Body.Close()
	var out bytes.Buffer
	_, _ = out.ReadFrom(resp.Body)
	return resp.StatusCode, out.String()
}

func cek(t *testing.T, nama string, got, want int, body string) {
	t.Helper()
	if got != want {
		t.Errorf("%s: status = %d, seharusnya %d (isi: %s)", nama, got, want, body)
	}
}

func TestAlurAutentikasiLengkap(t *testing.T) {
	pool := testutil.NewPool(t)
	cfg := &config.Config{
		AppEnv:     "development",
		SetupToken: "token-setup-untuk-tes",
		JWTSecret:  strings.Repeat("r", 40),
	}
	router, err := NewRouter(pool, cfg)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(router)
	defer srv.Close()

	anon := klienBaru(t, srv.URL)
	pelanggan := klienBaru(t, srv.URL)
	admin := klienBaru(t, srv.URL)

	daftar := map[string]string{
		"name": "Budi", "email": "budi@example.com", "phone": "081234567890", "password": "password-pelanggan-1",
	}

	code, body := anon.kirim("POST", "/api/auth/register", daftar)
	cek(t, "daftar sebelum setup", code, http.StatusConflict, body)

	setup := map[string]any{
		"setup_token": "token-setup-untuk-tes",
		"store":       map[string]string{"name": "Toko Tes"},
		"admin": map[string]string{
			"name": "Pemilik", "email": "admin@example.com", "password": "password-admin-1",
		},
	}
	code, body = anon.kirim("POST", "/api/setup", setup)
	cek(t, "setup", code, http.StatusCreated, body)

	code, body = anon.kirim("POST", "/api/auth/register", daftar)
	cek(t, "daftar pelanggan", code, http.StatusCreated, body)
	if strings.Contains(body, "password") {
		t.Errorf("jawaban daftar membocorkan password: %s", body)
	}

	code, body = anon.kirim("POST", "/api/auth/register", daftar)
	cek(t, "daftar email kembar", code, http.StatusConflict, body)

	code, body = anon.kirim("GET", "/api/auth/me", nil)
	cek(t, "me tanpa login", code, http.StatusUnauthorized, body)
	code, body = anon.kirim("GET", "/api/admin/ping", nil)
	cek(t, "admin tanpa login", code, http.StatusUnauthorized, body)

	code, body = pelanggan.kirim("POST", "/api/auth/login", map[string]string{"email": "budi@example.com", "password": "salah-total"})
	cek(t, "login salah", code, http.StatusUnauthorized, body)

	code, body = pelanggan.kirim("POST", "/api/auth/login", map[string]string{"email": "BUDI@example.com", "password": "password-pelanggan-1"})
	cek(t, "login pelanggan", code, http.StatusOK, body)

	code, body = pelanggan.kirim("GET", "/api/auth/me", nil)
	cek(t, "me pelanggan", code, http.StatusOK, body)
	if !strings.Contains(body, `"role":"customer"`) {
		t.Errorf("peran pelanggan salah: %s", body)
	}

	code, body = pelanggan.kirim("GET", "/api/admin/ping", nil)
	cek(t, "pelanggan ke rute admin", code, http.StatusForbidden, body)

	code, body = admin.kirim("POST", "/api/auth/login", map[string]string{"email": "admin@example.com", "password": "password-admin-1"})
	cek(t, "login admin", code, http.StatusOK, body)
	code, body = admin.kirim("GET", "/api/admin/ping", nil)
	cek(t, "admin ke rute admin", code, http.StatusOK, body)

	code, body = pelanggan.kirim("POST", "/api/auth/logout", nil)
	cek(t, "logout", code, http.StatusNoContent, body)
	code, body = pelanggan.kirim("GET", "/api/auth/me", nil)
	cek(t, "me setelah logout", code, http.StatusUnauthorized, body)
}

func TestLoginDibatasi_EndToEnd(t *testing.T) {
	pool := testutil.NewPool(t)
	cfg := &config.Config{AppEnv: "development", SetupToken: "t", JWTSecret: strings.Repeat("r", 40)}
	router, err := NewRouter(pool, cfg)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(router)
	defer srv.Close()
	k := klienBaru(t, srv.URL)

	salah := map[string]string{"email": "siapa@example.com", "password": "salah-terus"}
	for i := 1; i <= 5; i++ {
		code, body := k.kirim("POST", "/api/auth/login", salah)
		cek(t, "percobaan gagal", code, http.StatusUnauthorized, body)
	}
	code, body := k.kirim("POST", "/api/auth/login", salah)
	cek(t, "percobaan ke-6", code, http.StatusTooManyRequests, body)
}

func TestCookieSesi_Atribut(t *testing.T) {
	pool := testutil.NewPool(t)
	cfg := &config.Config{AppEnv: "development", SetupToken: "t", JWTSecret: strings.Repeat("r", 40)}
	router, err := NewRouter(pool, cfg)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(router)
	defer srv.Close()

	k := klienBaru(t, srv.URL)
	k.kirim("POST", "/api/setup", map[string]any{
		"setup_token": "t",
		"store":       map[string]string{"name": "Toko"},
		"admin":       map[string]string{"name": "A", "email": "a@example.com", "password": "password-admin-1"},
	})

	body, _ := json.Marshal(map[string]string{"email": "a@example.com", "password": "password-admin-1"})
	resp, err := http.Post(srv.URL+"/api/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var sesi *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == httpx.SessionCookie {
			sesi = c
		}
	}
	if sesi == nil {
		t.Fatal("cookie sesi tidak ada")
	}
	if !sesi.HttpOnly || sesi.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie harus HttpOnly dan SameSite=Lax: %+v", sesi)
	}
	if sesi.MaxAge < 3*3600 || sesi.MaxAge > 4*3600 {
		t.Errorf("MaxAge admin = %d detik, seharusnya sekitar 4 jam", sesi.MaxAge)
	}
}
