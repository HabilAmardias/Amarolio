package transactioncategories

import "amarfin/src/dto"

type (
	TransactionCategoryNameReq struct {
		Name string `json:"category_name" validate:"alphaspace,min=3"`
	}
	TransactionCategoryDetailRes struct {
		ID           string `json:"id"`
		CategoryName string `json:"category_name"`
	}
	TransactionCategoryIDRes struct {
		ID string `json:"id"`
	}
	GetCategoryListReq struct {
		Name string `validate:"omitempty"`
		dto.OffsetReq
	}
)
