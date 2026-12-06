package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type SetupService interface {
	Status(ctx context.Context) (bool, error)
	Setup(ctx context.Context, in model.SetupInput) error
}

type SetupHandler struct {
	svc SetupService
}

func NewSetupHandler(svc SetupService) *SetupHandler {
	return &SetupHandler{svc: svc}
}

func (h *SetupHandler) Status(w http.ResponseWriter, r *http.Request) {
	done, err := h.svc.Status(r.Context())
	if err != nil {
		log.Printf("cek status setup gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"initialized": done})
}

func (h *SetupHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var in model.SetupInput
	if err := dec.Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Format data tidak valid.")
		return
	}

	err := h.svc.Setup(r.Context(), in)

	var ve *model.ValidationError
	switch {
	case err == nil:
		writeJSON(w, http.StatusCreated, map[string]bool{"initialized": true})
	case errors.Is(err, model.ErrAlreadySetup):
		writeError(w, http.StatusConflict, "already_setup", "Toko sudah di-setup.")
	case errors.Is(err, model.ErrInvalidSetupToken):
		writeError(w, http.StatusForbidden, "invalid_setup_token", "Token setup salah.")
	case errors.As(err, &ve):
		writeError(w, http.StatusUnprocessableEntity, "validation_error", ve.Message)
	default:
		log.Printf("setup gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
	}
}
