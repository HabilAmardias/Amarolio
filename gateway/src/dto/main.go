package dto

import "fmt"

type (
	ServerResponse[T interface{}] struct {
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
	TurnstileReq struct {
		Token string `query:"token" validate:"required"`
	}
	SeekPaginateReq struct {
		LastID *int64 `query:"last_id"`
		Limit  *int64 `query:"limit" validate:"omitempty,lte=26"`
	}
	PaginateOffsetReq struct {
		Page  int64 `query:"page" validate:"required"`
		Limit int64 `query:"limit" validate:"required,lte=26"`
	}
	FilterBy struct {
		Name  string `json:"name"`
		Value any    `json:"value"`
	}
	SortBy struct {
		Name   string `json:"name"`
		Ascend bool   `json:"ascend"`
	}
	PageInfo[U any] struct {
		NextLastID U          `json:"next_last_id,omitempty"`
		Page       int        `json:"page,omitempty"`
		Limit      int        `json:"limit"`
		FilterBy   []FilterBy `json:"filter_by,omitempty"`
		SortBy     []SortBy   `json:"sort_by,omitempty"`
	}
	PaginateRes[T any, U any] struct {
		Entries  []T         `json:"entries"`
		PageInfo PageInfo[U] `json:"page_info"`
	}
	PaginateOffsetRes[T any] struct {
		Entries  []T              `json:"entries"`
		PageInfo PageInfo[string] `json:"page_info"`
	}
	PlainMessageRes struct {
		Message string `json:"message"`
	}
	TextResponse struct {
		Message string `json:"message"`
	}
)

func (de *DetailsError) ToString() string {
	return fmt.Sprintf("%s:%s", de.Field, de.Message)
}
