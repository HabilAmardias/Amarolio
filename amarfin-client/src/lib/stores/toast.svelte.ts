export type ToastKind = 'success' | 'error' | 'info';

export interface ToastItem {
	id: number;
	kind: ToastKind;
	message: string;
}

class ToastStore {
	toasts = $state<ToastItem[]>([]);

	private nextId = 0;
	private timers = new Map<number, ReturnType<typeof setTimeout>>();

	success(message: string): void {
		this.push('success', message, 4500);
	}

	error(message: string): void {
		this.push('error', message, 8000);
	}

	info(message: string): void {
		this.push('info', message, 5000);
	}

	dismiss(id: number): void {
		const timer = this.timers.get(id);

		if (timer) {
			clearTimeout(timer);
			this.timers.delete(id);
		}

		this.toasts = this.toasts.filter((item) => item.id !== id);
	}

	private push(kind: ToastKind, message: string, duration: number): void {
		const text = message.trim();
		if (!text) return;

		const duplicate = this.toasts.find((item) => item.kind === kind && item.message === text);

		if (duplicate) {
			const previous = this.timers.get(duplicate.id);
			if (previous) clearTimeout(previous);

			this.timers.set(
				duplicate.id,
				setTimeout(() => this.dismiss(duplicate.id), duration)
			);
			return;
		}

		const id = ++this.nextId;
		this.toasts = [...this.toasts, { id, kind, message: text }];

		if (this.toasts.length > 4) {
			this.dismiss(this.toasts[0].id);
		}

		this.timers.set(id, setTimeout(() => this.dismiss(id), duration));
	}
}

export const toast = new ToastStore();
