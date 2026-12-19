<script lang="ts">
	import DashboardMock from '#lib/components/DashboardMock.svelte';
	import FeatureCard from '#lib/components/FeatureCard.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import { site } from '#lib/config/site';
	import { formatMoney } from '#lib/utils/format';

	const trust = [
		{ icon: 'shield', label: 'One Amarolio sign-in' },
		{ icon: 'leaf', label: 'Calm by design' },
		{ icon: 'clock', label: 'Timezone-true totals' },
		{ icon: 'globe', label: 'Any device, no install' }
	] as const;

	const features = [
		{
			icon: 'dashboard',
			title: 'A calmer dashboard',
			body: 'Today, this week and this month totals, a category pie and your latest 10 transactions — without the clutter.'
		},
		{
			icon: 'chart',
			title: 'Spending, shaped like a pie',
			body: 'A true pie chart splits spending by category. Switch between Today, This week and This month to see what shaped the period.'
		},
		{
			icon: 'plus',
			title: 'Add and edit in dialogs',
			body: 'Open Transactions to record income or an expense. Edit any entry the same way; every change updates the dashboard totals.'
		},
		{
			icon: 'tags',
			title: 'Categories, curated for you',
			body: 'Choose from the categories your Amarfin administrator maintains, or leave a transaction uncategorized if you prefer.'
		},
		{
			icon: 'clock',
			title: 'Browse at your own pace',
			body: 'Page through the full ledger 5, 10, 15 or 25 rows at a time. Delete asks for confirmation before anything is removed.'
		},
		{
			icon: 'shield',
			title: 'Secure by default',
			body: 'Sign in through Amarolio Account. Short-lived access tokens refresh quietly in the background.'
		}
	] as const;

	const steps = [
		{
			title: 'Sign in with Amarolio',
			body: 'One account for every Amarolio service. You are handed to auth.amarolio.id and returned here with a secure session.'
		},
		{
			title: 'Open Transactions',
			body: 'Use Add transaction to pick income or expense, enter the amount, choose a category and add a brief note. It opens in a dialog and closes when saved.'
		},
		{
			title: 'Read the month',
			body: 'The dashboard gathers today, this week and this month totals, a period-switchable category pie and your latest 10 transactions.'
		}
	] as const;

	const ledgerPreview = [
		{ name: 'Weekly groceries', category: 'Food', amount: -245000 },
		{ name: 'Monthly wage', category: 'Wage', amount: 8000000 },
		{ name: 'Train pass', category: 'Travel', amount: -180000 },
		{ name: 'Lunch with the team', category: 'Food', amount: -85000 }
	] as const;

	const faqs = [
		{
			question: 'Is Amarfin free?',
			answer:
				'Yes. Amarfin is part of the Amarolio family and is included with your Amarolio account — no card, no trial countdown.'
		},
		{
			question: 'Do I need to install an app?',
			answer:
				'No. Amarfin is a web app that works in any modern browser on desktop, tablet and phone. Sign in and your data is there.'
		},
		{
			question: 'How does signing in work?',
			answer:
				'You are redirected to Amarolio Account at auth.amarolio.id, sign in there, and are returned to Amarfin with a secure session. Amarfin never sees your password.'
		},
		{
			question: 'Can I fix a mistake?',
			answer:
				'Yes. Open Transactions and edit or delete any entry. Editing opens the same dialog as adding, pre-filled with the existing values; deleting asks for confirmation. Categories themselves are managed by an Amarfin administrator.'
		},
		{
			question: 'Does it follow my timezone?',
			answer:
				'Daily and weekly totals are calculated in the IANA timezone your browser reports, so a late-night coffee counts on the right day.'
		},
		{
			question: 'Where does my data live?',
			answer:
				'In your Amarolio account, behind authenticated API requests. No ads, no data resale, and no third-party trackers on this page.'
		}
	] as const;

	const jsonLd = [
		{
			'@context': 'https://schema.org',
			'@type': 'WebApplication',
			name: site.name,
			url: site.url,
			applicationCategory: 'FinanceApplication',
			operatingSystem: 'Any',
			description: site.description,
			inLanguage: 'en',
			isAccessibleForFree: true,
			offers: {
				'@type': 'Offer',
				price: '0',
				priceCurrency: 'IDR'
			},
			publisher: {
				'@type': 'Organization',
				name: 'Amarolio',
				url: 'https://amarolio.id'
			},
			featureList: features.map((feature) => feature.title)
		},
		{
			'@context': 'https://schema.org',
			'@type': 'FAQPage',
			mainEntity: faqs.map((faq) => ({
				'@type': 'Question',
				name: faq.question,
				acceptedAnswer: {
					'@type': 'Answer',
					text: faq.answer
				}
			}))
		},
		{
			'@context': 'https://schema.org',
			'@type': 'WebSite',
			name: site.name,
			url: site.url,
			inLanguage: 'en'
		}
	];
