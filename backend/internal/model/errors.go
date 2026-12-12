package model

import "errors"

var (
	ErrAlreadySetup      = errors.New("toko sudah di-setup")
	ErrInvalidSetupToken = errors.New("token setup salah")

	ErrEmailTaken         = errors.New("email sudah terdaftar")
	ErrInvalidCredentials = errors.New("email atau password salah")
	ErrNotSetup           = errors.New("toko belum di-setup")
	ErrUserNotFound       = errors.New("pengguna tidak ditemukan")
	ErrUnauthenticated    = errors.New("belum masuk atau sesi tidak valid")

	ErrCategoryNotFound  = errors.New("kategori tidak ditemukan")
	ErrCategoryNameTaken = errors.New("nama kategori sudah dipakai")
	ErrCategoryInUse     = errors.New("kategori masih digunakan oleh barang")
	ErrProductNotFound   = errors.New("barang tidak ditemukan")
	ErrProductSKUTaken   = errors.New("SKU barang sudah terdaftar")
	ErrProductInactive   = errors.New("barang sedang tidak aktif")

	ErrInsufficientStock         = errors.New("stok barang tidak mencukupi")
	ErrInsufficientPaidAmount    = errors.New("jumlah bayar kurang dari total belanja")
	ErrOrderNotFound             = errors.New("pesanan tidak ditemukan")
	ErrInvalidOrderTransition    = errors.New("aksi tidak dapat dilakukan pada status pesanan saat ini")
	ErrOrderExpired              = errors.New("batas waktu pembayaran pesanan sudah habis")
	ErrPickupCodeNotFound        = errors.New("kode pengambilan tidak ditemukan")
	ErrPickupCodeAlreadyRedeemed = errors.New("kode pengambilan sudah pernah ditukar")
	ErrProofNotFound             = errors.New("bukti pembayaran belum diunggah")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}
