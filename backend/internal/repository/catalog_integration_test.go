package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
	"github.com/FGPF0307/omnishelf/backend/internal/testutil"
)

func TestCatalogRepository_KategoriDanProduk(t *testing.T) {
	pool := testutil.NewPool(t)
	repo := NewCatalogRepository(pool)
	ctx := context.Background()

	cat, err := repo.CreateCategory(ctx, "Pakaian", "pakaian")
	if err != nil {
		t.Fatalf("CreateCategory gagal: %v", err)
	}

	_, err = repo.CreateCategory(ctx, "pakaian", "pakaian")
	if !errors.Is(err, model.ErrCategoryNameTaken) {
		t.Fatalf("kategori kembar beda huruf seharusnya ErrCategoryNameTaken, dapat %v", err)
	}

	prod, err := repo.CreateProduct(ctx, model.CreateProductParams{
		CategoryID:  &cat.ID,
		SKU:         "KAOS-01",
		Name:        "Kaos Polos",
		Description: "Katun 30s",
		Price:       65000,
		Stock:       12,
		MinStock:    5,
		IsActive:    true,
	})
	if err != nil {
		t.Fatalf("CreateProduct gagal: %v", err)
	}
	if prod.CategoryName != "Pakaian" || prod.AvailableStock != 12 {
		t.Errorf("hasil produk tidak sesuai: %+v", prod)
	}

	// Kategori yang masih dipakai produk tidak boleh terhapus.
	err = repo.DeleteCategory(ctx, cat.ID)
	if !errors.Is(err, model.ErrCategoryInUse) {
		t.Fatalf("DeleteCategory terpakai seharusnya ErrCategoryInUse, dapat %v", err)
	}

	// SKU duplikat (case-insensitive) ditolak.
	_, err = repo.CreateProduct(ctx, model.CreateProductParams{
		SKU:      "kaos-01",
		Name:     "Duplikat",
		Price:    10000,
		IsActive: true,
	})
	if !errors.Is(err, model.ErrProductSKUTaken) {
		t.Fatalf("SKU kembar seharusnya ErrProductSKUTaken, dapat %v", err)
	}

	// Filter low_stock dan query pencarian.
	onlyActive := true
	items, err := repo.ListProducts(ctx, model.ProductFilter{Query: "kaos", OnlyActive: &onlyActive})
	if err != nil || len(items) != 1 {
		t.Fatalf("ListProducts query=kaos: len=%d err=%v", len(items), err)
	}

	lowItems, err := repo.ListProducts(ctx, model.ProductFilter{LowStock: true})
	if err != nil || len(lowItems) != 0 {
		t.Fatalf("ListProducts low_stock seharusnya kosong (12 > 5): len=%d err=%v", len(lowItems), err)
	}

	// Update detail produk non-stok.
	updated, err := repo.UpdateProduct(ctx, prod.ID, model.UpdateProductParams{
		CategoryID: &cat.ID,
		SKU:        "KAOS-01",
		Name:       "Kaos Polos Premium",
		Price:      75000,
		MinStock:   15,
		IsActive:   false,
	})
	if err != nil {
		t.Fatalf("UpdateProduct gagal: %v", err)
	}
	if updated.Name != "Kaos Polos Premium" || updated.Stock != 12 || updated.IsActive {
		t.Errorf("UpdateProduct mengubah stok atau field tidak sesuai: %+v", updated)
	}

	// Produk nonaktif tidak muncul untuk query publik.
	_, err = repo.FindProductByID(ctx, prod.ID, true)
	if !errors.Is(err, model.ErrProductNotFound) {
		t.Fatalf("produk nonaktif seharusnya tidak ditemukan di query publik: %v", err)
	}
}
