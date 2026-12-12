package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/FGPF0307/omnishelf/backend/internal/metrics"
	"github.com/FGPF0307/omnishelf/backend/internal/middleware"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type OrderService interface {
	CreateOrder(ctx context.Context, customerID int64, in model.CreateOrderInput) (*model.Order, error)
	ListMine(ctx context.Context, customerID int64) ([]model.Order, error)
	CancelMine(ctx context.Context, orderID, customerID int64) (*model.Order, error)
	UploadProof(ctx context.Context, orderID, customerID int64, proof model.PaymentProof) (*model.Order, error)
	GetLatestProofForActor(ctx context.Context, orderID int64, actor *model.User) (*model.PaymentProof, error)

	ListAdmin(ctx context.Context, f model.OrderFilter) ([]model.Order, error)
	Confirm(ctx context.Context, adminID, orderID int64) (*model.Order, error)
	Reject(ctx context.Context, orderID int64, in model.RejectOrderInput) (*model.Order, error)
	CancelByAdmin(ctx context.Context, orderID int64, in model.RejectOrderInput) (*model.Order, error)
	RedeemPickup(ctx context.Context, adminID int64, in model.RedeemPickupInput) (*model.Order, error)
}

// OrderHandler menangani pesanan online pelanggan, unggah bukti bayar, verifikasi admin, dan tukar kode ambil.
type OrderHandler struct {
	svc       OrderService
	uploadDir string
	metrics   *metrics.Registry
}

func NewOrderHandler(svc OrderService, uploadDir string, reg *metrics.Registry) *OrderHandler {
	return &OrderHandler{svc: svc, uploadDir: uploadDir, metrics: reg}
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu.")
		return
	}
	var in model.CreateOrderInput
	if !decodeJSON(w, r, &in) {
		return
	}
	order, err := h.svc.CreateOrder(r.Context(), user.ID, in)
	if err != nil {
		handleOrderAndSaleError(w, "buat pesanan", err)
		return
	}
	if h.metrics != nil {
		h.metrics.OrdersCreatedTotal.Add(1)
	}
	writeJSON(w, http.StatusCreated, order)
}

func (h *OrderHandler) ListMine(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu.")
		return
	}
	items, err := h.svc.ListMine(r.Context(), user.ID)
	if err != nil {
		handleOrderAndSaleError(w, "ambil pesanan saya", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *OrderHandler) CancelMine(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu.")
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "ID pesanan tidak valid.")
		return
	}
	order, err := h.svc.CancelMine(r.Context(), id, user.ID)
	if err != nil {
		handleOrderAndSaleError(w, "batalkan pesanan", err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) UploadProof(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu.")
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "ID pesanan tidak valid.")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+4096)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Format unggahan tidak valid atau ukuran melebihi 5 MB.")
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "File bukti pembayaran wajib dipilih.")
		return
	}
	defer file.Close()

	saved, err := saveUploadedImage(h.uploadDir, "proofs", file, hdr)
	if err != nil {
		handleOrderAndSaleError(w, "simpan file bukti bayar", err)
		return
	}

	order, err := h.svc.UploadProof(r.Context(), id, user.ID, model.PaymentProof{
		FilePath:     saved.RelPath,
		OriginalName: saved.OriginalName,
		MimeType:     saved.MimeType,
		SizeBytes:    saved.SizeBytes,
		SenderName:   r.FormValue("sender_name"),
		Note:         r.FormValue("note"),
	})
	if err != nil {
		handleOrderAndSaleError(w, "catat bukti bayar", err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) ViewProof(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu.")
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "ID pesanan tidak valid.")
		return
	}
	proof, err := h.svc.GetLatestProofForActor(r.Context(), id, user)
	if err != nil {
		handleOrderAndSaleError(w, "ambil bukti bayar", err)
		return
	}
	serveSafeFile(w, r, h.uploadDir, proof.FilePath)
}

func (h *OrderHandler) ListAdmin(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items, err := h.svc.ListAdmin(r.Context(), model.OrderFilter{
		Status: strings.TrimSpace(q.Get("status")),
		Query:  strings.TrimSpace(q.Get("q")),
	})
	if err != nil {
		handleOrderAndSaleError(w, "ambil daftar pesanan admin", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *OrderHandler) Confirm(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu.")
		return
	}
	id, ok := parseIDParam(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "ID pesanan tidak valid.")
		return
	}
	order, err := h.svc.Confirm(r.Context(), user.ID, id)
	if err != nil {
		handleOrderAndSaleError(w, "konfirmasi pesanan", err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) Reject(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "ID pesanan tidak valid.")
		return
	}
	var in model.RejectOrderInput
	if !decodeJSON(w, r, &in) {
		return
	}
	order, err := h.svc.Reject(r.Context(), id, in)
	if err != nil {
		handleOrderAndSaleError(w, "tolak bukti bayar", err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) CancelAdmin(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "ID pesanan tidak valid.")
		return
	}
	var in model.RejectOrderInput
	if r.ContentLength > 0 {
		if !decodeJSON(w, r, &in) {
			return
		}
	}
	order, err := h.svc.CancelByAdmin(r.Context(), id, in)
	if err != nil {
		handleOrderAndSaleError(w, "batalkan pesanan admin", err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) RedeemPickup(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu.")
		return
	}
	var in model.RedeemPickupInput
	if !decodeJSON(w, r, &in) {
		return
	}
	order, err := h.svc.RedeemPickup(r.Context(), user.ID, in)
	if err != nil {
		handleOrderAndSaleError(w, "tukar kode pengambilan", err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}
