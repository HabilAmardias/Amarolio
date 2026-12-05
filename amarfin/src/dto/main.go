package dto

import "fmt"

type (
	ServerResponse[T any] struct {
		Success bool `json:"success"`
		Data    T    `json:"data"`
	}
	ErrorResponse struct {
		Detail    string `json:"detail"`
		ErrorCode int    `json:"error_code"`
	}
	DetailsError struct {
		Field   string `json:"field"`
		Message string `json:"message"`
	}
	OffsetReq struct {
		Page  int `validate:"gte=1"`
		Limit int `validate:"gte=1,lte=25"`
	}
	FilterInfo struct {
		Key   string `json:"key"`
		Value any    `json:"value"`
	}
	OffsetPaginationInfo struct {
		Page   int          `json:"page"`
		Limit  int          `json:"limit"`
		Filter []FilterInfo `json:"filter,omitempty"`
	}
	OffsetRes[T any] struct {
		List           []T                  `json:"list"`
		PaginationInfo OffsetPaginationInfo `json:"pagination_info"`
	}
)

func (de *DetailsError) ToString() string {
	return fmt.Sprintf("%s:%s", de.Field, de.Message)
}
