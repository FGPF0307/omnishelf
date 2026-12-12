package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/FGPF0307/omnishelf/backend/internal/metrics"
	"github.com/FGPF0307/omnishelf/backend/internal/middleware"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type SaleService interface {
	CreateSale(ctx context.Context, cashierID int64, in model.CreateSaleInput) (*model.Sale, error)
	ListSales(ctx context.Context, limit int) ([]model.Sale, error)
}

// SaleHandler menangani transaksi penjualan langsung di kasir (POS).
type SaleHandler struct {
	svc     SaleService
	metrics *metrics.Registry
}

func NewSaleHandler(svc SaleService, reg *metrics.Registry) *SaleHandler {
	return &SaleHandler{svc: svc, metrics: reg}
}

func (h *SaleHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu.")
		return
	}
	var in model.CreateSaleInput
	if !decodeJSON(w, r, &in) {
		return
	}
	sale, err := h.svc.CreateSale(r.Context(), user.ID, in)
	if err != nil {
		handleOrderAndSaleError(w, "buat transaksi kasir", err)
		return
	}
	if h.metrics != nil {
		h.metrics.SalesTotal.Add(1)
	}
	writeJSON(w, http.StatusCreated, sale)
}

func (h *SaleHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := 30
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "Parameter limit tidak valid.")
			return
		}
		limit = n
	}
	items, err := h.svc.ListSales(r.Context(), limit)
	if err != nil {
		handleOrderAndSaleError(w, "ambil riwayat kasir", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func handleOrderAndSaleError(w http.ResponseWriter, action string, err error) {
	var ve *model.ValidationError
	switch {
	case errors.Is(err, model.ErrNotSetup):
		writeError(w, http.StatusConflict, "not_setup", "Toko belum di-setup.")
	case errors.Is(err, model.ErrProductNotFound):
		writeError(w, http.StatusNotFound, "product_not_found", "Barang tidak ditemukan.")
	case errors.Is(err, model.ErrProductInactive):
		writeError(w, http.StatusConflict, "product_inactive", "Barang sedang dinonaktifkan.")
	case errors.Is(err, model.ErrInsufficientStock):
		writeError(w, http.StatusConflict, "insufficient_stock", "Stok barang tidak mencukupi.")
	case errors.Is(err, model.ErrInsufficientPaidAmount):
		writeError(w, http.StatusUnprocessableEntity, "insufficient_paid_amount", "Jumlah bayar kurang dari total belanja.")
	case errors.Is(err, model.ErrOrderNotFound):
		writeError(w, http.StatusNotFound, "order_not_found", "Pesanan tidak ditemukan.")
	case errors.Is(err, model.ErrInvalidOrderTransition):
		writeError(w, http.StatusConflict, "invalid_order_transition", "Aksi ini tidak dapat dilakukan pada status pesanan saat ini.")
	case errors.Is(err, model.ErrOrderExpired):
		writeError(w, http.StatusConflict, "order_expired", "Batas waktu pembayaran pesanan sudah habis.")
	case errors.Is(err, model.ErrPickupCodeNotFound):
		writeError(w, http.StatusNotFound, "pickup_code_not_found", "Kode pengambilan tidak ditemukan.")
	case errors.Is(err, model.ErrPickupCodeAlreadyRedeemed):
		writeError(w, http.StatusConflict, "pickup_code_redeemed", "Kode pengambilan sudah pernah ditukar.")
	case errors.Is(err, model.ErrProofNotFound):
		writeError(w, http.StatusNotFound, "proof_not_found", "Bukti pembayaran belum diunggah.")
	case errors.As(err, &ve):
		writeError(w, http.StatusUnprocessableEntity, "validation_error", ve.Message)
	default:
		log.Printf("%s gagal: %v", action, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
	}
}
