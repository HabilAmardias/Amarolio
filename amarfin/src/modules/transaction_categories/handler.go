package transactioncategories

import (
	"amarfin/src/customerror"
	"amarfin/src/dto"
	"amarfin/src/handler"
	"context"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type UseCaseItf interface {
	Delete(ctx context.Context, id string) error
	GetList(ctx context.Context, search string, page int, limit int) ([]TransactionCategoryDetail, error)
	Create(ctx context.Context, name string) (TransactionCategoryDetail, error)
	Update(ctx context.Context, id string, newName string) (TransactionCategoryDetail, error)
}

type Handler struct {
	uc UseCaseItf
}

func NewHandler(uc UseCaseItf) *Handler {
	return &Handler{uc}
}

func (h *Handler) GetList(w http.ResponseWriter, r *http.Request) {
	limit, err := handler.ConvertQueryToInt("limit", r)
	if err != nil {
		r = handler.Error(err, r)
		return
	}
	page, err := handler.ConvertQueryToInt("page", r)
	if err != nil {
		r = handler.Error(err, r)
		return
	}
	name := r.URL.Query().Get("category_name")

	req := GetCategoryListReq{
		Name: name,
		OffsetReq: dto.OffsetReq{
			Limit: limit,
			Page:  page,
		},
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		r = handler.Error(err, r)
		return
	}

	tcds, err := h.uc.GetList(r.Context(), req.Name, req.Page, req.Limit)
	if err != nil {
		r = handler.Error(err, r)
		return
	}

	el := []TransactionCategoryDetailRes{}
	for _, tcd := range tcds {
		el = append(el, TransactionCategoryDetailRes(tcd))
	}
	filter := []dto.FilterBy{}
	if len(req.Name) > 0 {
		filter = append(filter, dto.FilterBy{
			Name:  "search",
			Value: req.Name,
		})
	}
	res := dto.ServerResponse[dto.OffsetRes[TransactionCategoryDetailRes]]{
		Success: true,
		Data: dto.OffsetRes[TransactionCategoryDetailRes]{
			Entries: el,
			PageInfo: dto.PageInfo[string]{
				Page:     req.Page,
				Limit:    req.Limit,
				FilterBy: filter,
			},
		},
	}
	if err := handler.WriteJSON(res, http.StatusOK, w); err != nil {
		r = handler.Error(err, r)
		return
	}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := uuid.Validate(id); err != nil {
		r = handler.Error(customerror.NewError(
			"invalid id",
			err,
			customerror.InvalidAction,
		), r)
		return
	}
	var req TransactionCategoryNameReq
	if err := handler.ReadJSON(&req, r); err != nil {
		r = handler.Error(err, r)
		return
	}
	tcd, err := h.uc.Update(r.Context(), id, req.Name)
	if err != nil {
		r = handler.Error(err, r)
		return
	}
	res := dto.ServerResponse[TransactionCategoryDetailRes]{
		Success: true,
		Data: TransactionCategoryDetailRes{
			ID:           tcd.ID,
			CategoryName: tcd.CategoryName,
		},
	}
	if err := handler.WriteJSON(res, http.StatusOK, w); err != nil {
		r = handler.Error(err, r)
		return
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req TransactionCategoryNameReq
	if err := handler.ReadJSON(&req, r); err != nil {
		r = handler.Error(err, r)
		return
	}

	tcd, err := h.uc.Create(r.Context(), req.Name)
	if err != nil {
		r = handler.Error(err, r)
		return
	}

	if err := handler.WriteJSON(dto.ServerResponse[TransactionCategoryDetailRes]{
		Success: true,
		Data:    TransactionCategoryDetailRes(tcd),
	}, http.StatusCreated, w); err != nil {
		r = handler.Error(err, r)
		return
	}
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := uuid.Validate(id); err != nil {
		r = handler.Error(customerror.NewError(
			"invalid id",
			err,
			customerror.InvalidAction,
		), r)
		return
	}
	if err := h.uc.Delete(r.Context(), id); err != nil {
		r = handler.Error(err, r)
		return
	}
	res := dto.ServerResponse[TransactionCategoryIDRes]{
		Success: true,
		Data: TransactionCategoryIDRes{
			ID: id,
		},
	}
	if err := handler.WriteJSON(res, http.StatusOK, w); err != nil {
		r = handler.Error(err, r)
		return
	}
}
