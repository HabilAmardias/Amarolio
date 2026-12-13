package transactions

import (
	"amarfin/src/customerror"
	"amarfin/src/db"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type Repository struct {
	handle db.DBTX
}

func NewRepository(handle db.DBTX) *Repository {
	return &Repository{handle}
}

func (tr *Repository) GetTransactionList(ctx context.Context, userID string, limit int, lastCreatedAt *int64, lastID *string) ([]TransactionDetail, error) {
	args := []any{userID}
	query := `
	SELECT
		t.id,
		t.amount,
		t.user_id,
		t.description,
		t.transaction_category_id,
		tc.category_name
	FROM transactions t
	LEFT JOIN transaction_categories tc ON t.transaction_category_id = tc.id
	WHERE t.user_id = $1 AND t.deleted_at IS NULL
	`
	if lastCreatedAt != nil && lastID != nil {
		args = append(args, *lastCreatedAt, *lastID)
		createdAtIdx := len(args) - 1
		idIdx := len(args)
		query += fmt.Sprintf(
			" AND (t.created_at < $%d OR (t.created_at = $%d AND t.id < $%d))",
			createdAtIdx,
			createdAtIdx,
			idIdx,
		)
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY t.created_at DESC, t.id DESC LIMIT $%d", len(args))

	tds := make([]TransactionDetail, 0, limit)
	rows, err := tr.handle.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	defer rows.Close()
	for rows.Next() {
		var td TransactionDetail
		if err := rows.Scan(
			&td.ID,
			&td.Amount,
			&td.UserID,
			&td.Description,
			&td.TransactionCategoryID,
			&td.TransactionCategoryName,
		); err != nil {
			return nil, customerror.NewError(
				"something went wrong",
				err,
				customerror.DatabaseExecutionErr,
			)
		}
		tds = append(tds, td)
	}

	return tds, nil
}

func (tr *Repository) GetSumOfIncomeByRangeAndCategory(ctx context.Context, userID string, startEpoch int64, endEpoch int64) ([]TransactionAmountByCategory, error) {
	var els []TransactionAmountByCategory = []TransactionAmountByCategory{}
	query := `
	SELECT
		COALESCE(SUM(t.amount), 0),
		t.transaction_category_id,
		tc.category_name
	FROM transactions t
	LEFT JOIN transaction_categories tc ON tc.id = t.transaction_category_id
	WHERE t.amount > 0 AND t.created_at >= $1 AND t.created_at <= $2 AND t.user_id = $3 AND t.deleted_at IS NULL
	GROUP BY t.transaction_category_id, tc.category_name
	`
	rows, err := tr.handle.QueryContext(ctx, query, startEpoch, endEpoch, userID)
	if err != nil {
		return nil, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	defer rows.Close()
	for rows.Next() {
		var e TransactionAmountByCategory
		if err := rows.Scan(
			&e.Amount,
			&e.TransactionCategoryID,
			&e.TransactionCategoryName,
		); err != nil {
			return nil, customerror.NewError(
				"something went wrong",
				err,
				customerror.DatabaseExecutionErr,
			)
		}
		els = append(els, e)
	}
	return els, nil
}

func (tr *Repository) GetSumOfExpenseByRangeAndCategory(ctx context.Context, userID string, startEpoch int64, endEpoch int64) ([]TransactionAmountByCategory, error) {
	var els []TransactionAmountByCategory = []TransactionAmountByCategory{}
	query := `
	SELECT
		COALESCE(SUM(t.amount), 0),
		t.transaction_category_id,
		tc.category_name
	FROM transactions t
	LEFT JOIN transaction_categories tc ON tc.id = t.transaction_category_id
	WHERE t.amount < 0 AND t.created_at >= $1 AND t.created_at <= $2 AND t.user_id = $3 AND t.deleted_at IS NULL
	GROUP BY t.transaction_category_id, tc.category_name
	`
	rows, err := tr.handle.QueryContext(ctx, query, startEpoch, endEpoch, userID)
	if err != nil {
		return nil, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	defer rows.Close()
	for rows.Next() {
		var e TransactionAmountByCategory
		if err := rows.Scan(
			&e.Amount,
			&e.TransactionCategoryID,
			&e.TransactionCategoryName,
		); err != nil {
			return nil, customerror.NewError(
				"something went wrong",
				err,
				customerror.DatabaseExecutionErr,
			)
		}
		els = append(els, e)
	}
	return els, nil
}

func (tr *Repository) GetSumOfExpenseByRange(ctx context.Context, userID string, startEpoch int64, endEpoch int64) (int64, error) {
	var totalAmount int64 = 0
	query := `
	SELECT
		COALESCE(SUM(amount), 0)
	FROM transactions
	WHERE amount < 0 AND created_at >= $1 AND created_at <= $2 AND user_id = $3 AND deleted_at IS NULL
	`
	if err := tr.handle.QueryRowContext(ctx, query, startEpoch, endEpoch, userID).Scan(
		&totalAmount,
	); err != nil {
		return totalAmount, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return totalAmount, nil
}

func (tr *Repository) GetSumOfIncomeByRange(ctx context.Context, userID string, startEpoch int64, endEpoch int64) (int64, error) {
	var totalAmount int64 = 0
	query := `
	SELECT
		COALESCE(SUM(amount), 0)
	FROM transactions
	WHERE amount > 0 AND created_at >= $1 AND created_at <= $2 AND user_id = $3 AND deleted_at IS NULL
	`
	if err := tr.handle.QueryRowContext(ctx, query, startEpoch, endEpoch, userID).Scan(
		&totalAmount,
	); err != nil {
		return totalAmount, customerror.NewError(
			"something went wrong",
			err,
			customerror.DatabaseExecutionErr,
		)
	}
	return totalAmount, nil
}

func (tr *Repository) Update(ctx context.Context, id string, amount *int64, categoryID *string, desc *string) (Transaction, error) {
	now := time.Now().Unix()
	query := `
	UPDATE transactions
	SET
		amount = COALESCE($1, amount),
		transaction_category_id = COALESCE($2, transaction_category_id),
		description = COALESCE($3, description),
		updated_at = $4
	WHERE id = $5 AND deleted_at IS NULL
	RETURNING id, amount, user_id, transaction_category_id, description, scheduler_id, scheduled_for, created_at, updated_at, deleted_at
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
	now := time.Now().Unix()
	query := `
	UPDATE transactions
	SET transaction_category_id = NULL, updated_at = $1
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
	now := time.Now().Unix()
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
	amount int64,
	userID string,
	transactionCategoryID *string,
	description string,
	schedulerID *string,
	scheduledFor *string,
) (Transaction, error) {
	t := Transaction{}

	query := `
	INSERT INTO transactions (id, amount, user_id, transaction_category_id, description, scheduler_id, scheduled_for)
	VALUES
	($1, $2, $3, $4, $5, $6, $7)
	RETURNING id, amount, user_id, transaction_category_id, description, scheduler_id, scheduled_for, created_at, updated_at, deleted_at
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
