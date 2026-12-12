package service

import (
	"context"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type ReportRepository interface {
	Summary(ctx context.Context) (*model.ReportSummary, error)
	DailySales(ctx context.Context, days int) ([]model.DailySalesPoint, error)
	TopProducts(ctx context.Context, limit int) ([]model.TopProductReport, error)
	ListCustomers(ctx context.Context) ([]model.CustomerSummary, error)
	ResetCustomerPassword(ctx context.Context, customerID int64, passwordHash string) error
}

// ReportService menyediakan data dashboard analitik dan reset password pelanggan oleh admin.
type ReportService struct {
	repo ReportRepository
}

func NewReportService(repo ReportRepository) *ReportService {
	return &ReportService{repo: repo}
}

func (s *ReportService) Summary(ctx context.Context) (*model.ReportSummary, error) {
	return s.repo.Summary(ctx)
}

func (s *ReportService) DailySales(ctx context.Context, days int) ([]model.DailySalesPoint, error) {
	return s.repo.DailySales(ctx, days)
}

func (s *ReportService) TopProducts(ctx context.Context, limit int) ([]model.TopProductReport, error) {
	return s.repo.TopProducts(ctx, limit)
}

func (s *ReportService) ListCustomers(ctx context.Context) ([]model.CustomerSummary, error) {
	return s.repo.ListCustomers(ctx)
}

func (s *ReportService) ResetCustomerPassword(ctx context.Context, customerID int64, in model.ResetPasswordInput) error {
	if customerID <= 0 {
		return model.ErrUserNotFound
	}
	if utf8.RuneCountInString(in.NewPassword) < 8 {
		return &model.ValidationError{Message: "Password baru minimal 8 karakter."}
	}
	if len(in.NewPassword) > 72 {
		return &model.ValidationError{Message: "Password baru maksimal 72 karakter."}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.ResetCustomerPassword(ctx, customerID, string(hash))
}
