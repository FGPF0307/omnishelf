package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

const orderSelect = `
	SELECT o.id, o.order_number, o.customer_id, u.name, u.email, u.phone,
	       o.status, o.total_amount, o.note, o.reject_reason,
	       COALESCE(pc.code, ''), pc.redeemed_at,
	       EXISTS (SELECT 1 FROM payment_proofs pp WHERE pp.order_id = o.id) AS has_proof,
	       o.expires_at, o.confirmed_at, o.completed_at, o.cancelled_at, o.created_at, o.updated_at
	FROM orders o
	JOIN users u ON u.id = o.customer_id
	LEFT JOIN pickup_codes pc ON pc.order_id = o.id`

func scanOrder(row pgx.Row) (*model.Order, error) {
	var o model.Order
	err := row.Scan(
		&o.ID, &o.OrderNumber, &o.CustomerID, &o.CustomerName, &o.CustomerEmail, &o.CustomerPhone,
		&o.Status, &o.TotalAmount, &o.Note, &o.RejectReason,
		&o.PickupCode, &o.PickupAt, &o.HasProof,
		&o.ExpiresAt, &o.ConfirmedAt, &o.CompletedAt, &o.CancelledAt, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrOrderNotFound
	}
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *OrderRepository) GetOrderByID(ctx context.Context, orderID int64) (*model.Order, error) {
	o, err := scanOrder(r.pool.QueryRow(ctx, orderSelect+` WHERE o.id = $1`, orderID))
	if err != nil {
		return nil, err
	}
	orders := []model.Order{*o}
	if err := r.hydrateOrders(ctx, orders); err != nil {
		return nil, err
	}
	return &orders[0], nil
}

func (r *OrderRepository) ListCustomerOrders(ctx context.Context, customerID int64) ([]model.Order, error) {
	return r.listOrders(ctx, ` WHERE o.customer_id = $1 ORDER BY o.created_at DESC, o.id DESC`, customerID)
}

func (r *OrderRepository) ListAdminOrders(ctx context.Context, f model.OrderFilter) ([]model.Order, error) {
	var conds []string
	var args []any

	if f.Status != "" {
		args = append(args, f.Status)
		conds = append(conds, fmt.Sprintf("o.status = $%d", len(args)))
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		args = append(args, "%"+q+"%")
		n := len(args)
		conds = append(conds, fmt.Sprintf("(o.order_number ILIKE $%d OR u.name ILIKE $%d OR u.email ILIKE $%d OR COALESCE(pc.code, '') ILIKE $%d)", n, n, n, n))
	}

	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	return r.listOrders(ctx, where+` ORDER BY o.created_at DESC, o.id DESC LIMIT 100`, args...)
}

func (r *OrderRepository) listOrders(ctx context.Context, suffix string, args ...any) ([]model.Order, error) {
	rows, err := r.pool.Query(ctx, orderSelect+suffix, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]model.Order, 0)
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, *o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.hydrateOrders(ctx, orders); err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *OrderRepository) hydrateOrders(ctx context.Context, orders []model.Order) error {
	if len(orders) == 0 {
		return nil
	}
	ids := make([]int64, len(orders))
	for i := range orders {
		ids[i] = orders[i].ID
	}

	itemRows, err := r.pool.Query(ctx,
		`SELECT id, order_id, product_id, product_name, sku, unit_price, qty, subtotal
		 FROM order_items
		 WHERE order_id = ANY($1)
		 ORDER BY id ASC`,
		ids,
	)
	if err != nil {
		return err
	}
	itemMap := make(map[int64][]model.OrderItem, len(ids))
	for itemRows.Next() {
		var it model.OrderItem
		if err := itemRows.Scan(&it.ID, &it.OrderID, &it.ProductID, &it.ProductName, &it.SKU, &it.UnitPrice, &it.Qty, &it.Subtotal); err != nil {
			itemRows.Close()
			return err
		}
		itemMap[it.OrderID] = append(itemMap[it.OrderID], it)
	}
	itemRows.Close()
	if err := itemRows.Err(); err != nil {
		return err
	}

	proofRows, err := r.pool.Query(ctx,
		`SELECT DISTINCT ON (order_id)
		        id, order_id, file_path, original_name, mime_type, size_bytes, sender_name, note, uploaded_at
		 FROM payment_proofs
		 WHERE order_id = ANY($1)
		 ORDER BY order_id, uploaded_at DESC, id DESC`,
		ids,
	)
	if err != nil {
		return err
	}
	proofMap := make(map[int64]*model.PaymentProof)
	for proofRows.Next() {
		var p model.PaymentProof
		if err := proofRows.Scan(&p.ID, &p.OrderID, &p.FilePath, &p.OriginalName, &p.MimeType, &p.SizeBytes, &p.SenderName, &p.Note, &p.UploadedAt); err != nil {
			proofRows.Close()
			return err
		}
		cp := p
		proofMap[p.OrderID] = &cp
	}
	proofRows.Close()
	if err := proofRows.Err(); err != nil {
		return err
	}

	for i := range orders {
		orders[i].Items = itemMap[orders[i].ID]
		if orders[i].Items == nil {
			orders[i].Items = []model.OrderItem{}
		}
		orders[i].LatestProof = proofMap[orders[i].ID]
	}
	return nil
}
