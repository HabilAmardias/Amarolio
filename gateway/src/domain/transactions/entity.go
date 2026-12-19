package transactions

import "amarolio-gateway/src/dto"

type (
	CreateTransactionBody struct {
		Amount                int64   `json:"amount"`
		TransactionCategoryID *string `json:"transaction_category_id"`
		Description           string  `json:"description"`
	}
	UpdateTransactionBody struct {
		Amount                *int64  `json:"amount,omitempty"`
		TransactionCategoryID *string `json:"transaction_category_id,omitempty"`
		Description           *string `json:"description,omitempty"`
	}
	DashboardBody struct {
		Timezone string `json:"timezone"`
	}
	TransactionDetail struct {
		ID                      string  `json:"id"`
		Amount                  int64   `json:"amount"`
		UserID                  string  `json:"user_id"`
		Description             string  `json:"description"`
		TransactionCategoryID   *string `json:"transaction_category_id"`
		TransactionCategoryName *string `json:"transaction_category_name"`
	}
	TransactionList             = dto.PaginateRes[TransactionDetail, string]
	TransactionAmountByCategory struct {
		Amount                  int64   `json:"amount"`
		TransactionCategoryID   *string `json:"transaction_category_id"`
		TransactionCategoryName *string `json:"transaction_category_name"`
	}
	TransactionDashboard struct {
		TodayIncome                       int64                         `json:"today_income"`
		TodayExpense                      int64                         `json:"today_expense"`
		ThisWeekIncome                    int64                         `json:"this_week_income"`
		ThisWeekExpense                   int64                         `json:"this_week_expense"`
		ThisMonthIncome                   int64                         `json:"this_month_income"`
		ThisMonthExpense                  int64                         `json:"this_month_expense"`
		TodayIncomeGroupedByCategory      []TransactionAmountByCategory `json:"today_income_grouped_by_category"`
		TodayExpenseGroupedByCategory     []TransactionAmountByCategory `json:"today_expense_grouped_by_category"`
		ThisWeekIncomeGroupedByCategory   []TransactionAmountByCategory `json:"this_week_income_grouped_by_category"`
		ThisWeekExpenseGroupedByCategory  []TransactionAmountByCategory `json:"this_week_expense_grouped_by_category"`
		ThisMonthIncomeGroupedByCategory  []TransactionAmountByCategory `json:"this_month_income_grouped_by_category"`
		ThisMonthExpenseGroupedByCategory []TransactionAmountByCategory `json:"this_month_expense_grouped_by_category"`
	}
	TransactionID struct {
		ID string `json:"id"`
	}
)
