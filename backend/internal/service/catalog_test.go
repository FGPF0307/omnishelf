package service

import (
	"context"
	"errors"
	"testing"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type fakeCatalogRepo struct{}

func (f *fakeCatalogRepo) ListCategories(ctx context.Context, onlyActiveProducts bool) ([]model.Category, error) {
	return nil, nil
}
func (f *fakeCatalogRepo) CreateCategory(ctx context.Context, name, slug string) (*model.Category, error) {
	return nil, nil
}
func (f *fakeCatalogRepo) UpdateCategory(ctx context.Context, id int64, name, slug string) (*model.Category, error) {
	return nil, nil
}
func (f *fakeCatalogRepo) DeleteCategory(ctx context.Context, id int64) error { return nil }
func (f *fakeCatalogRepo) ListProducts(ctx context.Context, filter model.ProductFilter) ([]model.Product, error) {
	return nil, nil
}
func (f *fakeCatalogRepo) FindProductByID(ctx context.Context, id int64, onlyActive bool) (*model.Product, error) {
	return nil, model.ErrProductNotFound
}
func (f *fakeCatalogRepo) CreateProduct(ctx context.Context, p model.CreateProductParams) (*model.Product, error) {
	return &model.Product{ID: 1, SKU: p.SKU, Name: p.Name}, nil
}
func (f *fakeCatalogRepo) UpdateProduct(ctx context.Context, id int64, p model.UpdateProductParams) (*model.Product, error) {
	return nil, nil
}
func (f *fakeCatalogRepo) DeleteProduct(ctx context.Context, id int64) error { return nil }

func TestCreateProduct_InputTidakValid(t *testing.T) {
	svc := NewCatalogService(&fakeCatalogRepo{})
	var ve *model.ValidationError

	cases := []struct {
		nama string
		in   model.CreateProductInput
	}{
		{"sku kosong", model.CreateProductInput{Name: "Barang", Price: 1000}},
		{"sku berspasi", model.CreateProductInput{SKU: "KAOS 01", Name: "Barang", Price: 1000}},
		{"nama kosong", model.CreateProductInput{SKU: "K-1", Price: 1000}},
		{"harga negatif", model.CreateProductInput{SKU: "K-1", Name: "Barang", Price: -1}},
		{"stok negatif", model.CreateProductInput{SKU: "K-1", Name: "Barang", Price: 1000, Stock: -5}},
		{"min_stock negatif", model.CreateProductInput{SKU: "K-1", Name: "Barang", Price: 1000, MinStock: -1}},
		{"image url tidak aman", model.CreateProductInput{SKU: "K-1", Name: "Barang", Price: 1000, ImageURL: "javascript:alert(1)"}},
	}

	for _, tc := range cases {
		t.Run(tc.nama, func(t *testing.T) {
			_, err := svc.CreateProduct(context.Background(), tc.in)
			if !errors.As(err, &ve) {
				t.Fatalf("seharusnya ValidationError, dapat: %v", err)
			}
		})
	}
}
