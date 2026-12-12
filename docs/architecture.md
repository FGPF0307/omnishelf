# Arsitektur Omnishelf

## 1. Alur Sistem

```
Browser
  └──► frontend (Nginx :3000)
         ├── /      ──► React SPA (Storefront & Admin)
         └── /api/* ──► backend (Go + chi :8080) ──► PostgreSQL (:5433 host / :5432 container)
                              │
                              ├── Worker kedaluwarsa pesanan (interval 1 menit)
                              └── /metrics ──► Prometheus (:9090) ──► Grafana (:3001)
```

## 2. Lapisan Backend

- **Middleware**: autentikasi cookie JWT (`HttpOnly`, `SameSite=Lax`), otorisasi role (`admin` / `customer`), rate limiter login, logging request, dan metrik Prometheus.
- **Handler**: validasi payload JSON/multipart serta pemetaan domain error ke kode status HTTP konsisten (`{"error": {"code", "message"}}`).
- **Service**: seluruh aturan bisnis dan normalisasi input.
- **Repository**: query PostgreSQL (`pgx/v5`) dan transaksi atomik.

## 3. Konsistensi Stok Lintas Kanal

- **Kasir (POS)**: mengurangi stok langsung dalam transaksi dengan syarat `is_active = TRUE AND (stock - reserved) >= qty`, diurutkan berdasarkan `product_id` untuk mencegah deadlock.
- **Pesanan Online**: mengunci stok lewat kolom `reserved = reserved + qty` dengan syarat `(stock - reserved) >= qty`.
- **Konfirmasi Admin**: menurunkan `stock` dan `reserved` bersamaan, lalu menerbitkan kode pengambilan unik `OMN-XXXXXX`.
- **Worker Kedaluwarsa**: melepaskan `reserved` bila pesanan melewati `expires_at` menggunakan `FOR UPDATE SKIP LOCKED`.
- **Buku Besar Stok (`stock_movements`)**: bersifat *append-only* mencatat setiap `in`, `adjust`, `sale`, dan `order_confirm`.
