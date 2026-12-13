package transactions

type (
	CreateReq struct {
		Amount                int64   `json:"amount" validate:"ne=0"`
		TransactionCategoryID *string `json:"transaction_category_id" validate:"omitempty,uuid"`
		Description           string  `json:"description" validate:"min=1,max=255"`
	}
	TransactionDetailRes struct {
		ID                      string  `json:"id"`
		Amount                  int64   `json:"amount"`
		UserID                  string  `json:"user_id"`
		Description             string  `json:"description"`
		TransactionCategoryID   *string `json:"transaction_category_id"`
		TransactionCategoryName *string `json:"transaction_category_name"`
	}
	DashboardReq struct {
		Timezone string `json:"timezone" validate:"required"` //IANA Timezone
	}
	TransactionIDRes struct {
		ID string `json:"id"`
	}
	UpdateReq struct {
		Amount                *int64  `json:"amount" validate:"omitempty,ne=0"`
		TransactionCategoryID *string `json:"transaction_category_id" validate:"omitempty,uuid"`
		Description           *string `json:"description" validate:"omitempty,min=1,max=255"`
	}
	TransactionAmountByCategoryRes struct {
		Amount                  int64   `json:"amount"`
		TransactionCategoryID   *string `json:"transaction_category_id"`
		TransactionCategoryName *string `json:"transaction_category_name"`
	}
	DashboardRes struct {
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
)
