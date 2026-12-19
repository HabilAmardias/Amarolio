<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import { formatMoney } from '#lib/utils/format';
	import type { Transaction } from '#lib/api/types';

	interface Props {
		transactions: Transaction[];
	}

	let { transactions }: Props = $props();
</script>

<section class="card recent" aria-labelledby="recent-title">
	<header class="recent-head">
		<div>
			<h2 id="recent-title">Recent transactions</h2>
			<p class="muted">
				{transactions.length > 0 ? `Latest ${transactions.length}` : 'Nothing yet'}
			</p>
		</div>
		<Icon name="wallet" size={18} />
	</header>

	{#if transactions.length === 0}
		<div class="empty">
			<span class="empty-icon" aria-hidden="true"><Icon name="sparkle" size={22} /></span>
			<h3>No transactions yet</h3>
			<p>Open the Transactions page to record your first entry.</p>
			<a class="btn btn--quiet btn--sm" href="/transactions">Open Transactions</a>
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
						<span class="tx-cat">{transaction.transaction_category_name ?? 'Uncategorized'}</span>
					</div>

					<div class="tx-amount">
						<span class={['tabular', isIncome && 'income']}>
							{isIncome ? '+' : '−'}{formatMoney(transaction.amount)}
						</span>
						<span class={['badge', isIncome ? 'badge--income' : 'badge--expense']}>
							{isIncome ? 'Income' : 'Expense'}
						</span>
					</div>
				</li>
			{/each}
		</ul>
	{/if}
</section>

<style>
	.recent {
		display: grid;
		gap: var(--space-md);
	}

	.recent-head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-sm);
		color: var(--color-muted-foreground);
	}

	.recent-head h2 {
		font-size: 1.2rem;
	}

	.recent-head p {
		margin-top: 2px;
		font-size: 0.8rem;
	}

	.tx-list {
		display: grid;
		gap: 6px;
	}

	.tx {
		display: grid;
		grid-template-columns: 40px minmax(0, 1fr) auto;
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

	.empty p {
		color: var(--color-foreground-soft);
		font-size: 0.9rem;
		max-width: 44ch;
	}

	@media (max-width: 520px) {
		.tx {
			grid-template-columns: 40px minmax(0, 1fr);
			row-gap: 8px;
		}

		.tx-amount {
			grid-column: 2;
			grid-auto-flow: column;
			align-items: center;
			justify-items: start;
			gap: 8px;
		}
	}
</style>
