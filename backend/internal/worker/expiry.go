package worker

import (
	"context"
	"log"
	"time"

	"github.com/FGPF0307/omnishelf/backend/internal/metrics"
)

type ExpiryStore interface {
	ExpireOverdueOrders(ctx context.Context) (int, error)
}

// ExpiryWorker memeriksa pesanan yang melewati batas waktu pembayaran dan melepas reservasi stoknya.
type ExpiryWorker struct {
	store    ExpiryStore
	interval time.Duration
	metrics  *metrics.Registry
}

func NewExpiryWorker(store ExpiryStore, interval time.Duration, reg *metrics.Registry) *ExpiryWorker {
	if interval <= 0 {
		interval = time.Minute
	}
	return &ExpiryWorker{store: store, interval: interval, metrics: reg}
}

func (w *ExpiryWorker) RunOnce(ctx context.Context) (int, error) {
	n, err := w.store.ExpireOverdueOrders(ctx)
	if err != nil {
		return 0, err
	}
	if n > 0 && w.metrics != nil {
		w.metrics.OrdersExpiredTotal.Add(uint64(n))
	}
	return n, nil
}

func (w *ExpiryWorker) Start(ctx context.Context) {
	if n, err := w.RunOnce(ctx); err != nil {
		log.Printf("worker kedaluwarsa gagal pada pemeriksaan awal: %v", err)
	} else if n > 0 {
		log.Printf("worker kedaluwarsa melepas %d pesanan kedaluwarsa", n)
	}

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			n, err := w.RunOnce(ctx)
			if err != nil {
				log.Printf("worker kedaluwarsa gagal: %v", err)
			} else if n > 0 {
				log.Printf("worker kedaluwarsa melepas %d pesanan kedaluwarsa", n)
			}
		}
	}
}
