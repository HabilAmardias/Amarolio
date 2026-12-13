package transactioncategories

import (
	"amarolio-gateway/src/constants"
	"amarolio-gateway/src/customerrors"
	"amarolio-gateway/src/dto"
	"amarolio-gateway/src/services"
	"encoding/json"
	"net/http"
	"strconv"
)

type TransactionCategoryServiceImpl struct {
	hs string
	pr string
}

func NewTransactionCategoryService(hs string, pr string) *TransactionCategoryServiceImpl {
	return &TransactionCategoryServiceImpl{hs, pr}
}

func (tcs *TransactionCategoryServiceImpl) GetList(userID string, name *string, page int64, limit int64) (TransactionCategoryList, error) {
	res, err := tcs.callGetList(userID, name, page, limit)
	if err != nil {
		return TransactionCategoryList{}, err
	}
	return res.Data, nil
}

func (tcs *TransactionCategoryServiceImpl) Create(userID string, name string) (TransactionCategoryDetail, error) {
	res, err := tcs.callCreate(userID, name)
	if err != nil {
		return TransactionCategoryDetail{}, err
	}
	return res.Data, nil
}

func (tcs *TransactionCategoryServiceImpl) Update(userID string, id string, name string) (TransactionCategoryDetail, error) {
	res, err := tcs.callUpdate(userID, id, name)
	if err != nil {
		return TransactionCategoryDetail{}, err
	}
	return res.Data, nil
}

func (tcs *TransactionCategoryServiceImpl) Delete(userID string, id string) (string, error) {
	res, err := tcs.callDelete(userID, id)
	if err != nil {
		return "", err
	}
	return res.Data.ID, nil
}

func (tcs *TransactionCategoryServiceImpl) callGetList(userID string, name *string, page int64, limit int64) (*dto.ServerResponse[TransactionCategoryList], error) {
	headers := map[string]string{
		constants.X_USER_ID: userID,
	}
	queries := map[string]string{
		"page":  strconv.FormatInt(page, 10),
		"limit": strconv.FormatInt(limit, 10),
	}
	if name != nil && len(*name) > 0 {
		queries["category_name"] = *name
	}
	return services.Call[TransactionCategoryList](
		tcs.hs,
		tcs.pr,
		"/api/v1/categories",
		http.MethodGet,
		http.StatusOK,
		nil,
		queries,
		headers,
	)
}

func (tcs *TransactionCategoryServiceImpl) callCreate(userID string, name string) (*dto.ServerResponse[TransactionCategoryDetail], error) {
	b, err := json.Marshal(CategoryNameBody{CategoryName: name})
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
	return services.Call[TransactionCategoryDetail](
		tcs.hs,
		tcs.pr,
		"/api/v1/categories",
		http.MethodPost,
		http.StatusCreated,
		b,
		nil,
		headers,
	)
}

func (tcs *TransactionCategoryServiceImpl) callUpdate(userID string, id string, name string) (*dto.ServerResponse[TransactionCategoryDetail], error) {
	b, err := json.Marshal(CategoryNameBody{CategoryName: name})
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
	return services.Call[TransactionCategoryDetail](
		tcs.hs,
		tcs.pr,
		"/api/v1/categories/"+id,
		http.MethodPatch,
		http.StatusOK,
		b,
		nil,
		headers,
	)
}

func (tcs *TransactionCategoryServiceImpl) callDelete(userID string, id string) (*dto.ServerResponse[TransactionCategoryID], error) {
	headers := map[string]string{
		constants.X_USER_ID: userID,
	}
	return services.Call[TransactionCategoryID](
		tcs.hs,
		tcs.pr,
		"/api/v1/categories/"+id,
		http.MethodDelete,
		http.StatusOK,
		nil,
		nil,
		headers,
	)
}
