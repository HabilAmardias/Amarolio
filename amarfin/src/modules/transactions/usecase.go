package transactions

import (
	"amarfin/src/customerror"
	"amarfin/src/db"
	"amarfin/src/usecase"
	"context"
	"errors"
	"time"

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

func (tus *Usecase) GetTransactionList(ctx context.Context, userID string, lastID *string, limit int) ([]TransactionDetail, error) {
	r := NewRepository(tus.dbHandle)

	var lastCreatedAt *int64 = nil
	if lastID != nil {
		t, err := r.FindByID(ctx, *lastID, false)
		if err != nil {
			return nil, err
		}
		if t.UserID != userID {
			return nil, customerror.NewError(
				"forbidden",
				errors.New("transaction does not belong to the user"),
				customerror.ForbiddenAction,
			)
		}
		lastCreatedAt = &t.CreatedAt
	}

	return r.GetTransactionList(ctx, userID, limit, lastCreatedAt, lastID)
}

func (tus *Usecase) GetThisMonthExpenseGroupedByCategory(
	ctx context.Context,
	timeZone string,
	userID string,
) ([]TransactionAmountByCategory, error) {
	var totalAmount []TransactionAmountByCategory = []TransactionAmountByCategory{}

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return totalAmount, customerror.NewError(
			"invalid timezone",
			err,
			customerror.InvalidAction,
		)
	}

	clientTime := time.Now().UTC().In(loc)

	// 1st day of current month at 00:00:00 in client's timezone
	monthStart := time.Date(
		clientTime.Year(),
		clientTime.Month(),
		1,
		0, 0, 0, 0,
		loc,
	)

	// last day of current month at 23:59:59 in client's timezone
	monthEnd := time.Date(
		clientTime.Year(),
		clientTime.Month()+1,
		0,
		23, 59, 59, 0,
		loc,
	)

	tr := NewRepository(tus.dbHandle)
	return tr.GetSumOfExpenseByRangeAndCategory(ctx, userID, monthStart.Unix(), monthEnd.Unix())
}

func (tus *Usecase) GetThisMonthIncomeGroupedByCategory(
	ctx context.Context,
	timeZone string,
	userID string,
) ([]TransactionAmountByCategory, error) {
	var totalAmount []TransactionAmountByCategory = []TransactionAmountByCategory{}

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return totalAmount, customerror.NewError(
			"invalid timezone",
			err,
			customerror.InvalidAction,
		)
	}

	clientTime := time.Now().UTC().In(loc)

	// 1st day of current month at 00:00:00 in client's timezone
	monthStart := time.Date(
		clientTime.Year(),
		clientTime.Month(),
		1,
		0, 0, 0, 0,
		loc,
	)

	// last day of current month at 23:59:59 in client's timezone
	monthEnd := time.Date(
		clientTime.Year(),
		clientTime.Month()+1,
		0,
		23, 59, 59, 0,
		loc,
	)

	tr := NewRepository(tus.dbHandle)
	return tr.GetSumOfIncomeByRangeAndCategory(ctx, userID, monthStart.Unix(), monthEnd.Unix())
}

func (tus *Usecase) GetThisWeekExpenseGroupedByCategory(
	ctx context.Context,
	timeZone string,
	userID string,
) ([]TransactionAmountByCategory, error) {
	var totalAmount []TransactionAmountByCategory = []TransactionAmountByCategory{}

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return totalAmount, customerror.NewError(
			"invalid timezone",
			err,
			customerror.InvalidAction,
		)
	}

	clientTime := time.Now().UTC().In(loc)

	daysSinceMonday := (int(clientTime.Weekday()) + 6) % 7
	monday := clientTime.AddDate(0, 0, -daysSinceMonday)

	mondayStart := time.Date(
		monday.Year(),
		monday.Month(),
		monday.Day(),
		0,
		0,
		0,
		0,
		monday.Location(),
	) // start of week (monday) client time 00:00

	sundayStart := mondayStart.AddDate(0, 0, 6) // end of week (sunday) client time 23:59
	sundayEnd := time.Date(
		sundayStart.Year(),
		sundayStart.Month(),
		sundayStart.Day(),
		23, 59, 59, 0,
		sundayStart.Location(),
	)

	tr := NewRepository(tus.dbHandle)
	return tr.GetSumOfExpenseByRangeAndCategory(ctx, userID, mondayStart.Unix(), sundayEnd.Unix())
}

