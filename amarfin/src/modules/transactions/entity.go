package transactions

import "amarfin/src/entity"

type (
	Transaction struct {
		ID                    string
		Amount                int64
		UserID                string
		TransactionCategoryID *string
		Description           string
		SchedulerID           *string
		ScheduledFor          *string
		entity.AuditTimestamp
	}
	TransactionDetail struct {
		ID                      string
		Amount                  int64
		UserID                  string
		Description             string
		TransactionCategoryID   *string
		TransactionCategoryName *string
	}
	TransactionAmountByCategory struct {
		Amount                  int64
		TransactionCategoryID   *string
		TransactionCategoryName *string
	}
)
