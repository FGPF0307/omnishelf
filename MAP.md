# Omnishelf: Peta Proyek

> Satu halaman untuk tahu "file apa ada di mana dan kapan dibuat". Sumber: `Omnishelf-Brief.md`.
> Status per 2026-12-05: baru ada `README.md` dan `compose.yml` (belum diisi). Step 0 belum dikerjakan.

## 1. Alur besar

```
Browser -> frontend (Nginx :3000) -> /api -> backend (Go :8080) -> PostgreSQL
Prometheus (:9090) -> backend:/metrics -> Grafana (:3001)
```

Lapisan backend (aturan bisnis HANYA di `service`):
`middleware -> handler -> service -> repository -> database`

## 2. Peta folder

| Lokasi | Isi | Dibuat di Step |
|---|---|---|
| `backend/cmd/api/main.go` | Titik masuk: baca config, sambung DB, jalankan server + worker | 2 |
| `backend/internal/config/` | Baca variabel lingkungan | 3 |
| `backend/internal/database/` | Pool pgx, helper transaksi | 3 |
| `backend/internal/model/` | Struct: User, Product, Order, dst. | 4 dst. |
| `backend/internal/repository/` | Query SQL saja, tanpa aturan bisnis | 4 dst. |
| `backend/internal/service/` | **Logika bisnis** (stok, pesanan, kode unik, kedaluwarsa) | 4 dst. |
| `backend/internal/handler/` | HTTP: baca request, panggil service, balas JSON | 4 dst. |
| `backend/internal/middleware/` | Auth JWT, role, logging, rate limit, metrik | 5, 16 |
| `backend/internal/worker/` | Job kedaluwarsa pesanan | 14 |
| `backend/internal/metrics/` | Definisi metrik Prometheus | 16 |
| `backend/Dockerfile`, `.dockerignore` | Image backend (multi-stage) | 2 |
| `db/migrations/` | `000001_xxx.up.sql` / `.down.sql` berurutan | 3, 8, 9, 10, 12, 13 |
| `db/seeds/demo_data.sql` | Data demo | 15 |
| `frontend/src/api/` | Satu tempat memanggil backend | 6 |
| `frontend/src/components/` | Button, Card, Input, Table, Modal, Badge, layout | 6 |
| `frontend/src/features/setup/` | Wizard setup | 7 |
| `frontend/src/features/auth/` | Login admin, login/daftar pelanggan | 7 |
| `frontend/src/features/warehouse/` | Halaman Gudang | 8, 9 |
| `frontend/src/features/cashier/` | Halaman Kasir + tukar kode | 10, 13 |
| `frontend/src/features/storefront/` | Katalog, keranjang, bayar, pesanan saya | 11, 12 |
| `frontend/src/features/dashboard/` | Laporan | 15 |
| `frontend/src/features/settings/` | Pengaturan toko (info, rekening, QRIS) | menyusul |
| `frontend/src/styles/tokens.css` | Variabel warna terang/gelap | 6 |
| `frontend/Dockerfile`, `nginx.conf` | Build React + Nginx | 17 |
| `monitoring/` | `prometheus.yml`, provisioning Grafana | 16 |
| `docs/requests.http` | Request untuk REST Client VS Code | 4 dst. |
| `docs/architecture.md` | Diagram dan keputusan desain (bertahap) | bertahap |
| `.github/workflows/ci.yml` | CI: lint, `go test`, build image | 17 |
| `compose.yml` | db, migrate, backend, frontend, prometheus, grafana | 1, 2, 3, 16, 17 |
| `.env.example` / `.gitignore` | Contoh variabel / abaikan rahasia | 0 |
| `README.md` | Cara jalan, screenshot, keputusan desain | 17 |

## 3. Tabel database dan migrasinya

| Tabel | Step |
|---|---|
| `store_settings`, `users` | 3 |
| `categories`, `products` | 8 |
| `stock_movements` | 9 |
| `sales`, `sale_items` | 10 |
| `orders`, `order_items` | 12 |
| `payment_proofs`, `pickup_codes` | 13 |

## 4. Endpoint per Step

| Step | Endpoint |
|---|---|
| 2 | `GET /api/health` |
| 4 | `GET /api/setup/status`, `POST /api/setup` |
| 5 | `/auth/register`, `/auth/login`, `/auth/logout`, `/auth/me` |
| 8 | `/categories`, `/products`, `/admin/categories`, `/admin/products`, `/admin/store`, `/store` |
| 9 | `/admin/stock/in`, `/admin/stock/adjust`, `/admin/stock/movements` |
| 10 | `/admin/sales` |
| 12 | `POST /orders`, `GET /orders/mine`, `POST /orders/{id}/cancel` |
| 13 | `/orders/{id}/proof`, `/admin/orders`, `.../confirm`, `.../reject`, `.../cancel`, `/admin/pickup/redeem` |
| 15 | `/admin/reports/*` |
| 16 | `/metrics` |
| menyusul | `/admin/customers/{id}/reset-password` |

## 5. Rencana Step (ringkas)

| Step | Hasil |
|---|---|
| 0 | Alat dicek, struktur folder, `.gitignore`, `.env.example` |
| 1 | PostgreSQL jalan lewat Docker |
| 2 | Backend `/api/health` + Dockerfile |
| 3 | Koneksi DB + migrasi pertama |
| 4 | Wizard setup (API) |
| 5 | Auth + peran |
| 6 | Rangka frontend + tema |
| 7 | Halaman setup dan login |
| 8 | Kategori + barang (Gudang) |
| 9 | Barang masuk, koreksi, riwayat stok |
| 10 | Kasir + tes rebutan stok |
| 11 | Katalog toko online |
| 12 | Buat pesanan online |
| 13 | Bukti bayar, konfirmasi, kode pengambilan |
| 14 | Worker kedaluwarsa |
| 15 | Dashboard laporan |
| 16 | Prometheus + Grafana |
| 17 | Docker penuh, CI, README |

## 6. Aturan yang sering terlupa

- Satu Step per giliran, tunggu "lanjut".
- Komentar penjelasan di dalam kode, Bahasa Indonesia.
- Uang `BIGINT`/`int64` (rupiah), waktu `TIMESTAMPTZ`.
- Rahasia hanya di `.env`; di PowerShell pakai `curl.exe`.
- Stok: UPDATE bersyarat `stock - reserved >= qty` dalam transaksi.
- `stock_movements` append-only.
