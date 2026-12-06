package service

import (
	"context"
	"errors"
	"log"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
	"github.com/FGPF0307/omnishelf/backend/internal/token"
	"github.com/FGPF0307/omnishelf/backend/internal/validation"
)

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByID(ctx context.Context, id int64) (*model.User, error)
	CreateUser(ctx context.Context, p model.CreateUserParams) (*model.User, error)
	TouchLastLogin(ctx context.Context, id int64) error
}

type SetupChecker interface {
	IsInitialized(ctx context.Context) (bool, error)
}

type AuthService struct {
	users     UserRepository
	setup     SetupChecker
	tokens    *token.Manager
	dummyHash []byte
}

func NewAuthService(users UserRepository, setup SetupChecker, tokens *token.Manager) (*AuthService, error) {
	dummy, err := bcrypt.GenerateFromPassword([]byte("password-pura-pura"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &AuthService{users: users, setup: setup, tokens: tokens, dummyHash: dummy}, nil
}

func (s *AuthService) Register(ctx context.Context, in model.RegisterInput) (*model.User, error) {
	done, err := s.setup.IsInitialized(ctx)
	if err != nil {
		return nil, err
	}
	if !done {
		return nil, model.ErrNotSetup
	}

	params, err := buildCustomerParams(in)
	if err != nil {
		return nil, err
	}
	return s.users.CreateUser(ctx, params)
}

func (s *AuthService) Login(ctx context.Context, in model.LoginInput) (*model.LoginResult, error) {
	var user *model.User
	if email, ok := validation.NormalizeEmail(in.Email); ok {
		found, err := s.users.FindByEmail(ctx, email)
		if err != nil && !errors.Is(err, model.ErrUserNotFound) {
			return nil, err
		}
		user = found
	}

	hash := s.dummyHash
	if user != nil {
		hash = []byte(user.PasswordHash)
	}
	cmpErr := bcrypt.CompareHashAndPassword(hash, []byte(in.Password))

	if user == nil || !user.IsActive || cmpErr != nil {
		return nil, model.ErrInvalidCredentials
	}

	raw, expires, err := s.tokens.Issue(user.ID, user.Role)
	if err != nil {
		return nil, err
	}
	if err := s.users.TouchLastLogin(ctx, user.ID); err != nil {
		log.Printf("gagal mencatat waktu login terakhir: %v", err)
	}
	return &model.LoginResult{User: user, Token: raw, ExpiresAt: expires}, nil
}

func (s *AuthService) Authenticate(ctx context.Context, raw string) (*model.User, error) {
	id, err := s.tokens.Parse(raw)
	if err != nil {
		return nil, model.ErrUnauthenticated
	}
	user, err := s.users.FindByID(ctx, id)
	if errors.Is(err, model.ErrUserNotFound) {
		return nil, model.ErrUnauthenticated
	}
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, model.ErrUnauthenticated
	}
	return user, nil
}

func buildCustomerParams(in model.RegisterInput) (model.CreateUserParams, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return model.CreateUserParams{}, &model.ValidationError{Message: "Nama wajib diisi."}
	}
	if utf8.RuneCountInString(name) > 100 {
		return model.CreateUserParams{}, &model.ValidationError{Message: "Nama maksimal 100 karakter."}
	}

	email, ok := validation.NormalizeEmail(in.Email)
	if !ok {
		return model.CreateUserParams{}, &model.ValidationError{Message: "Format email tidak valid."}
	}

	phone, ok := validation.NormalizePhone(in.Phone)
	if !ok {
		return model.CreateUserParams{}, &model.ValidationError{Message: "Nomor telepon harus berformat 08xx atau +62xx."}
	}

	if utf8.RuneCountInString(in.Password) < 8 {
		return model.CreateUserParams{}, &model.ValidationError{Message: "Password minimal 8 karakter."}
	}
	if len(in.Password) > 72 {
		return model.CreateUserParams{}, &model.ValidationError{Message: "Password maksimal 72 karakter."}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return model.CreateUserParams{}, err
	}

	return model.CreateUserParams{
		Role:         model.RoleCustomer,
		Name:         name,
		Email:        email,
		Phone:        phone,
		PasswordHash: string(hash),
	}, nil
}
