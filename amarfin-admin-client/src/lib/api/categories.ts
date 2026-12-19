import { apiFetch } from './client';
import type { PaginateRes, TransactionCategory } from './types';

export const CATEGORY_PAGE_LIMIT = 26;
const MAX_PAGES = 20;

export async function fetchCategoryPage(page = 1): Promise<PaginateRes<TransactionCategory>> {
	const params = new URLSearchParams({
		page: String(page),
		limit: String(CATEGORY_PAGE_LIMIT)
	});

	return apiFetch<PaginateRes<TransactionCategory>>(`/api/v1/categories?${params.toString()}`);
}

export async function fetchAllCategories(): Promise<TransactionCategory[]> {
	const categories: TransactionCategory[] = [];

	for (let page = 1; page <= MAX_PAGES; page += 1) {
		const result = await fetchCategoryPage(page);
		categories.push(...result.entries);

		if (result.entries.length < CATEGORY_PAGE_LIMIT) break;
	}

	return categories;
}

export async function createCategory(categoryName: string): Promise<TransactionCategory> {
	return apiFetch<TransactionCategory>('/api/v1/categories', {
		method: 'POST',
		body: { category_name: categoryName },
		expectedStatus: 201
	});
}

export async function updateCategory(
	id: string,
	categoryName: string
): Promise<TransactionCategory> {
	return apiFetch<TransactionCategory>(`/api/v1/categories/${id}`, {
		method: 'PATCH',
		body: { category_name: categoryName }
	});
}

export async function deleteCategory(id: string): Promise<{ id: string }> {
	return apiFetch<{ id: string }>(`/api/v1/categories/${id}`, { method: 'DELETE' });
}
