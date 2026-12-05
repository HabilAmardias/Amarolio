package transactioncategories

import (
	"amarfin/src/customerror"
	"amarfin/src/db"
	"context"
	"database/sql"
	"errors"
	"time"
)

type Repository struct {
	handle db.DBTX
}

func NewRepository(handle db.DBTX) *Repository {
	return &Repository{handle: handle}
}

func (tcr *Repository) UpdateName(ctx context.Context, newName string, id string) (TransactionCategory, error) {
	query := `
	UPDATE transaction_categories
	SET category_name = $1 AND updated_at = $2
	WHERE id = $3 AND deleted_at IS NULL
	RETURNING id, category_name, created_at, updated_at, deleted_at
	`
	now := time.Now().String()
	tc := TransactionCategory{}
	if err := tcr.handle.QueryRowContext(ctx, query, newName, now, id).Scan(
		&tc.ID,
		&tc.CategoryName,
		&tc.CreatedAt,
		&tc.UpdatedAt,
		&tc.DeletedAt,
	); err != nil {
		return tc, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return tc, nil
}

func (tcr *Repository) IsExistByName(ctx context.Context, name string) (bool, error) {
	query := `
	SELECT
		id,
		category_name,
		created_at,
		updated_at,
		deleted_at
	FROM transaction_categories
	WHERE name = $1 AND deleted_at IS NULL
	`
	tc := TransactionCategory{}
	if err := tcr.handle.QueryRowContext(
		ctx,
		query,
		name,
	).Scan(
		&tc.ID,
		&tc.CategoryName,
		&tc.CreatedAt,
		&tc.UpdatedAt,
		&tc.DeletedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return true, nil
}

func (tcr *Repository) FindNameByID(
	ctx context.Context,
	id string,
) (string, error) {
	query := `
	SELECT
		category_name
	FROM transaction_categories
	WHERE id = $1 AND deleted_at IS NULL
	`
	var tcName string

	if err := tcr.handle.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(
		&tcName,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return tcName, customerror.NewError(
				"category not found",
				err,
				customerror.ItemNotFound,
			)
		}
		return tcName, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return tcName, nil
}

func (tcr *Repository) FindByID(
	ctx context.Context,
	id string,
) (TransactionCategory, error) {
	query := `
	SELECT
		id,
		category_name,
		created_at,
		updated_at,
		deleted_at
	FROM transaction_categories
	WHERE id = $1 AND deleted_at IS NULL
	`
	tc := TransactionCategory{}

	if err := tcr.handle.QueryRowContext(
		ctx,
		query,
		id,
	).Scan(
		&tc.ID,
		&tc.CategoryName,
		&tc.CreatedAt,
		&tc.UpdatedAt,
		&tc.DeletedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return tc, customerror.NewError(
				"category not found",
				err,
				customerror.ItemNotFound,
			)
		}
		return tc, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return tc, nil
}

func (tcr *Repository) Delete(
	ctx context.Context,
	id string,
) error {
	now := time.Now().String()
	query := `
	UPDATE transaction_categories
	SET deleted_at = $1
	WHERE id = $2 AND deleted_at IS NULL
	`

	_, err := tcr.handle.ExecContext(ctx, query, now, id)
	if err != nil {
		return customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return nil
}

func (tcr *Repository) Create(
	ctx context.Context,
	id string,
	categoryName string,
) (TransactionCategory, error) {
	now := time.Now().String()
	tc := TransactionCategory{}
	query := `
	INSERT INTO transaction_categories (id, category_name, created_at, updated_at)
	VALUES
	($1, $2, $3, $4)
	RETURNING id, category_name, created_at, updated_at, deleted_at
	`
	if err := tcr.handle.QueryRowContext(
		ctx,
		query,
		id,
		categoryName,
		now,
		now,
	).Scan(
		&tc.ID,
		&tc.CategoryName,
		&tc.CreatedAt,
		&tc.UpdatedAt,
		&tc.DeletedAt,
	); err != nil {
		return tc, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return tc, nil
}
