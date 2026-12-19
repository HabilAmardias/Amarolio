import { apiFetch } from './client';
import type {
	CreateTransactionInput,
	PaginateRes,
	Transaction,
	TransactionCategory,
	TransactionDashboard,
	UpdateTransactionInput
} from './types';

export const PAGE_LIMIT = 26;
export const TOP_RECENT_LIMIT = 10;
export const TRANSACTION_PAGE_SIZES = [5, 10, 15, 25] as const;
export const DEFAULT_TRANSACTION_PAGE_SIZE = 10;

export async function fetchTransactions(
	lastId?: string | null,
	limit = DEFAULT_TRANSACTION_PAGE_SIZE
): Promise<PaginateRes<Transaction>> {
	const params = new URLSearchParams({ limit: String(limit) });
	if (lastId) params.set('last_id', lastId);

	return apiFetch<PaginateRes<Transaction>>(`/api/v1/transactions?${params.toString()}`);
}

export async function fetchCategories(page = 1): Promise<PaginateRes<TransactionCategory>> {
	const params = new URLSearchParams({ page: String(page), limit: String(PAGE_LIMIT) });
	return apiFetch<PaginateRes<TransactionCategory>>(`/api/v1/categories?${params.toString()}`);
}

export async function fetchAllCategories(): Promise<TransactionCategory[]> {
	const categories: TransactionCategory[] = [];

	for (let page = 1; page <= 20; page += 1) {
		const result = await fetchCategories(page);
		categories.push(...result.entries);

		if (result.entries.length < PAGE_LIMIT) break;
	}

	return categories;
}

export async function createTransaction(input: CreateTransactionInput): Promise<Transaction> {
	return apiFetch<Transaction>('/api/v1/transactions', {
		method: 'POST',
		body: input,
		expectedStatus: 201
	});
}

export async function updateTransaction(
	id: string,
	input: UpdateTransactionInput
): Promise<Transaction> {
	return apiFetch<Transaction>(`/api/v1/transactions/${id}`, { method: 'PATCH', body: input });
}

export async function deleteTransaction(id: string): Promise<{ id: string }> {
	return apiFetch<{ id: string }>(`/api/v1/transactions/${id}`, { method: 'DELETE' });
}

export async function fetchDashboard(timezone: string): Promise<TransactionDashboard> {
	return apiFetch<TransactionDashboard>('/api/v1/transactions/dashboard', {
		method: 'POST',
		body: { timezone }
	});
}
