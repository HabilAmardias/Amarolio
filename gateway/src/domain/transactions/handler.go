package transactions

import (
	"amarolio-gateway/src/constants"
	"amarolio-gateway/src/customerrors"
	"amarolio-gateway/src/dto"
	"amarolio-gateway/src/handlers"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

type TransactionServiceItf interface {
	GetTransactionList(userID string, lastID *string, limit int64) (TransactionList, error)
	GetDetail(userID string, id string) (TransactionDetail, error)
	Create(userID string, amount int64, transactionCategoryID *string, description string) (TransactionDetail, error)
	Update(userID string, id string, amount *int64, transactionCategoryID *string, description *string) (TransactionDetail, error)
	Delete(userID string, id string) (string, error)
	GetDashboard(userID string, timezone string) (TransactionDashboard, error)
}

type TransactionHandlerImpl struct {
	ts TransactionServiceItf
}

func NewTransactionHandler(ts TransactionServiceItf) *TransactionHandlerImpl {
	return &TransactionHandlerImpl{ts}
}

func (th *TransactionHandlerImpl) GetTransactionList(ctx fiber.Ctx) error {
	req := new(GetTransactionListReq)
	if err := ctx.Bind().Query(req); err != nil {
		return err
	}
	claim, err := handlers.GetAuthPayload(ctx, constants.AUTH_CLAIM_KEY)
	if err != nil {
		return err
	}
	var reqLimit int64 = constants.DEFAULT_LIMIT_PAGINATION
	if req.Limit != nil {
		reqLimit = *req.Limit
	}
	list, err := th.ts.GetTransactionList(claim.Subject, req.LastID, reqLimit)
	if err != nil {
		return err
	}
	return ctx.Status(http.StatusOK).JSON(dto.ServerResponse[dto.PaginateRes[TransactionRes, string]]{
		Success: true,
		Data: dto.PaginateRes[TransactionRes, string]{
			Entries:  toTransactionResList(list.Entries),
			PageInfo: list.PageInfo,
		},
	})
}

func (th *TransactionHandlerImpl) GetDetail(ctx fiber.Ctx) error {
	claim, err := handlers.GetAuthPayload(ctx, constants.AUTH_CLAIM_KEY)
	if err != nil {
		return err
	}
	detail, err := th.ts.GetDetail(claim.Subject, ctx.Params("id"))
	if err != nil {
		return err
	}
	return ctx.Status(http.StatusOK).JSON(dto.ServerResponse[TransactionRes]{
		Success: true,
		Data:    TransactionRes(detail),
	})
}

func (th *TransactionHandlerImpl) Create(ctx fiber.Ctx) error {
	req := new(CreateTransactionReq)
	if err := ctx.Bind().JSON(req); err != nil {
		return customerrors.NewError(
			"invalid input",
			err,
			customerrors.InvalidAction,
		)
	}
	claim, err := handlers.GetAuthPayload(ctx, constants.AUTH_CLAIM_KEY)
	if err != nil {
		return err
	}
	detail, err := th.ts.Create(claim.Subject, req.Amount, req.TransactionCategoryID, req.Description)
	if err != nil {
		return err
	}
	return ctx.Status(http.StatusCreated).JSON(dto.ServerResponse[TransactionRes]{
		Success: true,
		Data:    TransactionRes(detail),
	})
}

func (th *TransactionHandlerImpl) Update(ctx fiber.Ctx) error {
	req := new(UpdateTransactionReq)
	if err := ctx.Bind().JSON(req); err != nil {
		return customerrors.NewError(
			"invalid input",
			err,
			customerrors.InvalidAction,
		)
	}
	claim, err := handlers.GetAuthPayload(ctx, constants.AUTH_CLAIM_KEY)
	if err != nil {
		return err
	}
	detail, err := th.ts.Update(claim.Subject, ctx.Params("id"), req.Amount, req.TransactionCategoryID, req.Description)
	if err != nil {
		return err
	}
	return ctx.Status(http.StatusOK).JSON(dto.ServerResponse[TransactionRes]{
		Success: true,
		Data:    TransactionRes(detail),
	})
}

func (th *TransactionHandlerImpl) Delete(ctx fiber.Ctx) error {
	claim, err := handlers.GetAuthPayload(ctx, constants.AUTH_CLAIM_KEY)
	if err != nil {
		return err
	}
	id, err := th.ts.Delete(claim.Subject, ctx.Params("id"))
	if err != nil {
		return err
	}
	return ctx.Status(http.StatusOK).JSON(dto.ServerResponse[TransactionIDRes]{
		Success: true,
		Data:    TransactionIDRes{ID: id},
	})
}

func (th *TransactionHandlerImpl) GetDashboard(ctx fiber.Ctx) error {
	req := new(DashboardReq)
	if err := ctx.Bind().JSON(req); err != nil {
		return customerrors.NewError(
			"invalid input",
			err,
			customerrors.InvalidAction,
		)
	}
	claim, err := handlers.GetAuthPayload(ctx, constants.AUTH_CLAIM_KEY)
	if err != nil {
		return err
	}
	dashboard, err := th.ts.GetDashboard(claim.Subject, req.Timezone)
	if err != nil {
		return err
	}
	return ctx.Status(http.StatusOK).JSON(dto.ServerResponse[TransactionDashboardRes]{
		Success: true,
		Data:    toTransactionDashboardRes(dashboard),
	})
}

func toTransactionResList(entries []TransactionDetail) []TransactionRes {
	res := make([]TransactionRes, 0, len(entries))
	for _, entry := range entries {
		res = append(res, TransactionRes(entry))
	}
	return res
}

func toAmountByCategoryResList(entries []TransactionAmountByCategory) []TransactionAmountByCategoryRes {
	res := make([]TransactionAmountByCategoryRes, 0, len(entries))
	for _, entry := range entries {
		res = append(res, TransactionAmountByCategoryRes(entry))
	}
	return res
}

func toTransactionDashboardRes(d TransactionDashboard) TransactionDashboardRes {
	return TransactionDashboardRes{
		TodayIncome:                       d.TodayIncome,
		TodayExpense:                      d.TodayExpense,
		ThisWeekIncome:                    d.ThisWeekIncome,
		ThisWeekExpense:                   d.ThisWeekExpense,
		ThisMonthIncome:                   d.ThisMonthIncome,
		ThisMonthExpense:                  d.ThisMonthExpense,
		TodayIncomeGroupedByCategory:      toAmountByCategoryResList(d.TodayIncomeGroupedByCategory),
		TodayExpenseGroupedByCategory:     toAmountByCategoryResList(d.TodayExpenseGroupedByCategory),
		ThisWeekIncomeGroupedByCategory:   toAmountByCategoryResList(d.ThisWeekIncomeGroupedByCategory),
		ThisWeekExpenseGroupedByCategory:  toAmountByCategoryResList(d.ThisWeekExpenseGroupedByCategory),
		ThisMonthIncomeGroupedByCategory:  toAmountByCategoryResList(d.ThisMonthIncomeGroupedByCategory),
		ThisMonthExpenseGroupedByCategory: toAmountByCategoryResList(d.ThisMonthExpenseGroupedByCategory),
	}
}
