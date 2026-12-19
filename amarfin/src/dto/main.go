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
	CursorReq struct {
		Limit  int     `validate:"gte=1,lte=26"`
		LastID *string `validate:"omitempty,uuid"`
	}
	OffsetReq struct {
		Page  int `validate:"gte=1"`
		Limit int `validate:"gte=1,lte=26"`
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
	CursorRes[T any, U any] struct {
		Entries  []T         `json:"entries"`
		PageInfo PageInfo[U] `json:"page_info"`
	}
	OffsetRes[T any] struct {
		Entries  []T              `json:"entries"`
		PageInfo PageInfo[string] `json:"page_info"`
	}
)

func (de *DetailsError) ToString() string {
	return fmt.Sprintf("%s:%s", de.Field, de.Message)
}
