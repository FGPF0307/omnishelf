package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

const storeColumns = `name, address, phone, open_hours, bank_name, bank_account_number, bank_account_name, qris_image_path, order_expiry_hours, updated_at`

// StoreRepository membaca dan memperbarui profil toko pada tabel store_settings.
type StoreRepository struct {
	pool *pgxpool.Pool
}

func NewStoreRepository(pool *pgxpool.Pool) *StoreRepository {
	return &StoreRepository{pool: pool}
}

func scanStore(row pgx.Row) (*model.StoreProfile, error) {
	var s model.StoreProfile
	err := row.Scan(
		&s.Name, &s.Address, &s.Phone, &s.OpenHours,
		&s.BankName, &s.BankAccountNumber, &s.BankAccountName,
		&s.QRISImagePath, &s.OrderExpiryHours, &s.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrNotSetup
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *StoreRepository) Get(ctx context.Context) (*model.StoreProfile, error) {
	return scanStore(r.pool.QueryRow(ctx,
		`SELECT `+storeColumns+` FROM store_settings WHERE id = 1 AND setup_completed = TRUE`))
}

func (r *StoreRepository) Update(ctx context.Context, p model.StoreProfile) (*model.StoreProfile, error) {
	return scanStore(r.pool.QueryRow(ctx,
		`UPDATE store_settings
		 SET name = $1,
		     address = $2,
		     phone = $3,
		     open_hours = $4,
		     bank_name = $5,
		     bank_account_number = $6,
		     bank_account_name = $7,
		     order_expiry_hours = $8,
		     updated_at = now()
		 WHERE id = 1 AND setup_completed = TRUE
		 RETURNING `+storeColumns,
		p.Name, p.Address, p.Phone, p.OpenHours,
		p.BankName, p.BankAccountNumber, p.BankAccountName, p.OrderExpiryHours,
	))
}

func (r *StoreRepository) UpdateQRISPath(ctx context.Context, path string) (*model.StoreProfile, error) {
	return scanStore(r.pool.QueryRow(ctx,
		`UPDATE store_settings
		 SET qris_image_path = $1, updated_at = now()
		 WHERE id = 1 AND setup_completed = TRUE
		 RETURNING `+storeColumns,
		path,
	))
}
