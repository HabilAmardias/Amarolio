package transactions

import (
	"amarolio-gateway/src/constants"
	"amarolio-gateway/src/customerrors"
	"amarolio-gateway/src/dto"
	"amarolio-gateway/src/services"
	"encoding/json"
	"net/http"
	"strconv"
)

type TransactionServiceImpl struct {
	hs string
	pr string
}

func NewTransactionService(hs string, pr string) *TransactionServiceImpl {
	return &TransactionServiceImpl{hs, pr}
}

func (ts *TransactionServiceImpl) GetTransactionList(userID string, lastID *string, limit int64) (TransactionList, error) {
	res, err := ts.callGetTransactionList(userID, lastID, limit)
	if err != nil {
		return TransactionList{}, err
	}
	return res.Data, nil
}

func (ts *TransactionServiceImpl) GetDetail(userID string, id string) (TransactionDetail, error) {
	res, err := ts.callGetDetail(userID, id)
	if err != nil {
		return TransactionDetail{}, err
	}
	return res.Data, nil
}

func (ts *TransactionServiceImpl) Create(userID string, amount int64, transactionCategoryID *string, description string) (TransactionDetail, error) {
	res, err := ts.callCreate(userID, amount, transactionCategoryID, description)
	if err != nil {
		return TransactionDetail{}, err
	}
	return res.Data, nil
}

func (ts *TransactionServiceImpl) Update(userID string, id string, amount *int64, transactionCategoryID *string, description *string) (TransactionDetail, error) {
	res, err := ts.callUpdate(userID, id, amount, transactionCategoryID, description)
	if err != nil {
		return TransactionDetail{}, err
	}
	return res.Data, nil
}

func (ts *TransactionServiceImpl) Delete(userID string, id string) (string, error) {
	res, err := ts.callDelete(userID, id)
	if err != nil {
		return "", err
	}
	return res.Data.ID, nil
}

func (ts *TransactionServiceImpl) GetDashboard(userID string, timezone string) (TransactionDashboard, error) {
	res, err := ts.callGetDashboard(userID, timezone)
	if err != nil {
		return TransactionDashboard{}, err
	}
	return res.Data, nil
}

func (ts *TransactionServiceImpl) callGetTransactionList(userID string, lastID *string, limit int64) (*dto.ServerResponse[TransactionList], error) {
	headers := map[string]string{
		constants.X_USER_ID: userID,
	}
	queries := map[string]string{
		"limit": strconv.FormatInt(limit, 10),
	}
	if lastID != nil {
		queries["last_id"] = *lastID
	}
	return services.Call[TransactionList](
		ts.hs,
		ts.pr,
		"/api/v1/transactions",
		http.MethodGet,
		http.StatusOK,
		nil,
		queries,
		headers,
	)
}

func (ts *TransactionServiceImpl) callGetDetail(userID string, id string) (*dto.ServerResponse[TransactionDetail], error) {
	headers := map[string]string{
		constants.X_USER_ID: userID,
	}
	return services.Call[TransactionDetail](
		ts.hs,
		ts.pr,
		"/api/v1/transactions/"+id,
		http.MethodGet,
		http.StatusOK,
		nil,
		nil,
		headers,
	)
}

func (ts *TransactionServiceImpl) callCreate(userID string, amount int64, transactionCategoryID *string, description string) (*dto.ServerResponse[TransactionDetail], error) {
	body := CreateTransactionBody{
		Amount:                amount,
		TransactionCategoryID: transactionCategoryID,
		Description:           description,
	}
	b, err := json.Marshal(body)
	if err != nil {
		return nil, customerrors.NewError(
			"something went wrong",
			err,
			customerrors.CommonErr,
		)
	}
	headers := map[string]string{
		constants.X_USER_ID: userID,
	}
	return services.Call[TransactionDetail](
		ts.hs,
		ts.pr,
		"/api/v1/transactions",
		http.MethodPost,
		http.StatusCreated,
		b,
		nil,
		headers,
	)
}

func (ts *TransactionServiceImpl) callUpdate(userID string, id string, amount *int64, transactionCategoryID *string, description *string) (*dto.ServerResponse[TransactionDetail], error) {
	body := UpdateTransactionBody{
		Amount:                amount,
		TransactionCategoryID: transactionCategoryID,
		Description:           description,
	}
	b, err := json.Marshal(body)
	if err != nil {
		return nil, customerrors.NewError(
			"something went wrong",
			err,
			customerrors.CommonErr,
		)
	}
	headers := map[string]string{
		constants.X_USER_ID: userID,
	}
	return services.Call[TransactionDetail](
		ts.hs,
		ts.pr,
		"/api/v1/transactions/"+id,
		http.MethodPatch,
		http.StatusOK,
		b,
		nil,
		headers,
	)
}

func (ts *TransactionServiceImpl) callDelete(userID string, id string) (*dto.ServerResponse[TransactionID], error) {
	headers := map[string]string{
		constants.X_USER_ID: userID,
	}
	return services.Call[TransactionID](
		ts.hs,
		ts.pr,
		"/api/v1/transactions/"+id,
		http.MethodDelete,
		http.StatusOK,
		nil,
		nil,
		headers,
	)
}

func (ts *TransactionServiceImpl) callGetDashboard(userID string, timezone string) (*dto.ServerResponse[TransactionDashboard], error) {
	body := DashboardBody{
		Timezone: timezone,
	}
	b, err := json.Marshal(body)
	if err != nil {
		return nil, customerrors.NewError(
			"something went wrong",
			err,
			customerrors.CommonErr,
		)
	}
	headers := map[string]string{
		constants.X_USER_ID: userID,
	}
	return services.Call[TransactionDashboard](
		ts.hs,
		ts.pr,
		"/api/v1/transactions/dashboard",
		http.MethodPost,
		http.StatusOK,
		b,
		nil,
		headers,
	)
}
