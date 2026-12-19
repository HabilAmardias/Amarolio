<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import { formatMoney } from '#lib/utils/format';
	import type { TransactionDashboard } from '#lib/api/types';

	interface Props {
		dashboard: TransactionDashboard | null;
		onRetry: () => void;
	}

	let { dashboard, onRetry }: Props = $props();

	const periods = $derived(
		dashboard
			? [
					{
						key: 'today',
						label: 'Today',
						hint: 'Since midnight, your time',
						income: dashboard.today_income,
						expense: dashboard.today_expense
					},
					{
						key: 'week',
						label: 'This week',
						hint: 'Since Monday, your time',
						income: dashboard.this_week_income,
						expense: dashboard.this_week_expense
					},
					{
						key: 'month',
						label: 'This month',
						hint: 'Current calendar month',
						income: dashboard.this_month_income,
						expense: dashboard.this_month_expense
					}
				]
			: []
	);
</script>

{#if !dashboard}
	<div class="summary-fallback" role="status">
		<span class="fallback-icon" aria-hidden="true"><Icon name="alert" size={18} /></span>
		<p>The period summary is not available right now.</p>
		<button class="btn btn--sm" type="button" onclick={onRetry}>
			<Icon name="refresh" size={15} />
			Try again
		</button>
	</div>
{:else}
	<div class="summary-grid">
		{#each periods as period (period.key)}
			{@const net = period.income + period.expense}
			<article class="card summary">
				<header class="summary-head">
					<h2>{period.label}</h2>
					<span>{period.hint}</span>
				</header>

				<p class="net">
					<span>Net</span>
					<strong class={['tabular', net < 0 && 'negative']}>
						{net >= 0 ? '+' : '−'}{formatMoney(net)}
					</strong>
				</p>

				<dl class="split">
					<div>
						<dt>In</dt>
						<dd class="income tabular">+{formatMoney(period.income)}</dd>
					</div>
					<div>
						<dt>Out</dt>
						<dd class="expense tabular">−{formatMoney(period.expense)}</dd>
					</div>
				</dl>
			</article>
		{/each}
	</div>
{/if}

<style>
	.summary-grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-md);
	}

	.summary {
		display: grid;
		gap: 12px;
		padding: var(--space-lg);
	}

	.summary-head {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: space-between;
		gap: 6px;
	}

	.summary-head h2 {
		font-family: var(--font-sans);
		font-size: 0.78rem;
		font-weight: 800;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--color-muted-foreground);
	}

	.summary-head span {
		font-size: 0.72rem;
		color: var(--color-muted-foreground);
	}

	.net {
		display: grid;
		gap: 2px;
	}

	.net span {
		font-size: 0.78rem;
		font-weight: 600;
		color: var(--color-foreground-soft);
	}

	.net strong {
		font-size: clamp(1.35rem, 1.1rem + 0.9vw, 1.75rem);
		font-weight: 700;
		letter-spacing: -0.02em;
		color: var(--color-income);
		white-space: nowrap;
	}

	.net strong.negative {
		color: var(--color-expense);
	}

	.split {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 8px;
		padding-top: 12px;
		border-top: 1px solid var(--color-border);
	}

	.split div {
		display: grid;
		gap: 2px;
	}

	.split dt {
		font-size: 0.72rem;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-muted-foreground);
	}

	.split dd {
		margin: 0;
		font-size: 0.9rem;
		font-weight: 700;
	}

	.income {
		color: var(--color-income);
	}

	.expense {
		color: var(--color-expense);
	}

	.summary-fallback {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-md);
		padding: var(--space-md) var(--space-lg);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-lg);
		background: var(--color-surface);
		box-shadow: var(--shadow-raised);
	}

	.fallback-icon {
		display: grid;
		place-items: center;
		width: 36px;
		height: 36px;
		border-radius: 10px;
		background: #f6e8e4;
		color: var(--color-destructive);
		flex: none;
	}

	.summary-fallback p {
		flex: 1 1 260px;
		font-size: 0.9rem;
		color: var(--color-foreground-soft);
	}

	@media (max-width: 900px) {
		.summary-grid {
			grid-template-columns: 1fr;
		}
	}
</style>
