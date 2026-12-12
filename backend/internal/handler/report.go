package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type ReportService interface {
	Summary(ctx context.Context) (*model.ReportSummary, error)
	DailySales(ctx context.Context, days int) ([]model.DailySalesPoint, error)
	TopProducts(ctx context.Context, limit int) ([]model.TopProductReport, error)
	ListCustomers(ctx context.Context) ([]model.CustomerSummary, error)
	ResetCustomerPassword(ctx context.Context, customerID int64, in model.ResetPasswordInput) error
}

// ReportHandler menyediakan data laporan dashboard dan manajemen pelanggan untuk admin.
type ReportHandler struct {
	svc ReportService
}

func NewReportHandler(svc ReportService) *ReportHandler {
	return &ReportHandler{svc: svc}
}

func (h *ReportHandler) Summary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.svc.Summary(r.Context())
	if err != nil {
		log.Printf("ambil ringkasan laporan gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *ReportHandler) DailySales(w http.ResponseWriter, r *http.Request) {
	days := 14
	if raw := strings.TrimSpace(r.URL.Query().Get("days")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "Parameter days tidak valid.")
			return
		}
		days = n
	}
	items, err := h.svc.DailySales(r.Context(), days)
	if err != nil {
		log.Printf("ambil penjualan harian gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *ReportHandler) TopProducts(w http.ResponseWriter, r *http.Request) {
	limit := 8
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			writeError(w, http.StatusBadRequest, "bad_request", "Parameter limit tidak valid.")
			return
		}
		limit = n
	}
	items, err := h.svc.TopProducts(r.Context(), limit)
	if err != nil {
		log.Printf("ambil produk terlaris gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *ReportHandler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListCustomers(r.Context())
	if err != nil {
		log.Printf("ambil daftar pelanggan gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *ReportHandler) ResetCustomerPassword(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "ID pelanggan tidak valid.")
		return
	}
	var in model.ResetPasswordInput
	if !decodeJSON(w, r, &in) {
		return
	}

	err := h.svc.ResetCustomerPassword(r.Context(), id, in)
	var ve *model.ValidationError
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, model.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user_not_found", "Pelanggan tidak ditemukan.")
	case errors.As(err, &ve):
		writeError(w, http.StatusUnprocessableEntity, "validation_error", ve.Message)
	default:
		log.Printf("reset password pelanggan gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
	}
}