func (tus *Usecase) GetThisWeekIncomeGroupedByCategory(
	ctx context.Context,
	timeZone string,
	userID string,
) ([]TransactionAmountByCategory, error) {
	var totalAmount []TransactionAmountByCategory = []TransactionAmountByCategory{}

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return totalAmount, customerror.NewError(
			"invalid timezone",
			err,
			customerror.InvalidAction,
		)
	}

	clientTime := time.Now().UTC().In(loc)

	daysSinceMonday := (int(clientTime.Weekday()) + 6) % 7
	monday := clientTime.AddDate(0, 0, -daysSinceMonday)

	mondayStart := time.Date(
		monday.Year(),
		monday.Month(),
		monday.Day(),
		0,
		0,
		0,
		0,
		monday.Location(),
	) // start of week (monday) client time 00:00

	sundayStart := mondayStart.AddDate(0, 0, 6) // end of week (sunday) client time 23:59
	sundayEnd := time.Date(
		sundayStart.Year(),
		sundayStart.Month(),
		sundayStart.Day(),
		23, 59, 59, 0,
		sundayStart.Location(),
	)

	tr := NewRepository(tus.dbHandle)
	return tr.GetSumOfIncomeByRangeAndCategory(ctx, userID, mondayStart.Unix(), sundayEnd.Unix())
}

func (tus *Usecase) GetTodayExpenseGroupedByCategory(
	ctx context.Context,
	timeZone string,
	userID string,
) ([]TransactionAmountByCategory, error) {
	var totalAmount []TransactionAmountByCategory = []TransactionAmountByCategory{}

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return totalAmount, customerror.NewError(
			"invalid timezone",
			err,
			customerror.InvalidAction,
		)
	}

	clientTime := time.Now().UTC().In(loc)

	startOfDay := time.Date(
		clientTime.Year(),
		clientTime.Month(),
		clientTime.Day(),
		0,
		0,
		0,
		0,
		clientTime.Location(),
	) // today client time 00:00
	endOfDay := startOfDay.Add(23 * time.Hour).Add(59 * time.Minute).Add(59 * time.Second) // today client time 23:59

	tr := NewRepository(tus.dbHandle)
	return tr.GetSumOfExpenseByRangeAndCategory(ctx, userID, startOfDay.Unix(), endOfDay.Unix())
}

func (tus *Usecase) GetTodayIncomeGroupedByCategory(
	ctx context.Context,
	timeZone string,
	userID string,
) ([]TransactionAmountByCategory, error) {
	var totalAmount []TransactionAmountByCategory = []TransactionAmountByCategory{}

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return totalAmount, customerror.NewError(
			"invalid timezone",
			err,
			customerror.InvalidAction,
		)
	}

	clientTime := time.Now().UTC().In(loc)

	startOfDay := time.Date(
		clientTime.Year(),
		clientTime.Month(),
		clientTime.Day(),
		0,
		0,
		0,
		0,
		clientTime.Location(),
	) // today client time 00:00
	endOfDay := startOfDay.Add(23 * time.Hour).Add(59 * time.Minute).Add(59 * time.Second) // today client time 23:59

	tr := NewRepository(tus.dbHandle)
	return tr.GetSumOfIncomeByRangeAndCategory(ctx, userID, startOfDay.Unix(), endOfDay.Unix())
}

func (tus *Usecase) GetThisMonthExpense(
	ctx context.Context,
	timeZone string,
	userID string,
) (int64, error) {
	var totalAmount int64 = 0

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return totalAmount, customerror.NewError(
			"invalid timezone",
			err,
			customerror.InvalidAction,
		)
	}

	clientTime := time.Now().UTC().In(loc)

	// 1st day of current month at 00:00:00 in client's timezone
	monthStart := time.Date(
		clientTime.Year(),
		clientTime.Month(),
		1,
		0, 0, 0, 0,
		loc,
	)

	// last day of current month at 23:59:59 in client's timezone
	monthEnd := time.Date(
		clientTime.Year(),
		clientTime.Month()+1,
		0,
		23, 59, 59, 0,
		loc,
	)

	tr := NewRepository(tus.dbHandle)
	return tr.GetSumOfExpenseByRange(ctx, userID, monthStart.Unix(), monthEnd.Unix())
}

func (tus *Usecase) GetThisMonthIncome(
	ctx context.Context,
	timeZone string,
	userID string,
) (int64, error) {
	var totalAmount int64 = 0

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return totalAmount, customerror.NewError(
			"invalid timezone",
			err,
			customerror.InvalidAction,
		)
	}

	clientTime := time.Now().UTC().In(loc)

	// 1st day of current month at 00:00:00 in client's timezone
	monthStart := time.Date(
		clientTime.Year(),
		clientTime.Month(),
		1,
		0, 0, 0, 0,
		loc,
	)

	// last day of current month at 23:59:59 in client's timezone
	monthEnd := time.Date(
		clientTime.Year(),
		clientTime.Month()+1,
		0,
		23, 59, 59, 0,
		loc,
	)

	tr := NewRepository(tus.dbHandle)
	return tr.GetSumOfIncomeByRange(ctx, userID, monthStart.Unix(), monthEnd.Unix())
}

