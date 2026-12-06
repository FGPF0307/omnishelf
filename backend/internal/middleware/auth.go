package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/FGPF0307/omnishelf/backend/internal/httpx"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type Authenticator interface {
	Authenticate(ctx context.Context, rawToken string) (*model.User, error)
}

type Auth struct {
	authn Authenticator
}

func NewAuth(authn Authenticator) *Auth {
	return &Auth{authn: authn}
}

type userKey struct{}

func ContextWithUser(ctx context.Context, u *model.User) context.Context {
	return context.WithValue(ctx, userKey{}, u)
}

func UserFromContext(ctx context.Context) (*model.User, bool) {
	u, ok := ctx.Value(userKey{}).(*model.User)
	return u, ok && u != nil
}

func unauthorized(w http.ResponseWriter) {
	httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu.")
}

func (a *Auth) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(httpx.SessionCookie)
		if err != nil || cookie.Value == "" {
			unauthorized(w)
			return
		}

		user, err := a.authn.Authenticate(r.Context(), cookie.Value)
		if errors.Is(err, model.ErrUnauthenticated) {
			unauthorized(w)
			return
		}
		if err != nil {
			log.Printf("gagal memeriksa sesi: %v", err)
			httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
			return
		}

		next.ServeHTTP(w, r.WithContext(ContextWithUser(r.Context(), user)))
	})
}

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, role := range roles {
		allowed[role] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := UserFromContext(r.Context())
			if !ok {
				unauthorized(w)
				return
			}
			if !allowed[user.Role] {
				httpx.WriteError(w, http.StatusForbidden, "forbidden", "Anda tidak punya akses ke halaman ini.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
