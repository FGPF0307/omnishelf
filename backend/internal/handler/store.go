package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"path/filepath"

	"github.com/go-chi/chi/v5"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type StoreService interface {
	Get(ctx context.Context) (*model.StoreProfile, error)
	Update(ctx context.Context, in model.UpdateStoreInput) (*model.StoreProfile, error)
	UpdateQRISPath(ctx context.Context, path string) (*model.StoreProfile, error)
}

// StoreHandler menangani endpoint profil toko publik, pengaturan admin, dan unggah QRIS.
type StoreHandler struct {
	svc       StoreService
	uploadDir string
}

func NewStoreHandler(svc StoreService, uploadDir string) *StoreHandler {
	return &StoreHandler{svc: svc, uploadDir: uploadDir}
}

func (h *StoreHandler) Get(w http.ResponseWriter, r *http.Request) {
	store, err := h.svc.Get(r.Context())
	if err != nil {
		handleStoreError(w, "ambil profil toko", err)
		return
	}
	writeJSON(w, http.StatusOK, store)
}

func (h *StoreHandler) Update(w http.ResponseWriter, r *http.Request) {
	var in model.UpdateStoreInput
	if !decodeJSON(w, r, &in) {
		return
	}

	store, err := h.svc.Update(r.Context(), in)
	if err != nil {
		handleStoreError(w, "perbarui profil toko", err)
		return
	}
	writeJSON(w, http.StatusOK, store)
}

func (h *StoreHandler) UploadQRIS(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+1024)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Format unggahan QRIS tidak valid atau melebihi 5 MB.")
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "File gambar QRIS wajib dipilih.")
		return
	}
	defer file.Close()

	saved, err := saveUploadedImage(h.uploadDir, "qris", file, hdr)
	if err != nil {
		handleStoreError(w, "unggah QRIS", err)
		return
	}

	publicPath := "/api/uploads/" + saved.RelPath
	store, err := h.svc.UpdateQRISPath(r.Context(), publicPath)
	if err != nil {
		handleStoreError(w, "simpan path QRIS", err)
		return
	}
	writeJSON(w, http.StatusOK, store)
}

func (h *StoreHandler) ServeQRIS(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(chi.URLParam(r, "filename"))
	if name == "" || name == "." || name == ".." {
		writeError(w, http.StatusBadRequest, "bad_request", "Nama file tidak valid.")
		return
	}
	serveSafeFile(w, r, h.uploadDir, "qris/"+name)
}

func handleStoreError(w http.ResponseWriter, action string, err error) {
	var ve *model.ValidationError
	switch {
	case errors.Is(err, model.ErrNotSetup):
		writeError(w, http.StatusConflict, "not_setup", "Toko belum di-setup.")
	case errors.As(err, &ve):
		writeError(w, http.StatusUnprocessableEntity, "validation_error", ve.Message)
	default:
		log.Printf("%s gagal: %v", action, err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
	}
}
