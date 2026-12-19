<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import { toast, type ToastKind } from '#lib/stores/toast.svelte';

	const icons = {
		success: 'check',
		error: 'alert',
		info: 'info'
	} as const satisfies Record<ToastKind, 'check' | 'alert' | 'info'>;
</script>

<div class="toast-viewport" role="region" aria-live="polite" aria-label="Notifications">
	{#each toast.toasts as item (item.id)}
		<div
			class="toast toast--{item.kind}"
			role={item.kind === 'error' ? 'alert' : 'status'}
		>
			<span class="toast-icon" aria-hidden="true">
				<Icon name={icons[item.kind]} size={18} />
			</span>
			<p>{item.message}</p>
			<button
				class="toast-close"
				type="button"
				aria-label="Dismiss notification"
				onclick={() => toast.dismiss(item.id)}
			>
				<Icon name="close" size={16} />
			</button>
		</div>
	{/each}
</div>

<style>
	.toast-viewport {
		position: fixed;
		right: max(16px, env(safe-area-inset-right));
		bottom: max(16px, env(safe-area-inset-bottom));
		z-index: 200;
		display: grid;
		gap: 10px;
		width: min(380px, calc(100vw - 32px));
		pointer-events: none;
	}

	.toast {
		display: grid;
		grid-template-columns: 32px minmax(0, 1fr) 36px;
		align-items: start;
		gap: 10px;
		padding: 12px 12px 12px 14px;
		border: 1px solid transparent;
		border-radius: var(--radius-md);
		background: var(--color-surface);
		color: var(--color-foreground);
		box-shadow: var(--shadow-floating);
		pointer-events: auto;
		animation: toast-in 220ms var(--ease-soft);
	}

	.toast--success {
		background: #e9f3ed;
		border-color: #c9dfd3;
		color: #1f5c43;
	}

	.toast--error {
		background: #fbeeeb;
		border-color: #e4c6bf;
		color: #7a2e27;
	}

	.toast--info {
		background: var(--color-surface);
		border-color: var(--color-border);
	}

	.toast-icon {
		display: grid;
		place-items: center;
		width: 30px;
		height: 30px;
		border-radius: 9px;
		background: rgba(30, 42, 38, 0.07);
	}

	.toast p {
		margin: 0;
		padding-top: 6px;
		font-size: 0.88rem;
		font-weight: 600;
		line-height: 1.4;
		overflow-wrap: anywhere;
	}

	.toast-close {
		display: grid;
		place-items: center;
		width: 36px;
		height: 36px;
		border: 0;
		border-radius: 9px;
		background: transparent;
		color: inherit;
		cursor: pointer;
		opacity: 0.78;
	}

	.toast-close:hover {
		opacity: 1;
		background: rgba(30, 42, 38, 0.08);
	}

	.toast-close:focus-visible {
		outline: 3px solid currentColor;
		outline-offset: 2px;
	}

	@keyframes toast-in {
		from {
			opacity: 0;
			transform: translateY(10px);
		}
		to {
			opacity: 1;
			transform: translateY(0);
		}
	}

	@media (max-width: 520px) {
		.toast-viewport {
			right: 16px;
			left: 16px;
			width: auto;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.toast {
			animation: none;
		}
	}
</style>