</script>

<Seo
	title={site.title}
	description={site.description}
	jsonLd={jsonLd}
	type="website"
/>

<section class="hero" aria-labelledby="hero-title">
	<div class="container hero-grid">
		<div class="hero-copy">
			<p class="eyebrow reveal">
				<span class="eyebrow-dot" aria-hidden="true"></span>
				Personal finance, softly
			</p>

			<h1 id="hero-title" class="reveal" style:--reveal-delay="60ms">
				Your money, <em>calmly</em> in view.
			</h1>

			<p class="lead reveal" style:--reveal-delay="120ms">
				Amarfin turns everyday income and spending into a quiet, clear picture — daily, weekly
				and monthly totals, a category pie by period and your latest 10 transactions.
			</p>

			<div class="hero-actions reveal" style:--reveal-delay="180ms">
				<a class="btn btn--primary btn--giant" href="/app">
					Start tracking
					<Icon name="arrow-right" size={18} />
				</a>
				<a class="btn btn--quiet btn--giant" href="#how-it-works">See how it works</a>
			</div>

			<ul class="hero-points reveal" style:--reveal-delay="240ms">
				<li><Icon name="check" size={16} /> Included with your Amarolio account</li>
				<li><Icon name="check" size={16} /> No spreadsheets, no clutter</li>
				<li><Icon name="check" size={16} /> Add, edit and delete from Transactions</li>
			</ul>
		</div>

		<div class="hero-visual reveal" style:--reveal-delay="160ms">
			<DashboardMock />
			<p class="hero-caption">
				<Icon name="info" size={15} />
				Example figures. Your dashboard fills with your own transactions.
			</p>
		</div>
	</div>

	<div class="container">
		<ul class="trust" aria-label="What you can expect">
			{#each trust as item (item.label)}
				<li>
					<span class="trust-icon" aria-hidden="true">
						<Icon name={item.icon} size={18} />
					</span>
					{item.label}
				</li>
			{/each}
		</ul>
	</div>
</section>

<section class="section" id="features" aria-labelledby="features-title">
	<div class="container">
		<div class="section-head">
			<p class="eyebrow">Features</p>
			<h2 id="features-title">Everything you need to keep the month legible</h2>
			<p class="lead">
				No dashboards to configure, no charts that need a tutorial. Six focused pieces that
				together make the month readable.
			</p>
		</div>

		<div class="feature-grid">
			{#each features as feature (feature.title)}
				<FeatureCard
					icon={feature.icon}
					title={feature.title}
					body={feature.body}
					tint={feature.icon === 'chart' || feature.icon === 'plus' ? 'clay' : 'sage'}
				/>
			{/each}
		</div>
	</div>
</section>

<section class="section section--deep" id="how-it-works" aria-labelledby="how-title">
	<div class="container">
		<div class="section-head">
			<p class="eyebrow">How it works</p>
			<h2 id="how-title">Three small steps, then it is a habit</h2>
			<p class="lead">
				Amarfin is deliberately short. The value is in returning to it, not in learning it.
			</p>
		</div>

		<ol class="steps">
			{#each steps as step, index (step.title)}
				<li class="step">
					<span class="step-number" aria-hidden="true">{String(index + 1).padStart(2, '0')}</span>
					<h3>{step.title}</h3>
					<p>{step.body}</p>
				</li>
			{/each}
		</ol>
	</div>
</section>

<section class="section" id="insights" aria-labelledby="insights-title">
	<div class="container insight-grid">
		<div class="insight-copy">
			<p class="eyebrow">Insights</p>
			<h2 id="insights-title">A month you can read at a glance</h2>
			<p class="lead">
				The dashboard gives you the glance; the Transactions page gives you the controls.
			</p>

			<ul class="insight-list">
				<li>
					<Icon name="check" size={18} />
					<span>Period totals for today, this week and this month, kept in your timezone.</span>
				</li>
				<li>
					<Icon name="check" size={18} />
					<span>A pie chart for the top five categories plus Other, switchable across the three periods.</span>
				</li>
				<li>
					<Icon name="check" size={18} />
					<span>The latest 10 transactions stay on the dashboard; the full ledger is paginated by 5, 10, 15 or 25 rows, with edit and delete dialogs.</span>
				</li>
			</ul>

			<p class="insight-net">
				<span>Example month net</span>
				<strong class="tabular">{formatMoney(3060000)}</strong>
			</p>
		</div>

		<div class="card ledger">
			<header class="ledger-head">
				<div>
					<h3>Transactions, page by page</h3>
					<span class="ledger-sub">The full ledger beyond the dashboard</span>
				</div>
				<span class="badge badge--neutral">Illustrative</span>
			</header>

			<div class="ledger-toolbar">
				<div class="ledger-size">
					<span class="ledger-label">Rows per page</span>
					<span class="ledger-select">10 <Icon name="chevron" size={14} /></span>
				</div>
				<div class="ledger-pager">
					<span>Previous</span>
					<span class="ledger-page">Page 1</span>
					<span>Next</span>
				</div>
			</div>

			<ul class="ledger-list">
				{#each ledgerPreview as entry (entry.name)}
					<li class="ledger-row">
						<span class="ledger-main">
							<span class="ledger-name">{entry.name}</span>
							<span class="ledger-cat">{entry.category}</span>
						</span>
						<span class={['ledger-amount tabular', entry.amount > 0 && 'income']}>
							{entry.amount > 0 ? '+' : '−'}{formatMoney(entry.amount)}
						</span>
						<span class="ledger-actions" aria-hidden="true">
							<span class="ledger-icon"><Icon name="pencil" size={13} /></span>
							<span class="ledger-icon"><Icon name="trash" size={13} /></span>
						</span>
					</li>
				{/each}
			</ul>

			<p class="ledger-note">
				Add and edit open dialogs. Delete asks for confirmation first.
			</p>
		</div>
	</div>
</section>

<section class="section section--tight" id="faq" aria-labelledby="faq-title">
	<div class="container faq-grid">
		<div class="faq-intro">
			<p class="eyebrow">FAQ</p>
			<h2 id="faq-title">Small questions, answered plainly</h2>
			<p class="lead">
				Still curious? Write to
				<a href="mailto:{site.email}">{site.email}</a> and a human will reply.
			</p>
		</div>

		<div class="faq-list">
			{#each faqs as faq (faq.question)}
				<details>
					<summary>
						<span>{faq.question}</span>
						<Icon name="chevron" size={18} />
					</summary>
					<p>{faq.answer}</p>
				</details>
			{/each}
		</div>
	</div>
</section>

<section class="section" aria-labelledby="cta-title">
	<div class="container">
		<div class="cta">
			<div>
				<p class="eyebrow">Begin</p>
				<h2 id="cta-title">Give the month a calmer shape</h2>
				<p class="lead">
					Start with a single transaction. The picture builds itself from there.
				</p>
			</div>
			<div class="cta-actions">
				<a class="btn btn--primary btn--giant" href="/app">
					Start tracking
					<Icon name="arrow-right" size={18} />
				</a>
				<a class="btn btn--quiet btn--giant" href="/login">I already have an account</a>
			</div>
		</div>
	</div>
</section>

<style>
	.hero {
		padding-block: clamp(40px, 6vw, 88px) var(--space-2xl);
	}

	.hero-grid {
		display: grid;
		grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.18fr);
		gap: clamp(32px, 5vw, 64px);
		align-items: center;
	}

	.hero-copy {
		display: grid;
		gap: var(--space-md);
		justify-items: start;
	}

	.eyebrow-dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--color-primary);
		box-shadow: 0 0 0 4px var(--color-primary-soft);
	}

	h1 {
		max-width: 15ch;
	}

	h1 em {
		font-style: italic;
		color: var(--color-primary);
	}

	.hero-actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-sm);
		margin-top: var(--space-sm);
	}

	.hero-points {
		display: grid;
		gap: 8px;
		margin-top: var(--space-sm);
		color: var(--color-foreground-soft);
		font-size: 0.92rem;
	}

	.hero-points li {
		display: flex;
		align-items: center;
		gap: 10px;
	}

	.hero-points :global(svg) {
		color: var(--color-primary);
		flex: none;
	}

	.hero-visual {
		display: grid;
		gap: 12px;
		min-width: 0;
	}

	.hero-caption {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		font-size: 0.78rem;
		color: var(--color-muted-foreground);
		text-align: center;
	}

	.trust {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: var(--space-md);
		margin-top: var(--space-2xl);
		padding: var(--space-md) var(--space-lg);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-xl);
		background: var(--color-surface);
		box-shadow: var(--shadow-raised);
	}

	.trust li {
		display: flex;
		align-items: center;
		gap: 10px;
		font-size: 0.86rem;
		font-weight: 600;
		color: var(--color-foreground-soft);
	}

	.trust-icon {
		display: grid;
		place-items: center;
		width: 32px;
		height: 32px;
		flex: none;
		border-radius: 10px;
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
		color: var(--color-primary-strong);
	}

	.section-head {
		display: grid;
		gap: var(--space-sm);
		max-width: 720px;
		margin-bottom: var(--space-2xl);
	}

	.feature-grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-md);
	}

	.steps {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-md);
		counter-reset: step;
	}

	.step {
		position: relative;
		display: grid;
		gap: 10px;
		padding: var(--space-lg);
		background: var(--color-surface);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-lg);
		box-shadow: var(--shadow-raised);
	}

	.step-number {
		display: inline-grid;
		place-items: center;
		width: 44px;
		height: 44px;
		border-radius: 50%;
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
		color: var(--color-primary-strong);
		font-family: var(--font-display);
		font-size: 1.05rem;
		font-weight: 600;
	}

	.step p {
		color: var(--color-foreground-soft);
		font-size: 0.95rem;
	}

	.insight-grid {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		gap: clamp(32px, 5vw, 72px);
		align-items: center;
	}

	.insight-copy {
		display: grid;
		gap: var(--space-md);
		justify-items: start;
	}

	.insight-list {
		display: grid;
		gap: 10px;
		margin-top: var(--space-sm);
		color: var(--color-foreground-soft);
	}

	.insight-list li {
		display: grid;
		grid-template-columns: 20px 1fr;
		gap: 10px;
		align-items: start;
		font-size: 0.95rem;
	}

	.insight-list :global(svg) {
		margin-top: 3px;
		color: var(--color-primary);
	}

	.insight-net {
		display: flex;
		align-items: baseline;
		gap: 12px;
		margin-top: var(--space-sm);
		padding: 12px 18px;
		border-radius: var(--radius-md);
		background: var(--color-surface);
		border: 1px solid var(--color-border);
		box-shadow: var(--shadow-raised);
		font-size: 0.9rem;
		color: var(--color-foreground-soft);
	}

	.insight-net strong {
		font-size: 1.2rem;
		color: var(--color-income);
	}

	.ledger {
		display: grid;
		gap: var(--space-md);
	}

	.ledger-head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-sm);
	}

	.ledger-head h3 {
		font-size: 1.1rem;
	}

	.ledger-sub {
		display: block;
		margin-top: 2px;
		font-size: 0.8rem;
		color: var(--color-muted-foreground);
	}

	.ledger-toolbar {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: space-between;
		gap: var(--space-sm);
		padding: 10px 12px;
		border-radius: var(--radius-md);
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
	}

	.ledger-size {
		display: grid;
		gap: 4px;
	}

	.ledger-label {
		font-size: 0.65rem;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-muted-foreground);
	}

	.ledger-select {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font-size: 0.8rem;
		font-weight: 700;
		color: var(--color-foreground);
	}

	.ledger-pager {
		display: flex;
		align-items: center;
		gap: 10px;
		font-size: 0.72rem;
		font-weight: 600;
		color: var(--color-foreground-soft);
	}

	.ledger-page {
		color: var(--color-muted-foreground);
	}

	.ledger-list {
		display: grid;
		gap: 6px;
	}

	.ledger-row {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto auto;
		align-items: center;
		gap: 10px;
		padding: 9px 10px;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
	}

	.ledger-main {
		display: grid;
		min-width: 0;
	}

	.ledger-name {
		font-size: 0.8rem;
		font-weight: 600;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.ledger-cat {
		font-size: 0.68rem;
		color: var(--color-muted-foreground);
		text-transform: capitalize;
	}

	.ledger-amount {
		font-size: 0.78rem;
		font-weight: 700;
		color: var(--color-expense);
		white-space: nowrap;
	}

	.ledger-amount.income {
		color: var(--color-income);
	}

	.ledger-actions {
		display: flex;
		gap: 4px;
	}

	.ledger-icon {
		display: grid;
		place-items: center;
		width: 28px;
		height: 28px;
		border: 1px solid var(--color-border);
		border-radius: 7px;
		background: var(--color-background);
		color: var(--color-foreground-soft);
	}

	.ledger-note {
		font-size: 0.78rem;
		color: var(--color-muted-foreground);
	}

	.faq-grid {
		display: grid;
		grid-template-columns: minmax(0, 0.8fr) minmax(0, 1.2fr);
		gap: clamp(24px, 5vw, 64px);
		align-items: start;
	}

	.faq-intro {
		display: grid;
		gap: var(--space-sm);
		position: sticky;
		top: calc(var(--header-height) + 24px);
	}

	.faq-list {
		display: grid;
		gap: 10px;
	}

	details {
		background: var(--color-surface);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-md);
		box-shadow: var(--shadow-raised);
		transition: box-shadow var(--duration-base) var(--ease-soft);
	}

	details[open] {
		box-shadow: var(--shadow-raised-hover);
	}

	summary {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-sm);
		min-height: 56px;
		padding: 14px 18px;
		cursor: pointer;
		font-weight: 700;
		color: var(--color-foreground);
		list-style: none;
		border-radius: var(--radius-md);
	}

	summary::-webkit-details-marker {
		display: none;
	}

	summary:focus-visible {
		outline: 3px solid var(--color-primary);
		outline-offset: 2px;
	}

	summary :global(svg) {
		flex: none;
		color: var(--color-muted-foreground);
		transition: transform var(--duration-base) var(--ease-soft);
	}

	details[open] summary :global(svg) {
		transform: rotate(180deg);
	}

	details p {
		padding: 0 18px 18px;
		color: var(--color-foreground-soft);
		font-size: 0.93rem;
		max-width: 60ch;
	}

	.cta {
		display: grid;
		grid-template-columns: minmax(0, 1.2fr) auto;
		align-items: center;
		gap: var(--space-xl);
		padding: clamp(24px, 4vw, 48px);
		background: var(--color-surface);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-xl);
		box-shadow:
			-8px -8px 24px rgba(255, 255, 255, 0.9),
			12px 14px 36px rgba(46, 58, 52, 0.12);
	}

	.cta h2 {
		margin-top: var(--space-xs);
	}

	.cta-actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-sm);
	}

	@media (max-width: 1024px) {
		.feature-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}

		.hero-grid {
			grid-template-columns: 1fr;
		}

		.hero-visual {
			max-width: 640px;
		}

		.insight-grid {
			grid-template-columns: 1fr;
		}

		.faq-grid {
			grid-template-columns: 1fr;
		}

		.faq-intro {
			position: static;
		}
	}

	@media (max-width: 860px) {
		.steps {
			grid-template-columns: 1fr;
		}

		.trust {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}

		.cta {
			grid-template-columns: 1fr;
		}
	}

	@media (max-width: 620px) {
		.feature-grid {
			grid-template-columns: 1fr;
		}

		.trust {
			grid-template-columns: 1fr;
			gap: 10px;
		}
	}
</style>
