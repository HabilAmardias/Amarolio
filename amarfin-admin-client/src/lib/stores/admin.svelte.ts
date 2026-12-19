import { fetchMe } from '#lib/api/auth';
import {
	createCategory,
	deleteCategory,
	fetchAllCategories,
	updateCategory
} from '#lib/api/categories';
import { ApiError, type TransactionCategory, type User } from '#lib/api/types';
import { errorMessage } from '#lib/utils/format';

export type AdminPhase = 'idle' | 'loading' | 'ready' | 'anonymous' | 'error';

export class AdminStore {
	user = $state<User | null>(null);
	phase = $state<AdminPhase>('idle');
	errorMessage = $state('');
	categories = $state<TransactionCategory[]>([]);
	mutating = $state(false);

	get categoryCount(): number {
		return this.categories.length;
	}

	async load(force = false): Promise<void> {
		if (this.phase === 'loading') return;
		if (this.phase === 'ready' && !force) return;

		this.phase = 'loading';
		this.errorMessage = '';

		try {
			const user = await fetchMe();

			if (!user) {
				this.phase = 'anonymous';
				return;
			}

			this.user = user;
			this.categories = await fetchAllCategories();
			this.phase = 'ready';
		} catch (error) {
			if (isAuthError(error)) {
				this.phase = 'anonymous';
				return;
			}

			this.errorMessage = errorMessage(error);
			this.phase = 'error';
		}
	}

	async addCategory(categoryName: string): Promise<TransactionCategory> {
		this.mutating = true;

		try {
			const created = await createCategory(categoryName);
			this.categories = [...this.categories, created].sort((a, b) =>
				a.category_name.localeCompare(b.category_name)
			);

			return created;
		} finally {
			this.mutating = false;
		}
	}

	async renameCategory(id: string, categoryName: string): Promise<void> {
		this.mutating = true;

		try {
			const updated = await updateCategory(id, categoryName);
			this.categories = this.categories
				.map((entry) => (entry.id === id ? updated : entry))
				.sort((a, b) => a.category_name.localeCompare(b.category_name));
		} finally {
			this.mutating = false;
		}
	}

	async removeCategory(id: string): Promise<void> {
		this.mutating = true;

		try {
			await deleteCategory(id);
			this.categories = this.categories.filter((entry) => entry.id !== id);
		} finally {
			this.mutating = false;
		}
	}
}

export const admin = new AdminStore();

function isAuthError(error: unknown): boolean {
	if (error instanceof ApiError && error.code === 40102) return false;

	return (
		error instanceof ApiError &&
		(error.status === 401 ||
			error.status === 403 ||
			error.code === 40101 ||
			error.code === 40301)
	);
}
