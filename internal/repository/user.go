package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/bilaaah/SeduhPoin/internal/model"
)

type UserRepo struct {
	DB *sql.DB
}

// HashByEmail hanya dipakai saat login.
func (r *UserRepo) HashByEmail(ctx context.Context, email string) (int64, string, error) {
	var id int64
	var hash string

	err := r.DB.QueryRowContext(ctx,
		"SELECT id, password_hash FROM users WHERE email = ?", email,
	).Scan(&id, &hash)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", model.ErrNotFound
	}

	return id, hash, err
}

