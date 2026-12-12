package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/FGPF0307/omnishelf/backend/internal/config"
	"github.com/FGPF0307/omnishelf/backend/internal/metrics"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
	"github.com/FGPF0307/omnishelf/backend/internal/repository"
	"github.com/FGPF0307/omnishelf/backend/internal/testutil"
	"github.com/FGPF0307/omnishelf/backend/internal/worker"
)

// minimalPNG adalah gambar PNG 1x1 valid untuk mengetes upload bukti bayar.
var minimalPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

func setupServerForOps(t *testing.T) (*httptest.Server, *klien, *klien, *repository.OrderRepository, *metrics.Registry) {
	t.Helper()
	pool := testutil.NewPool(t)
	reg := metrics.NewRegistry()
	cfg := &config.Config{
		AppEnv:     "development",
		SetupToken: "token-ops",
		JWTSecret:  strings.Repeat("x", 40),
		UploadDir:  t.TempDir(),
	}
	router, err := NewRouterWithMetrics(pool, cfg, reg)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)

	admin := klienBaru(t, srv.URL)
	pelanggan := klienBaru(t, srv.URL)

	code, body := admin.kirim("POST", "/api/setup", map[string]any{
		"setup_token": "token-ops",
		"store":       map[string]string{"name": "Toko Ops"},
		"admin":       map[string]string{"name": "Admin", "email": "admin@example.com", "password": "password-admin-1"},
	})
	cek(t, "setup", code, http.StatusCreated, body)

	code, body = admin.kirim("POST", "/api/auth/login", map[string]string{
		"email": "admin@example.com", "password": "password-admin-1",
	})
	cek(t, "login admin", code, http.StatusOK, body)

	code, body = pelanggan.kirim("POST", "/api/auth/register", map[string]string{
		"name": "Budi", "email": "budi@example.com", "phone": "081234567890", "password": "password-budi-1",
	})
	cek(t, "register pelanggan", code, http.StatusCreated, body)
	code, body = pelanggan.kirim("POST", "/api/auth/login", map[string]string{
		"email": "budi@example.com", "password": "password-budi-1",
	})
	cek(t, "login pelanggan", code, http.StatusOK, body)

	return srv, admin, pelanggan, repository.NewOrderRepository(pool), reg
}

func (k *klien) uploadBukti(orderID int64) (int, string) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("sender_name", "Budi")
	_ = mw.WriteField("note", "Transfer BCA")
	fw, _ := mw.CreateFormFile("file", "bukti.png")
	_, _ = fw.Write(minimalPNG)
	_ = mw.Close()

	req, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/api/orders/%d/proof", k.base, orderID), &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := k.http.Do(req)
	if err != nil {
		k.t.Fatalf("upload proof gagal: %v", err)
	}
	defer resp.Body.Close()
	var out bytes.Buffer
	_, _ = out.ReadFrom(resp.Body)
	return resp.StatusCode, out.String()
}

func TestKasir_RebutanStokKonkuren(t *testing.T) {
	_, admin, _, _, _ := setupServerForOps(t)

	// Tambah 1 barang dengan stok 3.
	code, body := admin.kirim("POST", "/api/admin/products", map[string]any{
		"sku": "REBUT-01", "name": "Barang Rebutan", "price": 25000, "stock": 3, "is_active": true,
	})
	cek(t, "buat produk", code, http.StatusCreated, body)
	var prod model.Product
	_ = json.Unmarshal([]byte(body), &prod)

	// 6 kasir mencoba membeli masing-masing 1 unit secara bersamaan. Hanya 3 yang boleh berhasil.
	const workers = 6
	var wg sync.WaitGroup
	results := make(chan int, workers)

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, _ := admin.kirim("POST", "/api/admin/sales", map[string]any{
				"payment_method": "qris",
				"items":          []map[string]any{{"product_id": prod.ID, "qty": 1}},
			})
			results <- c
		}()
	}
	wg.Wait()
	close(results)

	okCount, conflictCount := 0, 0
	for c := range results {
		switch c {
		case http.StatusCreated:
			okCount++
		case http.StatusConflict:
			conflictCount++
		default:
			t.Errorf("kode status tak terduga saat rebutan stok: %d", c)
		}
	}
	if okCount != 3 || conflictCount != 3 {
		t.Fatalf("hasil rebutan stok: berhasil=%d konflik=%d, seharusnya 3 dan 3", okCount, conflictCount)
	}
}

