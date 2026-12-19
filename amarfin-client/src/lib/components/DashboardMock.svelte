<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import { formatMoney, formatPercent } from '#lib/utils/format';

	type Period = 'today' | 'week' | 'month';

	interface Example {
		label: string;
		income: number;
		expense: number;
		categories: { name: string; amount: number }[];
	}

	const examples: Record<Period, Example> = {
		today: {
			label: 'Today',
			income: 450000,
			expense: 165000,
			categories: [
				{ name: 'Food', amount: 95000 },
				{ name: 'Travel', amount: 40000 },
				{ name: 'Hobby', amount: 30000 }
			]
		},
		week: {
			label: 'This week',
			income: 2150000,
			expense: 1240000,
			categories: [
				{ name: 'Food', amount: 480000 },
				{ name: 'Travel', amount: 320000 },
				{ name: 'Shopping', amount: 260000 },
				{ name: 'Hobby', amount: 180000 }
			]
		},
		month: {
			label: 'This month',
			income: 8240000,
			expense: 5180000,
			categories: [
				{ name: 'Food', amount: 1450000 },
				{ name: 'Bills', amount: 1000000 },
				{ name: 'Travel', amount: 980000 },
				{ name: 'Shopping', amount: 760000 },
				{ name: 'Entertainment', amount: 470000 },
				{ name: 'Hobby', amount: 520000 }
			]
		}
	};

	const order: Period[] = ['today', 'week', 'month'];

	const recent = [
		{ name: 'Monthly wage', category: 'Wage', amount: 8000000 },
		{ name: 'Weekly groceries', category: 'Food', amount: -245000 },
		{ name: 'Train pass', category: 'Travel', amount: -180000 },
		{ name: 'Lunch with the team', category: 'Food', amount: -85000 },
		{ name: 'Electricity bill', category: 'Bills', amount: -310000 },
		{ name: 'New shoes', category: 'Shopping', amount: -260000 },
		{ name: 'Freelance retainer', category: 'Wage', amount: 240000 },
		{ name: 'Cinema night', category: 'Entertainment', amount: -120000 },
		{ name: 'Pharmacy', category: 'Health', amount: -95000 },
		{ name: 'Coffee beans', category: 'Food', amount: -65000 }
	];

	const palette = ['#2F6F5E', '#A8532F', '#C28B5E', '#4F7C8A', '#8A6D5A', '#8A8F87'];
	const center = 60;
	const radius = 50;

	let period = $state<Period>('month');
	const view = $derived(examples[period]);
	const summary = $derived(
		order.map((key) => ({
			key,
			...examples[key],
			net: examples[key].income - examples[key].expense
		}))
	);
	const totalOut = $derived(view.categories.reduce((sum, category) => sum + category.amount, 0));

	const categories = $derived.by(() => {
		const sorted = [...view.categories].sort((a, b) => b.amount - a.amount);
		const top = sorted.slice(0, 5);
		const rest = sorted.slice(5);

		if (rest.length > 0) {
			top.push({
				name: 'Other',
				amount: rest.reduce((sum, category) => sum + category.amount, 0)
			});
		}

		return top;
	});

	const slices = $derived.by(() => {
		let angle = -Math.PI / 2;

		return categories.map((category, index) => {
			const share = totalOut > 0 ? category.amount / totalOut : 0;
			const sweep = share * Math.PI * 2;
			const start = angle;
			const end = start + sweep;
			const color = category.name === 'Other' ? '#8A8F87' : palette[index] ?? palette[5];

			angle = end;

			return {
				...category,
				share,
				color,
				path: slicePath(start, end)
			};
		});
	});

	function point(angle: number, distance: number) {
		return [center + distance * Math.cos(angle), center + distance * Math.sin(angle)] as const;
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
</script>

<figure class="mock" aria-label="Example Amarfin dashboard">
	<figcaption class="sr-only">
		Example dashboard preview with Today, This week and This month totals, a category pie
		that switches between those periods, and the latest 10 transactions. Figures are
		illustrative and not a live account.
	</figcaption>

	<div class="mock-head">
		<div class="mock-title">
			<span class="dot" aria-hidden="true"></span>
			<span>Dashboard</span>
			<span class="example">Example data</span>
		</div>
	</div>

	<div class="summary-grid">
		{#each summary as item (item.key)}
			<div class="summary">
				<span class="summary-label">{item.label}</span>
				<span class="net-label">Net</span>
				<strong class={['net tabular', item.net < 0 && 'negative']}>
					{item.net >= 0 ? '+' : '−'}{formatMoney(item.net)}
				</strong>
				<div class="split">
					<span>In <b class="income">+{formatMoney(item.income)}</b></span>
					<span>Out <b class="expense">−{formatMoney(item.expense)}</b></span>
				</div>
			</div>
		{/each}
	</div>

	<div class="mock-body">
		<div class="panel recent-panel">
			<div class="panel-head">
				<div>
					<h3>Recent transactions</h3>
					<span class="panel-sub">Latest 10</span>
				</div>
				<Icon name="clock" size={18} />
			</div>
			<ul class="recent">
				{#each recent as item (item.name)}
					<li>
						<span class="recent-icon" aria-hidden="true">
							<Icon name={item.amount > 0 ? 'wallet' : 'tags'} size={14} />
						</span>
						<span class="recent-copy">
							<span class="recent-name">{item.name}</span>
							<span class="recent-cat">{item.category}</span>
						</span>
						<span class={['recent-amount tabular', item.amount > 0 && 'income']}>
							{item.amount > 0 ? '+' : '−'}{formatMoney(item.amount)}
						</span>
					</li>
				{/each}
			</ul>
			<p class="recent-note">Read-only on the dashboard. The full ledger is on Transactions.</p>
		</div>

		<div class="panel pie-panel">
			<div class="panel-head">
				<h3>Spending by category</h3>
				<Icon name="chart" size={18} />
			</div>

			<div class="segmented" role="group" aria-label="Preview spending period">
				{#each order as option (option)}
					<button
						type="button"
						class="segment"
						aria-pressed={period === option}
						onclick={() => (period = option)}
					>
						{examples[option].label}
					</button>
				{/each}
			</div>

			<svg
				class="pie"
				viewBox="0 0 120 120"
				role="img"
				aria-label="Example spending by category for {view.label}"
			>
				{#each slices as slice (slice.name)}
					<path
						d={slice.path}
						fill={slice.color}
						stroke="var(--color-surface)"
						stroke-width="1.5"
					>
						<title>{slice.name}: {formatMoney(slice.amount)} ({formatPercent(slice.amount, totalOut)})</title>
					</path>
				{/each}
			</svg>

			<ul class="legend" aria-label="Example category shares">
				{#each slices as slice (slice.name)}
					<li>
						<span class="swatch" style:--swatch={slice.color} aria-hidden="true"></span>
						<span class="legend-name">{slice.name}</span>
						<span class="share tabular">{formatPercent(slice.amount, totalOut)}</span>
						<span class="legend-amount tabular">{formatMoney(slice.amount)}</span>
					</li>
				{/each}
			</ul>

			<p class="total">
				<span>Total out</span>
				<strong class="tabular">−{formatMoney(totalOut)}</strong>
			</p>
		</div>
	</div>
</figure>

<style>
	.mock {
		margin: 0;
		display: grid;
		gap: 14px;
		padding: clamp(16px, 2vw, 22px);
		background: var(--color-surface);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-xl);
		box-shadow:
			-10px -10px 28px rgba(255, 255, 255, 0.9),
			14px 16px 40px rgba(46, 58, 52, 0.14);
	}

	.mock-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-md);
	}

	.mock-title {
		display: flex;
		align-items: center;
		gap: 10px;
		font-weight: 700;
		color: var(--color-foreground-soft);
	}

	.dot {
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: var(--color-primary);
		box-shadow: 0 0 0 4px var(--color-primary-soft);
	}

	.example {
		font-size: 0.7rem;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-muted-foreground);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-pill);
		padding: 2px 8px;
	}

	.summary-grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 8px;
	}

	.summary {
		display: grid;
		gap: 2px;
		padding: 10px 12px;
		background: var(--color-background);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-md);
	}

	.summary-label {
		font-family: var(--font-sans);
		font-size: 0.62rem;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-muted-foreground);
	}

	.net-label {
		font-size: 0.65rem;
		font-weight: 600;
		color: var(--color-muted-foreground);
	}

	.net {
		font-family: var(--font-sans);
		font-size: clamp(0.74rem, 0.65rem + 0.3vw, 0.92rem);
		font-weight: 700;
		color: var(--color-income);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.net.negative {
		color: var(--color-expense);
	}

	.split {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: 2px 8px;
		font-size: 0.62rem;
		color: var(--color-muted-foreground);
	}

	.split b {
		font-weight: 700;
		white-space: nowrap;
	}

	.split .income {
		color: var(--color-income);
	}

	.split .expense {
		color: var(--color-expense);
	}

	.mock-body {
		display: grid;
		grid-template-columns: 1.15fr 1fr;
		gap: 10px;
		align-items: start;
	}

	.panel {
		padding: 12px;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
		box-shadow: var(--shadow-raised);
	}

	.panel-head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 8px;
		margin-bottom: 8px;
		color: var(--color-muted-foreground);
	}

	.panel-head h3 {
		font-family: var(--font-sans);
		font-size: 0.68rem;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-muted-foreground);
	}

	.panel-sub {
		font-size: 0.64rem;
		color: var(--color-muted-foreground);
	}

	.recent {
		display: grid;
		gap: 5px;
	}

	.recent li {
		display: flex;
		align-items: center;
		gap: 7px;
		min-width: 0;
	}

	.recent-icon {
		display: grid;
		place-items: center;
		width: 24px;
		height: 24px;
		flex: none;
		border-radius: 7px;
		background: var(--color-primary-soft);
		color: var(--color-primary-strong);
	}

	.recent-copy {
		display: grid;
		min-width: 0;
	}

	.recent-name {
		font-size: 0.72rem;
		font-weight: 600;
		line-height: 1.2;
		overflow-wrap: anywhere;
	}

	.recent-cat {
		font-size: 0.64rem;
		color: var(--color-muted-foreground);
	}

	.recent-amount {
		margin-left: auto;
		font-size: 0.68rem;
		font-weight: 700;
		color: var(--color-expense);
		white-space: nowrap;
	}

	.recent-amount.income {
		color: var(--color-income);
	}

	.recent-note {
		margin-top: 8px;
		padding-top: 8px;
		border-top: 1px solid var(--color-border);
		font-size: 0.64rem;
		line-height: 1.35;
		color: var(--color-muted-foreground);
	}

	.segmented {
		display: inline-flex;
		gap: 2px;
		padding: 2px;
		border-radius: var(--radius-pill);
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
		width: 100%;
	}

	.segment {
		min-height: 30px;
		flex: 1;
		padding: 4px 5px;
		border: 0;
		border-radius: var(--radius-pill);
		background: transparent;
		color: var(--color-foreground-soft);
		font-size: 0.66rem;
		font-weight: 700;
		cursor: pointer;
		transition:
			background-color var(--duration-base) var(--ease-soft),
			color var(--duration-base) var(--ease-soft),
			box-shadow var(--duration-base) var(--ease-soft);
	}

	.segment:hover {
		color: var(--color-primary-strong);
	}

	.segment[aria-pressed='true'] {
		background: var(--color-surface);
		color: var(--color-primary-strong);
		box-shadow:
			-2px -2px 6px rgba(255, 255, 255, 0.9),
			2px 2px 6px rgba(46, 58, 52, 0.12);
	}

	.segment:focus-visible {
		outline: 3px solid var(--color-primary);
		outline-offset: 2px;
	}

	.pie {
		display: block;
		width: min(100%, 138px);
		height: auto;
		margin: 10px auto 8px;
	}

	.legend {
		display: grid;
		gap: 5px;
	}

	.legend li {
		display: grid;
		grid-template-columns: 8px minmax(0, 1fr) auto auto;
		align-items: center;
		gap: 5px;
		font-size: 0.66rem;
	}

	.swatch {
		width: 8px;
		height: 8px;
		border-radius: 2px;
		background: var(--swatch);
	}

	.legend-name {
		font-weight: 600;
		color: var(--color-foreground-soft);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.share {
		font-size: 0.62rem;
		font-weight: 700;
		color: var(--color-muted-foreground);
	}

	.legend-amount {
		font-size: 0.64rem;
		color: var(--color-foreground-soft);
		white-space: nowrap;
	}

	.total {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 6px;
		margin-top: 8px;
		padding-top: 8px;
		border-top: 1px solid var(--color-border);
		font-size: 0.64rem;
		color: var(--color-foreground-soft);
	}

	.total strong {
		font-size: 0.72rem;
		color: var(--color-expense);
		white-space: nowrap;
	}

	@media (max-width: 720px) {
		.mock-body {
			grid-template-columns: 1fr;
		}
	}

	@media (max-width: 520px) {
		.summary-grid {
			grid-template-columns: 1fr;
		}
	}
</style>
