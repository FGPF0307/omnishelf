package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

// CatalogRepository mengelola query kategori dan produk di PostgreSQL.
type CatalogRepository struct {
	pool *pgxpool.Pool
}

func NewCatalogRepository(pool *pgxpool.Pool) *CatalogRepository {
	return &CatalogRepository{pool: pool}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

func (r *CatalogRepository) ListCategories(ctx context.Context, onlyActiveProducts bool) ([]model.Category, error) {
	countExpr := `COUNT(p.id)::int`
	if onlyActiveProducts {
		countExpr = `COUNT(p.id) FILTER (WHERE p.is_active)::int`
	}

	query := `
		SELECT c.id, c.name, c.slug, ` + countExpr + ` AS product_count, c.created_at, c.updated_at
		FROM categories c
		LEFT JOIN products p ON p.category_id = c.id
		GROUP BY c.id
		ORDER BY lower(c.name) ASC, c.id ASC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]model.Category, 0)
	for rows.Next() {
		var c model.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.ProductCount, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

func (r *CatalogRepository) CreateCategory(ctx context.Context, name, slug string) (*model.Category, error) {
	var c model.Category
	err := r.pool.QueryRow(ctx,
		`INSERT INTO categories (name, slug)
		 VALUES ($1, $2)
		 RETURNING id, name, slug, 0, created_at, updated_at`,
		name, slug,
	).Scan(&c.ID, &c.Name, &c.Slug, &c.ProductCount, &c.CreatedAt, &c.UpdatedAt)

	if isUniqueViolation(err) {
		return nil, model.ErrCategoryNameTaken
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CatalogRepository) UpdateCategory(ctx context.Context, id int64, name, slug string) (*model.Category, error) {
	var c model.Category
	err := r.pool.QueryRow(ctx,
		`UPDATE categories
		 SET name = $2, slug = $3, updated_at = now()
		 WHERE id = $1
		 RETURNING id, name, slug,
		   (SELECT COUNT(*)::int FROM products WHERE category_id = categories.id),
		   created_at, updated_at`,
		id, name, slug,
	).Scan(&c.ID, &c.Name, &c.Slug, &c.ProductCount, &c.CreatedAt, &c.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrCategoryNotFound
	}
	if isUniqueViolation(err) {
		return nil, model.ErrCategoryNameTaken
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CatalogRepository) DeleteCategory(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM categories WHERE id = $1`, id)
	if isForeignKeyViolation(err) {
		return model.ErrCategoryInUse
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrCategoryNotFound
	}
	return nil
}

const productSelect = `
	SELECT p.id, p.category_id, COALESCE(c.name, ''), p.sku, p.name, p.description,
	       p.price, p.stock, p.reserved, (p.stock - p.reserved) AS available_stock,
	       p.min_stock, p.image_url, p.is_active, p.created_at, p.updated_at
	FROM products p
	LEFT JOIN categories c ON c.id = p.category_id`

func scanProduct(row pgx.Row) (*model.Product, error) {
	var p model.Product
	err := row.Scan(
		&p.ID, &p.CategoryID, &p.CategoryName, &p.SKU, &p.Name, &p.Description,
		&p.Price, &p.Stock, &p.Reserved, &p.AvailableStock,
		&p.MinStock, &p.ImageURL, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *CatalogRepository) ListProducts(ctx context.Context, f model.ProductFilter) ([]model.Product, error) {
	var conds []string
	var args []any

	if q := strings.TrimSpace(f.Query); q != "" {
		args = append(args, "%"+q+"%")
		n := len(args)
		conds = append(conds, fmt.Sprintf("(p.name ILIKE $%d OR p.sku ILIKE $%d)", n, n))
	}
	if f.CategoryID != nil {
		args = append(args, *f.CategoryID)
		conds = append(conds, fmt.Sprintf("p.category_id = $%d", len(args)))
	}
	if f.OnlyActive != nil {
		args = append(args, *f.OnlyActive)
		conds = append(conds, fmt.Sprintf("p.is_active = $%d", len(args)))
	}
	if f.LowStock {
		conds = append(conds, "(p.stock - p.reserved) <= p.min_stock")
	}

	query := productSelect
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY p.created_at DESC, p.id DESC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]model.Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, *p)
	}
	return products, rows.Err()
}

func (r *CatalogRepository) FindProductByID(ctx context.Context, id int64, onlyActive bool) (*model.Product, error) {
	query := productSelect + ` WHERE p.id = $1`
	if onlyActive {
		query += ` AND p.is_active = TRUE`
	}
	return scanProduct(r.pool.QueryRow(ctx, query, id))
}

func (r *CatalogRepository) CreateProduct(ctx context.Context, p model.CreateProductParams) (*model.Product, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		`INSERT INTO products (category_id, sku, name, description, price, stock, min_stock, image_url, is_active)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		 RETURNING id`,
		p.CategoryID, p.SKU, p.Name, p.Description, p.Price, p.Stock, p.MinStock, p.ImageURL, p.IsActive,
	).Scan(&id)

	if isUniqueViolation(err) {
		return nil, model.ErrProductSKUTaken
	}
	if isForeignKeyViolation(err) {
		return nil, model.ErrCategoryNotFound
	}
	if err != nil {
		return nil, err
	}
	return r.FindProductByID(ctx, id, false)
}

func (r *CatalogRepository) UpdateProduct(ctx context.Context, id int64, p model.UpdateProductParams) (*model.Product, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE products
		 SET category_id = $2,
		     sku = $3,
		     name = $4,
		     description = $5,
		     price = $6,
		     min_stock = $7,
		     image_url = $8,
		     is_active = $9,
		     updated_at = now()
		 WHERE id = $1`,
		id, p.CategoryID, p.SKU, p.Name, p.Description, p.Price, p.MinStock, p.ImageURL, p.IsActive,
	)

	if isUniqueViolation(err) {
		return nil, model.ErrProductSKUTaken
	}
	if isForeignKeyViolation(err) {
		return nil, model.ErrCategoryNotFound
	}
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, model.ErrProductNotFound
	}
	return r.FindProductByID(ctx, id, false)
}

func (r *CatalogRepository) DeleteProduct(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrProductNotFound
	}
	return nil
}
