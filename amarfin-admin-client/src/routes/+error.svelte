<script lang="ts">
	import { page } from '$app/state';
	import Brand from '#lib/components/Brand.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import Seo from '#lib/components/Seo.svelte';

	const isNotFound = $derived(page.status === 404);
</script>

<Seo title={isNotFound ? 'Page not found' : 'Something went wrong'} />

<div class="error-page">
	<div class="container error-inner">
		<Brand href="/categories" />

		<div class="panel error-card">
			<span class="status" aria-hidden="true">{page.status}</span>
			<h1>{isNotFound ? 'That console page does not exist' : 'The console hit a snag'}</h1>
			<p>
				{isNotFound
					? 'Check the address, or head back to the category console to keep working.'
					: 'Nothing was changed. Reload the page or return to the category console.'}
			</p>
			<div class="actions">
				<a class="btn btn--primary" href="/categories">
					<Icon name="arrow-right" size={15} />
					Back to categories
				</a>
				<a class="btn btn--quiet" href="/">Console start</a>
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
		gap: 10px;
		text-align: center;
		max-width: 500px;
	}

	.status {
		display: inline-grid;
		place-items: center;
		min-width: 52px;
		height: 52px;
		padding-inline: 10px;
		border-radius: 14px;
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
		font-family: var(--font-display);
		font-size: 1.3rem;
		font-weight: 600;
		color: var(--color-primary-strong);
	}

	h1 {
		font-size: clamp(1.5rem, 1.2rem + 1.2vw, 2rem);
	}

	p {
		font-size: 0.9rem;
		color: var(--color-foreground-soft);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-sm);
		margin-top: var(--space-sm);
	}
</style>
