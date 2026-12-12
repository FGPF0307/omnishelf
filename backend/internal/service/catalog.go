package service

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type CatalogRepository interface {
	ListCategories(ctx context.Context, onlyActiveProducts bool) ([]model.Category, error)
	CreateCategory(ctx context.Context, name, slug string) (*model.Category, error)
	UpdateCategory(ctx context.Context, id int64, name, slug string) (*model.Category, error)
	DeleteCategory(ctx context.Context, id int64) error

	ListProducts(ctx context.Context, f model.ProductFilter) ([]model.Product, error)
	FindProductByID(ctx context.Context, id int64, onlyActive bool) (*model.Product, error)
	CreateProduct(ctx context.Context, p model.CreateProductParams) (*model.Product, error)
	UpdateProduct(ctx context.Context, id int64, p model.UpdateProductParams) (*model.Product, error)
	DeleteProduct(ctx context.Context, id int64) error
}

// CatalogService menerapkan aturan validasi kategori dan barang di gudang maupun katalog publik.
type CatalogService struct {
	repo CatalogRepository
}

func NewCatalogService(repo CatalogRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

func (s *CatalogService) ListCategories(ctx context.Context, onlyActiveProducts bool) ([]model.Category, error) {
	return s.repo.ListCategories(ctx, onlyActiveProducts)
}

func (s *CatalogService) CreateCategory(ctx context.Context, in model.CategoryInput) (*model.Category, error) {
	name, slug, err := validateCategory(in)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateCategory(ctx, name, slug)
}

func (s *CatalogService) UpdateCategory(ctx context.Context, id int64, in model.CategoryInput) (*model.Category, error) {
	if id <= 0 {
		return nil, model.ErrCategoryNotFound
	}
	name, slug, err := validateCategory(in)
	if err != nil {
		return nil, err
	}
	return s.repo.UpdateCategory(ctx, id, name, slug)
}

func (s *CatalogService) DeleteCategory(ctx context.Context, id int64) error {
	if id <= 0 {
		return model.ErrCategoryNotFound
	}
	return s.repo.DeleteCategory(ctx, id)
}

func (s *CatalogService) ListProducts(ctx context.Context, f model.ProductFilter) ([]model.Product, error) {
	return s.repo.ListProducts(ctx, f)
}

func (s *CatalogService) GetProduct(ctx context.Context, id int64, onlyActive bool) (*model.Product, error) {
	if id <= 0 {
		return nil, model.ErrProductNotFound
	}
	return s.repo.FindProductByID(ctx, id, onlyActive)
}

func (s *CatalogService) CreateProduct(ctx context.Context, in model.CreateProductInput) (*model.Product, error) {
	p, err := validateCreateProduct(in)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateProduct(ctx, p)
}

func (s *CatalogService) UpdateProduct(ctx context.Context, id int64, in model.UpdateProductInput) (*model.Product, error) {
	if id <= 0 {
		return nil, model.ErrProductNotFound
	}
	p, err := validateUpdateProduct(in)
	if err != nil {
		return nil, err
	}
	return s.repo.UpdateProduct(ctx, id, p)
}

func (s *CatalogService) DeleteProduct(ctx context.Context, id int64) error {
	if id <= 0 {
		return model.ErrProductNotFound
	}
	return s.repo.DeleteProduct(ctx, id)
}

func validateCategory(in model.CategoryInput) (string, string, error) {
	name := strings.TrimSpace(in.Name)
	count := utf8.RuneCountInString(name)
	if count < 2 {
		return "", "", &model.ValidationError{Message: "Nama kategori minimal 2 karakter."}
	}
	if count > 60 {
		return "", "", &model.ValidationError{Message: "Nama kategori maksimal 60 karakter."}
	}

	slug := makeSlug(name)
	if slug == "" {
		return "", "", &model.ValidationError{Message: "Nama kategori harus mengandung huruf atau angka."}
	}
	return name, slug, nil
}

func makeSlug(s string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		case unicode.IsSpace(r) || r == '-' || r == '_':
			if b.Len() > 0 && !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	return strings.TrimRight(b.String(), "-")
}

func validateCommonProduct(categoryID *int64, rawSKU, rawName, rawDesc string, price int64, minStock int, rawImageURL string) (
	sku, name, desc, imageURL string, err error,
) {
	if categoryID != nil && *categoryID <= 0 {
		return "", "", "", "", &model.ValidationError{Message: "Kategori tidak valid."}
	}

	sku = strings.ToUpper(strings.TrimSpace(rawSKU))
	if sku == "" {
		return "", "", "", "", &model.ValidationError{Message: "SKU wajib diisi."}
	}
	if utf8.RuneCountInString(sku) > 40 {
		return "", "", "", "", &model.ValidationError{Message: "SKU maksimal 40 karakter."}
	}
	for _, r := range sku {
		if !((r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.') {
			return "", "", "", "", &model.ValidationError{Message: "SKU hanya boleh berisi huruf, angka, '-', '_', atau '.' tanpa spasi."}
		}
	}

	name = strings.TrimSpace(rawName)
	if name == "" {
		return "", "", "", "", &model.ValidationError{Message: "Nama barang wajib diisi."}
	}
	if utf8.RuneCountInString(name) > 150 {
		return "", "", "", "", &model.ValidationError{Message: "Nama barang maksimal 150 karakter."}
	}

	desc = strings.TrimSpace(rawDesc)
	if utf8.RuneCountInString(desc) > 2000 {
		return "", "", "", "", &model.ValidationError{Message: "Deskripsi barang maksimal 2000 karakter."}
	}

	if price < 0 {
		return "", "", "", "", &model.ValidationError{Message: "Harga tidak boleh negatif."}
	}
	if minStock < 0 {
		return "", "", "", "", &model.ValidationError{Message: "Stok minimum tidak boleh negatif."}
	}

	imageURL = strings.TrimSpace(rawImageURL)
	if utf8.RuneCountInString(imageURL) > 500 {
		return "", "", "", "", &model.ValidationError{Message: "URL gambar maksimal 500 karakter."}
	}
	if imageURL != "" && !strings.HasPrefix(imageURL, "https://") && !strings.HasPrefix(imageURL, "http://") && !strings.HasPrefix(imageURL, "/") {
		return "", "", "", "", &model.ValidationError{Message: "URL gambar harus diawali http://, https://, atau /."}
	}
	return sku, name, desc, imageURL, nil
}

func validateCreateProduct(in model.CreateProductInput) (model.CreateProductParams, error) {
	sku, name, desc, imageURL, err := validateCommonProduct(
		in.CategoryID, in.SKU, in.Name, in.Description, in.Price, in.MinStock, in.ImageURL,
	)
	if err != nil {
		return model.CreateProductParams{}, err
	}
	if in.Stock < 0 {
		return model.CreateProductParams{}, &model.ValidationError{Message: "Stok awal tidak boleh negatif."}
	}

	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}

	return model.CreateProductParams{
		CategoryID:  in.CategoryID,
		SKU:         sku,
		Name:        name,
		Description: desc,
		Price:       in.Price,
		Stock:       in.Stock,
		MinStock:    in.MinStock,
		ImageURL:    imageURL,
		IsActive:    isActive,
	}, nil
}

func validateUpdateProduct(in model.UpdateProductInput) (model.UpdateProductParams, error) {
	sku, name, desc, imageURL, err := validateCommonProduct(
		in.CategoryID, in.SKU, in.Name, in.Description, in.Price, in.MinStock, in.ImageURL,
	)
	if err != nil {
		return model.UpdateProductParams{}, err
	}

	return model.UpdateProductParams{
		CategoryID:  in.CategoryID,
		SKU:         sku,
		Name:        name,
		Description: desc,
		Price:       in.Price,
		MinStock:    in.MinStock,
		ImageURL:    imageURL,
		IsActive:    in.IsActive,
	}, nil
}
