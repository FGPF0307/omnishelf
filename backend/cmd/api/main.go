package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/FGPF0307/omnishelf/backend/internal/config"
	"github.com/FGPF0307/omnishelf/backend/internal/database"
	"github.com/FGPF0307/omnishelf/backend/internal/metrics"
	"github.com/FGPF0307/omnishelf/backend/internal/repository"
	"github.com/FGPF0307/omnishelf/backend/internal/server"
	"github.com/FGPF0307/omnishelf/backend/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi tidak valid: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.DBURL)
	if err != nil {
		log.Fatalf("gagal menyambung database: %v", err)
	}

	defer pool.Close()
	log.Println("terhubung ke database")

	reg := metrics.NewRegistry()
	orderRepo := repository.NewOrderRepository(pool)
	expiryWorker := worker.NewExpiryWorker(orderRepo, time.Minute, reg)
	go expiryWorker.Start(ctx)

	router, err := server.NewRouterWithMetrics(pool, cfg, reg)
	if err != nil {
		log.Fatalf("gagal menyiapkan router: %v", err)
	}

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,

		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Omnishelf API berjalan di port %s (APP_ENV=%s)", cfg.Port, cfg.AppEnv)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server gagal berjalan: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("sinyal berhenti diterima, mematikan server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("gagal mematikan server dengan rapi: %v", err)
	}
	log.Println("server berhenti")
}
