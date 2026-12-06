package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/FGPF0307/omnishelf/backend/internal/database"
	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

type SetupRepository struct {
	pool *pgxpool.Pool
}

func NewSetupRepository(pool *pgxpool.Pool) *SetupRepository {
	return &SetupRepository{pool: pool}
}

func (r *SetupRepository) IsInitialized(ctx context.Context) (bool, error) {
	var done bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM store_settings WHERE setup_completed)`,
	).Scan(&done)
	return done, err
}

func (r *SetupRepository) CreateStoreAndAdmin(ctx context.Context, p model.SetupParams) error {
	return database.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		var adminExists bool
		err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM users WHERE role = 'admin')`,
		).Scan(&adminExists)
		if err != nil {
			return err
		}
		if adminExists {
			return model.ErrAlreadySetup
		}

		tag, err := tx.Exec(ctx,
			`INSERT INTO store_settings (name, address, phone, open_hours, setup_completed)
			 VALUES ($1, $2, $3, $4, TRUE)
			 ON CONFLICT (id) DO NOTHING`,
			p.StoreName, p.StoreAddress, p.StorePhone, p.StoreOpenHours,
		)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return model.ErrAlreadySetup
		}

		_, err = tx.Exec(ctx,
			`INSERT INTO users (role, name, email, phone, password_hash)
			 VALUES ('admin', $1, $2, $3, $4)`,
			p.AdminName, p.AdminEmail, p.AdminPhone, p.AdminPasswordHash,
		)
		return err
	})
}
