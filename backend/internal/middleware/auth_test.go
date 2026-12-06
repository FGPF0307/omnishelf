package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/FGPF0307/omnishelf/backend/internal/httpx"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type fakeAuthenticator struct {
	users map[string]*model.User
	err   error
}

func (f fakeAuthenticator) Authenticate(ctx context.Context, raw string) (*model.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	if u, ok := f.users[raw]; ok {
		return u, nil
	}
	return nil, model.ErrUnauthenticated
}

func rutePenjaga(authn Authenticator) http.Handler {
	a := NewAuth(authn)
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	return a.RequireAuth(RequireRole(model.RoleAdmin)(ok))
}

func panggil(h http.Handler, cookie string) int {
	req := httptest.NewRequest(http.MethodGet, "/api/admin/ping", nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: httpx.SessionCookie, Value: cookie})
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestRuteAdmin_HakAkses(t *testing.T) {
	authn := fakeAuthenticator{users: map[string]*model.User{
		"token-admin":     {ID: 1, Role: model.RoleAdmin, IsActive: true},
		"token-pelanggan": {ID: 2, Role: model.RoleCustomer, IsActive: true},
	}}
	h := rutePenjaga(authn)

	tests := []struct {
		nama   string
		cookie string
		want   int
	}{
		{"tanpa login", "", http.StatusUnauthorized},
		{"token tidak dikenal", "token-ngawur", http.StatusUnauthorized},
		{"pelanggan", "token-pelanggan", http.StatusForbidden},
		{"admin", "token-admin", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.nama, func(t *testing.T) {
			if got := panggil(h, tt.cookie); got != tt.want {
				t.Errorf("status = %d, seharusnya %d", got, tt.want)
			}
		})
	}
}

func TestRequireAuth_ErrorServerBukan401(t *testing.T) {
	h := rutePenjaga(fakeAuthenticator{err: errors.New("database putus")})
	if got := panggil(h, "apa-saja"); got != http.StatusInternalServerError {
		t.Errorf("status = %d, seharusnya 500", got)
	}
}

func TestRequireRole_TanpaPenggunaDiKonteks(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	h := RequireRole(model.RoleAdmin)(ok)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, seharusnya 401", rec.Code)
	}
}

func TestRequireAuth_PenggunaMasukKeKonteks(t *testing.T) {
	authn := fakeAuthenticator{users: map[string]*model.User{
		"t": {ID: 7, Role: model.RoleCustomer, IsActive: true},
	}}
	var dilihat *model.User
	h := NewAuth(authn).RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dilihat, _ = UserFromContext(r.Context())
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: httpx.SessionCookie, Value: "t"})
	h.ServeHTTP(httptest.NewRecorder(), req)

	if dilihat == nil || dilihat.ID != 7 {
		t.Errorf("pengguna di konteks = %+v, seharusnya ID 7", dilihat)
	}
}
