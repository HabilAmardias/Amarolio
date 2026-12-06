package transactions

type (
	CreateReq struct {
		Amount                uint64  `json:"amount" validate:"gte=1"`
		TransactionCategoryID *string `json:"transaction_category_id" validate:"omitempty,uuid"`
		Description           string  `json:"description" validate:"min=1"`
	}
	TransactionDetailRes struct {
		ID                      string  `json:"id"`
		Amount                  uint64  `json:"amount"`
		UserID                  string  `json:"user_id"`
		Description             string  `json:"description"`
		TransactionCategoryID   *string `json:"transaction_category_id"`
		TransactionCategoryName *string `json:"transaction_category_name"`
	}
	TransactionIDRes struct {
		ID string `json:"id"`
	}
	UpdateReq struct {
		Amount                *uint64 `json:"amount" validate:"omitempty,gte=1"`
		TransactionCategoryID *string `json:"transaction_category_id" validate:"omitempty,uuid"`
		Description           *string `json:"description" validate:"omitempty,min=1"`
	}
)
