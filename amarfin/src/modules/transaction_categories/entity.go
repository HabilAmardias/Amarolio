package transactioncategories

import "amarfin/src/entity"

type (
	TransactionCategory struct {
		ID           string
		CategoryName string
		entity.AuditTimestamp
	}
)
