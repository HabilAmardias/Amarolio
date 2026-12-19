package transactions

import (
	"amarfin/src/customerror"
	"amarfin/src/dto"
	"amarfin/src/handler"
	"context"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"golang.org/x/sync/errgroup"
)

type UsecaseItf interface {
	Delete(
		ctx context.Context,
		id string,
		userID string,
	) error
	Create(
		ctx context.Context,
		amount int64,
		userID string,
		transactionCategoryID *string,
		description string,
		schedulerID *string,
		scheduledFor *string,
	) (TransactionDetail, error)
	Update(
		ctx context.Context,
		userID string,
		amount *int64,
		categoryID *string,
		desc *string,
		id string,
	) (TransactionDetail, error)
	GetDetail(
		ctx context.Context,
		id string,
		userID string,
	) (TransactionDetail, error)
	GetThisMonthExpenseGroupedByCategory(
		ctx context.Context,
		timeZone string,
		userID string,
	) ([]TransactionAmountByCategory, error)
	GetThisMonthIncomeGroupedByCategory(
		ctx context.Context,
		timeZone string,
		userID string,
	) ([]TransactionAmountByCategory, error)
	GetThisWeekExpenseGroupedByCategory(
		ctx context.Context,
		timeZone string,
		userID string,
	) ([]TransactionAmountByCategory, error)
	GetThisWeekIncomeGroupedByCategory(
		ctx context.Context,
		timeZone string,
		userID string,
	) ([]TransactionAmountByCategory, error)
	GetTodayExpenseGroupedByCategory(
		ctx context.Context,
		timeZone string,
		userID string,
	) ([]TransactionAmountByCategory, error)
	GetTodayIncomeGroupedByCategory(
		ctx context.Context,
		timeZone string,
		userID string,
	) ([]TransactionAmountByCategory, error)
	GetThisMonthExpense(
		ctx context.Context,
		timeZone string,
		userID string,
	) (int64, error)
	GetThisMonthIncome(
		ctx context.Context,
		timeZone string,
		userID string,
	) (int64, error)
	GetThisWeekExpense(
		ctx context.Context,
		timeZone string,
		userID string,
	) (int64, error)
	GetThisWeekIncome(
		ctx context.Context,
		timeZone string,
		userID string,
	) (int64, error)
	GetTodayExpense(
		ctx context.Context,
		timeZone string,
		userID string,
	) (int64, error)
	GetTodayIncome(
		ctx context.Context,
		timeZone string,
		userID string,
	) (int64, error)
	GetTransactionList(ctx context.Context, userID string, lastID *string, limit int) ([]TransactionDetail, error)
}

type Handler struct {
	tus UsecaseItf
}

func NewHandler(tus UsecaseItf) *Handler {
	return &Handler{tus}
}

func (th *Handler) GetTransactionList(w http.ResponseWriter, r *http.Request) {
	uid, err := handler.GetAuth(r)
	if err != nil {
		r = handler.Error(err, r)
		return
	}

	limit, err := handler.ConvertQueryToInt("limit", r)
	if err != nil {
		r = handler.Error(err, r)
		return
	}

	var lastID *string = nil

	val := r.URL.Query().Get("last_id")
	if len(val) > 0 {
		lastID = &val
	}

	validate := validator.New()
	req := dto.CursorReq{
		LastID: lastID,
		Limit:  limit,
	}
	if err := validate.Struct(req); err != nil {
		r = handler.Error(err, r)
		return
	}

	tds, err := th.tus.GetTransactionList(r.Context(), uid, req.LastID, req.Limit)
	if err != nil {
		r = handler.Error(err, r)
		return
	}

	els := make([]TransactionDetailRes, 0, len(tds))
	for _, v := range tds {
		els = append(els, TransactionDetailRes(v))
	}

	nextLastID := ""
	if len(els) > 0 {
		nextLastID = els[len(els)-1].ID
	}

	res := dto.ServerResponse[dto.CursorRes[TransactionDetailRes, string]]{
		Success: true,
		Data: dto.CursorRes[TransactionDetailRes, string]{
			Entries: els,
			PageInfo: dto.PageInfo[string]{
				Limit:      req.Limit,
				NextLastID: nextLastID,
			},
		},
	}

	if err := handler.WriteJSON(res, http.StatusOK, w); err != nil {
		r = handler.Error(err, r)
		return
	}
}

