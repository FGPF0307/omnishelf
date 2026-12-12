package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

// ReportRepository menyajikan ringkasan laporan penjualan, stok menipis, dan pengelolaan pelanggan.
type ReportRepository struct {
	pool *pgxpool.Pool
}

func NewReportRepository(pool *pgxpool.Pool) *ReportRepository {
	return &ReportRepository{pool: pool}
}

func (r *ReportRepository) Summary(ctx context.Context) (*model.ReportSummary, error) {
	var s model.ReportSummary
	err := r.pool.QueryRow(ctx, `
		SELECT
			COALESCE((SELECT SUM(total_amount) FROM sales), 0)::bigint,
			COALESCE((SELECT COUNT(*) FROM sales), 0)::int,
			COALESCE((SELECT SUM(total_amount) FROM orders WHERE status IN ('ready_for_pickup', 'completed')), 0)::bigint,
			COALESCE((SELECT COUNT(*) FROM orders WHERE status IN ('ready_for_pickup', 'completed')), 0)::int,
			COALESCE((SELECT COUNT(*) FROM orders WHERE status = 'waiting_confirmation'), 0)::int,
			COALESCE((SELECT COUNT(*) FROM orders WHERE status = 'ready_for_pickup'), 0)::int,
			COALESCE((SELECT COUNT(*) FROM products WHERE is_active = TRUE), 0)::int,
			COALESCE((SELECT COUNT(*) FROM products WHERE (stock - reserved) <= min_stock), 0)::int
	`).Scan(
		&s.POSRevenue,
		&s.POSSalesCount,
		&s.OnlineRevenue,
		&s.OnlineOrdersCount,
		&s.PendingConfirmations,
		&s.ReadyForPickupCount,
		&s.ActiveProductsCount,
		&s.LowStockProductsCount,
	)
	if err != nil {
		return nil, err
	}
	s.TotalRevenue = s.POSRevenue + s.OnlineRevenue
	return &s, nil
}

func (r *ReportRepository) DailySales(ctx context.Context, days int) ([]model.DailySalesPoint, error) {
	if days <= 0 || days > 90 {
		days = 14
	}
	rows, err := r.pool.Query(ctx, `
		WITH dates AS (
			SELECT generate_series(
				(now() AT TIME ZONE 'Asia/Jakarta')::date - ($1::int - 1),
				(now() AT TIME ZONE 'Asia/Jakarta')::date,
				interval '1 day'
			)::date AS day
		),
		pos AS (
			SELECT (created_at AT TIME ZONE 'Asia/Jakarta')::date AS day,
			       SUM(total_amount)::bigint AS rev,
			       COUNT(*)::int AS cnt
			FROM sales
			GROUP BY 1
		),
		online AS (
			SELECT (confirmed_at AT TIME ZONE 'Asia/Jakarta')::date AS day,
			       SUM(total_amount)::bigint AS rev,
			       COUNT(*)::int AS cnt
			FROM orders
			WHERE status IN ('ready_for_pickup', 'completed') AND confirmed_at IS NOT NULL
			GROUP BY 1
		)
		SELECT to_char(d.day, 'YYYY-MM-DD'),
		       COALESCE(p.rev, 0)::bigint,
		       COALESCE(o.rev, 0)::bigint,
		       (COALESCE(p.rev, 0) + COALESCE(o.rev, 0))::bigint,
		       (COALESCE(p.cnt, 0) + COALESCE(o.cnt, 0))::int
		FROM dates d
		LEFT JOIN pos p ON p.day = d.day
		LEFT JOIN online o ON o.day = d.day
		ORDER BY d.day ASC
	`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.DailySalesPoint, 0, days)
	for rows.Next() {
		var pt model.DailySalesPoint
		if err := rows.Scan(&pt.Date, &pt.POSRevenue, &pt.OnlineRevenue, &pt.TotalRevenue, &pt.Transactions); err != nil {
			return nil, err
		}
		out = append(out, pt)
	}
	return out, rows.Err()
}

func (r *ReportRepository) TopProducts(ctx context.Context, limit int) ([]model.TopProductReport, error) {
	if limit <= 0 || limit > 50 {
		limit = 8
	}
	rows, err := r.pool.Query(ctx, `
		WITH combined AS (
			SELECT product_id, sku, product_name, qty, subtotal FROM sale_items
			UNION ALL
			SELECT oi.product_id, oi.sku, oi.product_name, oi.qty, oi.subtotal
			FROM order_items oi
			JOIN orders o ON o.id = oi.order_id
			WHERE o.status IN ('ready_for_pickup', 'completed')
		)
		SELECT product_id, MAX(sku), MAX(product_name), SUM(qty)::int, SUM(subtotal)::bigint
		FROM combined
		GROUP BY product_id
		ORDER BY SUM(qty) DESC, SUM(subtotal) DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.TopProductReport, 0, limit)
	for rows.Next() {
		var tp model.TopProductReport
		if err := rows.Scan(&tp.ProductID, &tp.SKU, &tp.Name, &tp.QtySold, &tp.Revenue); err != nil {
			return nil, err
		}
		out = append(out, tp)
	}
	return out, rows.Err()
}

func (r *ReportRepository) ListCustomers(ctx context.Context) ([]model.CustomerSummary, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, email, phone, is_active, last_login_at, created_at
		FROM users
		WHERE role = 'customer'
		ORDER BY created_at DESC, id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]model.CustomerSummary, 0)
	for rows.Next() {
		var c model.CustomerSummary
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.IsActive, &c.LastLoginAt, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *ReportRepository) ResetCustomerPassword(ctx context.Context, customerID int64, passwordHash string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE users SET password_hash = $2 WHERE id = $1 AND role = 'customer'`,
		customerID, passwordHash,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrUserNotFound
	}
	return nil
}
