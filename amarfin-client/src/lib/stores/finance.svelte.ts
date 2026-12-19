import { fetchMe } from '#lib/api/auth';
import {
	createTransaction,
	DEFAULT_TRANSACTION_PAGE_SIZE,
	deleteTransaction,
	fetchAllCategories,
	fetchDashboard,
	fetchTransactions,
	TOP_RECENT_LIMIT,
	TRANSACTION_PAGE_SIZES,
	updateTransaction
} from '#lib/api/finance';
import { ApiError } from '#lib/api/types';
import type {
	CreateTransactionInput,
	Transaction,
	TransactionCategory,
	TransactionDashboard,
	UpdateTransactionInput,
	User
} from '#lib/api/types';
import { errorMessage, getTimezone } from '#lib/utils/format';
import { toast } from '#lib/stores/toast.svelte';

export type FinancePhase = 'idle' | 'loading' | 'ready' | 'anonymous' | 'error';

export class FinanceStore {
	user = $state<User | null>(null);
	phase = $state<FinancePhase>('idle');

	categories = $state<TransactionCategory[]>([]);
	dashboard = $state<TransactionDashboard | null>(null);

	recentTransactions = $state<Transaction[]>([]);

	pageSize = $state<number>(DEFAULT_TRANSACTION_PAGE_SIZE);
	pageEntries = $state<Transaction[]>([]);
	pageIndex = $state(0);
	pageCursors = $state<(string | null)[]>([null]);
	nextCursor = $state<string | null>(null);
	pageLoading = $state(false);
	pageError = $state('');
	pageLoaded = $state(false);

	mutating = $state(false);

	private loadPromise: Promise<void> | null = null;

	get currentPageNumber(): number {
		return this.pageIndex + 1;
	}

	get hasPreviousPage(): boolean {
		return this.pageIndex > 0;
	}

	get hasNextPage(): boolean {
		return Boolean(this.nextCursor);
	}

	async ensureLoaded(): Promise<void> {
		if (this.phase === 'ready') return;
		await this.load();
	}

	async load(): Promise<void> {
		if (this.loadPromise) return this.loadPromise;

		this.loadPromise = this.performLoad();

		try {
			await this.loadPromise;
		} finally {
			this.loadPromise = null;
		}
	}

	private async performLoad(): Promise<void> {
		this.phase = 'loading';

		try {
			const user = await fetchMe();

			if (!user) {
				this.phase = 'anonymous';
				return;
			}

			this.user = user;

			const [recent, cats] = await Promise.all([
				fetchTransactions(null, TOP_RECENT_LIMIT),
				fetchAllCategories()
			]);

			this.recentTransactions = recent.entries.slice(0, TOP_RECENT_LIMIT);
			this.categories = cats;
			this.phase = 'ready';

			await this.loadDashboard();
		} catch (error) {
			if (isAuthError(error)) {
				this.phase = 'anonymous';
				return;
			}

			this.phase = 'error';
			toast.error(errorMessage(error));
		}
	}

	async loadDashboard(): Promise<void> {
		try {
			this.dashboard = await fetchDashboard(getTimezone());
		} catch (error) {
			if (isAuthError(error)) {
				this.phase = 'anonymous';
				return;
			}

			this.dashboard = null;
			toast.error(errorMessage(error));
			console.warn('[amarfin] dashboard unavailable', error);
		}
	}

	async loadTransactionsPage(index: number): Promise<void> {
		if (this.pageLoading) return;

		if (index > 0 && !this.pageCursors[index]) return;

		const cursor = this.pageCursors[index] ?? null;
		this.pageLoading = true;
		this.pageError = '';

		try {
			const page = await fetchTransactions(cursor, this.pageSize + 1);
			const hasMore = page.entries.length > this.pageSize;
			const entries = hasMore ? page.entries.slice(0, this.pageSize) : page.entries;

			this.pageEntries = entries;
			this.pageIndex = index;
			this.nextCursor = hasMore ? (entries[entries.length - 1]?.id ?? null) : null;
			this.pageLoaded = true;
		} catch (error) {
			if (isAuthError(error)) {
				this.phase = 'anonymous';
				return;
			}

			const message = errorMessage(error);
			this.pageError = message;
			toast.error(message);
		} finally {
			this.pageLoading = false;
		}
	}

	async nextTransactionsPage(): Promise<void> {
		if (!this.nextCursor || this.pageLoading) return;

		const nextIndex = this.pageIndex + 1;
		const cursors = [...this.pageCursors];
		cursors[nextIndex] = this.nextCursor;
		this.pageCursors = cursors;

		await this.loadTransactionsPage(nextIndex);
	}

	async previousTransactionsPage(): Promise<void> {
		if (!this.hasPreviousPage || this.pageLoading) return;

		await this.loadTransactionsPage(this.pageIndex - 1);
	}

	async setTransactionPageSize(size: number): Promise<void> {
		if (!(TRANSACTION_PAGE_SIZES as readonly number[]).includes(size)) return;
		if (this.pageLoading) return;

		this.pageSize = size;
		this.pageCursors = [null];
		this.pageIndex = 0;
		this.pageEntries = [];
		this.pageError = '';
		this.nextCursor = null;

		await this.loadTransactionsPage(0);
	}

	async reloadTransactionsFirstPage(): Promise<void> {
		this.pageCursors = [null];
		this.pageIndex = 0;
		await this.loadTransactionsPage(0);
	}

	private async refreshRecent(): Promise<void> {
		try {
			const recent = await fetchTransactions(null, TOP_RECENT_LIMIT);
			this.recentTransactions = recent.entries.slice(0, TOP_RECENT_LIMIT);
		} catch (error) {
			if (isAuthError(error)) {
				this.phase = 'anonymous';
				return;
			}

			toast.error(errorMessage(error));
			console.warn('[amarfin] recent transactions unavailable', error);
		}
	}

	async addTransaction(input: CreateTransactionInput): Promise<void> {
		this.mutating = true;

		try {
			await createTransaction(input);
			await Promise.all([this.loadDashboard(), this.refreshRecent()]);

			if (this.pageLoaded) {
				await this.reloadTransactionsFirstPage();
			}
		} finally {
			this.mutating = false;
		}
	}

	async editTransaction(id: string, input: UpdateTransactionInput): Promise<void> {
		this.mutating = true;

		try {
			const updated = await updateTransaction(id, input);

			this.pageEntries = this.pageEntries.map((entry) => (entry.id === id ? updated : entry));
			this.recentTransactions = this.recentTransactions.map((entry) =>
				entry.id === id ? updated : entry
			);

			await this.loadDashboard();
		} finally {
			this.mutating = false;
		}
	}

	async removeTransaction(id: string): Promise<void> {
		this.mutating = true;

		try {
			await deleteTransaction(id);

			this.pageEntries = this.pageEntries.filter((entry) => entry.id !== id);
			this.recentTransactions = this.recentTransactions.filter((entry) => entry.id !== id);

			await Promise.all([this.loadDashboard(), this.refreshRecent()]);

			if (this.pageLoaded) {
				const targetIndex = this.pageEntries.length === 0 && this.pageIndex > 0
					? this.pageIndex - 1
					: this.pageIndex;

				await this.loadTransactionsPage(targetIndex);
			}
		} finally {
			this.mutating = false;
		}
	}
}

export const finance = new FinanceStore();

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
