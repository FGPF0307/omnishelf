package repository

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/FGPF0307/omnishelf/backend/internal/database"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

func generatePickupCode() string {
	const alphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	var b [6]byte
	_, _ = rand.Read(b[:])
	out := make([]byte, 6)
	for i := range out {
		out[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return "OMN-" + string(out)
}

func (r *OrderRepository) SavePaymentProof(ctx context.Context, orderID, customerID int64, p model.PaymentProof) (*model.Order, error) {
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status string
		var expiresAt time.Time
		err := tx.QueryRow(ctx,
			`SELECT status, expires_at FROM orders WHERE id = $1 AND customer_id = $2 FOR UPDATE`,
			orderID, customerID,
		).Scan(&status, &expiresAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ErrOrderNotFound
		}
		if err != nil {
			return err
		}
		if status != model.OrderWaitingPayment && status != model.OrderRejected {
			return model.ErrInvalidOrderTransition
		}
		if !expiresAt.After(time.Now()) {
			return model.ErrOrderExpired
		}

		if _, err := tx.Exec(ctx,
			`INSERT INTO payment_proofs (order_id, file_path, original_name, mime_type, size_bytes, sender_name, note)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			orderID, p.FilePath, p.OriginalName, p.MimeType, p.SizeBytes, p.SenderName, p.Note,
		); err != nil {
			return err
		}

		_, err = tx.Exec(ctx,
			`UPDATE orders SET status = $2, reject_reason = '', updated_at = now() WHERE id = $1`,
			orderID, model.OrderWaitingConfirmation,
		)
		return err
	})
	if err != nil {
		return nil, err
	}
	return r.GetOrderByID(ctx, orderID)
}

func (r *OrderRepository) GetLatestProof(ctx context.Context, orderID int64) (*model.PaymentProof, error) {
	var p model.PaymentProof
	err := r.pool.QueryRow(ctx,
		`SELECT id, order_id, file_path, original_name, mime_type, size_bytes, sender_name, note, uploaded_at
		 FROM payment_proofs
		 WHERE order_id = $1
		 ORDER BY uploaded_at DESC, id DESC
		 LIMIT 1`,
		orderID,
	).Scan(&p.ID, &p.OrderID, &p.FilePath, &p.OriginalName, &p.MimeType, &p.SizeBytes, &p.SenderName, &p.Note, &p.UploadedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrProofNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *OrderRepository) ConfirmOrder(ctx context.Context, adminID, orderID int64) (*model.Order, error) {
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status, orderNumber string
		err := tx.QueryRow(ctx,
			`SELECT status, order_number FROM orders WHERE id = $1 FOR UPDATE`,
			orderID,
		).Scan(&status, &orderNumber)
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ErrOrderNotFound
		}
		if err != nil {
			return err
		}
		if status != model.OrderWaitingConfirmation {
			return model.ErrInvalidOrderTransition
		}

		items, err := listOrderItemPairsTx(ctx, tx, orderID)
		if err != nil {
			return err
		}

		for _, it := range items {
			var stockAfter int
			err := tx.QueryRow(ctx,
				`UPDATE products
				 SET stock = stock - $2, reserved = reserved - $2, updated_at = now()
				 WHERE id = $1 AND stock >= $2 AND reserved >= $2
				 RETURNING stock`,
				it.productID, it.qty,
			).Scan(&stockAfter)
			if errors.Is(err, pgx.ErrNoRows) {
				return model.ErrInsufficientStock
			}
			if err != nil {
				return err
			}

			if _, err := tx.Exec(ctx,
				`INSERT INTO stock_movements (product_id, user_id, type, delta, stock_before, stock_after, note, reference_type, reference_id)
				 VALUES ($1, $2, $3, $4, $5, $6, $7, 'order', $8)`,
				it.productID, adminID, model.MovementOrderConfirm, -it.qty, stockAfter+it.qty, stockAfter,
				"Konfirmasi pesanan "+orderNumber, orderID,
			); err != nil {
				return err
			}
		}

		var codeInserted bool
		for range 5 {
			_, err := tx.Exec(ctx,
				`INSERT INTO pickup_codes (order_id, code) VALUES ($1, $2)`,
				orderID, generatePickupCode(),
			)
			if isUniqueViolation(err) {
				continue
			}
			if err != nil {
				return err
			}
			codeInserted = true
			break
		}
		if !codeInserted {
			return errors.New("gagal membuat kode pengambilan unik")
		}

		_, err = tx.Exec(ctx,
			`UPDATE orders SET status = $2, confirmed_at = now(), updated_at = now() WHERE id = $1`,
			orderID, model.OrderReadyForPickup,
		)
		return err
	})
	if err != nil {
		return nil, err
	}
	return r.GetOrderByID(ctx, orderID)
}

func (r *OrderRepository) RejectOrder(ctx context.Context, orderID int64, reason string) (*model.Order, error) {
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx,
			`SELECT status FROM orders WHERE id = $1 FOR UPDATE`,
			orderID,
		).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ErrOrderNotFound
		}
		if err != nil {
			return err
		}
		if status != model.OrderWaitingConfirmation {
			return model.ErrInvalidOrderTransition
		}

		_, err = tx.Exec(ctx,
			`UPDATE orders SET status = $2, reject_reason = $3, updated_at = now() WHERE id = $1`,
			orderID, model.OrderRejected, reason,
		)
		return err
	})
	if err != nil {
		return nil, err
	}
	return r.GetOrderByID(ctx, orderID)
}

func (r *OrderRepository) RedeemPickupCode(ctx context.Context, adminID int64, code string) (*model.Order, error) {
	var orderID int64
	err := database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var pickupID int64
		var redeemedAt *time.Time
		var status string
		err := tx.QueryRow(ctx,
			`SELECT pc.id, pc.order_id, pc.redeemed_at, o.status
			 FROM pickup_codes pc
			 JOIN orders o ON o.id = pc.order_id
			 WHERE upper(pc.code) = upper($1)
			 FOR UPDATE`,
			strings.TrimSpace(code),
		).Scan(&pickupID, &orderID, &redeemedAt, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ErrPickupCodeNotFound
		}
		if err != nil {
			return err
		}
		if redeemedAt != nil || status != model.OrderReadyForPickup {
			return model.ErrPickupCodeAlreadyRedeemed
		}

		if _, err := tx.Exec(ctx,
			`UPDATE pickup_codes SET redeemed_at = now(), redeemed_by = $2 WHERE id = $1`,
			pickupID, adminID,
		); err != nil {
			return err
		}

		_, err = tx.Exec(ctx,
			`UPDATE orders SET status = $2, completed_at = now(), updated_at = now() WHERE id = $1`,
			orderID, model.OrderCompleted,
		)
		return err
	})
	if err != nil {
		return nil, err
	}
	return r.GetOrderByID(ctx, orderID)
}
