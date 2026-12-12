package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type OrderRepository interface {
	CreateOrder(ctx context.Context, customerID int64, note string, items []model.OrderItemInput) (*model.Order, error)
	GetOrderByID(ctx context.Context, orderID int64) (*model.Order, error)
	ListCustomerOrders(ctx context.Context, customerID int64) ([]model.Order, error)
	CancelCustomerOrder(ctx context.Context, orderID, customerID int64) (*model.Order, error)
	SavePaymentProof(ctx context.Context, orderID, customerID int64, proof model.PaymentProof) (*model.Order, error)
	GetLatestProof(ctx context.Context, orderID int64) (*model.PaymentProof, error)

	ListAdminOrders(ctx context.Context, f model.OrderFilter) ([]model.Order, error)
	ConfirmOrder(ctx context.Context, adminID, orderID int64) (*model.Order, error)
	RejectOrder(ctx context.Context, orderID int64, reason string) (*model.Order, error)
	CancelAdminOrder(ctx context.Context, orderID int64, reason string) (*model.Order, error)
	RedeemPickupCode(ctx context.Context, adminID int64, code string) (*model.Order, error)
}

// OrderService mengatur alur pesanan online, bukti pembayaran, konfirmasi, dan penukaran kode pengambilan.
type OrderService struct {
	repo OrderRepository
}

func NewOrderService(repo OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) CreateOrder(ctx context.Context, customerID int64, in model.CreateOrderInput) (*model.Order, error) {
	note := strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(note) > 300 {
		return nil, &model.ValidationError{Message: "Catatan pesanan maksimal 300 karakter."}
	}
	items, err := mergeOrderItems(in.Items)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateOrder(ctx, customerID, note, items)
}

func (s *OrderService) ListMine(ctx context.Context, customerID int64) ([]model.Order, error) {
	return s.repo.ListCustomerOrders(ctx, customerID)
}

func (s *OrderService) CancelMine(ctx context.Context, orderID, customerID int64) (*model.Order, error) {
	if orderID <= 0 {
		return nil, model.ErrOrderNotFound
	}
	return s.repo.CancelCustomerOrder(ctx, orderID, customerID)
}

func (s *OrderService) UploadProof(ctx context.Context, orderID, customerID int64, proof model.PaymentProof) (*model.Order, error) {
	if orderID <= 0 {
		return nil, model.ErrOrderNotFound
	}
	proof.SenderName = strings.TrimSpace(proof.SenderName)
	proof.Note = strings.TrimSpace(proof.Note)
	if utf8.RuneCountInString(proof.SenderName) > 100 || utf8.RuneCountInString(proof.Note) > 300 {
		return nil, &model.ValidationError{Message: "Nama pengirim atau catatan bukti bayar terlalu panjang."}
	}
	return s.repo.SavePaymentProof(ctx, orderID, customerID, proof)
}

func (s *OrderService) GetOrderForActor(ctx context.Context, orderID int64, actor *model.User) (*model.Order, error) {
	if orderID <= 0 {
		return nil, model.ErrOrderNotFound
	}
	order, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if actor.Role != model.RoleAdmin && order.CustomerID != actor.ID {
		return nil, model.ErrOrderNotFound
	}
	return order, nil
}

func (s *OrderService) GetLatestProofForActor(ctx context.Context, orderID int64, actor *model.User) (*model.PaymentProof, error) {
	if _, err := s.GetOrderForActor(ctx, orderID, actor); err != nil {
		return nil, err
	}
	return s.repo.GetLatestProof(ctx, orderID)
}

func (s *OrderService) ListAdmin(ctx context.Context, f model.OrderFilter) ([]model.Order, error) {
	return s.repo.ListAdminOrders(ctx, f)
}

func (s *OrderService) Confirm(ctx context.Context, adminID, orderID int64) (*model.Order, error) {
	if orderID <= 0 {
		return nil, model.ErrOrderNotFound
	}
	return s.repo.ConfirmOrder(ctx, adminID, orderID)
}

func (s *OrderService) Reject(ctx context.Context, orderID int64, in model.RejectOrderInput) (*model.Order, error) {
	if orderID <= 0 {
		return nil, model.ErrOrderNotFound
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return nil, &model.ValidationError{Message: "Alasan penolakan bukti bayar wajib diisi."}
	}
	if utf8.RuneCountInString(reason) > 300 {
		return nil, &model.ValidationError{Message: "Alasan maksimal 300 karakter."}
	}
	return s.repo.RejectOrder(ctx, orderID, reason)
}

func (s *OrderService) CancelByAdmin(ctx context.Context, orderID int64, in model.RejectOrderInput) (*model.Order, error) {
	if orderID <= 0 {
		return nil, model.ErrOrderNotFound
	}
	reason := strings.TrimSpace(in.Reason)
	if utf8.RuneCountInString(reason) > 300 {
		return nil, &model.ValidationError{Message: "Alasan pembatalan maksimal 300 karakter."}
	}
	return s.repo.CancelAdminOrder(ctx, orderID, reason)
}

func (s *OrderService) RedeemPickup(ctx context.Context, adminID int64, in model.RedeemPickupInput) (*model.Order, error) {
	code := strings.ToUpper(strings.TrimSpace(in.Code))
	if code == "" {
		return nil, &model.ValidationError{Message: "Kode pengambilan wajib diisi."}
	}
	return s.repo.RedeemPickupCode(ctx, adminID, code)
}
