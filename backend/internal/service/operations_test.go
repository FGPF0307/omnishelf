package service

import (
	"context"
	"errors"
	"testing"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type fakeSaleRepo struct {
	lastItems []model.OrderItemInput
}

func (f *fakeSaleRepo) CreateSale(ctx context.Context, cashierID int64, paymentMethod string, paidAmount int64, note string, items []model.OrderItemInput) (*model.Sale, error) {
	f.lastItems = items
	return &model.Sale{ID: 1, PaymentMethod: paymentMethod}, nil
}

func (f *fakeSaleRepo) ListSales(ctx context.Context, limit int) ([]model.Sale, error) {
	return nil, nil
}

func TestSaleService_GabungItemDanValidasi(t *testing.T) {
	repo := &fakeSaleRepo{}
	svc := NewSaleService(repo)

	_, err := svc.CreateSale(context.Background(), 1, model.CreateSaleInput{
		PaymentMethod: "qris",
		Items: []model.OrderItemInput{
			{ProductID: 5, Qty: 2},
			{ProductID: 5, Qty: 3},
			{ProductID: 2, Qty: 1},
		},
	})
	if err != nil {
		t.Fatalf("CreateSale valid gagal: %v", err)
	}
	if len(repo.lastItems) != 2 || repo.lastItems[0].Qty != 5 || repo.lastItems[1].Qty != 1 {
		t.Errorf("penggabungan item salah: %+v", repo.lastItems)
	}

	var ve *model.ValidationError
	_, err = svc.CreateSale(context.Background(), 1, model.CreateSaleInput{
		PaymentMethod: "crypto",
		Items:         []model.OrderItemInput{{ProductID: 1, Qty: 1}},
	})
	if !errors.As(err, &ve) {
		t.Fatalf("metode bayar asing seharusnya ValidationError, dapat %v", err)
	}
}

func TestStockService_Validasi(t *testing.T) {
	svc := NewStockService(nil)
	var ve *model.ValidationError

	if _, err := svc.StockIn(context.Background(), 1, model.StockInInput{ProductID: 1, Qty: 0}); !errors.As(err, &ve) {
		t.Fatalf("qty 0 seharusnya ValidationError, dapat %v", err)
	}
	if _, err := svc.StockAdjust(context.Background(), 1, model.StockAdjustInput{ProductID: 1, NewStock: 5, Note: ""}); !errors.As(err, &ve) {
		t.Fatalf("koreksi tanpa catatan seharusnya ValidationError, dapat %v", err)
	}
}
