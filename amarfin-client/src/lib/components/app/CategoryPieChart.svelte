<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import type { TransactionDashboard } from '#lib/api/types';
	import { formatMoney, formatPercent } from '#lib/utils/format';

	interface Props {
		dashboard: TransactionDashboard | null;
	}

	let { dashboard }: Props = $props();

	const periods = [
		{ id: 'today', label: 'Today', empty: 'No categorized spending today yet.' },
		{ id: 'week', label: 'This week', empty: 'No categorized spending this week yet.' },
		{ id: 'month', label: 'This month', empty: 'No categorized spending this month yet.' }
	] as const;

	type Period = (typeof periods)[number]['id'];

	let period = $state<Period>('month');

	const active = $derived(periods.find((option) => option.id === period) ?? periods[2]);
	const center = 100;
	const radius = 82;
	const sliceColors = ['#2F6F5E', '#A8532F', '#C28B5E', '#4F7C8A', '#8A6D5A'];
	const otherColor = '#8A8F87';

	const rawItems = $derived.by(() => {
		if (!dashboard) return [];

		const grouped =
			(period === 'today'
				? dashboard.today_expense_grouped_by_category
				: period === 'week'
					? dashboard.this_week_expense_grouped_by_category
					: dashboard.this_month_expense_grouped_by_category) ?? [];

		return grouped
			.map((item) => ({
				key: item.transaction_category_id ?? `uncategorized:${item.transaction_category_name ?? 'none'}`,
				name: item.transaction_category_name ?? 'Uncategorized',
				amount: Math.abs(item.amount)
			}))
			.filter((item) => item.amount > 0)
			.sort((a, b) => b.amount - a.amount);
	});

	const total = $derived(rawItems.reduce((sum, item) => sum + item.amount, 0));

	const slices = $derived.by(() => {
		if (rawItems.length === 0 || total <= 0) return [];

		const entries = rawItems.slice(0, 5);
		const rest = rawItems.slice(5);

		if (rest.length > 0) {
			entries.push({
				key: 'other',
				name: 'Other',
				amount: rest.reduce((sum, item) => sum + item.amount, 0)
			});
		}

		let angle = -Math.PI / 2;

		return entries.map((entry, index) => {
			const share = entry.amount / total;
			const sweep = share * Math.PI * 2;
			const start = angle;
			const end = angle + sweep;
			const mid = start + sweep / 2;
			const single = entries.length === 1;
			const color = entry.key === 'other' ? otherColor : sliceColors[index] ?? otherColor;

			angle = end;

			return {
				...entry,
				share,
				color,
				labelColor: contrastText(color),
				path: single ? null : slicePath(start, end),
				labelX: single ? center : center + Math.cos(mid) * radius * 0.62,
				labelY: single ? center : center + Math.sin(mid) * radius * 0.62,
				showLabel: single || share >= 0.08
			};
		});
	});

	const summary = $derived.by(() => {
		if (slices.length === 0) return '';

		const parts = slices
			.map((slice) => `${slice.name} ${formatPercent(slice.amount, total)}`)
			.join(', ');

		return `Spending for ${active.label.toLowerCase()} totals ${formatMoney(total)}. ${parts}.`;
	});

	function point(angle: number, distance: number) {
		return [
			center + distance * Math.cos(angle),
			center + distance * Math.sin(angle)
		] as const;
	}

	function slicePath(start: number, end: number): string {
		const [x1, y1] = point(start, radius);
		const [x2, y2] = point(end, radius);
		const largeArc = end - start > Math.PI ? 1 : 0;

		return [
			`M ${center} ${center}`,
			`L ${x1.toFixed(2)} ${y1.toFixed(2)}`,
			`A ${radius} ${radius} 0 ${largeArc} 1 ${x2.toFixed(2)} ${y2.toFixed(2)}`,
			'Z'
		].join(' ');
	}

	function luminance(hex: string): number {
		const channels = (hex.slice(1).match(/../g) ?? []).map((value) => {
			const channel = Number.parseInt(value, 16) / 255;
			return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
		});

		return 0.2126 * channels[0] + 0.7152 * channels[1] + 0.0722 * channels[2];
	}

	function contrastText(hex: string): string {
		const background = luminance(hex);
		const white = 1.05 / (background + 0.05);
		const inkLuminance = luminance('#1E2A26');
		const ink = (background + 0.05) / (inkLuminance + 0.05);
		return white >= ink ? '#FFFFFF' : '#1E2A26';
	}
</script>

