package transactioncategories

type (
	CategoryNameReq struct {
		CategoryName string `json:"category_name" validate:"required,alphaspace,min=3,max=255"`
	}
	GetCategoryListReq struct {
		Page  int64   `query:"page" validate:"required,gte=1"`
		Limit int64   `query:"limit" validate:"required,gte=1,lte=26"`
		Name  *string `query:"category_name"`
	}
	TransactionCategoryRes struct {
		ID           string `json:"id"`
		CategoryName string `json:"category_name"`
	}
	TransactionCategoryIDRes struct {
		ID string `json:"id"`
	}
)
