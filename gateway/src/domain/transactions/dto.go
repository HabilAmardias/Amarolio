package transactions

type (
	CreateTransactionReq struct {
		Amount                int64   `json:"amount" validate:"required,ne=0"`
		TransactionCategoryID *string `json:"transaction_category_id" validate:"omitempty,uuid"`
		Description           string  `json:"description" validate:"required,min=1,max=255"`
	}
	UpdateTransactionReq struct {
		Amount                *int64  `json:"amount" validate:"omitempty,ne=0"`
		TransactionCategoryID *string `json:"transaction_category_id" validate:"omitempty,uuid"`
		Description           *string `json:"description" validate:"omitempty,min=1,max=255"`
	}
	GetTransactionListReq struct {
		LastID *string `query:"last_id" validate:"omitempty,uuid"`
		Limit  *int64  `query:"limit" validate:"omitempty,gte=1,lte=26"`
	}
	DashboardReq struct {
		Timezone string `json:"timezone" validate:"required"`
	}
	TransactionRes struct {
		ID                      string  `json:"id"`
		Amount                  int64   `json:"amount"`
		UserID                  string  `json:"user_id"`
		Description             string  `json:"description"`
		TransactionCategoryID   *string `json:"transaction_category_id"`
		TransactionCategoryName *string `json:"transaction_category_name"`
	}
	TransactionAmountByCategoryRes struct {
		Amount                  int64   `json:"amount"`
		TransactionCategoryID   *string `json:"transaction_category_id"`
		TransactionCategoryName *string `json:"transaction_category_name"`
	}
	TransactionDashboardRes struct {
		TodayIncome                       int64                            `json:"today_income"`
		TodayExpense                      int64                            `json:"today_expense"`
		ThisWeekIncome                    int64                            `json:"this_week_income"`
		ThisWeekExpense                   int64                            `json:"this_week_expense"`
		ThisMonthIncome                   int64                            `json:"this_month_income"`
		ThisMonthExpense                  int64                            `json:"this_month_expense"`
		TodayIncomeGroupedByCategory      []TransactionAmountByCategoryRes `json:"today_income_grouped_by_category"`
		TodayExpenseGroupedByCategory     []TransactionAmountByCategoryRes `json:"today_expense_grouped_by_category"`
		ThisWeekIncomeGroupedByCategory   []TransactionAmountByCategoryRes `json:"this_week_income_grouped_by_category"`
		ThisWeekExpenseGroupedByCategory  []TransactionAmountByCategoryRes `json:"this_week_expense_grouped_by_category"`
		ThisMonthIncomeGroupedByCategory  []TransactionAmountByCategoryRes `json:"this_month_income_grouped_by_category"`
		ThisMonthExpenseGroupedByCategory []TransactionAmountByCategoryRes `json:"this_month_expense_grouped_by_category"`
	}
	TransactionIDRes struct {
		ID string `json:"id"`
	}
)
