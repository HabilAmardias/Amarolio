package transactioncategories

import "amarolio-gateway/src/dto"

type (
	CategoryNameBody struct {
		CategoryName string `json:"category_name"`
	}
	TransactionCategoryDetail struct {
		ID           string `json:"id"`
		CategoryName string `json:"category_name"`
	}
	TransactionCategoryList = dto.PaginateOffsetRes[TransactionCategoryDetail]
	TransactionCategoryID   struct {
		ID string `json:"id"`
	}
)
