package token

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

var ErrInvalid = errors.New("token tidak valid")

type Manager struct {
	secret      []byte
	adminTTL    time.Duration
	customerTTL time.Duration
	now         func() time.Time
}

func NewManager(secret string) *Manager {
	return &Manager{
		secret:      []byte(secret),
		adminTTL:    4 * time.Hour,
		customerTTL: 7 * 24 * time.Hour,
		now:         time.Now,
	}
}

func (m *Manager) TTL(role string) time.Duration {
	if role == model.RoleAdmin {
		return m.adminTTL
	}
	return m.customerTTL
}

func (m *Manager) Issue(userID int64, role string) (string, time.Time, error) {
	now := m.now()
	expires := now.Add(m.TTL(role))

	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expires),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expires, nil
}

func (m *Manager) Parse(raw string) (int64, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(
		raw,
		claims,
		func(t *jwt.Token) (any, error) { return m.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(m.now),
	)
	if err != nil {
		return 0, ErrInvalid
	}

	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalid
	}
	return id, nil
}
