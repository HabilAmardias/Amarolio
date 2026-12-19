package entity

import "amarolio-gateway/src/dto"

type (
	Paginate[T any, U any] = dto.PaginateRes[T, U]
	PlainMessageResponse   struct {
		Message string `json:"message"`
	}
)
