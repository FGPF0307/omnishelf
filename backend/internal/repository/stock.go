package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/FGPF0307/omnishelf/backend/internal/database"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

// StockRepository mengelola penambahan stok, koreksi stok, dan riwayat pergerakan append-only.
type StockRepository struct {
	pool *pgxpool.Pool
}

func NewStockRepository(pool *pgxpool.Pool) *StockRepository {
	return &StockRepository{pool: pool}
}

func (r *StockRepository) StockIn(ctx context.Context, userID, productID int64, qty int, note string) (*model.StockMovement, error) {
	var movementID int64
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var before int
		err := tx.QueryRow(ctx,
			`SELECT stock FROM products WHERE id = $1 FOR UPDATE`,
			productID,
		).Scan(&before)
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ErrProductNotFound
		}
		if err != nil {
			return err
		}

		after := before + qty
		if _, err := tx.Exec(ctx,
			`UPDATE products SET stock = $2, updated_at = now() WHERE id = $1`,
			productID, after,
		); err != nil {
			return err
		}

		return tx.QueryRow(ctx,
			`INSERT INTO stock_movements (product_id, user_id, type, delta, stock_before, stock_after, note, reference_type)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, 'manual')
			 RETURNING id`,
			productID, userID, model.MovementIn, qty, before, after, note,
		).Scan(&movementID)
	})
	if err != nil {
		return nil, err
	}
	return r.findMovementByID(ctx, movementID)
}

func (r *StockRepository) StockAdjust(ctx context.Context, userID, productID int64, newStock int, note string) (*model.StockMovement, error) {
	var movementID int64
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var before, reserved int
		err := tx.QueryRow(ctx,
			`SELECT stock, reserved FROM products WHERE id = $1 FOR UPDATE`,
			productID,
		).Scan(&before, &reserved)
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ErrProductNotFound
		}
		if err != nil {
			return err
		}
		// Stok fisik tidak boleh lebih kecil dari jumlah yang sedang direservasi pesanan online.
		if newStock < reserved {
			return &model.ValidationError{
				Message: fmt.Sprintf("Stok baru tidak boleh kurang dari jumlah yang sedang dipesan (%d).", reserved),
			}
		}

		delta := newStock - before
		if _, err := tx.Exec(ctx,
			`UPDATE products SET stock = $2, updated_at = now() WHERE id = $1`,
			productID, newStock,
		); err != nil {
			return err
		}

		return tx.QueryRow(ctx,
			`INSERT INTO stock_movements (product_id, user_id, type, delta, stock_before, stock_after, note, reference_type)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, 'manual')
			 RETURNING id`,
			productID, userID, model.MovementAdjust, delta, before, newStock, note,
		).Scan(&movementID)
	})
	if err != nil {
		return nil, err
	}
	return r.findMovementByID(ctx, movementID)
}

const movementSelect = `
	SELECT m.id, m.product_id, p.name, p.sku, m.user_id, COALESCE(u.name, 'Sistem'),
	       m.type, m.delta, m.stock_before, m.stock_after, m.note, m.reference_type, m.reference_id, m.created_at
	FROM stock_movements m
	JOIN products p ON p.id = m.product_id
	LEFT JOIN users u ON u.id = m.user_id`

func scanMovement(row pgx.Row) (*model.StockMovement, error) {
	var m model.StockMovement
	err := row.Scan(
		&m.ID, &m.ProductID, &m.ProductName, &m.SKU, &m.UserID, &m.UserName,
		&m.Type, &m.Delta, &m.StockBefore, &m.StockAfter, &m.Note, &m.ReferenceType, &m.ReferenceID, &m.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *StockRepository) findMovementByID(ctx context.Context, id int64) (*model.StockMovement, error) {
	return scanMovement(r.pool.QueryRow(ctx, movementSelect+` WHERE m.id = $1`, id))
}

func (r *StockRepository) ListMovements(ctx context.Context, f model.StockMovementFilter) ([]model.StockMovement, error) {
	var conds []string
	var args []any

	if f.ProductID != nil {
		args = append(args, *f.ProductID)
		conds = append(conds, fmt.Sprintf("m.product_id = $%d", len(args)))
	}
	if f.Type != "" {
		args = append(args, f.Type)
		conds = append(conds, fmt.Sprintf("m.type = $%d", len(args)))
	}

	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	args = append(args, limit)

	query := movementSelect
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += fmt.Sprintf(" ORDER BY m.created_at DESC, m.id DESC LIMIT $%d", len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.StockMovement, 0)
	for rows.Next() {
		m, err := scanMovement(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *m)
	}
	return items, rows.Err()
}