<section class="card pie-card" aria-labelledby="spending-title">
	<header class="card-head">
		<div>
			<h2 id="spending-title">Spending by category</h2>
			<p class="muted">{active.label}</p>
		</div>
		<Icon name="chart" size={18} />
	</header>

	<div class="segmented" role="group" aria-label="Spending period">
		{#each periods as option (option.id)}
			<button
				type="button"
				aria-pressed={period === option.id}
				onclick={() => (period = option.id)}
			>
				{option.label}
			</button>
		{/each}
	</div>

	{#if !dashboard}
		<div class="empty">
			<span class="empty-icon" aria-hidden="true"><Icon name="alert" size={20} /></span>
			<p>Spending breakdown is unavailable right now.</p>
		</div>
	{:else if slices.length === 0}
		<div class="empty">
			<span class="empty-icon" aria-hidden="true"><Icon name="leaf" size={20} /></span>
			<p>{active.empty}</p>
		</div>
	{:else}
		<div class="chart-wrap">
			<svg
				viewBox="0 0 200 200"
				role="img"
				aria-labelledby="spending-pie-title spending-pie-desc"
				class="pie"
			>
				<title id="spending-pie-title">Spending by category for {active.label}</title>
				<desc id="spending-pie-desc">{summary}</desc>

				{#if slices.length === 1}
					<circle cx={center} cy={center} r={radius} fill={slices[0].color}>
						<title>{slices[0].name}: {formatMoney(slices[0].amount)}</title>
					</circle>
				{:else}
					{#each slices as slice (slice.key)}
						<path
							d={slice.path ?? ''}
							fill={slice.color}
							stroke="var(--color-surface)"
							stroke-width="2"
							stroke-linejoin="round"
						>
							<title>{slice.name}: {formatMoney(slice.amount)} ({formatPercent(slice.amount, total)})</title>
						</path>
					{/each}
				{/if}

				{#each slices as slice (slice.key)}
					{#if slice.showLabel}
						<text
							x={slice.labelX}
							y={slice.labelY}
							text-anchor="middle"
							dominant-baseline="central"
							class="slice-label"
							fill={slice.labelColor}
						>
							{formatPercent(slice.amount, total)}
						</text>
					{/if}
				{/each}
			</svg>
		</div>

		<ul class="legend" aria-label="{active.label} spending by category">
			{#each slices as slice (slice.key)}
				<li>
					<span class="swatch" style:--swatch={slice.color} aria-hidden="true"></span>
					<span class="name">{slice.name}</span>
					<span class="share tabular">{formatPercent(slice.amount, total)}</span>
					<span class="amount tabular">{formatMoney(slice.amount)}</span>
				</li>
			{/each}
		</ul>

		<footer class="total">
			<span>Total out</span>
			<strong class="tabular">−{formatMoney(total)}</strong>
		</footer>
	{/if}
</section>

<style>
	.pie-card {
		display: grid;
		gap: var(--space-md);
	}

	.card-head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-sm);
		color: var(--color-muted-foreground);
	}

	.card-head h2 {
		font-family: var(--font-sans);
		font-size: 0.8rem;
		font-weight: 800;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--color-muted-foreground);
	}

	.card-head p {
		margin-top: 2px;
		font-size: 0.82rem;
	}

	.segmented {
		display: inline-flex;
		gap: 4px;
		padding: 4px;
		border-radius: var(--radius-pill);
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
		width: fit-content;
		max-width: 100%;
	}

	.segmented button {
		min-height: 44px;
		padding: 8px 14px;
		border: 0;
		border-radius: var(--radius-pill);
		background: transparent;
		color: var(--color-foreground-soft);
		font-size: 0.78rem;
		font-weight: 700;
		cursor: pointer;
		transition:
			background-color var(--duration-base) var(--ease-soft),
			color var(--duration-base) var(--ease-soft),
			box-shadow var(--duration-base) var(--ease-soft);
	}

	.segmented button:hover {
		color: var(--color-primary-strong);
	}

	.segmented button[aria-pressed='true'] {
		background: var(--color-surface);
		color: var(--color-primary-strong);
		box-shadow:
			-2px -2px 6px rgba(255, 255, 255, 0.9),
			3px 3px 8px rgba(46, 58, 52, 0.12);
	}

	.segmented button:focus-visible {
		outline: 3px solid var(--color-primary);
		outline-offset: 2px;
	}

	.chart-wrap {
		display: grid;
		place-items: center;
		padding: var(--space-sm);
		border-radius: var(--radius-md);
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
	}

	.pie {
		width: min(100%, 210px);
		height: auto;
		overflow: visible;
	}

	.slice-label {
		font-family: var(--font-sans);
		font-size: 12px;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
		pointer-events: none;
	}

	.legend {
		display: grid;
		gap: 8px;
	}

	.legend li {
		display: grid;
		grid-template-columns: 10px minmax(0, 1fr) auto auto;
		align-items: center;
		gap: 8px;
		font-size: 0.82rem;
	}

	.swatch {
		width: 10px;
		height: 10px;
		border-radius: 3px;
		background: var(--swatch);
		box-shadow: inset 0 0 0 1px rgba(30, 42, 38, 0.12);
	}

	.name {
		font-weight: 600;
		color: var(--color-foreground);
		text-transform: capitalize;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.share {
		font-size: 0.76rem;
		font-weight: 700;
		color: var(--color-muted-foreground);
	}

	.amount {
		font-size: 0.78rem;
		color: var(--color-foreground-soft);
		white-space: nowrap;
	}

	.total {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--space-sm);
		padding-top: 12px;
		border-top: 1px solid var(--color-border);
		font-size: 0.8rem;
		color: var(--color-foreground-soft);
	}

	.total strong {
		font-size: 0.95rem;
		color: var(--color-expense);
	}

	.empty {
		display: grid;
		gap: 10px;
		justify-items: start;
		padding: var(--space-md);
		border-radius: var(--radius-md);
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
	}

	.empty-icon {
		display: grid;
		place-items: center;
		width: 38px;
		height: 38px;
		border-radius: 10px;
		background: var(--color-primary-soft);
		color: var(--color-primary-strong);
	}

	.empty p {
		font-size: 0.86rem;
		color: var(--color-foreground-soft);
	}

	@media (max-width: 380px) {
		.segmented {
			width: 100%;
		}

		.segmented button {
			flex: 1;
			padding-inline: 6px;
		}
	}
</style>
