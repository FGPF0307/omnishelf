package model

import "time"

// StoreProfile menyimpan informasi toko yang tampil di storefront dan pengaturan admin.
type StoreProfile struct {
	Name              string    `json:"name"`
	Address           string    `json:"address"`
	Phone             string    `json:"phone"`
	OpenHours         string    `json:"open_hours"`
	BankName          string    `json:"bank_name"`
	BankAccountNumber string    `json:"bank_account_number"`
	BankAccountName   string    `json:"bank_account_name"`
	QRISImagePath     string    `json:"qris_image_path"`
	OrderExpiryHours  int       `json:"order_expiry_hours"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// UpdateStoreInput adalah payload dari admin untuk memperbarui profil toko.
type UpdateStoreInput struct {
	Name              string `json:"name"`
	Address           string `json:"address"`
	Phone             string `json:"phone"`
	OpenHours         string `json:"open_hours"`
	BankName          string `json:"bank_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountName   string `json:"bank_account_name"`
	OrderExpiryHours  *int   `json:"order_expiry_hours"`
}

// Category merepresentasikan kelompok barang di gudang dan katalog.
type Category struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	ProductCount int       `json:"product_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// CategoryInput adalah payload untuk membuat atau mengubah kategori.
type CategoryInput struct {
	Name string `json:"name"`
}

// Product merepresentasikan data barang di gudang maupun katalog toko.
type Product struct {
	ID             int64     `json:"id"`
	CategoryID     *int64    `json:"category_id"`
	CategoryName   string    `json:"category_name,omitempty"`
	SKU            string    `json:"sku"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	Price          int64     `json:"price"`
	Stock          int       `json:"stock"`
	Reserved       int       `json:"reserved"`
	AvailableStock int       `json:"available_stock"`
	MinStock       int       `json:"min_stock"`
	ImageURL       string    `json:"image_url"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// ProductFilter menyaring daftar produk berdasarkan pencarian, kategori, status, dan batas stok.
type ProductFilter struct {
	Query      string
	CategoryID *int64
	OnlyActive *bool
	LowStock   bool
}

// CreateProductInput adalah payload admin saat menambah barang baru.
type CreateProductInput struct {
	CategoryID  *int64 `json:"category_id"`
	SKU         string `json:"sku"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	Stock       int    `json:"stock"`
	MinStock    int    `json:"min_stock"`
	ImageURL    string `json:"image_url"`
	IsActive    *bool  `json:"is_active"`
}

// UpdateProductInput adalah payload admin saat mengubah detail barang.
type UpdateProductInput struct {
	CategoryID  *int64 `json:"category_id"`
	SKU         string `json:"sku"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	MinStock    int    `json:"min_stock"`
	ImageURL    string `json:"image_url"`
	IsActive    bool   `json:"is_active"`
}

// CreateProductParams berisi nilai tervalidasi yang siap disimpan ke tabel products.
type CreateProductParams struct {
	CategoryID  *int64
	SKU         string
	Name        string
	Description string
	Price       int64
	Stock       int
	MinStock    int
	ImageURL    string
	IsActive    bool
}

// UpdateProductParams berisi nilai tervalidasi untuk memperbarui kolom non-stok di products.
type UpdateProductParams struct {
	CategoryID  *int64
	SKU         string
	Name        string
	Description string
	Price       int64
	MinStock    int
	ImageURL    string
	IsActive    bool
}
