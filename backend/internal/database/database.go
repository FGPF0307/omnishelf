// Package database mengurus koneksi ke PostgreSQL.
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool membuat "pool" koneksi ke PostgreSQL.
//
// Apa itu pool? Membuka koneksi database itu mahal. Pool menyimpan beberapa koneksi
// yang sudah terbuka, lalu dipinjamkan ke tiap request dan dikembalikan setelah selesai.
// Pool aman dipakai banyak goroutine sekaligus (penting untuk server web).
func NewPool(ctx context.Context, dbURL string) (*pgxpool.Pool, error) {
	// ParseConfig membaca URL (postgres://user:pass@host:port/db) menjadi pengaturan.
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		// Sengaja TIDAK mencetak dbURL di pesan error karena memuat password.
		return nil, fmt.Errorf("format DB_URL tidak valid: %w", err)
	}

	// Batasi jumlah koneksi agar tidak membebani database (bawaan PostgreSQL maksimal 100).
	cfg.MaxConns = 10
	// Koneksi yang menganggur lama ditutup agar tidak menumpuk.
	cfg.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat pool database: %w", err)
	}

	// NewWithConfig belum tentu benar-benar menyambung, jadi kita "ping" untuk memastikan.
	// Dengan batas 5 detik agar tidak menggantung selamanya bila database mati.
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close() // bersihkan pool yang gagal supaya tidak bocor
		return nil, fmt.Errorf("database tidak bisa dihubungi: %w", err)
	}
	return pool, nil
}
