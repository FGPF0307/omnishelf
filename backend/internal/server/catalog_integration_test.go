package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/FGPF0307/omnishelf/backend/internal/config"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
	"github.com/FGPF0307/omnishelf/backend/internal/testutil"
)

func TestAlurGudangDanKatalog_EndToEnd(t *testing.T) {
	pool := testutil.NewPool(t)
	cfg := &config.Config{
		AppEnv:     "development",
		SetupToken: "token-setup-tes",
		JWTSecret:  strings.Repeat("k", 40),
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

	// 1. Setup awal toko dan admin.
	code, body := anon.kirim("POST", "/api/setup", map[string]any{
		"setup_token": "token-setup-tes",
		"store":       map[string]string{"name": "Toko Omnishelf", "open_hours": "08.00 - 20.00"},
		"admin":       map[string]string{"name": "Admin", "email": "admin@example.com", "password": "password-admin-1"},
	})
	cek(t, "setup awal", code, http.StatusCreated, body)

	// 2. Daftar & login pelanggan, lalu login admin.
	code, body = pelanggan.kirim("POST", "/api/auth/register", map[string]string{
		"name": "Siti", "email": "siti@example.com", "phone": "081234567890", "password": "password-siti-1",
	})
	cek(t, "daftar pelanggan", code, http.StatusCreated, body)
	code, body = pelanggan.kirim("POST", "/api/auth/login", map[string]string{
		"email": "siti@example.com", "password": "password-siti-1",
	})
	cek(t, "login pelanggan", code, http.StatusOK, body)

	code, body = admin.kirim("POST", "/api/auth/login", map[string]string{
		"email": "admin@example.com", "password": "password-admin-1",
	})
	cek(t, "login admin", code, http.StatusOK, body)

	// 3. Pelanggan tidak boleh mengakses endpoint admin gudang.
	code, body = pelanggan.kirim("POST", "/api/admin/categories", map[string]string{"name": "Ilegal"})
	cek(t, "pelanggan buat kategori", code, http.StatusForbidden, body)

	// 4. Admin membuat kategori dan 2 produk (1 aktif, 1 nonaktif).
	code, body = admin.kirim("POST", "/api/admin/categories", map[string]string{"name": "Minuman"})
	cek(t, "admin buat kategori", code, http.StatusCreated, body)

	var cat model.Category
	if err := json.Unmarshal([]byte(body), &cat); err != nil {
		t.Fatal(err)
	}

	code, body = admin.kirim("POST", "/api/admin/products", map[string]any{
		"category_id": cat.ID,
		"sku":         "kopi-01",
		"name":        "Kopi Tubruk",
		"price":       18000,
		"stock":       25,
		"min_stock":   5,
		"is_active":   true,
	})
	cek(t, "admin buat produk aktif", code, http.StatusCreated, body)

	var activeProd model.Product
	if err := json.Unmarshal([]byte(body), &activeProd); err != nil {
		t.Fatal(err)
	}
	if activeProd.SKU != "KOPI-01" {
		t.Errorf("SKU tidak dinormalisasi: %s", activeProd.SKU)
	}

	code, body = admin.kirim("POST", "/api/admin/products", map[string]any{
		"category_id": cat.ID,
		"sku":         "kopi-02",
		"name":        "Kopi Arsip",
		"price":       20000,
		"stock":       0,
		"is_active":   false,
	})
	cek(t, "admin buat produk nonaktif", code, http.StatusCreated, body)

	// 5. Publik hanya melihat produk aktif; admin melihat keduanya.
	code, body = anon.kirim("GET", "/api/products", nil)
	cek(t, "produk publik", code, http.StatusOK, body)
	if !strings.Contains(body, "Kopi Tubruk") || strings.Contains(body, "Kopi Arsip") {
		t.Errorf("filter produk publik tidak sesuai: %s", body)
	}

	code, body = admin.kirim("GET", "/api/admin/products", nil)
	cek(t, "produk admin", code, http.StatusOK, body)
	if !strings.Contains(body, "Kopi Arsip") {
		t.Errorf("produk nonaktif seharusnya tampil untuk admin: %s", body)
	}

	// 6. Admin mengubah produk dan profil toko.
	code, body = admin.kirim("PUT", "/api/admin/products/"+strconv.FormatInt(activeProd.ID, 10), map[string]any{
		"category_id": cat.ID,
		"sku":         "KOPI-01",
		"name":        "Kopi Tubruk Robusta",
		"price":       19500,
		"min_stock":   5,
		"is_active":   true,
	})
	cek(t, "admin update produk", code, http.StatusOK, body)

	code, body = admin.kirim("PUT", "/api/admin/store", map[string]any{
		"name":        "Toko Omnishelf Jaya",
		"open_hours":  "09.00 - 21.00",
		"bank_name":   "BCA",
	})
	cek(t, "admin update toko", code, http.StatusOK, body)

	code, body = anon.kirim("GET", "/api/store", nil)
	cek(t, "profil toko publik", code, http.StatusOK, body)
	if !strings.Contains(body, "Toko Omnishelf Jaya") {
		t.Errorf("profil toko publik belum terbarui: %s", body)
	}
}
