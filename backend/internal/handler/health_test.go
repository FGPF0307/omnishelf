package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakePinger adalah database palsu untuk tes: hasil Ping ditentukan oleh field err.
type fakePinger struct{ err error }

func (f fakePinger) Ping(ctx context.Context) error { return f.err }

// Tes: database sehat -> 200 dan database "ok".
func TestHealth_DatabaseSehat(t *testing.T) {
	h := NewHealthHandler(fakePinger{err: nil})
	rec := httptest.NewRecorder() // "penangkap" jawaban, tanpa server sungguhan
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, seharusnya 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"database":"ok"`) {
		t.Errorf("isi jawaban tidak memuat database ok: %s", rec.Body.String())
	}
}

// Tes: database mati -> 503 dan detail error tidak bocor ke klien.
func TestHealth_DatabaseMati(t *testing.T) {
	h := NewHealthHandler(fakePinger{err: errors.New("connection refused: password=rahasia")})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, seharusnya 503", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "rahasia") {
		t.Error("detail error bocor ke klien")
	}
}
