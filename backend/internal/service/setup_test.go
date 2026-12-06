package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type fakeSetupRepo struct {
	initialized bool
	createCalls int
	saved       model.SetupParams
}

func (f *fakeSetupRepo) IsInitialized(ctx context.Context) (bool, error) {
	return f.initialized, nil
}

func (f *fakeSetupRepo) CreateStoreAndAdmin(ctx context.Context, p model.SetupParams) error {
	f.createCalls++
	f.saved = p
	f.initialized = true
	return nil
}

func validInput() model.SetupInput {
	return model.SetupInput{
		Token: "token-benar",
		Store: model.StoreInput{Name: "Toko Maju"},
		Admin: model.AdminInput{
			Name:     "Farrel",
			Email:    "Admin@Example.com",
			Phone:    "081234567890",
			Password: "password-panjang-123",
		},
	}
}

func TestSetup_TokenSalahDitolak(t *testing.T) {
	repo := &fakeSetupRepo{}
	svc := NewSetupService(repo, "token-benar")

	in := validInput()
	in.Token = "token-salah"
	err := svc.Setup(context.Background(), in)

	if !errors.Is(err, model.ErrInvalidSetupToken) {
		t.Fatalf("error = %v, seharusnya ErrInvalidSetupToken", err)
	}
	if repo.createCalls != 0 {
		t.Error("data tidak boleh disimpan saat token salah")
	}
}

func TestSetup_TokenKosongDiServerDitolak(t *testing.T) {
	repo := &fakeSetupRepo{}
	svc := NewSetupService(repo, "")

	in := validInput()
	in.Token = ""
	err := svc.Setup(context.Background(), in)

	if !errors.Is(err, model.ErrInvalidSetupToken) {
		t.Fatalf("error = %v, seharusnya ErrInvalidSetupToken", err)
	}
}

func TestSetup_GandaDitolak(t *testing.T) {
	repo := &fakeSetupRepo{}
	svc := NewSetupService(repo, "token-benar")

	if err := svc.Setup(context.Background(), validInput()); err != nil {
		t.Fatalf("setup pertama gagal: %v", err)
	}
	err := svc.Setup(context.Background(), validInput())

	if !errors.Is(err, model.ErrAlreadySetup) {
		t.Fatalf("error = %v, seharusnya ErrAlreadySetup", err)
	}
	if repo.createCalls != 1 {
		t.Errorf("createCalls = %d, seharusnya 1", repo.createCalls)
	}
}

func TestSetup_PasswordDiHash(t *testing.T) {
	repo := &fakeSetupRepo{}
	svc := NewSetupService(repo, "token-benar")
	in := validInput()

	if err := svc.Setup(context.Background(), in); err != nil {
		t.Fatalf("setup gagal: %v", err)
	}

	hash := repo.saved.AdminPasswordHash
	if hash == in.Admin.Password || strings.Contains(hash, in.Admin.Password) {
		t.Fatal("password asli tersimpan tanpa di-hash")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Admin.Password)); err != nil {
		t.Errorf("hash tidak cocok dengan password asli: %v", err)
	}
}

func TestSetup_DataDirapikan(t *testing.T) {
	repo := &fakeSetupRepo{}
	svc := NewSetupService(repo, "token-benar")

	if err := svc.Setup(context.Background(), validInput()); err != nil {
		t.Fatalf("setup gagal: %v", err)
	}
	if repo.saved.AdminEmail != "admin@example.com" {
		t.Errorf("email = %q, seharusnya huruf kecil semua", repo.saved.AdminEmail)
	}
	if repo.saved.AdminPhone != "+6281234567890" {
		t.Errorf("telepon = %q, seharusnya +6281234567890", repo.saved.AdminPhone)
	}
}

func TestSetup_InputTidakValid(t *testing.T) {
	tests := []struct {
		nama  string
		ubah  func(in *model.SetupInput)
		pesan string
	}{
		{"nama toko kosong", func(in *model.SetupInput) { in.Store.Name = "  " }, "Nama toko"},
		{"nama admin kosong", func(in *model.SetupInput) { in.Admin.Name = "" }, "Nama admin"},
		{"email salah", func(in *model.SetupInput) { in.Admin.Email = "bukan-email" }, "email"},
		{"telepon salah", func(in *model.SetupInput) { in.Admin.Phone = "12345" }, "telepon"},
		{"password pendek", func(in *model.SetupInput) { in.Admin.Password = "pendek" }, "minimal 8"},
		{"password kepanjangan", func(in *model.SetupInput) { in.Admin.Password = strings.Repeat("a", 73) }, "maksimal 72"},
	}

	for _, tt := range tests {
		t.Run(tt.nama, func(t *testing.T) {
			repo := &fakeSetupRepo{}
			svc := NewSetupService(repo, "token-benar")
			in := validInput()
			tt.ubah(&in)

			err := svc.Setup(context.Background(), in)

			var ve *model.ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("error = %v, seharusnya ValidationError", err)
			}
			if !strings.Contains(ve.Message, tt.pesan) {
				t.Errorf("pesan = %q, seharusnya memuat %q", ve.Message, tt.pesan)
			}
			if repo.createCalls != 0 {
				t.Error("data tidak boleh disimpan saat input tidak valid")
			}
		})
	}
}

func TestSetup_TeleponAdminBolehKosong(t *testing.T) {
	repo := &fakeSetupRepo{}
	svc := NewSetupService(repo, "token-benar")
	in := validInput()
	in.Admin.Phone = ""

	if err := svc.Setup(context.Background(), in); err != nil {
		t.Fatalf("setup gagal: %v", err)
	}
	if repo.saved.AdminPhone != "" {
		t.Errorf("telepon = %q, seharusnya kosong", repo.saved.AdminPhone)
	}
}
