package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
	"github.com/FGPF0307/omnishelf/backend/internal/testutil"
)

func paramsPelanggan(email string) model.CreateUserParams {
	return model.CreateUserParams{
		Role: model.RoleCustomer, Name: "Budi", Email: email,
		Phone: "+6281234567890", PasswordHash: "hash-palsu",
	}
}

func TestUser_BuatDanCari(t *testing.T) {
	pool := testutil.NewPool(t)
	repo := NewUserRepository(pool)
	ctx := context.Background()

	dibuat, err := repo.CreateUser(ctx, paramsPelanggan("budi@example.com"))
	if err != nil {
		t.Fatalf("CreateUser gagal: %v", err)
	}
	if dibuat.ID == 0 || !dibuat.IsActive || dibuat.Role != model.RoleCustomer {
		t.Errorf("hasil tidak sesuai: %+v", dibuat)
	}

	byEmail, err := repo.FindByEmail(ctx, "BUDI@Example.com")
	if err != nil || byEmail.ID != dibuat.ID {
		t.Errorf("FindByEmail tanpa peduli huruf = (%v, %v)", byEmail, err)
	}
	byID, err := repo.FindByID(ctx, dibuat.ID)
	if err != nil || byID.Email != "budi@example.com" {
		t.Errorf("FindByID = (%v, %v)", byID, err)
	}

	if _, err := repo.FindByEmail(ctx, "tidakada@example.com"); !errors.Is(err, model.ErrUserNotFound) {
		t.Errorf("email tidak ada: error = %v, seharusnya ErrUserNotFound", err)
	}
	if _, err := repo.FindByID(ctx, 999999); !errors.Is(err, model.ErrUserNotFound) {
		t.Errorf("ID tidak ada: error = %v, seharusnya ErrUserNotFound", err)
	}
}

func TestUser_EmailKembarTanpaPedulihHuruf(t *testing.T) {
	pool := testutil.NewPool(t)
	repo := NewUserRepository(pool)
	ctx := context.Background()

	if _, err := repo.CreateUser(ctx, paramsPelanggan("budi@example.com")); err != nil {
		t.Fatal(err)
	}
	_, err := repo.CreateUser(ctx, paramsPelanggan("BUDI@example.com"))
	if !errors.Is(err, model.ErrEmailTaken) {
		t.Fatalf("error = %v, seharusnya ErrEmailTaken", err)
	}
}

func TestUser_TouchLastLogin(t *testing.T) {
	pool := testutil.NewPool(t)
	repo := NewUserRepository(pool)
	ctx := context.Background()

	u, _ := repo.CreateUser(ctx, paramsPelanggan("budi@example.com"))
	if u.LastLoginAt != nil {
		t.Fatal("pengguna baru seharusnya belum punya last_login_at")
	}
	if err := repo.TouchLastLogin(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	u2, _ := repo.FindByID(ctx, u.ID)
	if u2.LastLoginAt == nil {
		t.Error("last_login_at seharusnya terisi")
	}
}
