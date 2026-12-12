package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type StockRepository interface {
	StockIn(ctx context.Context, userID, productID int64, qty int, note string) (*model.StockMovement, error)
	StockAdjust(ctx context.Context, userID, productID int64, newStock int, note string) (*model.StockMovement, error)
	ListMovements(ctx context.Context, f model.StockMovementFilter) ([]model.StockMovement, error)
}

// StockService memvalidasi penambahan dan koreksi stok sebelum dicatat ke buku besar stok.
type StockService struct {
	repo StockRepository
}

func NewStockService(repo StockRepository) *StockService {
	return &StockService{repo: repo}
}

func (s *StockService) StockIn(ctx context.Context, userID int64, in model.StockInInput) (*model.StockMovement, error) {
	if in.ProductID <= 0 {
		return nil, &model.ValidationError{Message: "Barang wajib dipilih."}
	}
	if in.Qty <= 0 {
		return nil, &model.ValidationError{Message: "Jumlah barang masuk minimal 1."}
	}
	note := strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(note) > 300 {
		return nil, &model.ValidationError{Message: "Catatan maksimal 300 karakter."}
	}
	return s.repo.StockIn(ctx, userID, in.ProductID, in.Qty, note)
}

func (s *StockService) StockAdjust(ctx context.Context, userID int64, in model.StockAdjustInput) (*model.StockMovement, error) {
	if in.ProductID <= 0 {
		return nil, &model.ValidationError{Message: "Barang wajib dipilih."}
	}
	if in.NewStock < 0 {
		return nil, &model.ValidationError{Message: "Stok hasil koreksi tidak boleh negatif."}
	}
	note := strings.TrimSpace(in.Note)
	if note == "" {
		return nil, &model.ValidationError{Message: "Alasan koreksi stok wajib diisi."}
	}
	if utf8.RuneCountInString(note) > 300 {
		return nil, &model.ValidationError{Message: "Catatan maksimal 300 karakter."}
	}
	return s.repo.StockAdjust(ctx, userID, in.ProductID, in.NewStock, note)
}

func (s *StockService) ListMovements(ctx context.Context, f model.StockMovementFilter) ([]model.StockMovement, error) {
	return s.repo.ListMovements(ctx, f)
}
