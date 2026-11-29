package transactions

import "amarfin/src/entity"

type (
	Transaction struct {
		ID                    string
		Amount                uint64
		UserID                string
		TransactionCategoryID *string
		Description           string
		SchedulerID           *string
		ScheduledFor          *string
		entity.AuditTimestamp
	}
	TransactionDetail struct {
		ID                      string
		Amount                  uint64
		UserID                  string
		Description             string
		TransactionCategoryID   *string
		TransactionCategoryName *string
	}
)