func (tus *Usecase) GetThisWeekExpense(
	ctx context.Context,
	timeZone string,
	userID string,
) (int64, error) {
	var totalAmount int64 = 0

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return totalAmount, customerror.NewError(
			"invalid timezone",
			err,
			customerror.InvalidAction,
		)
	}

	clientTime := time.Now().UTC().In(loc)

	daysSinceMonday := (int(clientTime.Weekday()) + 6) % 7
	monday := clientTime.AddDate(0, 0, -daysSinceMonday)

	mondayStart := time.Date(
		monday.Year(),
		monday.Month(),
		monday.Day(),
		0,
		0,
		0,
		0,
		monday.Location(),
	) // start of week (monday) client time 00:00

	sundayStart := mondayStart.AddDate(0, 0, 6) // end of week (sunday) client time 23:59
	sundayEnd := time.Date(
		sundayStart.Year(),
		sundayStart.Month(),
		sundayStart.Day(),
		23, 59, 59, 0,
		sundayStart.Location(),
	)

	tr := NewRepository(tus.dbHandle)
	return tr.GetSumOfExpenseByRange(ctx, userID, mondayStart.Unix(), sundayEnd.Unix())
}

func (tus *Usecase) GetThisWeekIncome(
	ctx context.Context,
	timeZone string,
	userID string,
) (int64, error) {
	var totalAmount int64 = 0

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return totalAmount, customerror.NewError(
			"invalid timezone",
			err,
			customerror.InvalidAction,
		)
	}

	clientTime := time.Now().UTC().In(loc)

	daysSinceMonday := (int(clientTime.Weekday()) + 6) % 7
	monday := clientTime.AddDate(0, 0, -daysSinceMonday)

	mondayStart := time.Date(
		monday.Year(),
		monday.Month(),
		monday.Day(),
		0,
		0,
		0,
		0,
		monday.Location(),
	) // start of week (monday) client time 00:00

	sundayStart := mondayStart.AddDate(0, 0, 6) // end of week (sunday) client time 23:59
	sundayEnd := time.Date(
		sundayStart.Year(),
		sundayStart.Month(),
		sundayStart.Day(),
		23, 59, 59, 0,
		sundayStart.Location(),
	)

	tr := NewRepository(tus.dbHandle)
	return tr.GetSumOfIncomeByRange(ctx, userID, mondayStart.Unix(), sundayEnd.Unix())
}

func (tus *Usecase) GetTodayExpense(
	ctx context.Context,
	timeZone string,
	userID string,
) (int64, error) {
	var totalAmount int64 = 0

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return totalAmount, customerror.NewError(
			"invalid timezone",
			err,
			customerror.InvalidAction,
		)
	}

	clientTime := time.Now().UTC().In(loc)

	startOfDay := time.Date(
		clientTime.Year(),
		clientTime.Month(),
		clientTime.Day(),
		0,
		0,
		0,
		0,
		clientTime.Location(),
	) // today client time 00:00
	endOfDay := startOfDay.Add(23 * time.Hour).Add(59 * time.Minute).Add(59 * time.Second) // today client time 23:59

	tr := NewRepository(tus.dbHandle)
	return tr.GetSumOfExpenseByRange(ctx, userID, startOfDay.Unix(), endOfDay.Unix())
}

func (tus *Usecase) GetTodayIncome(
	ctx context.Context,
	timeZone string,
	userID string,
) (int64, error) {
	var totalAmount int64 = 0

	loc, err := time.LoadLocation(timeZone)
	if err != nil {
		return totalAmount, customerror.NewError(
			"invalid timezone",
			err,
			customerror.InvalidAction,
		)
	}

	clientTime := time.Now().UTC().In(loc)

	startOfDay := time.Date(
		clientTime.Year(),
		clientTime.Month(),
		clientTime.Day(),
		0,
		0,
		0,
		0,
		clientTime.Location(),
	) // today client time 00:00
	endOfDay := startOfDay.Add(23 * time.Hour).Add(59 * time.Minute).Add(59 * time.Second) // today client time 23:59

	tr := NewRepository(tus.dbHandle)
	return tr.GetSumOfIncomeByRange(ctx, userID, startOfDay.Unix(), endOfDay.Unix())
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
	amount *int64,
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

		t, err = r.Update(ctx, id, amount, categoryID, desc)
		if err != nil {
			return err
		}
		if t.TransactionCategoryID != nil {
			tcr := tus.transactionCategoryRepositoryFactory(tx)
			found, err := tcr.FindNameByID(ctx, *t.TransactionCategoryID)
			if err != nil {
				return err
			}
			name = &found
		}
		return nil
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
	amount int64,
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
