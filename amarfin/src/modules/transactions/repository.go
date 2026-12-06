package transactions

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
	return &Repository{handle}
}

func (tr *Repository) Update(ctx context.Context, id string, amount *uint64, categoryID *string, desc *string) (Transaction, error) {
	now := time.Now().String()
	query := `
	UPDATE transactions
	SET
		amount = COALESCE($1, amount),
		transaction_category_id = COALESCE($2, transaction_category_id),
		description = COALESCE($3, description),
		updated_at = $4
	WHERE id = $5 AND deleted_at IS NULL
	RETURNING id, amount, user_id, transaction_category_id, description, scheduler_id, scheduler_for, created_at, updated_at, deleted_at
	`
	t := Transaction{}
	if err := tr.handle.QueryRowContext(ctx, query, amount, categoryID, desc, now, id).Scan(
		&t.ID,
		&t.Amount,
		&t.UserID,
		&t.TransactionCategoryID,
		&t.Description,
		&t.SchedulerID,
		&t.ScheduledFor,
		&t.CreatedAt,
		&t.UpdatedAt,
		&t.DeletedAt,
	); err != nil {
		return t, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return t, nil
}

func (tr *Repository) DeleteRelatedTransactionCategory(ctx context.Context, categoryID string) error {
	now := time.Now().String()
	query := `
	UPDATE transactions
	SET transaction_category_id = NULL and updated_at = $1
	WHERE transaction_category_id = $2
	`
	_, err := tr.handle.ExecContext(ctx, query, now, categoryID)
	if err != nil {
		return customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return nil
}

func (tr *Repository) FindByID(ctx context.Context, id string, lock bool) (Transaction, error) {
	t := Transaction{}
	query := `
	SELECT
		id,
		amount,
		user_id,
		transaction_category_id,
		description,
		scheduler_id,
		scheduled_for,
		created_at,
		updated_at,
		deleted_at
	FROM transactions
	WHERE id = $1 AND deleted_at IS NULL
	`
	if lock {
		query += " FOR UPDATE"
	}
	if err := tr.handle.QueryRowContext(ctx, query, id).Scan(
		&t.ID,
		&t.Amount,
		&t.UserID,
		&t.TransactionCategoryID,
		&t.Description,
		&t.SchedulerID,
		&t.ScheduledFor,
		&t.CreatedAt,
		&t.UpdatedAt,
		&t.DeletedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return t, customerror.NewError(
				"transaction not found",
				err,
				customerror.ItemNotFound,
			)
		}
		return t, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return t, nil
}

func (tr *Repository) Delete(ctx context.Context, id string) error {
	now := time.Now().String()
	query := `
	UPDATE transactions
	SET deleted_at = $1
	WHERE id = $2 AND deleted_at IS NULL
	`
	_, err := tr.handle.ExecContext(ctx, query, now, id)
	if err != nil {
		return customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return nil
}

func (tr *Repository) Create(
	ctx context.Context,
	id string,
	amount uint64,
	userID string,
	transactionCategoryID *string,
	description string,
	schedulerID *string,
	scheduledFor *string,
) (Transaction, error) {
	t := Transaction{}
	now := time.Now().String()

	query := `
	INSERT INTO transactions (id, amount, user_id, transaction_category_id, description, scheduler_id, scheduled_for, created_at, updated_at, deleted_at)
	VALUES
	($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	RETURNING id, amount, user_id, description, scheduler_id, scheduled_for, created_at, updated_at, deleted_at
	`

	if err := tr.handle.QueryRowContext(
		ctx,
		query,
		id,
		amount,
		userID,
		transactionCategoryID,
		description,
		schedulerID,
		scheduledFor,
		now,
		now,
		nil,
	).Scan(
		&t.ID,
		&t.Amount,
		&t.UserID,
		&t.TransactionCategoryID,
		&t.Description,
		&t.SchedulerID,
		&t.ScheduledFor,
		&t.CreatedAt,
		&t.UpdatedAt,
		&t.DeletedAt,
	); err != nil {
		return t, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return t, nil
}
