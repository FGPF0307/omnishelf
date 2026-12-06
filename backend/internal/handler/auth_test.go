package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/FGPF0307/omnishelf/backend/internal/httpx"
	"github.com/FGPF0307/omnishelf/backend/internal/middleware"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
	"github.com/FGPF0307/omnishelf/backend/internal/ratelimit"
)

type fakeAuthService struct {
	registerUser *model.User
	registerErr  error
	loginErr     error
	loginCalls   int
}

func (f *fakeAuthService) Register(ctx context.Context, in model.RegisterInput) (*model.User, error) {
	return f.registerUser, f.registerErr
}

func (f *fakeAuthService) Login(ctx context.Context, in model.LoginInput) (*model.LoginResult, error) {
	f.loginCalls++
	if f.loginErr != nil {
		return nil, f.loginErr
	}
	return &model.LoginResult{
		User:      &model.User{ID: 1, Role: model.RoleCustomer, Name: "Budi", Email: "budi@example.com", PasswordHash: "rahasia-hash"},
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

func TestLogin_CookieAman(t *testing.T) {
	h := NewAuthHandler(&fakeAuthService{}, ratelimit.NewLoginLimiter(5, time.Minute), false)
	rec := kirim(h.Login, "/api/auth/login", `{"email":"budi@example.com","password":"x"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, seharusnya 200", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != httpx.SessionCookie {
		t.Fatalf("cookie sesi tidak dikirim: %v", cookies)
	}
	c := cookies[0]
	if !c.HttpOnly {
		t.Error("cookie harus HttpOnly")
	}
	if c.SameSite != http.SameSiteLaxMode {
		t.Error("cookie harus SameSite=Lax")
	}
	if c.Secure {
		t.Error("cookie tidak boleh Secure di mode development")
	}
	if strings.Contains(rec.Body.String(), "rahasia-hash") || strings.Contains(rec.Body.String(), "password") {
		t.Errorf("jawaban membocorkan data rahasia: %s", rec.Body.String())
	}
}

func TestLogin_CookieSecureDiProduction(t *testing.T) {
	h := NewAuthHandler(&fakeAuthService{}, ratelimit.NewLoginLimiter(5, time.Minute), true)
	rec := kirim(h.Login, "/api/auth/login", `{"email":"a@b.com","password":"x"}`)

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure {
		t.Fatal("cookie harus Secure di mode production")
	}
}

func TestLogin_Gagal401(t *testing.T) {
	h := NewAuthHandler(&fakeAuthService{loginErr: model.ErrInvalidCredentials}, ratelimit.NewLoginLimiter(5, time.Minute), false)
	rec := kirim(h.Login, "/api/auth/login", `{"email":"a@b.com","password":"salah"}`)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, seharusnya 401", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Email atau password salah.") {
		t.Errorf("pesan tidak sesuai: %s", rec.Body.String())
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Error("tidak boleh ada cookie saat login gagal")
	}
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

func TestLogin_PembatasanPerEmail(t *testing.T) {
	svc := &fakeAuthService{loginErr: model.ErrInvalidCredentials}
	h := NewAuthHandler(svc, ratelimit.NewLoginLimiter(5, 15*time.Minute), false)

	for i := 0; i < 5; i++ {
		kirim(h.Login, "/api/auth/login", `{"email":"korban@example.com","password":"salah"}`)
	}
	rec := kirim(h.Login, "/api/auth/login", `{"email":"orang-lain@example.com","password":"salah"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("email lain status = %d, seharusnya 401 (tidak ikut diblokir)", rec.Code)
	}
}

func TestLogin_BerhasilMenghapusCatatanGagal(t *testing.T) {
	svc := &fakeAuthService{loginErr: model.ErrInvalidCredentials}
	h := NewAuthHandler(svc, ratelimit.NewLoginLimiter(5, 15*time.Minute), false)
	body := `{"email":"budi@example.com","password":"x"}`

	for i := 0; i < 4; i++ {
		kirim(h.Login, "/api/auth/login", body)
	}
	svc.loginErr = nil
	if rec := kirim(h.Login, "/api/auth/login", body); rec.Code != http.StatusOK {
		t.Fatalf("login benar status = %d, seharusnya 200", rec.Code)
	}

	svc.loginErr = model.ErrInvalidCredentials
	for i := 0; i < 4; i++ {
		if rec := kirim(h.Login, "/api/auth/login", body); rec.Code != http.StatusUnauthorized {
			t.Fatalf("setelah reset, percobaan %d status = %d, seharusnya 401", i+1, rec.Code)
		}
	}
}

func TestLogout_MenghapusCookie(t *testing.T) {
	h := NewAuthHandler(&fakeAuthService{}, ratelimit.NewLoginLimiter(5, time.Minute), false)
	rec := httptest.NewRecorder()
	h.Logout(rec, httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, seharusnya 204", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].MaxAge >= 0 || cookies[0].Value != "" {
		t.Errorf("cookie tidak dihapus dengan benar: %v", cookies)
	}
}

func TestRegister_PemetaanError(t *testing.T) {
	tests := []struct {
		nama string
		svc  *fakeAuthService
		code int
		kode string
	}{
		{"berhasil", &fakeAuthService{registerUser: &model.User{ID: 1, Role: model.RoleCustomer, PasswordHash: "rahasia-hash"}}, http.StatusCreated, ""},
		{"email kembar", &fakeAuthService{registerErr: model.ErrEmailTaken}, http.StatusConflict, "email_taken"},
		{"belum setup", &fakeAuthService{registerErr: model.ErrNotSetup}, http.StatusConflict, "not_setup"},
		{"validasi", &fakeAuthService{registerErr: &model.ValidationError{Message: "Password minimal 8 karakter."}}, http.StatusUnprocessableEntity, "validation_error"},
	}
	for _, tt := range tests {
		t.Run(tt.nama, func(t *testing.T) {
			h := NewAuthHandler(tt.svc, ratelimit.NewLoginLimiter(5, time.Minute), false)
			rec := kirim(h.Register, "/api/auth/register", `{"name":"Budi"}`)

			if rec.Code != tt.code {
				t.Errorf("status = %d, seharusnya %d", rec.Code, tt.code)
			}
			if tt.kode != "" && !strings.Contains(rec.Body.String(), `"code":"`+tt.kode+`"`) {
				t.Errorf("kode error tidak cocok: %s", rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), "rahasia-hash") {
				t.Error("hash password bocor ke klien")
			}
		})
	}
}

func TestRegister_FieldPeranDitolak(t *testing.T) {
	h := NewAuthHandler(&fakeAuthService{}, ratelimit.NewLoginLimiter(5, time.Minute), false)
	rec := kirim(h.Register, "/api/auth/register", `{"name":"Budi","email":"b@x.com","phone":"0812345678","password":"password123","role":"admin"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, seharusnya 400 (field role tidak boleh dikirim pendaftar)", rec.Code)
	}
}

func TestMe(t *testing.T) {
	h := NewAuthHandler(&fakeAuthService{}, ratelimit.NewLoginLimiter(5, time.Minute), false)

	rec := httptest.NewRecorder()
	h.Me(rec, httptest.NewRequest(http.MethodGet, "/api/auth/me", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("tanpa pengguna: status = %d, seharusnya 401", rec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	req = req.WithContext(middleware.ContextWithUser(req.Context(), &model.User{ID: 3, Role: model.RoleAdmin, Name: "Admin"}))
	rec = httptest.NewRecorder()
	h.Me(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"role":"admin"`) {
		t.Errorf("dengan pengguna: status = %d, isi = %s", rec.Code, rec.Body.String())
	}
}
