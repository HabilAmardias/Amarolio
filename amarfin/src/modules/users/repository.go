package users

import (
	"amarfin/src/customerror"
	"amarfin/src/db"
	"context"
	"database/sql"
	"errors"
)

type Repository struct {
	handle db.DBTX
}

func NewRepository(handle db.DBTX) *Repository {
	return &Repository{handle}
}

func (r *Repository) FindByID(ctx context.Context, id string) (User, error) {
	query := `
	SELECT
		id,
		role_id,
		created_at,
		updated_at,
		deleted_at
	FROM users
	WHERE id = $1 AND deleted_at IS NULL
	`
	u := User{}
	if err := r.handle.QueryRowContext(ctx, query, id).Scan(
		&u.ID,
		&u.RoleID,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.DeletedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return u, customerror.NewError(
				"not found",
				err,
				customerror.ItemNotFound,
			)
		}
		return u, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return u, nil
}

func (r *Repository) RegisterNewUser(ctx context.Context, id string, role int) error {
	query := `
	INSERT INTO users (id, role_id)
	VALUES ($1, $2)
	ON CONFLICT(id) DO NOTHING
	`
	_, err := r.handle.ExecContext(ctx, query, id, role)
	if err != nil {
		return customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return nil
}
