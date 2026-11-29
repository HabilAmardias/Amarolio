package transactions

import (
	"amarfin/src/customerror"
	"amarfin/src/db"
	"context"
	"errors"

	"github.com/google/uuid"
)

type TransactionCategoryRepository interface {
	FindNameByID(
		ctx context.Context,
		id string,
	) (string, error)
}

type TransactionCategoryRepositoryFactory func(db.DBTX) TransactionCategoryRepository

type TransactionUseCase struct {
	dbHandle                             *db.DBHandle
	transactionCategoryRepositoryFactory TransactionCategoryRepositoryFactory
}

func NewTransactionUseCase(db *db.DBHandle, transactionCategoryRepositoryFactory TransactionCategoryRepositoryFactory) *TransactionUseCase {
	return &TransactionUseCase{dbHandle: db, transactionCategoryRepositoryFactory: transactionCategoryRepositoryFactory}
}

func (tus *TransactionUseCase) Delete(
	ctx context.Context,
	id string,
	userID string,
) error {
	_, err := uuid.Parse(id)
	if err != nil {
		return customerror.NewError(
			"invalid transaction",
			err,
			customerror.InvalidAction,
		)
	}

	_, err = uuid.Parse(userID)
	if err != nil {
		return customerror.NewError(
			"invalid credentials",
			err,
			customerror.Unauthenticate,
		)
	}

	tr := NewTransactionRepository(tus.dbHandle)

	t, err := tr.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if t.UserID != userID {
		return customerror.NewError(
			"unauthorized access",
			errors.New("transaction does not belong to the user"),
			customerror.ForbiddenAction,
		)
	}

	return tr.Delete(ctx, id)
}

func (tus *TransactionUseCase) Create(
	ctx context.Context,
	amount uint64,
	userID string,
	transactionCategoryID string,
	description string,
	schedulerID *string,
	scheduledFor *string,
) (TransactionDetail, error) {

	id, err := uuid.NewRandom()
	if err != nil {
		return TransactionDetail{}, customerror.NewError(
			"something went wrong",
			err,
			customerror.CommonErr,
		)
	}
	idParsed := id.String()

	_, err = uuid.Parse(userID)
	if err != nil {
		return TransactionDetail{}, customerror.NewError(
			"invalid user",
			err,
			customerror.Unauthenticate,
		)
	}

	tcr := tus.transactionCategoryRepositoryFactory(tus.dbHandle)
	tr := NewTransactionRepository(tus.dbHandle)

	categoryName, err := tcr.FindNameByID(ctx, transactionCategoryID)
	if err != nil {
		return TransactionDetail{}, err
	}

	t, err := tr.Create(
		ctx,
		idParsed,
		amount,
		userID,
		transactionCategoryID,
		description,
		schedulerID,
		scheduledFor,
	)
	if err != nil {
		return TransactionDetail{}, err
	}

	return TransactionDetail{
		ID:                      t.ID,
		Amount:                  t.Amount,
		UserID:                  t.UserID,
		TransactionCategoryID:   &transactionCategoryID,
		TransactionCategoryName: &categoryName,
		Description:             t.Description,
	}, nil
}
