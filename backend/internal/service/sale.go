package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type SaleRepository interface {
	CreateSale(ctx context.Context, cashierID int64, paymentMethod string, paidAmount int64, note string, items []model.OrderItemInput) (*model.Sale, error)
	ListSales(ctx context.Context, limit int) ([]model.Sale, error)
}

// SaleService memvalidasi checkout kasir POS dan menggabungkan item duplikat sebelum transaksi.
type SaleService struct {
	repo SaleRepository
}

func NewSaleService(repo SaleRepository) *SaleService {
	return &SaleService{repo: repo}
}

func mergeOrderItems(raw []model.OrderItemInput) ([]model.OrderItemInput, error) {
	if len(raw) == 0 {
		return nil, &model.ValidationError{Message: "Daftar belanja tidak boleh kosong."}
	}
	merged := make(map[int64]int, len(raw))
	order := make([]int64, 0, len(raw))
	for _, it := range raw {
		if it.ProductID <= 0 {
			return nil, &model.ValidationError{Message: "ID barang tidak valid."}
		}
		if it.Qty <= 0 {
			return nil, &model.ValidationError{Message: "Jumlah setiap barang minimal 1."}
		}
		if _, ok := merged[it.ProductID]; !ok {
			order = append(order, it.ProductID)
		}
		merged[it.ProductID] += it.Qty
	}

	out := make([]model.OrderItemInput, 0, len(order))
	for _, id := range order {
		out = append(out, model.OrderItemInput{ProductID: id, Qty: merged[id]})
	}
	return out, nil
}

func (s *SaleService) CreateSale(ctx context.Context, cashierID int64, in model.CreateSaleInput) (*model.Sale, error) {
	method := strings.ToLower(strings.TrimSpace(in.PaymentMethod))
	switch method {
	case model.PaymentCash, model.PaymentQRIS, model.PaymentTransfer:
	default:
		return nil, &model.ValidationError{Message: "Metode pembayaran harus cash, qris, atau transfer."}
	}

	if method == model.PaymentCash && in.PaidAmount < 0 {
		return nil, &model.ValidationError{Message: "Jumlah uang bayar tidak boleh negatif."}
	}

	note := strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(note) > 300 {
		return nil, &model.ValidationError{Message: "Catatan transaksi maksimal 300 karakter."}
	}

	items, err := mergeOrderItems(in.Items)
	if err != nil {
		return nil, err
	}

	return s.repo.CreateSale(ctx, cashierID, method, in.PaidAmount, note, items)
}

func (s *SaleService) ListSales(ctx context.Context, limit int) ([]model.Sale, error) {
	return s.repo.ListSales(ctx, limit)
}
