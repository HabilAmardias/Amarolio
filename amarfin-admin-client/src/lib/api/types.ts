export interface ServerResponse<T> {
	success: boolean;
	data: T;
}

export interface ErrorResponseBody {
	detail: string;
	error_code: number;
}

export interface PageInfo {
	page?: number;
	limit: number;
}

export interface PaginateRes<T> {
	entries: T[];
	page_info: PageInfo;
}

export interface User {
	username: string;
}

export interface TransactionCategory {
	id: string;
	category_name: string;
}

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
