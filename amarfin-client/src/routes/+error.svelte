<script lang="ts">
	import { page } from '$app/state';
	import Brand from '#lib/components/Brand.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import Seo from '#lib/components/Seo.svelte';

	const isNotFound = $derived(page.status === 404);
</script>

<Seo
	title={isNotFound ? 'Page not found — Amarfin' : 'Something went wrong — Amarfin'}
	description="An Amarfin page could not be loaded."
	noindex
/>

<div class="error-page">
	<div class="container error-inner">
		<Brand />

		<div class="panel error-card">
			<span class="status" aria-hidden="true">{page.status}</span>
			<h1>{isNotFound ? 'This page has drifted away' : 'Something went sideways'}</h1>
			<p>
				{isNotFound
					? 'The page you asked for does not exist. The dashboard is still right where you left it.'
					: 'A temporary problem stopped this page from loading. Trying again usually helps.'}
			</p>
			<div class="actions">
				<a class="btn btn--primary" href="/">
					<Icon name="arrow-right" size={16} />
					Back to Amarfin
				</a>
				<a class="btn btn--quiet" href="/app">Open dashboard</a>
			</div>
		</div>
	</div>
</div>

<style>
	.error-page {
		display: grid;
		place-items: center;
		min-height: 100vh;
		padding-block: var(--space-2xl);
	}

	.error-inner {
		display: grid;
		justify-items: center;
		gap: var(--space-lg);
	}

	.error-card {
		display: grid;
		justify-items: center;
		gap: var(--space-sm);
		text-align: center;
		max-width: 520px;
	}

	.status {
		display: inline-grid;
		place-items: center;
		min-width: 56px;
		height: 56px;
		padding-inline: 12px;
		border-radius: 16px;
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
		font-family: var(--font-display);
		font-size: 1.4rem;
		font-weight: 600;
		color: var(--color-primary-strong);
	}

	h1 {
		font-size: clamp(1.6rem, 1.2rem + 1.4vw, 2.2rem);
	}

	p {
		color: var(--color-foreground-soft);
		font-size: 0.95rem;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-sm);
		margin-top: var(--space-sm);
	}
</style>
