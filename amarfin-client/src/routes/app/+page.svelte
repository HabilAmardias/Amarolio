<script lang="ts">
	import { onMount } from 'svelte';
	import Seo from '#lib/components/Seo.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import AppHeader from '#lib/components/app/AppHeader.svelte';
	import SummaryCards from '#lib/components/app/SummaryCards.svelte';
	import CategoryPieChart from '#lib/components/app/CategoryPieChart.svelte';
	import RecentTransactions from '#lib/components/app/RecentTransactions.svelte';
	import { finance } from '#lib/stores/finance.svelte';

	const monthLabel = new Intl.DateTimeFormat('en-GB', {
		month: 'long',
		year: 'numeric'
	}).format(new Date());
	const phase = $derived(finance.phase);

	onMount(() => {
		finance.ensureLoaded();
	});
</script>

<Seo title="Your dashboard — Amarfin" description="Your private Amarfin workspace." noindex />

<AppHeader username={finance.user?.username ?? '…'} />

<main id="main" class="container workspace">
	<section class="page-head" aria-labelledby="page-title">
		<div>
			<p class="eyebrow">Your workspace</p>
			<h1 id="page-title">
				{#if finance.user}Good to see you, {finance.user.username}{:else}Your money, in view{/if}
			</h1>
			<p class="page-sub">{monthLabel}</p>
		</div>
	</section>

	{#if phase === 'loading' || phase === 'idle'}
		<div class="skeletons" aria-busy="true" aria-label="Loading your financial data">
			<div class="skeleton-row">
				<span class="skeleton skeleton-card"></span>
				<span class="skeleton skeleton-card"></span>
				<span class="skeleton skeleton-card"></span>
			</div>
			<span class="skeleton skeleton-list"></span>
			<span class="skeleton skeleton-list"></span>
		</div>
	{:else if phase === 'anonymous'}
		<div class="panel state-panel" role="status">
			<span class="state-icon" aria-hidden="true">
				<Icon name="loading" size={22} class="spin" />
			</span>
			<div>
				<h2>Taking you to Amarolio Account…</h2>
				<p>Sign in once and you will come straight back to this workspace.</p>
			</div>
			<a class="btn btn--primary" href="/login">Continue to sign in</a>
		</div>
	{:else if phase === 'error'}
		<div class="panel state-panel" role="alert">
			<span class="state-icon state-icon--danger" aria-hidden="true">
				<Icon name="alert" size={22} />
			</span>
			<div>
				<h2>We could not load your workspace</h2>
			</div>
			<button class="btn btn--primary" type="button" onclick={() => finance.load()}>
				<Icon name="refresh" size={16} />
				Try again
			</button>
		</div>
	{:else}
		<SummaryCards dashboard={finance.dashboard} onRetry={() => finance.loadDashboard()} />

		<div class="columns">
			<div class="column-main">
				<RecentTransactions transactions={finance.recentTransactions} />
			</div>

			<aside class="column-side" aria-label="Spending breakdown">
				<CategoryPieChart dashboard={finance.dashboard} />
			</aside>
		</div>
	{/if}
</main>

<style>
	.workspace {
		padding-block: var(--space-xl) var(--space-3xl);
		display: grid;
		gap: var(--space-lg);
	}

	.page-head {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: space-between;
		gap: var(--space-md);
	}

	.page-head h1 {
		margin-top: 4px;
		font-size: clamp(1.8rem, 1.3rem + 1.8vw, 2.6rem);
		overflow-wrap: anywhere;
	}

	.page-sub {
		margin-top: 6px;
		font-size: 0.86rem;
		color: var(--color-muted-foreground);
	}

	.columns {
		display: grid;
		grid-template-columns: minmax(0, 1.6fr) minmax(280px, 1fr);
		gap: var(--space-md);
		align-items: start;
	}

	.column-main,
	.column-side {
		display: grid;
		gap: var(--space-md);
	}

	.state-panel {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-md);
	}

	.state-panel h2 {
		font-size: 1.3rem;
	}

	.state-panel p {
		margin-top: 4px;
		font-size: 0.9rem;
		color: var(--color-foreground-soft);
		max-width: 52ch;
	}

	.state-icon {
		display: grid;
		place-items: center;
		width: 48px;
		height: 48px;
		flex: none;
		border-radius: 14px;
		background: var(--color-primary-soft);
		color: var(--color-primary-strong);
	}

	.state-icon--danger {
		background: #f6e8e4;
		color: var(--color-destructive);
	}

	.skeletons {
		display: grid;
		gap: var(--space-md);
	}

	.skeleton-row {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: var(--space-md);
	}

	.skeleton-card {
		height: 168px;
		border-radius: var(--radius-lg);
	}

	.skeleton-list {
		height: 220px;
		border-radius: var(--radius-lg);
	}

	@media (max-width: 1024px) {
		.columns {
			grid-template-columns: 1fr;
		}
	}

	@media (max-width: 720px) {
		.skeleton-row {
			grid-template-columns: 1fr;
		}
	}
</style>
