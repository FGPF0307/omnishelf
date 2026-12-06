package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
	"github.com/FGPF0307/omnishelf/backend/internal/token"
)

type fakeUsers struct {
	byEmail map[string]*model.User
	nextID  int64
	touched []int64
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{byEmail: map[string]*model.User{}, nextID: 1}
}

func (f *fakeUsers) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	if u, ok := f.byEmail[email]; ok {
		return u, nil
	}
	return nil, model.ErrUserNotFound
}

func (f *fakeUsers) FindByID(ctx context.Context, id int64) (*model.User, error) {
	for _, u := range f.byEmail {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, model.ErrUserNotFound
}

func (f *fakeUsers) CreateUser(ctx context.Context, p model.CreateUserParams) (*model.User, error) {
	if _, ok := f.byEmail[p.Email]; ok {
		return nil, model.ErrEmailTaken
	}
	u := &model.User{
		ID: f.nextID, Role: p.Role, Name: p.Name, Email: p.Email,
		Phone: p.Phone, PasswordHash: p.PasswordHash, IsActive: true,
	}
	f.nextID++
	f.byEmail[p.Email] = u
	return u, nil
}

func (f *fakeUsers) TouchLastLogin(ctx context.Context, id int64) error {
	f.touched = append(f.touched, id)
	return nil
}

type fakeSetupChecker struct{ done bool }

func (f fakeSetupChecker) IsInitialized(ctx context.Context) (bool, error) { return f.done, nil }

func newAuthTes(t *testing.T, setupSelesai bool) (*AuthService, *fakeUsers) {
	t.Helper()
	users := newFakeUsers()
	svc, err := NewAuthService(users, fakeSetupChecker{done: setupSelesai}, token.NewManager(strings.Repeat("k", 40)))
	if err != nil {
		t.Fatal(err)
	}
	return svc, users
}

func tambahUser(t *testing.T, users *fakeUsers, email, password, role string, aktif bool) *model.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := users.CreateUser(context.Background(), model.CreateUserParams{
		Role: role, Name: "Tes", Email: email, Phone: "+6281234567890", PasswordHash: string(hash),
	})
	u.IsActive = aktif
	return u
}

func inputDaftar() model.RegisterInput {
	return model.RegisterInput{
		Name: "Budi", Email: "Budi@Example.com", Phone: "081234567890", Password: "password-aman-123",
	}
}

func TestRegister_Berhasil(t *testing.T) {
	svc, _ := newAuthTes(t, true)
	in := inputDaftar()

	user, err := svc.Register(context.Background(), in)
	if err != nil {
		t.Fatalf("Register gagal: %v", err)
	}
	if user.Role != model.RoleCustomer {
		t.Errorf("peran = %q, seharusnya customer", user.Role)
	}
	if user.Email != "budi@example.com" {
		t.Errorf("email = %q, seharusnya huruf kecil", user.Email)
	}
	if user.Phone != "+6281234567890" {
		t.Errorf("telepon = %q, seharusnya +6281234567890", user.Phone)
	}
	if user.PasswordHash == in.Password {
		t.Fatal("password tersimpan tanpa di-hash")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		t.Errorf("hash tidak cocok: %v", err)
	}
}

func TestRegister_PeranSelaluCustomer(t *testing.T) {
	svc, _ := newAuthTes(t, true)

	user, err := svc.Register(context.Background(), inputDaftar())
	if err != nil {
		t.Fatal(err)
	}
	if user.Role == model.RoleAdmin {
		t.Fatal("pendaftaran tidak boleh menghasilkan admin")
	}
}

func TestRegister_TokoBelumSetup(t *testing.T) {
	svc, users := newAuthTes(t, false)

	_, err := svc.Register(context.Background(), inputDaftar())
	if !errors.Is(err, model.ErrNotSetup) {
		t.Fatalf("error = %v, seharusnya ErrNotSetup", err)
	}
	if len(users.byEmail) != 0 {
		t.Error("tidak boleh ada pengguna dibuat sebelum setup")
	}
}

func TestRegister_EmailKembar(t *testing.T) {
	svc, _ := newAuthTes(t, true)
	if _, err := svc.Register(context.Background(), inputDaftar()); err != nil {
		t.Fatal(err)
	}

	_, err := svc.Register(context.Background(), inputDaftar())
	if !errors.Is(err, model.ErrEmailTaken) {
		t.Fatalf("error = %v, seharusnya ErrEmailTaken", err)
	}
}

