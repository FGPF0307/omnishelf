package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
	"github.com/FGPF0307/omnishelf/backend/internal/ratelimit"
)

type fakeAuthService struct {
	loginErr   error
	loginCalls int
}

func (f *fakeAuthService) Register(ctx context.Context, in model.RegisterInput) (*model.User, error) {
	return nil, nil
}

func (f *fakeAuthService) Login(ctx context.Context, in model.LoginInput) (*model.LoginResult, error) {
	f.loginCalls++
	if f.loginErr != nil {
		return nil, f.loginErr
	}
	return &model.LoginResult{
		User:      &model.User{ID: 1, Role: model.RoleCustomer, Name: "Budi", Email: "budi@example.com"},
		Token:     "token-palsu",
		ExpiresAt: time.Now().Add(time.Hour),
	}, nil
}

func kirim(h http.HandlerFunc, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.RemoteAddr = "10.0.0.1:5555"
	h(rec, req)
	return rec
}

func TestLogin_DibatasiSetelahLimaKaliGagal(t *testing.T) {
	svc := &fakeAuthService{loginErr: model.ErrInvalidCredentials}
	h := NewAuthHandler(svc, ratelimit.NewLoginLimiter(5, 15*time.Minute), false)
	body := `{"email":"korban@example.com","password":"salah"}`

	for i := 1; i <= 5; i++ {
		if rec := kirim(h.Login, "/api/auth/login", body); rec.Code != http.StatusUnauthorized {
			t.Fatalf("percobaan %d: status = %d, seharusnya 401", i, rec.Code)
		}
	}

	svc.loginErr = nil
	rec := kirim(h.Login, "/api/auth/login", body)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("percobaan ke-6: status = %d, seharusnya 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("header Retry-After tidak ada")
	}
	if svc.loginCalls != 5 {
		t.Errorf("service dipanggil %d kali, seharusnya 5 (percobaan ke-6 harus diblokir sebelum dicek)", svc.loginCalls)
	}
}

func TestRegister_FieldPeranDitolak(t *testing.T) {
	h := NewAuthHandler(&fakeAuthService{}, ratelimit.NewLoginLimiter(5, time.Minute), false)
	rec := kirim(h.Register, "/api/auth/register", `{"name":"Budi","email":"b@x.com","phone":"0812345678","password":"password123","role":"admin"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, seharusnya 400 (field role tidak boleh dikirim pendaftar)", rec.Code)
	}
}
