# Dockerfile multi-stage: tahap 1 untuk MEMBANGUN program, tahap 2 untuk MENJALANKANNYA.
# Hasilnya image akhir kecil, tanpa compiler Go dan tanpa kode sumber.

# ===== Tahap 1: build =====
# Image ini berisi compiler Go. Versi dibuat sama dengan Go di laptop (go.mod).
FROM golang:1.27-alpine AS build
WORKDIR /src

# Salin go.mod dan go.sum DULU, lalu unduh dependensi.
# Kenapa dipisah? Docker menyimpan cache per baris. Selama go.mod tidak berubah,
# unduhan dependensi tidak diulang saat kita hanya mengubah kode, jadi build jauh lebih cepat.
COPY go.mod go.sum ./
RUN go mod download

# Baru salin seluruh kode sumber.
COPY . .

# Kompilasi menjadi satu file biner bernama "api".
# CGO_ENABLED=0 : biner murni Go, tidak butuh library C di image akhir.
# -ldflags="-s -w" : buang info debug agar ukuran file lebih kecil.
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/api ./cmd/api

# ===== Tahap 2: image akhir (yang dijalankan) =====
FROM alpine:3.20

# Buat pengguna biasa. Menjalankan program sebagai root berbahaya
# kalau suatu hari ada celah keamanan.
RUN adduser -D -u 10001 app
# Folder untuk file unggahan nanti (bukti transfer, gambar produk).
RUN mkdir -p /app/uploads && chown app:app /app/uploads

WORKDIR /app
# Ambil HANYA file biner dari tahap build.
COPY --from=build /out/api /app/api

USER app
# EXPOSE hanya dokumentasi: program ini mendengarkan di 8080.
EXPOSE 8080
# Perintah yang dijalankan saat container menyala.
CMD ["/app/api"]