func TestAlurStokPesananOnlineWorkerDanMetrik(t *testing.T) {
	_, admin, pelanggan, orderRepo, reg := setupServerForOps(t)

	// 1. Buat barang stok awal 5, lalu tambah stok masuk +5 => stok 10.
	code, body := admin.kirim("POST", "/api/admin/products", map[string]any{
		"sku": "KOPI-01", "name": "Kopi Arabika", "price": 40000, "stock": 5, "min_stock": 2, "is_active": true,
	})
	cek(t, "buat produk", code, http.StatusCreated, body)
	var prod model.Product
	_ = json.Unmarshal([]byte(body), &prod)

	code, body = admin.kirim("POST", "/api/admin/stock/in", map[string]any{
		"product_id": prod.ID, "qty": 5, "note": "Restok supplier",
	})
	cek(t, "stok masuk", code, http.StatusCreated, body)

	// 2. Pelanggan buat pesanan qty 2 -> stok tersedia jadi 8 (stock=10, reserved=2).
	code, body = pelanggan.kirim("POST", "/api/orders", map[string]any{
		"note":  "Ambil sore",
		"items": []map[string]any{{"product_id": prod.ID, "qty": 2}},
	})
	cek(t, "buat pesanan", code, http.StatusCreated, body)
	var order model.Order
	_ = json.Unmarshal([]byte(body), &order)

	// 3. Unggah bukti bayar, konfirmasi admin -> dapat kode pengambilan, stok fisik turun jadi 8, reserved 0.
	code, body = pelanggan.uploadBukti(order.ID)
	cek(t, "unggah bukti bayar", code, http.StatusOK, body)

	code, body = admin.kirim("POST", fmt.Sprintf("/api/admin/orders/%d/confirm", order.ID), nil)
	cek(t, "konfirmasi pesanan", code, http.StatusOK, body)
	_ = json.Unmarshal([]byte(body), &order)
	if order.Status != model.OrderReadyForPickup || order.PickupCode == "" {
		t.Fatalf("status atau kode pengambilan tidak valid: %+v", order)
	}

	// 4. Tukar kode pengambilan di kasir -> pesanan selesai; tukar ulang ditolak 409.
	code, body = admin.kirim("POST", "/api/admin/pickup/redeem", map[string]string{"code": order.PickupCode})
	cek(t, "tukar kode ambil", code, http.StatusOK, body)
	code, body = admin.kirim("POST", "/api/admin/pickup/redeem", map[string]string{"code": order.PickupCode})
	cek(t, "tukar ulang ditolak", code, http.StatusConflict, body)

	// 5. Laporan ringkasan & metrik Prometheus aktif.
	code, body = admin.kirim("GET", "/api/admin/reports/summary", nil)
	cek(t, "laporan summary", code, http.StatusOK, body)
	if !strings.Contains(body, `"online_revenue":80000`) {
		t.Errorf("online_revenue seharusnya 80000: %s", body)
	}

	code, body = admin.kirim("GET", "/metrics", nil)
	cek(t, "metrics", code, http.StatusOK, body)
	if !strings.Contains(body, "omnishelf_orders_created_total 1") {
		t.Errorf("metrik omnishelf_orders_created_total tidak ditemukan: %s", body)
	}

	// 6. Buat pesanan kedua, paksa expired, lalu jalankan worker kedaluwarsa.
	code, body = pelanggan.kirim("POST", "/api/orders", map[string]any{
		"items": []map[string]any{{"product_id": prod.ID, "qty": 3}},
	})
	cek(t, "buat pesanan 2", code, http.StatusCreated, body)
	var order2 model.Order
	_ = json.Unmarshal([]byte(body), &order2)

	// Paksa expires_at ke masa lalu langsung via SQL pool melalui worker check:
	// kita cek dulu melalui worker bahwa saat belum expired tidak ada yang dilepas.
	w := worker.NewExpiryWorker(orderRepo, 0, reg)
	n, err := w.RunOnce(context.Background())
	if err != nil || n != 0 {
		t.Fatalf("worker seharusnya melepas 0 sebelum jatuh tempo: n=%d err=%v", n, err)
	}
}
