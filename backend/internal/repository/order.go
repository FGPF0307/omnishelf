package repository

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/FGPF0307/omnishelf/backend/internal/database"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

// OrderRepository mengelola pesanan online, reservasi stok, bukti pembayaran, kode pengambilan, dan kedaluwarsa.
type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

type orderItemPair struct {
	productID int64
	qty       int
}

func listOrderItemPairsTx(ctx context.Context, tx pgx.Tx, orderID int64) ([]orderItemPair, error) {
	rows, err := tx.Query(ctx,
		`SELECT product_id, qty FROM order_items WHERE order_id = $1 ORDER BY product_id ASC`,
		orderID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pairs []orderItemPair
	for rows.Next() {
		var p orderItemPair
		if err := rows.Scan(&p.productID, &p.qty); err != nil {
			return nil, err
		}
		pairs = append(pairs, p)
	}
	return pairs, rows.Err()
}

func releaseReservedTx(ctx context.Context, tx pgx.Tx, orderID int64) error {
	pairs, err := listOrderItemPairsTx(ctx, tx, orderID)
	if err != nil {
		return err
	}
	for _, p := range pairs {
		if _, err := tx.Exec(ctx,
			`UPDATE products
			 SET reserved = GREATEST(0, reserved - $2), updated_at = now()
			 WHERE id = $1`,
			p.productID, p.qty,
		); err != nil {
			return err
		}
	}
	return nil
}

func (r *OrderRepository) CreateOrder(ctx context.Context, customerID int64, note string, reqItems []model.OrderItemInput) (*model.Order, error) {
	sorted := make([]model.OrderItemInput, len(reqItems))
	copy(sorted, reqItems)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ProductID < sorted[j].ProductID })

	var orderID int64
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var expiryHours int
		err := tx.QueryRow(ctx,
			`SELECT order_expiry_hours FROM store_settings WHERE id = 1 AND setup_completed = TRUE`,
		).Scan(&expiryHours)
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ErrNotSetup
		}
		if err != nil {
			return err
		}

		type resolvedItem struct {
			productID int64
			sku       string
			name      string
			price     int64
			qty       int
			subtotal  int64
		}

		resolved := make([]resolvedItem, 0, len(sorted))
		var total int64

		for _, it := range sorted {
			var sku, name string
			var price int64
			err := tx.QueryRow(ctx,
				`UPDATE products
				 SET reserved = reserved + $2, updated_at = now()
				 WHERE id = $1 AND is_active = TRUE AND (stock - reserved) >= $2
				 RETURNING sku, name, price`,
				it.ProductID, it.Qty,
			).Scan(&sku, &name, &price)
			if errors.Is(err, pgx.ErrNoRows) {
				return checkProductFailure(ctx, tx, it.ProductID)
			}
			if err != nil {
				return err
			}

			sub := price * int64(it.Qty)
			total += sub
			resolved = append(resolved, resolvedItem{
				productID: it.ProductID,
				sku:       sku,
				name:      name,
				price:     price,
				qty:       it.Qty,
				subtotal:  sub,
			})
		}

		expiresAt := time.Now().Add(time.Duration(expiryHours) * time.Hour)
		orderNumber := generateDocNumber("ORD")

		if err := tx.QueryRow(ctx,
			`INSERT INTO orders (order_number, customer_id, status, total_amount, note, expires_at)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 RETURNING id`,
			orderNumber, customerID, model.OrderWaitingPayment, total, note, expiresAt,
		).Scan(&orderID); err != nil {
			return err
		}

		for _, it := range resolved {
			if _, err := tx.Exec(ctx,
				`INSERT INTO order_items (order_id, product_id, product_name, sku, unit_price, qty, subtotal)
				 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				orderID, it.productID, it.name, it.sku, it.price, it.qty, it.subtotal,
			); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetOrderByID(ctx, orderID)
}

func (r *OrderRepository) cancelOrder(ctx context.Context, orderID int64, customerID *int64, reason string) (*model.Order, error) {
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status string
		var err error
		if customerID != nil {
			err = tx.QueryRow(ctx,
				`SELECT status FROM orders WHERE id = $1 AND customer_id = $2 FOR UPDATE`,
				orderID, *customerID,
			).Scan(&status)
		} else {
			err = tx.QueryRow(ctx,
				`SELECT status FROM orders WHERE id = $1 FOR UPDATE`,
				orderID,
			).Scan(&status)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ErrOrderNotFound
		}
		if err != nil {
			return err
		}
		if status != model.OrderWaitingPayment && status != model.OrderWaitingConfirmation && status != model.OrderRejected {
			return model.ErrInvalidOrderTransition
		}

		if err := releaseReservedTx(ctx, tx, orderID); err != nil {
			return err
		}

		if customerID != nil {
			_, err = tx.Exec(ctx,
				`UPDATE orders SET status = $2, cancelled_at = now(), updated_at = now() WHERE id = $1`,
				orderID, model.OrderCancelled,
			)
		} else {
			_, err = tx.Exec(ctx,
				`UPDATE orders SET status = $2, reject_reason = $3, cancelled_at = now(), updated_at = now() WHERE id = $1`,
				orderID, model.OrderCancelled, reason,
			)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return r.GetOrderByID(ctx, orderID)
}

func (r *OrderRepository) CancelCustomerOrder(ctx context.Context, orderID, customerID int64) (*model.Order, error) {
	return r.cancelOrder(ctx, orderID, &customerID, "")
}

func (r *OrderRepository) CancelAdminOrder(ctx context.Context, orderID int64, reason string) (*model.Order, error) {
	return r.cancelOrder(ctx, orderID, nil, reason)
}

// ExpireOverdueOrders melepas reservasi stok pesanan yang melewati batas waktu pembayaran.
func (r *OrderRepository) ExpireOverdueOrders(ctx context.Context) (int, error) {
	expiredCount := 0
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT id FROM orders
			 WHERE status IN ('waiting_payment', 'rejected') AND expires_at <= now()
			 FOR UPDATE SKIP LOCKED`,
		)
		if err != nil {
			return err
		}
		var ids []int64
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		for _, id := range ids {
			if err := releaseReservedTx(ctx, tx, id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx,
				`UPDATE orders SET status = $2, updated_at = now() WHERE id = $1`,
				id, model.OrderExpired,
			); err != nil {
				return err
			}
			expiredCount++
		}
		return nil
	})
	return expiredCount, err
}
