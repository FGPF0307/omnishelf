package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/FGPF0307/omnishelf/backend/internal/middleware"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type StockService interface {
	StockIn(ctx context.Context, userID int64, in model.StockInInput) (*model.StockMovement, error)
	StockAdjust(ctx context.Context, userID int64, in model.StockAdjustInput) (*model.StockMovement, error)
	ListMovements(ctx context.Context, f model.StockMovementFilter) ([]model.StockMovement, error)
}

// StockHandler menangani endpoint barang masuk, koreksi stok, dan riwayat pergerakan stok.
type StockHandler struct {
	svc StockService
}

func NewStockHandler(svc StockService) *StockHandler {
	return &StockHandler{svc: svc}
}

func (h *StockHandler) StockIn(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu.")
		return
	}
	var in model.StockInInput
	if !decodeJSON(w, r, &in) {
		return
	}
	mov, err := h.svc.StockIn(r.Context(), user.ID, in)
	if err != nil {
		handleCatalogError(w, "catat barang masuk", err)
		return
	}
	writeJSON(w, http.StatusCreated, mov)
}

func (h *StockHandler) StockAdjust(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu.")
		return
	}
	var in model.StockAdjustInput
	if !decodeJSON(w, r, &in) {
		return
	}
	mov, err := h.svc.StockAdjust(r.Context(), user.ID, in)
	if err != nil {
		handleCatalogError(w, "koreksi stok", err)
		return
	}
	writeJSON(w, http.StatusCreated, mov)
}

func (h *StockHandler) ListMovements(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var f model.StockMovementFilter

	if rawID := strings.TrimSpace(q.Get("product_id")); rawID != "" {
		id, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "Filter product_id tidak valid.")
			return
		}
		f.ProductID = &id
	}
	f.Type = strings.TrimSpace(q.Get("type"))
	if rawLimit := strings.TrimSpace(q.Get("limit")); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil || limit <= 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "Filter limit tidak valid.")
			return
		}
		f.Limit = limit
	}

	items, err := h.svc.ListMovements(r.Context(), f)
	if err != nil {
		handleCatalogError(w, "ambil riwayat stok", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
