package token

import (
	"testing"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

const rahasia = "kunci-rahasia-untuk-tes-minimal-32-karakter"

func TestParse_DiubahDitolak(t *testing.T) {
	m := NewManager(rahasia)
	raw, _, _ := m.Issue(1, model.RoleCustomer)

	diubah := raw[:len(raw)-2] + "xx"
	if _, err := m.Parse(diubah); err == nil {
		t.Fatal("token yang diubah seharusnya ditolak")
	}
}
