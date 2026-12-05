package transactioncategories

import (
	"amarfin/src/customerror"
	"amarfin/src/dto"
	"amarfin/src/handler"
	"context"
	"net/http"

	"github.com/google/uuid"
)

type UseCaseItf interface {
	Delete(ctx context.Context, id string) error
	Create(ctx context.Context, name string) (TransactionCategoryDetail, error)
	Update(ctx context.Context, id string, newName string) (TransactionCategoryDetail, error)
}

type Handler struct {
	uc UseCaseItf
}

func NewHandler(uc UseCaseItf) *Handler {
	return &Handler{uc}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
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
	id := r.PathValue("id")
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
