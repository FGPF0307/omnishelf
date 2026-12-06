package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/FGPF0307/omnishelf/backend/internal/httpx"
	"github.com/FGPF0307/omnishelf/backend/internal/middleware"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type AuthService interface {
	Register(ctx context.Context, in model.RegisterInput) (*model.User, error)
	Login(ctx context.Context, in model.LoginInput) (*model.LoginResult, error)
}

type LoginGuard interface {
	Blocked(key string) (time.Duration, bool)
	Fail(key string)
	Reset(key string)
}

type AuthHandler struct {
	svc          AuthService
	guard        LoginGuard
	secureCookie bool
}

func NewAuthHandler(svc AuthService, guard LoginGuard, secureCookie bool) *AuthHandler {
	return &AuthHandler{svc: svc, guard: guard, secureCookie: secureCookie}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Format data tidak valid.")
		return false
	}
	return true
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (h *AuthHandler) setSessionCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     httpx.SessionCookie,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var in model.RegisterInput
	if !decodeJSON(w, r, &in) {
		return
	}

	user, err := h.svc.Register(r.Context(), in)

	var ve *model.ValidationError
	switch {
	case err == nil:
		writeJSON(w, http.StatusCreated, user)
	case errors.Is(err, model.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email_taken", "Email sudah terdaftar.")
	case errors.Is(err, model.ErrNotSetup):
		writeError(w, http.StatusConflict, "not_setup", "Toko belum di-setup.")
	case errors.As(err, &ve):
		writeError(w, http.StatusUnprocessableEntity, "validation_error", ve.Message)
	default:
		log.Printf("register gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in model.LoginInput
	if !decodeJSON(w, r, &in) {
		return
	}

	key := clientIP(r) + "|" + strings.ToLower(strings.TrimSpace(in.Email))
	if wait, blocked := h.guard.Blocked(key); blocked {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		minutes := int(wait.Minutes()) + 1
		writeError(w, http.StatusTooManyRequests, "too_many_attempts",
			fmt.Sprintf("Terlalu banyak percobaan masuk. Coba lagi dalam %d menit.", minutes))
		return
	}

	res, err := h.svc.Login(r.Context(), in)
	switch {
	case err == nil:
		h.guard.Reset(key)
		maxAge := int(time.Until(res.ExpiresAt).Seconds())
		h.setSessionCookie(w, res.Token, maxAge)
		writeJSON(w, http.StatusOK, res.User)
	case errors.Is(err, model.ErrInvalidCredentials):
		h.guard.Fail(key)
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "Email atau password salah.")
	default:
		log.Printf("login gagal: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan di server.")
	}
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	h.setSessionCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Silakan masuk terlebih dahulu.")
		return
	}
	writeJSON(w, http.StatusOK, user)
}
