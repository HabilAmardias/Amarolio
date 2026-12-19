<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { errorMessage } from '#lib/utils/format';
	import { toast } from '#lib/stores/toast.svelte';
	import type { Transaction, TransactionCategory } from '#lib/api/types';

	interface Props {
		mode: 'create' | 'edit';
		initial: Transaction | null;
		categories: TransactionCategory[];
		busy: boolean;
		onSave: (input: {
			amount: number;
			transaction_category_id: string | null;
			description: string;
		}) => Promise<void>;
		onClose: () => void;
	}

	let { mode, initial, categories, busy, onSave, onClose }: Props = $props();

	const seeded = untrack(() => initial);

	let kind = $state<'expense' | 'income'>(
		seeded && seeded.amount > 0 ? 'income' : 'expense'
	);
	let amount = $state(seeded ? String(Math.abs(seeded.amount)) : '');
	let description = $state(seeded?.description ?? '');
	let categoryId = $state(seeded?.transaction_category_id ?? '');
	let saving = $state(false);

	let amountInput: HTMLInputElement | null = $state(null);
	let descriptionInput: HTMLInputElement | null = $state(null);
	let dialogElement: HTMLDivElement | null = $state(null);

	onMount(() => {
		amountInput?.focus();
	});

	$effect(() => {
		const previous = document.body.style.overflow;
		document.body.style.overflow = 'hidden';

		return () => {
			document.body.style.overflow = previous;
		};
	});

	const disabled = $derived(busy || saving);

	function handleKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			if (!disabled) {
				event.preventDefault();
				onClose();
			}
			return;
		}

		if (event.key !== 'Tab' || !dialogElement) return;

		const focusable = dialogElement.querySelectorAll<HTMLElement>(
			'button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), a[href]'
		);

		if (focusable.length === 0) return;

		const first = focusable[0];
		const last = focusable[focusable.length - 1];

		if (event.shiftKey && document.activeElement === first) {
			event.preventDefault();
			last.focus();
		} else if (!event.shiftKey && document.activeElement === last) {
			event.preventDefault();
			first.focus();
		}
	}

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();

		const value = Number(amount);

		if (!Number.isFinite(value) || value <= 0) {
			toast.error('Enter an amount greater than zero.');
			amountInput?.focus();
			return;
		}

		const trimmed = description.trim();

		if (!trimmed) {
			toast.error('Add a short description so this is easy to recognise later.');
			descriptionInput?.focus();
			return;
		}

		const signed = Math.round(value) * (kind === 'income' ? 1 : -1);

		saving = true;

		try {
			await onSave({
				amount: signed,
				transaction_category_id: categoryId || null,
				description: trimmed
			});
		} catch (cause) {
			toast.error(errorMessage(cause));
		} finally {
			saving = false;
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="layer">
	<button
		class="backdrop"
		type="button"
		aria-label="Close dialog"
		onclick={onClose}
		disabled={disabled}
	></button>

	<div
		class="dialog"
		role="dialog"
		aria-modal="true"
		aria-labelledby="transaction-dialog-title"
		bind:this={dialogElement}
	>
		<header class="dialog-head">
			<div>
				<p class="eyebrow">{mode === 'edit' ? 'Edit' : 'New'} transaction</p>
				<h2 id="transaction-dialog-title">
					{mode === 'edit' ? 'Edit transaction' : 'Add transaction'}
				</h2>
			</div>
			<button
				class="icon-btn"
				type="button"
				aria-label="Close dialog"
				onclick={onClose}
				disabled={disabled}
			>
				<Icon name="close" size={18} />
			</button>
		</header>

		<form onsubmit={handleSubmit} novalidate>
			<div class="kind" role="group" aria-label="Transaction type">
				<button
					type="button"
					class="kind-btn"
					aria-pressed={kind === 'expense'}
					onclick={() => (kind = 'expense')}
					disabled={disabled}
				>
					<Icon name="tags" size={16} />
					Expense
				</button>
				<button
					type="button"
					class="kind-btn"
					aria-pressed={kind === 'income'}
					onclick={() => (kind = 'income')}
					disabled={disabled}
				>
					<Icon name="wallet" size={16} />
					Income
				</button>
			</div>

			<div class="fields">
				<div class="field">
					<label class="label" for="tx-amount">Amount (IDR)</label>
					<input
						id="tx-amount"
						class="input tabular"
						type="text"
						inputmode="numeric"
						pattern="[0-9]*"
						autocomplete="off"
						placeholder="250000"
						bind:value={amount}
						bind:this={amountInput}
						disabled={disabled}
						required
					/>
				</div>

				<div class="field">
					<label class="label" for="tx-category">Category</label>
					<select id="tx-category" class="select" bind:value={categoryId} disabled={disabled}>
						<option value="">No category</option>
						{#each categories as category (category.id)}
							<option value={category.id}>{category.category_name}</option>
						{/each}
					</select>
				</div>
			</div>

			<div class="field">
				<label class="label" for="tx-description">Description</label>
				<input
					id="tx-description"
					class="input"
					type="text"
					maxlength="255"
					placeholder="Weekly groceries"
					bind:value={description}
					bind:this={descriptionInput}
					disabled={disabled}
					required
				/>
				<span class="hint">Up to 255 characters. Be specific enough to recognise it later.</span>
			</div>

			<div class="form-actions">
				<button class="btn btn--primary" type="submit" disabled={disabled}>
					{#if disabled}
						<Icon name="loading" size={16} class="spin" />
						Saving…
					{:else}
						<Icon name="check" size={16} />
						{mode === 'edit' ? 'Save changes' : 'Add transaction'}
					{/if}
				</button>
				<button class="btn btn--quiet" type="button" onclick={onClose} disabled={disabled}>
					Cancel
				</button>
			</div>
		</form>
	</div>
</div>

<style>
	.layer {
		position: fixed;
		inset: 0;
		z-index: 90;
		display: grid;
		place-items: center;
		padding: 16px;
	}

	.backdrop {
		position: absolute;
		inset: 0;
		border: 0;
		background: rgba(30, 42, 38, 0.38);
		backdrop-filter: blur(4px);
		cursor: pointer;
	}

	.dialog {
		position: relative;
		width: min(100%, 560px);
		max-height: calc(100vh - 32px);
		overflow-y: auto;
		display: grid;
		gap: var(--space-md);
		padding: clamp(20px, 3vw, 28px);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-xl);
		background: var(--color-surface);
		box-shadow: var(--shadow-floating);
	}

	.dialog-head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 12px;
	}

	.dialog-head h2 {
		margin-top: 2px;
		font-size: 1.35rem;
	}

	.icon-btn {
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		flex: none;
		border: 1px solid var(--color-border);
		border-radius: 10px;
		background: var(--color-background);
		color: var(--color-foreground-soft);
	}

	form {
		display: grid;
		gap: var(--space-md);
	}

	.kind {
		display: inline-flex;
		gap: 4px;
		padding: 4px;
		border-radius: var(--radius-pill);
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
		width: fit-content;
	}

	.kind-btn {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		min-height: 44px;
		padding: 8px 16px;
		border: 0;
		border-radius: var(--radius-pill);
		background: transparent;
		color: var(--color-foreground-soft);
		font-size: 0.85rem;
		font-weight: 700;
		cursor: pointer;
		transition:
			background-color var(--duration-base) var(--ease-soft),
			color var(--duration-base) var(--ease-soft),
			box-shadow var(--duration-base) var(--ease-soft);
	}

	.kind-btn[aria-pressed='true'] {
		background: var(--color-surface);
		color: var(--color-primary-strong);
		box-shadow:
			-2px -2px 6px rgba(255, 255, 255, 0.9),
			3px 3px 8px rgba(46, 58, 52, 0.12);
	}

	.kind-btn:focus-visible {
		outline: 3px solid var(--color-primary);
		outline-offset: 2px;
	}

	.fields {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--space-md);
	}

	.form-actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-sm);
		padding-top: var(--space-sm);
		border-top: 1px solid var(--color-border);
	}

	@media (max-width: 620px) {
		.fields {
			grid-template-columns: 1fr;
		}
	}
</style>
