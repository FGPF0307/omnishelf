package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type fakeSetupService struct {
	initialized bool
	setupErr    error
}

func (f fakeSetupService) Status(ctx context.Context) (bool, error) {
	return f.initialized, nil
}

func (f fakeSetupService) Setup(ctx context.Context, in model.SetupInput) error {
	return f.setupErr
}

func postSetup(t *testing.T, svc SetupService, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/setup", strings.NewReader(body))
	NewSetupHandler(svc).Create(rec, req)
	return rec
}

func TestSetupStatus(t *testing.T) {
	rec := httptest.NewRecorder()
	NewSetupHandler(fakeSetupService{initialized: false}).Status(rec, httptest.NewRequest(http.MethodGet, "/api/setup/status", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, seharusnya 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"initialized":false`) {
		t.Errorf("isi = %s", rec.Body.String())
	}
}

func TestSetupCreate_Berhasil(t *testing.T) {
	rec := postSetup(t, fakeSetupService{}, `{"setup_token":"x"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, seharusnya 201", rec.Code)
	}
}

func TestSetupCreate_PemetaanError(t *testing.T) {
	tests := []struct {
		nama string
		err  error
		code int
		kode string
	}{
		{"token salah", model.ErrInvalidSetupToken, http.StatusForbidden, "invalid_setup_token"},
		{"sudah setup", model.ErrAlreadySetup, http.StatusConflict, "already_setup"},
		{"validasi", &model.ValidationError{Message: "Password minimal 8 karakter."}, http.StatusUnprocessableEntity, "validation_error"},
		{"error tak terduga", errors.New("koneksi db putus: password=rahasia"), http.StatusInternalServerError, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.nama, func(t *testing.T) {
			rec := postSetup(t, fakeSetupService{setupErr: tt.err}, `{}`)
			if rec.Code != tt.code {
				t.Errorf("status = %d, seharusnya %d", rec.Code, tt.code)
			}
			if !strings.Contains(rec.Body.String(), `"code":"`+tt.kode+`"`) {
				t.Errorf("kode error tidak cocok: %s", rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), "rahasia") {
				t.Error("detail error internal bocor ke klien")
			}
		})
	}
}

func TestSetupCreate_JSONRusak(t *testing.T) {
	rec := postSetup(t, fakeSetupService{}, `{bukan json`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, seharusnya 400", rec.Code)
	}
}

func TestSetupCreate_FieldAsingDitolak(t *testing.T) {
	rec := postSetup(t, fakeSetupService{}, `{"setup_token":"x","role":"admin"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, seharusnya 400", rec.Code)
	}
}
