package service

import (
	"context"
	"crypto/subtle"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
	"github.com/FGPF0307/omnishelf/backend/internal/validation"
)

type SetupRepository interface {
	IsInitialized(ctx context.Context) (bool, error)
	CreateStoreAndAdmin(ctx context.Context, p model.SetupParams) error
}

type SetupService struct {
	repo  SetupRepository
	token string
}

func NewSetupService(repo SetupRepository, token string) *SetupService {
	return &SetupService{repo: repo, token: token}
}

func (s *SetupService) Status(ctx context.Context) (bool, error) {
	return s.repo.IsInitialized(ctx)
}

func (s *SetupService) Setup(ctx context.Context, in model.SetupInput) error {
	done, err := s.repo.IsInitialized(ctx)
	if err != nil {
		return err
	}
	if done {
		return model.ErrAlreadySetup
	}

	if s.token == "" || subtle.ConstantTimeCompare([]byte(in.Token), []byte(s.token)) != 1 {
		return model.ErrInvalidSetupToken
	}

	params, err := buildSetupParams(in)
	if err != nil {
		return err
	}
	return s.repo.CreateStoreAndAdmin(ctx, params)
}

func buildSetupParams(in model.SetupInput) (model.SetupParams, error) {
	storeName := strings.TrimSpace(in.Store.Name)
	if storeName == "" {
		return model.SetupParams{}, &model.ValidationError{Message: "Nama toko wajib diisi."}
	}
	if utf8.RuneCountInString(storeName) > 100 {
		return model.SetupParams{}, &model.ValidationError{Message: "Nama toko maksimal 100 karakter."}
	}

	address := strings.TrimSpace(in.Store.Address)
	phone := strings.TrimSpace(in.Store.Phone)
	openHours := strings.TrimSpace(in.Store.OpenHours)
	if utf8.RuneCountInString(address) > 300 || utf8.RuneCountInString(phone) > 30 || utf8.RuneCountInString(openHours) > 100 {
		return model.SetupParams{}, &model.ValidationError{Message: "Alamat, telepon, atau jam buka toko terlalu panjang."}
	}

	adminName := strings.TrimSpace(in.Admin.Name)
	if adminName == "" {
		return model.SetupParams{}, &model.ValidationError{Message: "Nama admin wajib diisi."}
	}
	if utf8.RuneCountInString(adminName) > 100 {
		return model.SetupParams{}, &model.ValidationError{Message: "Nama admin maksimal 100 karakter."}
	}

	email, ok := validation.NormalizeEmail(in.Admin.Email)
	if !ok {
		return model.SetupParams{}, &model.ValidationError{Message: "Format email admin tidak valid."}
	}

	adminPhone := ""
	if strings.TrimSpace(in.Admin.Phone) != "" {
		adminPhone, ok = validation.NormalizePhone(in.Admin.Phone)
		if !ok {
			return model.SetupParams{}, &model.ValidationError{Message: "Nomor telepon admin harus berformat 08xx atau +62xx."}
		}
	}

	if utf8.RuneCountInString(in.Admin.Password) < 8 {
		return model.SetupParams{}, &model.ValidationError{Message: "Password minimal 8 karakter."}
	}
	if len(in.Admin.Password) > 72 {
		return model.SetupParams{}, &model.ValidationError{Message: "Password maksimal 72 karakter."}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Admin.Password), bcrypt.DefaultCost)
	if err != nil {
		return model.SetupParams{}, err
	}

	return model.SetupParams{
		StoreName:         storeName,
		StoreAddress:      address,
		StorePhone:        phone,
		StoreOpenHours:    openHours,
		AdminName:         adminName,
		AdminEmail:        email,
		AdminPhone:        adminPhone,
		AdminPasswordHash: string(hash),
	}, nil
}