func (th *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	uid, err := handler.GetAuth(r)
	if err != nil {
		r = handler.Error(err, r)
		return
	}
	var req DashboardReq
	if err := handler.ReadJSON(&req, r); err != nil {
		r = handler.Error(err, r)
		return
	}

	var (
		todayIncome      int64
		todayExpense     int64
		thisWeekIncome   int64
		thisWeekExpense  int64
		thisMonthIncome  int64
		thisMonthExpense int64
	)

	var (
		todayIncomeGroupedByCategory      []TransactionAmountByCategory = []TransactionAmountByCategory{}
		todayExpenseGroupedByCategory     []TransactionAmountByCategory = []TransactionAmountByCategory{}
		thisWeekIncomeGroupedByCategory   []TransactionAmountByCategory = []TransactionAmountByCategory{}
		thisWeekExpenseGroupedByCategory  []TransactionAmountByCategory = []TransactionAmountByCategory{}
		thisMonthIncomeGroupedByCategory  []TransactionAmountByCategory = []TransactionAmountByCategory{}
		thisMonthExpenseGroupedByCategory []TransactionAmountByCategory = []TransactionAmountByCategory{}
	)

	g, ctx := errgroup.WithContext(r.Context())
	// ------ total ----------------
	g.Go(func() error {
		var inErr error
		todayIncome, inErr = th.tus.GetTodayIncome(ctx, req.Timezone, uid)
		return inErr
	})
	g.Go(func() error {
		var inErr error
		todayExpense, inErr = th.tus.GetTodayExpense(ctx, req.Timezone, uid)
		return inErr
	})
	g.Go(func() error {
		var inErr error
		thisWeekIncome, inErr = th.tus.GetThisWeekIncome(ctx, req.Timezone, uid)
		return inErr
	})
	g.Go(func() error {
		var inErr error
		thisWeekExpense, inErr = th.tus.GetThisWeekExpense(ctx, req.Timezone, uid)
		return inErr
	})
	g.Go(func() error {
		var inErr error
		thisMonthIncome, inErr = th.tus.GetThisMonthIncome(ctx, req.Timezone, uid)
		return inErr
	})
	g.Go(func() error {
		var inErr error
		thisMonthExpense, inErr = th.tus.GetThisMonthExpense(ctx, req.Timezone, uid)
		return inErr
	})

	// ----- grouped by category -------
	g.Go(func() error {
		var inErr error
		todayIncomeGroupedByCategory, inErr = th.tus.GetTodayIncomeGroupedByCategory(ctx, req.Timezone, uid)
		return inErr
	})
	g.Go(func() error {
		var inErr error
		todayExpenseGroupedByCategory, inErr = th.tus.GetTodayExpenseGroupedByCategory(ctx, req.Timezone, uid)
		return inErr
	})
	g.Go(func() error {
		var inErr error
		thisWeekIncomeGroupedByCategory, inErr = th.tus.GetThisWeekIncomeGroupedByCategory(ctx, req.Timezone, uid)
		return inErr
	})
	g.Go(func() error {
		var inErr error
		thisWeekExpenseGroupedByCategory, inErr = th.tus.GetThisWeekExpenseGroupedByCategory(ctx, req.Timezone, uid)
		return inErr
	})
	g.Go(func() error {
		var inErr error
		thisMonthIncomeGroupedByCategory, inErr = th.tus.GetThisMonthIncomeGroupedByCategory(ctx, req.Timezone, uid)
		return inErr
	})
	g.Go(func() error {
		var inErr error
		thisMonthExpenseGroupedByCategory, inErr = th.tus.GetThisMonthExpenseGroupedByCategory(ctx, req.Timezone, uid)
		return inErr
	})

	if err := g.Wait(); err != nil {
		r = handler.Error(err, r)
		return
	}

	todayIncomeGroupedByCategoryRes := make([]TransactionAmountByCategoryRes, 0, len(todayIncomeGroupedByCategory))
	for _, v := range todayIncomeGroupedByCategory {
		todayIncomeGroupedByCategoryRes = append(todayIncomeGroupedByCategoryRes, TransactionAmountByCategoryRes(v))
	}

	todayExpenseGroupedByCategoryRes := make([]TransactionAmountByCategoryRes, 0, len(todayExpenseGroupedByCategory))
	for _, v := range todayExpenseGroupedByCategory {
		todayExpenseGroupedByCategoryRes = append(todayExpenseGroupedByCategoryRes, TransactionAmountByCategoryRes(v))
	}

	thisWeekIncomeGroupedByCategoryRes := make([]TransactionAmountByCategoryRes, 0, len(thisWeekIncomeGroupedByCategory))
	for _, v := range thisWeekIncomeGroupedByCategory {
		thisWeekIncomeGroupedByCategoryRes = append(thisWeekIncomeGroupedByCategoryRes, TransactionAmountByCategoryRes(v))
	}

	thisWeekExpenseGroupedByCategoryRes := make([]TransactionAmountByCategoryRes, 0, len(thisWeekExpenseGroupedByCategory))
	for _, v := range thisWeekExpenseGroupedByCategory {
		thisWeekExpenseGroupedByCategoryRes = append(thisWeekExpenseGroupedByCategoryRes, TransactionAmountByCategoryRes(v))
	}

	thisMonthIncomeGroupedByCategoryRes := make([]TransactionAmountByCategoryRes, 0, len(thisMonthIncomeGroupedByCategory))
	for _, v := range thisMonthIncomeGroupedByCategory {
		thisMonthIncomeGroupedByCategoryRes = append(thisMonthIncomeGroupedByCategoryRes, TransactionAmountByCategoryRes(v))
	}

	thisMonthExpenseGroupedByCategoryRes := make([]TransactionAmountByCategoryRes, 0, len(thisMonthExpenseGroupedByCategory))
	for _, v := range thisMonthExpenseGroupedByCategory {
		thisMonthExpenseGroupedByCategoryRes = append(thisMonthExpenseGroupedByCategoryRes, TransactionAmountByCategoryRes(v))
	}

	result := DashboardRes{
		TodayIncome:                       todayIncome,
		TodayExpense:                      todayExpense,
		ThisWeekIncome:                    thisWeekIncome,
		ThisWeekExpense:                   thisWeekExpense,
		ThisMonthIncome:                   thisMonthIncome,
		ThisMonthExpense:                  thisMonthExpense,
		TodayIncomeGroupedByCategory:      todayIncomeGroupedByCategoryRes,
		TodayExpenseGroupedByCategory:     todayExpenseGroupedByCategoryRes,
		ThisWeekIncomeGroupedByCategory:   thisWeekIncomeGroupedByCategoryRes,
		ThisWeekExpenseGroupedByCategory:  thisWeekExpenseGroupedByCategoryRes,
		ThisMonthIncomeGroupedByCategory:  thisMonthIncomeGroupedByCategoryRes,
		ThisMonthExpenseGroupedByCategory: thisMonthExpenseGroupedByCategoryRes,
	}

	res := dto.ServerResponse[DashboardRes]{
		Success: true,
		Data:    result,
	}

	if err := handler.WriteJSON(res, http.StatusOK, w); err != nil {
		r = handler.Error(err, r)
		return
	}
}

func (th *Handler) GetDetail(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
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
	id := mux.Vars(r)["id"]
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
	id := mux.Vars(r)["id"]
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
