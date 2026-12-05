// Package main adalah titik masuk (pintu pertama) program backend Omnishelf.
// Saat program dijalankan, Go mencari fungsi bernama main() di package main.
package main

import (
	"context"   // untuk membawa "sinyal berhenti" dan batas waktu ke fungsi lain
	"errors"    // untuk membandingkan jenis error
	"log"       // mencetak pesan ke log (terbaca lewat "docker compose logs")
	"net/http"  // server HTTP bawaan Go
	"os"        // sinyal sistem
	"os/signal" // menangkap sinyal berhenti (Ctrl+C / docker stop)
	"syscall"   // daftar sinyal sistem operasi
	"time"      // durasi untuk timeout

	"github.com/go-chi/chi/v5" // router: memetakan alamat URL ke fungsi handler

	"github.com/FGPF0307/omnishelf/backend/internal/config"
	"github.com/FGPF0307/omnishelf/backend/internal/database"
	"github.com/FGPF0307/omnishelf/backend/internal/handler"
)

func main() {
	// --- 1. Konfigurasi ---
	// Semua pembacaan env dilakukan di paket config. Kalau ada yang wajib tapi kosong,
	// program berhenti sekarang dengan pesan jelas.
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi tidak valid: %v", err)
	}

	// --- 2. Sinyal berhenti ---
	// signal.NotifyContext membuat "ctx" yang otomatis selesai saat program
	// menerima Ctrl+C (SIGINT) atau perintah stop dari Docker (SIGTERM).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// --- 3. Database ---
	// Sambung ke PostgreSQL. Kalau gagal, program berhenti (tidak ada gunanya jalan tanpa DB).
	// Docker akan menyalakan ulang container (restart: unless-stopped), jadi kalau
	// database baru bangun, percobaan berikutnya berhasil.
	pool, err := database.NewPool(ctx, cfg.DBURL)
	if err != nil {
		log.Fatalf("gagal menyambung database: %v", err)
	}
	// defer = dijalankan saat main() selesai, yaitu SETELAH server dimatikan di bawah.
	// Urutan ini penting: server berhenti dulu, baru koneksi database ditutup.
	defer pool.Close()
	log.Println("terhubung ke database")

	// --- 4. Router ---
	r := chi.NewRouter()
	// Semua endpoint API ada di bawah awalan /api (sesuai bagian 8 brief).
	r.Route("/api", func(api chi.Router) {
		// Health check kini ikut memeriksa koneksi database.
		api.Method(http.MethodGet, "/health", handler.NewHealthHandler(pool))
	})

	// --- 5. Server HTTP ---
	// Kita buat http.Server sendiri (bukan http.ListenAndServe langsung)
	// supaya bisa mengatur timeout dan mematikannya dengan rapi.
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
		// Timeout melindungi server dari klien lambat/nakal yang menahan koneksi selamanya.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Server dijalankan di goroutine terpisah (seperti "pekerja latar") supaya
	// main() tetap bisa menunggu sinyal berhenti di bawah.
	go func() {
		log.Printf("Omnishelf API berjalan di port %s (APP_ENV=%s)", cfg.Port, cfg.AppEnv)
		// http.ErrServerClosed adalah error NORMAL saat Shutdown dipanggil, jadi bukan kegagalan.
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server gagal berjalan: %v", err)
		}
	}()

	// --- 6. Mematikan server dengan rapi (graceful shutdown) ---
	// Tunggu di sini sampai sinyal berhenti datang.
	<-ctx.Done()
	log.Println("sinyal berhenti diterima, mematikan server...")

	// Beri waktu maksimal 10 detik bagi request yang sedang berjalan untuk selesai.
	// Tanpa ini, request yang sedang diproses bisa terputus di tengah jalan
	// (berbahaya nanti untuk transaksi stok).
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("gagal mematikan server dengan rapi: %v", err)
	}
	log.Println("server berhenti")
}
