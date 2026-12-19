const currency = new Intl.NumberFormat('id-ID', {
	style: 'currency',
	currency: 'IDR',
	maximumFractionDigits: 0
});

const compact = new Intl.NumberFormat('id-ID', {
	notation: 'compact',
	maximumFractionDigits: 1
});

export function formatMoney(amount: number): string {
	return currency.format(Math.abs(amount));
}

export function formatCompactMoney(amount: number): string {
	return compact.format(Math.abs(amount));
}

export function formatPercent(part: number, total: number): string {
	if (!total) return '0%';
	return `${Math.round((Math.abs(part) / Math.abs(total)) * 100)}%`;
}

export function parseAmount(value: string): number | null {
	const normalized = value.replace(/[^\d]/g, '');
	if (!normalized) return null;

	const amount = Number(normalized);
	return Number.isSafeInteger(amount) && amount !== 0 ? amount : null;
}

export function getTimezone(): string {
	try {
		return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
	} catch {
		return 'UTC';
	}
}

export function errorMessage(error: unknown): string {
	if (error instanceof Error && error.message) return error.message;
	return 'Something went wrong. Please try again.';
}
