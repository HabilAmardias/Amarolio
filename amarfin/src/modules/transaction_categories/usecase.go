package transactioncategories

import (
	"amarfin/src/customerror"
	"amarfin/src/db"
	"amarfin/src/usecase"
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

type TransactionRepository interface {
	DeleteRelatedTransactionCategory(ctx context.Context, categoryID string) error
}

type TransactionRepositoryFactory func(db.DBTX) TransactionRepository

type Usecase struct {
	db                           *db.DBHandle
	transactionRepositoryFactory TransactionRepositoryFactory
}

func NewUsecase(db *db.DBHandle, transactionRepositoryFactory TransactionRepositoryFactory) *Usecase {
	return &Usecase{db, transactionRepositoryFactory}
}

func (u *Usecase) GetList(ctx context.Context, search string, page int, limit int) ([]TransactionCategoryDetail, error) {
	tcr := NewRepository(u.db)

	tcs, err := tcr.GetList(ctx, search, page, limit)
	if err != nil {
		return nil, err
	}

	r := []TransactionCategoryDetail{}
	for _, tc := range tcs {
		r = append(r, TransactionCategoryDetail{
			ID:           tc.ID,
			CategoryName: tc.CategoryName,
		})
	}
	return r, nil
}

func (u *Usecase) Update(ctx context.Context, id string, newName string) (TransactionCategoryDetail, error) {
	cleaned := u.cleanName(newName)
	tcr := NewRepository(u.db)

	_, err := tcr.FindByID(ctx, id)
	if err != nil {
		return TransactionCategoryDetail{}, err
	}

	exist, err := tcr.IsExistByName(ctx, cleaned)
	if err != nil {
		return TransactionCategoryDetail{}, err
	}
	if exist {
		return TransactionCategoryDetail{}, customerror.NewError(
			"category name already exist",
			errors.New("category name already exist"),
			customerror.InvalidAction,
		)
	}

	tc, err := tcr.UpdateName(ctx, cleaned, id)
	if err != nil {
		return TransactionCategoryDetail{}, err
	}

	return TransactionCategoryDetail{
		ID:           tc.ID,
		CategoryName: tc.CategoryName,
	}, nil
}

func (u *Usecase) Delete(ctx context.Context, id string) error {
	tcr := NewRepository(u.db)

	_, err := tcr.FindByID(ctx, id)
	if err != nil {
		return err
	}
	return usecase.WithTransaction(u.db, func(tx db.DBTX) error {
		newTcr := NewRepository(tx)
		tr := u.transactionRepositoryFactory(tx)

		if err := tr.DeleteRelatedTransactionCategory(ctx, id); err != nil {
			return err
		}

		return newTcr.Delete(ctx, id)
	})
}

func (u *Usecase) Create(ctx context.Context, name string) (TransactionCategoryDetail, error) {
	cleaned := u.cleanName(name)
	tcr := NewRepository(u.db)

	exist, err := tcr.IsExistByName(ctx, cleaned)
	if err != nil {
		return TransactionCategoryDetail{}, err
	}
	if exist {
		return TransactionCategoryDetail{}, customerror.NewError(
			"category already exist",
			errors.New("category already exist"),
			customerror.InvalidAction,
		)
	}
	uuid, err := uuid.NewRandom()
	if err != nil {
		return TransactionCategoryDetail{}, customerror.NewError(
			"something went wrong",
			err,
			customerror.CommonErr,
		)
	}
	tc, err := tcr.Create(ctx, uuid.String(), cleaned)
	if err != nil {
		return TransactionCategoryDetail{}, err
	}
	return TransactionCategoryDetail{
		ID:           tc.ID,
		CategoryName: tc.CategoryName,
	}, nil
}

func (u *Usecase) cleanName(name string) string {
	return strings.ToLower(
		strings.ReplaceAll(name, " ", "_"),
	)
}
