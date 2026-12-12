package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type CatalogService interface {
	ListCategories(ctx context.Context, onlyActiveProducts bool) ([]model.Category, error)
	CreateCategory(ctx context.Context, in model.CategoryInput) (*model.Category, error)
	UpdateCategory(ctx context.Context, id int64, in model.CategoryInput) (*model.Category, error)
	DeleteCategory(ctx context.Context, id int64) error

	ListProducts(ctx context.Context, f model.ProductFilter) ([]model.Product, error)
	GetProduct(ctx context.Context, id int64, onlyActive bool) (*model.Product, error)
	CreateProduct(ctx context.Context, in model.CreateProductInput) (*model.Product, error)
	UpdateProduct(ctx context.Context, id int64, in model.UpdateProductInput) (*model.Product, error)
	DeleteProduct(ctx context.Context, id int64) error
}

// CatalogHandler melayani endpoint kategori dan barang untuk publik maupun admin gudang.
type CatalogHandler struct {
	svc CatalogService
}

func NewCatalogHandler(svc CatalogService) *CatalogHandler {
	return &CatalogHandler{svc: svc}
}

func parseIDParam(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func (h *CatalogHandler) ListPublicCategories(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListCategories(r.Context(), true)
	if err != nil {
		handleCatalogError(w, "ambil kategori publik", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *CatalogHandler) ListAdminCategories(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListCategories(r.Context(), false)
	if err != nil {
		handleCatalogError(w, "ambil kategori admin", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *CatalogHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var in model.CategoryInput
	if !decodeJSON(w, r, &in) {
		return
	}
	cat, err := h.svc.CreateCategory(r.Context(), in)
	if err != nil {
		handleCatalogError(w, "tambah kategori", err)
		return
	}
	writeJSON(w, http.StatusCreated, cat)
}

func (h *CatalogHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "ID kategori tidak valid.")
		return
	}
	var in model.CategoryInput
	if !decodeJSON(w, r, &in) {
		return
	}
	cat, err := h.svc.UpdateCategory(r.Context(), id, in)
	if err != nil {
		handleCatalogError(w, "ubah kategori", err)
		return
	}
	writeJSON(w, http.StatusOK, cat)
}

func (h *CatalogHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "ID kategori tidak valid.")
		return
	}
	if err := h.svc.DeleteCategory(r.Context(), id); err != nil {
		handleCatalogError(w, "hapus kategori", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseProductFilter(r *http.Request, forceActive bool) (model.ProductFilter, bool) {
	q := r.URL.Query()
	var f model.ProductFilter
	f.Query = strings.TrimSpace(q.Get("q"))

	if rawCat := strings.TrimSpace(q.Get("category_id")); rawCat != "" {
		catID, err := strconv.ParseInt(rawCat, 10, 64)
		if err != nil || catID <= 0 {
			return f, false
		}
		f.CategoryID = &catID
	}

	if forceActive {
		t := true
		f.OnlyActive = &t
		return f, true
	}

	if rawActive := strings.TrimSpace(q.Get("active")); rawActive != "" {
		val, err := strconv.ParseBool(rawActive)
		if err != nil {
			return f, false
		}
		f.OnlyActive = &val
	}
	if rawLow := strings.TrimSpace(q.Get("low_stock")); rawLow == "true" || rawLow == "1" {
		f.LowStock = true
	}
	return f, true
}

func (h *CatalogHandler) ListPublicProducts(w http.ResponseWriter, r *http.Request) {
	filter, ok := parseProductFilter(r, true)
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "Parameter filter produk tidak valid.")
		return
	}
	items, err := h.svc.ListProducts(r.Context(), filter)
	if err != nil {
		handleCatalogError(w, "ambil produk publik", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *CatalogHandler) GetPublicProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "ID barang tidak valid.")
		return
	}
	item, err := h.svc.GetProduct(r.Context(), id, true)
	if err != nil {
		handleCatalogError(w, "ambil detail produk publik", err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *CatalogHandler) ListAdminProducts(w http.ResponseWriter, r *http.Request) {
	filter, ok := parseProductFilter(r, false)
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "Parameter filter produk tidak valid.")
		return
	}
	items, err := h.svc.ListProducts(r.Context(), filter)
	if err != nil {
		handleCatalogError(w, "ambil produk admin", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *CatalogHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var in model.CreateProductInput
	if !decodeJSON(w, r, &in) {
		return
	}
	item, err := h.svc.CreateProduct(r.Context(), in)
	if err != nil {
		handleCatalogError(w, "tambah barang", err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *CatalogHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "ID barang tidak valid.")
		return
	}
	var in model.UpdateProductInput
	if !decodeJSON(w, r, &in) {
		return
	}
	item, err := h.svc.UpdateProduct(r.Context(), id, in)
	if err != nil {
		handleCatalogError(w, "ubah barang", err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (h *CatalogHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request", "ID barang tidak valid.")
		return
	}
	if err := h.svc.DeleteProduct(r.Context(), id); err != nil {
		handleCatalogError(w, "hapus barang", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func handleCatalogError(w http.ResponseWriter, action string, err error) {
	var ve *model.ValidationError
	switch {
	case errors.Is(err, model.ErrCategoryNotFound):
		writeError(w, http.StatusNotFound, "category_not_found", "Kategori tidak ditemukan.")
	case errors.Is(err, model.ErrCategoryNameTaken):
		writeError(w, http.StatusConflict, "category_name_taken", "Nama kategori sudah dipakai.")
	case errors.Is(err, model.ErrCategoryInUse):
		writeError(w, http.StatusConflict, "category_in_use", "Kategori tidak bisa dihapus karena masih digunakan oleh barang.")
	case errors.Is(err, model.ErrProductNotFound):
		writeError(w, http.StatusNotFound, "product_not_found", "Barang tidak ditemukan.")
	case errors.Is(err, model.ErrProductSKUTaken):
		writeError(w, http.StatusConflict, "product_sku_taken", "SKU barang sudah terdaftar.")
	case errors.As(err, &ve):
		writeError(w, http.StatusUnprocessableEntity, "validation_error", ve.Message)
	default:
		log.Printf("%s gagal: %v", action, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
	}
}
