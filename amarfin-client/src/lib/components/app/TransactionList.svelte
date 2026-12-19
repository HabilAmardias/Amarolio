<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import { formatMoney } from '#lib/utils/format';
	import type { Transaction } from '#lib/api/types';

	interface Props {
		transactions: Transaction[];
		busy: boolean;
		onEdit: (transaction: Transaction, trigger: HTMLElement | null) => void;
		onDelete: (transaction: Transaction, trigger: HTMLElement | null) => void;
		onAdd: () => void;
	}

	let { transactions, busy, onEdit, onDelete, onAdd }: Props = $props();
</script>

<section class="card list-card" aria-label="Transaction list">
	{#if transactions.length === 0}
		<div class="empty">
			<span class="empty-icon" aria-hidden="true"><Icon name="sparkle" size={22} /></span>
			<h2>No transactions here yet</h2>
			<p>Add your first transaction and it will appear at the top of this list.</p>
			<button class="btn btn--primary btn--sm" type="button" onclick={onAdd} disabled={busy}>
				<Icon name="plus" size={16} />
				Add transaction
			</button>
		</div>
	{:else}
		<ul class="tx-list">
			{#each transactions as transaction (transaction.id)}
				{@const isIncome = transaction.amount > 0}
				<li class="tx">
					<span class={['tx-icon', isIncome && 'income']} aria-hidden="true">
						<Icon name={isIncome ? 'wallet' : 'tags'} size={18} />
					</span>

					<div class="tx-main">
						<strong>{transaction.description}</strong>
						<span class="tx-cat">
							{transaction.transaction_category_name ?? 'Uncategorized'}
						</span>
					</div>

					<div class="tx-amount">
						<span class={['tabular', isIncome && 'income']}>
							{isIncome ? '+' : '−'}{formatMoney(transaction.amount)}
						</span>
						<span class={['badge', isIncome ? 'badge--income' : 'badge--expense']}>
							{isIncome ? 'Income' : 'Expense'}
						</span>
					</div>

					<div class="tx-actions">
						<button
							class="icon-btn"
							type="button"
							aria-label="Edit {transaction.description}"
							title="Edit"
							disabled={busy}
							onclick={(event) => onEdit(transaction, event.currentTarget)}
						>
							<Icon name="pencil" size={16} />
						</button>
						<button
							class="icon-btn icon-btn--danger"
							type="button"
							aria-label="Delete {transaction.description}"
							title="Delete"
							disabled={busy}
							onclick={(event) => onDelete(transaction, event.currentTarget)}
						>
							<Icon name="trash" size={16} />
						</button>
					</div>
				</li>
			{/each}
		</ul>
	{/if}
</section>

<style>
	.list-card {
		display: grid;
		gap: var(--space-md);
	}

	.tx-list {
		display: grid;
		gap: 6px;
	}

	.tx {
		display: grid;
		grid-template-columns: 40px minmax(0, 1fr) auto auto;
		align-items: center;
		gap: 12px;
		padding: 12px;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
		transition:
			background-color var(--duration-base) var(--ease-soft),
			box-shadow var(--duration-base) var(--ease-soft);
	}

	.tx:hover {
		background: var(--color-surface-raised);
		box-shadow: var(--shadow-raised);
	}

	.tx-icon {
		display: grid;
		place-items: center;
		width: 40px;
		height: 40px;
		border-radius: 12px;
		background: #f5e5de;
		color: var(--color-expense);
	}

	.tx-icon.income {
		background: #e2efe8;
		color: var(--color-income);
	}

	.tx-main {
		display: grid;
		min-width: 0;
	}

	.tx-main strong {
		font-size: 0.92rem;
		font-weight: 600;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.tx-cat {
		font-size: 0.76rem;
		color: var(--color-muted-foreground);
		text-transform: capitalize;
	}

	.tx-amount {
		display: grid;
		justify-items: end;
		gap: 4px;
	}

	.tx-amount > span:first-child {
		font-size: 0.92rem;
		font-weight: 700;
		color: var(--color-expense);
		white-space: nowrap;
	}

	.tx-amount > span.income {
		color: var(--color-income);
	}

	.tx-actions {
		display: flex;
		gap: 4px;
	}

	.icon-btn {
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		border: 1px solid var(--color-border);
		border-radius: 10px;
		background: var(--color-background);
		color: var(--color-foreground-soft);
		box-shadow: var(--shadow-raised);
		transition:
			color var(--duration-base) var(--ease-soft),
			box-shadow var(--duration-base) var(--ease-soft);
	}

	.icon-btn:hover:not(:disabled) {
		color: var(--color-primary-strong);
	}

	.icon-btn:active:not(:disabled) {
		box-shadow: var(--shadow-inset);
	}

	.icon-btn--danger:hover:not(:disabled) {
		color: var(--color-destructive);
	}

	.icon-btn:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	.empty {
		display: grid;
		gap: 10px;
		justify-items: start;
		padding: var(--space-lg);
		border-radius: var(--radius-md);
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
	}

	.empty-icon {
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		border-radius: 12px;
		background: var(--color-primary-soft);
		color: var(--color-primary-strong);
	}

	.empty h2 {
		font-size: 1.15rem;
	}

	.empty p {
		color: var(--color-foreground-soft);
		font-size: 0.9rem;
		max-width: 44ch;
	}

	@media (max-width: 720px) {
		.tx {
			grid-template-columns: 40px minmax(0, 1fr);
			grid-template-areas:
				'icon main'
				'amount actions';
			row-gap: 8px;
		}

		.tx-icon {
			grid-area: icon;
		}

		.tx-main {
			grid-area: main;
		}

		.tx-amount {
			grid-area: amount;
			justify-items: start;
			grid-auto-flow: column;
			align-items: center;
			gap: 8px;
		}

		.tx-actions {
			grid-area: actions;
			justify-content: flex-end;
		}
	}
</style>
