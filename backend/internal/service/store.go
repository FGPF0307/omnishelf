package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type StoreRepository interface {
	Get(ctx context.Context) (*model.StoreProfile, error)
	Update(ctx context.Context, p model.StoreProfile) (*model.StoreProfile, error)
	UpdateQRISPath(ctx context.Context, path string) (*model.StoreProfile, error)
}

// StoreService memvalidasi dan mengelola profil serta pengaturan toko.
type StoreService struct {
	repo StoreRepository
}

func NewStoreService(repo StoreRepository) *StoreService {
	return &StoreService{repo: repo}
}

func (s *StoreService) Get(ctx context.Context) (*model.StoreProfile, error) {
	return s.repo.Get(ctx)
}

func (s *StoreService) UpdateQRISPath(ctx context.Context, path string) (*model.StoreProfile, error) {
	return s.repo.UpdateQRISPath(ctx, path)
}

func (s *StoreService) Update(ctx context.Context, in model.UpdateStoreInput) (*model.StoreProfile, error) {
	current, err := s.repo.Get(ctx)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, &model.ValidationError{Message: "Nama toko wajib diisi."}
	}
	if utf8.RuneCountInString(name) > 100 {
		return nil, &model.ValidationError{Message: "Nama toko maksimal 100 karakter."}
	}

	address := strings.TrimSpace(in.Address)
	phone := strings.TrimSpace(in.Phone)
	openHours := strings.TrimSpace(in.OpenHours)
	if utf8.RuneCountInString(address) > 300 || utf8.RuneCountInString(phone) > 30 || utf8.RuneCountInString(openHours) > 100 {
		return nil, &model.ValidationError{Message: "Alamat, telepon, atau jam buka toko terlalu panjang."}
	}

	bankName := strings.TrimSpace(in.BankName)
	bankNumber := strings.TrimSpace(in.BankAccountNumber)
	bankOwner := strings.TrimSpace(in.BankAccountName)
	if utf8.RuneCountInString(bankName) > 100 || utf8.RuneCountInString(bankNumber) > 50 || utf8.RuneCountInString(bankOwner) > 100 {
		return nil, &model.ValidationError{Message: "Informasi rekening bank terlalu panjang."}
	}

	expiry := current.OrderExpiryHours
	if in.OrderExpiryHours != nil {
		if *in.OrderExpiryHours < 1 || *in.OrderExpiryHours > 168 {
			return nil, &model.ValidationError{Message: "Batas waktu kedaluwarsa pesanan harus antara 1 sampai 168 jam."}
		}
		expiry = *in.OrderExpiryHours
	}

	return s.repo.Update(ctx, model.StoreProfile{
		Name:              name,
		Address:           address,
		Phone:             phone,
		OpenHours:         openHours,
		BankName:          bankName,
		BankAccountNumber: bankNumber,
		BankAccountName:   bankOwner,
		OrderExpiryHours:  expiry,
	})
}
