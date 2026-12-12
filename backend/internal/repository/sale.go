package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/FGPF0307/omnishelf/backend/internal/database"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

// SaleRepository mencatat transaksi kasir POS dengan pengurangan stok atomik.
type SaleRepository struct {
	pool *pgxpool.Pool
}

func NewSaleRepository(pool *pgxpool.Pool) *SaleRepository {
	return &SaleRepository{pool: pool}
}

func generateDocNumber(prefix string) string {
	var b [3]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("%s-%s-%s", prefix, time.Now().Format("20060102-150405"), stringsToUpperHex(b[:]))
}

func stringsToUpperHex(b []byte) string {
	s := hex.EncodeToString(b)
	out := make([]byte, len(s))
	for i := range s {
		c := s[i]
		if c >= 'a' && c <= 'f' {
			c -= 32
		}
		out[i] = c
	}
	return string(out)
}

func checkProductFailure(ctx context.Context, tx pgx.Tx, productID int64) error {
	var isActive bool
	err := tx.QueryRow(ctx, `SELECT is_active FROM products WHERE id = $1`, productID).Scan(&isActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ErrProductNotFound
	}
	if err != nil {
		return err
	}
	if !isActive {
		return model.ErrProductInactive
	}
	return model.ErrInsufficientStock
}

func (r *SaleRepository) CreateSale(ctx context.Context, cashierID int64, paymentMethod string, paidAmount int64, note string, reqItems []model.OrderItemInput) (*model.Sale, error) {
	// Urutkan item berdasarkan product_id agar tidak terjadi deadlock saat dua kasir checkout bersamaan.
	sorted := make([]model.OrderItemInput, len(reqItems))
	copy(sorted, reqItems)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ProductID < sorted[j].ProductID })

	var saleID int64
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		type resolvedItem struct {
			productID   int64
			sku         string
			name        string
			price       int64
			qty         int
			subtotal    int64
			stockBefore int
			stockAfter  int
		}

		resolved := make([]resolvedItem, 0, len(sorted))
		var total int64

		for _, it := range sorted {
			var sku, name string
			var price int64
			var stockAfter int
			err := tx.QueryRow(ctx,
				`UPDATE products
				 SET stock = stock - $2, updated_at = now()
				 WHERE id = $1 AND is_active = TRUE AND (stock - reserved) >= $2
				 RETURNING sku, name, price, stock`,
				it.ProductID, it.Qty,
			).Scan(&sku, &name, &price, &stockAfter)
			if errors.Is(err, pgx.ErrNoRows) {
				return checkProductFailure(ctx, tx, it.ProductID)
			}
			if err != nil {
				return err
			}

			sub := price * int64(it.Qty)
			total += sub
			resolved = append(resolved, resolvedItem{
				productID:   it.ProductID,
				sku:         sku,
				name:        name,
				price:       price,
				qty:         it.Qty,
				subtotal:    sub,
				stockBefore: stockAfter + it.Qty,
				stockAfter:  stockAfter,
			})
		}

		if paymentMethod != model.PaymentCash {
			paidAmount = total
		}
		if paidAmount < total {
			return model.ErrInsufficientPaidAmount
		}
		change := paidAmount - total
		invoice := generateDocNumber("POS")

		if err := tx.QueryRow(ctx,
			`INSERT INTO sales (invoice_number, cashier_id, payment_method, total_amount, paid_amount, change_amount, note)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 RETURNING id`,
			invoice, cashierID, paymentMethod, total, paidAmount, change, note,
		).Scan(&saleID); err != nil {
			return err
		}

		for _, it := range resolved {
			if _, err := tx.Exec(ctx,
				`INSERT INTO sale_items (sale_id, product_id, product_name, sku, unit_price, qty, subtotal)
				 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				saleID, it.productID, it.name, it.sku, it.price, it.qty, it.subtotal,
			); err != nil {
				return err
			}

			if _, err := tx.Exec(ctx,
				`INSERT INTO stock_movements (product_id, user_id, type, delta, stock_before, stock_after, note, reference_type, reference_id)
				 VALUES ($1, $2, $3, $4, $5, $6, $7, 'sale', $8)`,
				it.productID, cashierID, model.MovementSale, -it.qty, it.stockBefore, it.stockAfter, "Penjualan kasir "+invoice, saleID,
			); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.findSaleByID(ctx, saleID)
}

func (r *SaleRepository) findSaleByID(ctx context.Context, id int64) (*model.Sale, error) {
	var s model.Sale
	err := r.pool.QueryRow(ctx,
		`SELECT s.id, s.invoice_number, s.cashier_id, COALESCE(u.name, ''), s.payment_method,
		        s.total_amount, s.paid_amount, s.change_amount, s.note, s.created_at
		 FROM sales s
		 LEFT JOIN users u ON u.id = s.cashier_id
		 WHERE s.id = $1`,
		id,
	).Scan(
		&s.ID, &s.InvoiceNumber, &s.CashierID, &s.CashierName, &s.PaymentMethod,
		&s.TotalAmount, &s.PaidAmount, &s.ChangeAmount, &s.Note, &s.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	items, err := r.listSaleItems(ctx, []int64{s.ID})
	if err != nil {
		return nil, err
	}
	s.Items = items[s.ID]
	return &s, nil
}

func (r *SaleRepository) listSaleItems(ctx context.Context, saleIDs []int64) (map[int64][]model.SaleItem, error) {
	res := make(map[int64][]model.SaleItem, len(saleIDs))
	if len(saleIDs) == 0 {
		return res, nil
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, sale_id, product_id, product_name, sku, unit_price, qty, subtotal
		 FROM sale_items
		 WHERE sale_id = ANY($1)
		 ORDER BY id ASC`,
		saleIDs,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var it model.SaleItem
		if err := rows.Scan(&it.ID, &it.SaleID, &it.ProductID, &it.ProductName, &it.SKU, &it.UnitPrice, &it.Qty, &it.Subtotal); err != nil {
			return nil, err
		}
		res[it.SaleID] = append(res[it.SaleID], it)
	}
	return res, rows.Err()
}

func (r *SaleRepository) ListSales(ctx context.Context, limit int) ([]model.Sale, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}

	rows, err := r.pool.Query(ctx,
		`SELECT s.id, s.invoice_number, s.cashier_id, COALESCE(u.name, ''), s.payment_method,
		        s.total_amount, s.paid_amount, s.change_amount, s.note, s.created_at
		 FROM sales s
		 LEFT JOIN users u ON u.id = s.cashier_id
		 ORDER BY s.created_at DESC, s.id DESC
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sales := make([]model.Sale, 0)
	ids := make([]int64, 0)
	for rows.Next() {
		var s model.Sale
		if err := rows.Scan(
			&s.ID, &s.InvoiceNumber, &s.CashierID, &s.CashierName, &s.PaymentMethod,
			&s.TotalAmount, &s.PaidAmount, &s.ChangeAmount, &s.Note, &s.CreatedAt,
		); err != nil {
			return nil, err
		}
		sales = append(sales, s)
		ids = append(ids, s.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	itemMap, err := r.listSaleItems(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range sales {
		sales[i].Items = itemMap[sales[i].ID]
		if sales[i].Items == nil {
			sales[i].Items = []model.SaleItem{}
		}
	}
	return sales, nil
}
