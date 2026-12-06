package transactions

import (
	"amarfin/src/customerror"
	"amarfin/src/dto"
	"amarfin/src/handler"
	"context"
	"net/http"

	"github.com/google/uuid"
)

type UsecaseItf interface {
	Delete(
		ctx context.Context,
		id string,
		userID string,
	) error
	Create(
		ctx context.Context,
		amount uint64,
		userID string,
		transactionCategoryID *string,
		description string,
		schedulerID *string,
		scheduledFor *string,
	) (TransactionDetail, error)
	Update(
		ctx context.Context,
		userID string,
		amount *uint64,
		categoryID *string,
		desc *string,
		id string,
	) (TransactionDetail, error)
	GetDetail(
		ctx context.Context,
		id string,
		userID string,
	) (TransactionDetail, error)
}

type Handler struct {
	tus UsecaseItf
}

func NewHandler(tus UsecaseItf) *Handler {
	return &Handler{tus}
}

func (th *Handler) GetDetail(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := uuid.Validate(id); err != nil {
		r = handler.Error(customerror.NewError(
			"invalid id",
			err,
			customerror.InvalidAction,
		), r)
		return
	}
	uid, err := handler.GetAuth(r)
	if err != nil {
		r = handler.Error(err, r)
		return
	}
	td, err := th.tus.GetDetail(r.Context(), id, uid)
	if err != nil {
		r = handler.Error(err, r)
		return
	}
	res := dto.ServerResponse[TransactionDetailRes]{
		Success: true,
		Data:    TransactionDetailRes(td),
	}
	if err := handler.WriteJSON(res, http.StatusOK, w); err != nil {
		r = handler.Error(err, r)
		return
	}
}

func (th *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := uuid.Validate(id); err != nil {
		r = handler.Error(customerror.NewError(
			"invalid id",
			err,
			customerror.InvalidAction,
		), r)
		return
	}
	uid, err := handler.GetAuth(r)
	if err != nil {
		r = handler.Error(err, r)
		return
	}
	var req UpdateReq
	if err := handler.ReadJSON(&req, r); err != nil {
		r = handler.Error(err, r)
		return
	}
	td, err := th.tus.Update(r.Context(), uid, req.Amount, req.TransactionCategoryID, req.Description, id)
	if err != nil {
		r = handler.Error(err, r)
		return
	}
	res := dto.ServerResponse[TransactionDetailRes]{
		Success: true,
		Data:    TransactionDetailRes(td),
	}
	if err := handler.WriteJSON(res, http.StatusOK, w); err != nil {
		r = handler.Error(err, r)
		return
	}
}

func (th *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := uuid.Validate(id); err != nil {
		r = handler.Error(customerror.NewError(
			"invalid id",
			err,
			customerror.InvalidAction,
		), r)
		return
	}

	uid, err := handler.GetAuth(r)
	if err != nil {
		r = handler.Error(err, r)
		return
	}

	if err := th.tus.Delete(r.Context(), id, uid); err != nil {
		r = handler.Error(err, r)
		return
	}
	res := dto.ServerResponse[TransactionIDRes]{
		Success: true,
		Data:    TransactionIDRes{ID: id},
	}
	if err := handler.WriteJSON(res, http.StatusOK, w); err != nil {
		r = handler.Error(err, r)
	}
}

func (th *Handler) Create(w http.ResponseWriter, r *http.Request) {
	req := new(CreateReq)
	if err := handler.ReadJSON(req, r); err != nil {
		r = handler.Error(err, r)
		return
	}

	uid, err := handler.GetAuth(r)
	if err != nil {
		r = handler.Error(err, r)
		return
	}

	t, err := th.tus.Create(r.Context(), req.Amount, uid, req.TransactionCategoryID, req.Description, nil, nil)
	if err != nil {
		r = handler.Error(err, r)
		return
	}

	res := dto.ServerResponse[TransactionDetailRes]{
		Success: true,
		Data:    TransactionDetailRes(t),
	}

	if err := handler.WriteJSON(res, http.StatusCreated, w); err != nil {
		r = handler.Error(err, r)
	}
}
