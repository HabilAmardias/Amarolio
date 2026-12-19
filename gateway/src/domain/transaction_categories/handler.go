package transactioncategories

import (
	"amarolio-gateway/src/constants"
	"amarolio-gateway/src/customerrors"
	"amarolio-gateway/src/dto"
	"amarolio-gateway/src/handlers"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

type TransactionCategoryServiceItf interface {
	GetList(userID string, name *string, page int64, limit int64) (TransactionCategoryList, error)
	Create(userID string, name string) (TransactionCategoryDetail, error)
	Update(userID string, id string, name string) (TransactionCategoryDetail, error)
	Delete(userID string, id string) (string, error)
}

type TransactionCategoryHandlerImpl struct {
	tcs TransactionCategoryServiceItf
}

func NewTransactionCategoryHandler(tcs TransactionCategoryServiceItf) *TransactionCategoryHandlerImpl {
	return &TransactionCategoryHandlerImpl{tcs}
}

func (tch *TransactionCategoryHandlerImpl) GetList(ctx fiber.Ctx) error {
	req := new(GetCategoryListReq)
	if err := ctx.Bind().Query(req); err != nil {
		return err
	}
	claim, err := handlers.GetAuthPayload(ctx, constants.AUTH_CLAIM_KEY)
	if err != nil {
		return err
	}
	list, err := tch.tcs.GetList(claim.Subject, req.Name, req.Page, req.Limit)
	if err != nil {
		return err
	}
	return ctx.Status(http.StatusOK).JSON(dto.ServerResponse[dto.PaginateOffsetRes[TransactionCategoryRes]]{
		Success: true,
		Data: dto.PaginateOffsetRes[TransactionCategoryRes]{
			Entries:  toTransactionCategoryResList(list.Entries),
			PageInfo: list.PageInfo,
		},
	})
}

func (tch *TransactionCategoryHandlerImpl) Create(ctx fiber.Ctx) error {
	req := new(CategoryNameReq)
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
	detail, err := tch.tcs.Create(claim.Subject, req.CategoryName)
	if err != nil {
		return err
	}
	return ctx.Status(http.StatusCreated).JSON(dto.ServerResponse[TransactionCategoryRes]{
		Success: true,
		Data:    TransactionCategoryRes(detail),
	})
}

func (tch *TransactionCategoryHandlerImpl) Update(ctx fiber.Ctx) error {
	req := new(CategoryNameReq)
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
	detail, err := tch.tcs.Update(claim.Subject, ctx.Params("id"), req.CategoryName)
	if err != nil {
		return err
	}
	return ctx.Status(http.StatusOK).JSON(dto.ServerResponse[TransactionCategoryRes]{
		Success: true,
		Data:    TransactionCategoryRes(detail),
	})
}

func (tch *TransactionCategoryHandlerImpl) Delete(ctx fiber.Ctx) error {
	claim, err := handlers.GetAuthPayload(ctx, constants.AUTH_CLAIM_KEY)
	if err != nil {
		return err
	}
	id, err := tch.tcs.Delete(claim.Subject, ctx.Params("id"))
	if err != nil {
		return err
	}
	return ctx.Status(http.StatusOK).JSON(dto.ServerResponse[TransactionCategoryIDRes]{
		Success: true,
		Data:    TransactionCategoryIDRes{ID: id},
	})
}

func toTransactionCategoryResList(entries []TransactionCategoryDetail) []TransactionCategoryRes {
	res := make([]TransactionCategoryRes, 0, len(entries))
	for _, entry := range entries {
		res = append(res, TransactionCategoryRes(entry))
	}
	return res
}
