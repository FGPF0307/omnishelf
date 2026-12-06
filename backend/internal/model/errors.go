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
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}
