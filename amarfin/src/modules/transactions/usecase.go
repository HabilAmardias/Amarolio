package transactions

import (
	"amarfin/src/customerror"
	"amarfin/src/db"
	"amarfin/src/usecase"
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

type Usecase struct {
	dbHandle                             *db.DBHandle
	transactionCategoryRepositoryFactory TransactionCategoryRepositoryFactory
}

func NewUsecase(db *db.DBHandle, transactionCategoryRepositoryFactory TransactionCategoryRepositoryFactory) *Usecase {
	return &Usecase{dbHandle: db, transactionCategoryRepositoryFactory: transactionCategoryRepositoryFactory}
}

func (tus *Usecase) GetDetail(
	ctx context.Context,
	id string,
	userID string,
) (TransactionDetail, error) {
	tr := NewRepository(tus.dbHandle)

	t, err := tr.FindByID(
		ctx,
		id,
		false,
	)
	if err != nil {
		return TransactionDetail{}, err
	}
	if t.UserID != userID {
		return TransactionDetail{}, customerror.NewError(
			"forbidden",
			errors.New("transaction does not belong to the user"),
			customerror.ForbiddenAction,
		)
	}

	var name *string = nil
	if t.TransactionCategoryID != nil {
		tcr := tus.transactionCategoryRepositoryFactory(tus.dbHandle)
		found, err := tcr.FindNameByID(ctx, *t.TransactionCategoryID)
		if err != nil {
			return TransactionDetail{}, err
		}
		name = &found
	}

	return TransactionDetail{
		ID:                      t.ID,
		UserID:                  t.UserID,
		Amount:                  t.Amount,
		Description:             t.Description,
		TransactionCategoryID:   t.TransactionCategoryID,
		TransactionCategoryName: name,
	}, nil
}

func (tus *Usecase) Update(
	ctx context.Context,
	userID string,
	amount *uint64,
	categoryID *string,
	desc *string,
	id string,
) (TransactionDetail, error) {
	var (
		err  error
		t    Transaction
		name *string = nil
	)

	if err := usecase.WithTransaction(tus.dbHandle, func(tx db.DBTX) error {
		r := NewRepository(tx)

		t, err = r.FindByID(ctx, id, true)
		if err != nil {
			return err
		}

		if t.SchedulerID != nil {
			return customerror.NewError(
				"scheduled transaction cannot be updated",
				errors.New("scheduled transaction cannot be updated"),
				customerror.InvalidAction,
			)
		}

		if t.ScheduledFor != nil {
			return customerror.NewError(
				"scheduled transaction cannot be updated",
				errors.New("scheduled transaction cannot be updated"),
				customerror.InvalidAction,
			)
		}

		if t.UserID != userID {
			return customerror.NewError(
				"forbidden",
				errors.New("transaction does not belong to the user"),
				customerror.ForbiddenAction,
			)
		}

		if categoryID != nil {
			tcr := tus.transactionCategoryRepositoryFactory(tx)
			found, err := tcr.FindNameByID(ctx, *categoryID)
			if err != nil {
				return err
			}
			name = &found
		}

		t, err = r.Update(ctx, id, amount, categoryID, desc)
		return err
	}); err != nil {
		return TransactionDetail{}, err
	}

	return TransactionDetail{
		ID:                      t.ID,
		Amount:                  t.Amount,
		UserID:                  t.UserID,
		Description:             t.Description,
		TransactionCategoryID:   t.TransactionCategoryID,
		TransactionCategoryName: name,
	}, nil
}

func (tus *Usecase) Delete(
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

	tr := NewRepository(tus.dbHandle)

	t, err := tr.FindByID(ctx, id, false)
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

func (tus *Usecase) Create(
	ctx context.Context,
	amount uint64,
	userID string,
	transactionCategoryID *string,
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
	tr := NewRepository(tus.dbHandle)

	var categoryName *string = nil
	if transactionCategoryID != nil {
		tcr := tus.transactionCategoryRepositoryFactory(tus.dbHandle)
		found, err := tcr.FindNameByID(ctx, *transactionCategoryID)
		if err != nil {
			return TransactionDetail{}, err
		}
		categoryName = &found
	}

	t, err := tr.Create(
		ctx,
		id.String(),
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
		TransactionCategoryID:   transactionCategoryID,
		TransactionCategoryName: categoryName,
		Description:             t.Description,
	}, nil
}