func TestRegister_InputTidakValid(t *testing.T) {
	tests := []struct {
		nama  string
		ubah  func(in *model.RegisterInput)
		pesan string
	}{
		{"nama kosong", func(in *model.RegisterInput) { in.Name = " " }, "Nama"},
		{"email salah", func(in *model.RegisterInput) { in.Email = "bukan-email" }, "email"},
		{"telepon kosong", func(in *model.RegisterInput) { in.Phone = "" }, "telepon"},
		{"telepon salah", func(in *model.RegisterInput) { in.Phone = "12345" }, "telepon"},
		{"password pendek", func(in *model.RegisterInput) { in.Password = "pendek" }, "minimal 8"},
		{"password kepanjangan", func(in *model.RegisterInput) { in.Password = strings.Repeat("a", 73) }, "maksimal 72"},
	}
	for _, tt := range tests {
		t.Run(tt.nama, func(t *testing.T) {
			svc, users := newAuthTes(t, true)
			in := inputDaftar()
			tt.ubah(&in)

			_, err := svc.Register(context.Background(), in)

			var ve *model.ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("error = %v, seharusnya ValidationError", err)
			}
			if !strings.Contains(ve.Message, tt.pesan) {
				t.Errorf("pesan = %q, seharusnya memuat %q", ve.Message, tt.pesan)
			}
			if len(users.byEmail) != 0 {
				t.Error("tidak boleh membuat pengguna saat input tidak valid")
			}
		})
	}
}

func TestLogin_Berhasil(t *testing.T) {
	svc, users := newAuthTes(t, true)
	u := tambahUser(t, users, "budi@example.com", "password-aman-123", model.RoleCustomer, true)

	res, err := svc.Login(context.Background(), model.LoginInput{Email: "Budi@Example.com", Password: "password-aman-123"})
	if err != nil {
		t.Fatalf("Login gagal: %v", err)
	}
	if res.User.ID != u.ID || res.Token == "" {
		t.Errorf("hasil login tidak lengkap: %+v", res)
	}
	if len(users.touched) != 1 || users.touched[0] != u.ID {
		t.Errorf("last_login_at tidak dicatat: %v", users.touched)
	}

	dikenali, err := svc.Authenticate(context.Background(), res.Token)
	if err != nil || dikenali.ID != u.ID {
		t.Errorf("Authenticate = (%v, %v), seharusnya pengguna ID %d", dikenali, err, u.ID)
	}
}

func TestLogin_SemuaKegagalanSamaPesannya(t *testing.T) {
	svc, users := newAuthTes(t, true)
	tambahUser(t, users, "aktif@example.com", "password-benar-1", model.RoleCustomer, true)
	tambahUser(t, users, "mati@example.com", "password-benar-1", model.RoleCustomer, false)

	tests := []struct{ nama, email, password string }{
		{"password salah", "aktif@example.com", "password-salah"},
		{"email tidak ada", "tidakada@example.com", "password-benar-1"},
		{"email tidak valid", "ngawur", "password-benar-1"},
		{"akun nonaktif", "mati@example.com", "password-benar-1"},
	}
	for _, tt := range tests {
		t.Run(tt.nama, func(t *testing.T) {
			res, err := svc.Login(context.Background(), model.LoginInput{Email: tt.email, Password: tt.password})
			if !errors.Is(err, model.ErrInvalidCredentials) {
				t.Fatalf("error = %v, seharusnya ErrInvalidCredentials", err)
			}
			if res != nil {
				t.Error("tidak boleh ada hasil login saat gagal")
			}
		})
	}
}

func TestAuthenticate_Ditolak(t *testing.T) {
	svc, users := newAuthTes(t, true)
	u := tambahUser(t, users, "budi@example.com", "password-aman-123", model.RoleCustomer, true)
	res, err := svc.Login(context.Background(), model.LoginInput{Email: "budi@example.com", Password: "password-aman-123"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Authenticate(context.Background(), "token-ngawur"); !errors.Is(err, model.ErrUnauthenticated) {
		t.Errorf("token ngawur: error = %v, seharusnya ErrUnauthenticated", err)
	}

	u.IsActive = false
	if _, err := svc.Authenticate(context.Background(), res.Token); !errors.Is(err, model.ErrUnauthenticated) {
		t.Errorf("akun dinonaktifkan: error = %v, seharusnya ErrUnauthenticated", err)
	}
}
