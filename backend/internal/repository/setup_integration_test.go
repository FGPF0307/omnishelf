package repository

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
	"github.com/FGPF0307/omnishelf/backend/internal/testutil"
)

func contohParams(i int) model.SetupParams {
	return model.SetupParams{
		StoreName:         "Toko Tes",
		AdminName:         fmt.Sprintf("Admin %d", i),
		AdminEmail:        fmt.Sprintf("admin%d@example.com", i),
		AdminPasswordHash: "hash-palsu",
	}
}

func TestSetup_Serentak_HanyaSatuYangBerhasil(t *testing.T) {
	pool := testutil.NewPool(t)
	repo := NewSetupRepository(pool)
	ctx := context.Background()

	const jumlah = 8
	hasil := make([]error, jumlah)
	var wg sync.WaitGroup
	mulai := make(chan struct{})

	for i := 0; i < jumlah; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-mulai
			hasil[i] = repo.CreateStoreAndAdmin(ctx, contohParams(i))
		}(i)
	}
	close(mulai)
	wg.Wait()

	berhasil := 0
	for _, err := range hasil {
		switch err {
		case nil:
			berhasil++
		case model.ErrAlreadySetup:
		default:
			t.Errorf("error tak terduga: %v", err)
		}
	}
	if berhasil != 1 {
		t.Fatalf("yang berhasil = %d, seharusnya tepat 1", berhasil)
	}

	var admin, toko int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE role = 'admin'`).Scan(&admin)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM store_settings`).Scan(&toko)
	if admin != 1 || toko != 1 {
		t.Errorf("jumlah admin = %d, jumlah toko = %d, keduanya seharusnya 1", admin, toko)
	}

	done, err := repo.IsInitialized(ctx)
	if err != nil || !done {
		t.Errorf("IsInitialized = (%v, %v), seharusnya (true, nil)", done, err)
	}
}

func TestSetup_SetelahSelesai_DitolakLagi(t *testing.T) {
	pool := testutil.NewPool(t)
	repo := NewSetupRepository(pool)
	ctx := context.Background()

	done, err := repo.IsInitialized(ctx)
	if err != nil || done {
		t.Fatalf("sebelum setup: IsInitialized = (%v, %v), seharusnya (false, nil)", done, err)
	}
	if err := repo.CreateStoreAndAdmin(ctx, contohParams(1)); err != nil {
		t.Fatalf("setup pertama gagal: %v", err)
	}
	if err := repo.CreateStoreAndAdmin(ctx, contohParams(2)); err != model.ErrAlreadySetup {
		t.Fatalf("setup kedua = %v, seharusnya ErrAlreadySetup", err)
	}
}
