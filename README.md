# Omnishelf

**One shelf, every channel.** Platform toko omnichannel yang menyatukan katalog online (pesanan ambil di toko), kasir langsung (POS), pengelolaan gudang, buku besar stok, dan monitoring real-time.

## Fitur Utama

- **Storefront Pelanggan (`/`, `/produk/:id`, `/keranjang`, `/pesanan-saya`)**: katalog produk sinkron dengan stok gudang, keranjang belanja, checkout dengan reservasi stok otomatis, unggah bukti bayar, dan kode pengambilan unik.
- **Setup Wizard (`/setup`)**: konfigurasi awal toko dan pembuatan akun admin pertama yang diamankan dengan `SETUP_TOKEN`.
- **Gudang (`/admin/gudang`)**: CRUD kategori dan produk, pencatatan barang masuk, koreksi stok, dan riwayat pergerakan stok (*append-only*).
- **Kasir POS (`/admin/kasir`)**: transaksi tatap muka (Tunai, QRIS, Transfer) dengan pemotongan stok atomik serta penukaran kode pengambilan pesanan online.
- **Manajemen Pesanan (`/admin/pesanan`)**: verifikasi bukti pembayaran, tolak/batalkan pesanan, dan penerbitan kode pengambilan.
- **Dashboard & Pengaturan (`/admin`, `/admin/pengaturan`)**: laporan omzet 14 hari, produk terlaris, peringatan stok menipis, unggah QRIS toko, dan reset password pelanggan.
- **Observability**: endpoint `/metrics` untuk Prometheus (`:9090`) dan dashboard Grafana (`:3001`).

## Cara Menjalankan (Docker Penuh)

1. Pastikan file `.env` tersedia (salin dari `.env.example` dan isi variabel yang diperlukan).
2. Jalankan seluruh layanan:
   ```powershell
   docker compose up -d --build
   ```
3. *(Opsional)* Isi data demo katalog & produk:
   ```powershell
   Get-Content db/seeds/demo_data.sql | docker exec -i omnishelf-db psql -U omnishelf -d omnishelf
   ```
4. Akses layanan:
   - **Aplikasi Web (Frontend + API):** `http://localhost:3080`
   - **API Langsung:** `http://localhost:8080/api/health`
   - **Prometheus:** `http://localhost:9090`
   - **Grafana:** `http://localhost:3001` (bawaan: `admin` / `admin`)

## Pengembangan Lokal

- **Backend tests (dengan PostgreSQL):**
  ```powershell
  cd backend
  $env:TEST_DB_URL="postgres://omnishelf:omnishelfwebproject@127.0.0.1:5433/postgres?sslmode=disable"
  go test ./...
  ```
- **Frontend dev server:**
  ```powershell
  cd frontend
  npm install
  npm run dev
  ```
