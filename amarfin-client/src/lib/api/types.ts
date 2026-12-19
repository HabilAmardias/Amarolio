export interface ServerResponse<T> {
	success: boolean;
	data: T;
}

export interface ErrorResponseBody {
	detail: string;
	error_code: number;
}

export interface PageInfo<TCursor = string> {
	next_last_id?: TCursor | null;
	page?: number;
	limit: number;
}

export interface PaginateRes<T, TCursor = string> {
	entries: T[];
	page_info: PageInfo<TCursor>;
}

export interface User {
	username: string;
}

export interface Transaction {
	id: string;
	amount: number;
	user_id: string;
	description: string;
	transaction_category_id: string | null;
	transaction_category_name: string | null;
}

export interface TransactionCategory {
	id: string;
	category_name: string;
}

export interface AmountByCategory {
	amount: number;
	transaction_category_id: string | null;
	transaction_category_name: string | null;
}

export interface TransactionDashboard {
	today_income: number;
	today_expense: number;
	this_week_income: number;
	this_week_expense: number;
	this_month_income: number;
	this_month_expense: number;
	today_income_grouped_by_category: AmountByCategory[];
	today_expense_grouped_by_category: AmountByCategory[];
	this_week_income_grouped_by_category: AmountByCategory[];
	this_week_expense_grouped_by_category: AmountByCategory[];
	this_month_income_grouped_by_category: AmountByCategory[];
	this_month_expense_grouped_by_category: AmountByCategory[];
}

export interface CreateTransactionInput {
	amount: number;
	transaction_category_id: string | null;
	description: string;
}

export type UpdateTransactionInput = Partial<CreateTransactionInput>;

export class ApiError extends Error {
	readonly code?: number;
	readonly status: number;

	constructor(message: string, status: number, code?: number) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
		this.code = code;
	}
}
