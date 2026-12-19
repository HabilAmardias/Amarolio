<script lang="ts">
	import { page } from '$app/state';
	import Seo from '#lib/components/Seo.svelte';
	import Icon from '#lib/components/Icon.svelte';

	const isNotFound = $derived(page.status === 404);
</script>

<Seo
	title={isNotFound ? 'Page not found · Amarolio' : 'Something went wrong · Amarolio'}
	description="That page could not be loaded. Return to Amarolio to continue exploring."
	noindex
/>

<section class="error-section" aria-labelledby="error-title">
	<div class="container error-inner">
		<p class="error-code" aria-hidden="true">{page.status}</p>
		<p class="eyebrow">Error / {page.status}</p>
		<h1 id="error-title">
			{isNotFound ? 'This page is not here.' : 'Something went wrong at our end.'}
		</h1>
		<p class="error-copy">
			{isNotFound
				? 'The address may have changed, or it may never have existed. The rest of the site is still in its place.'
				: 'The page did not load. A quick retry is usually the right next step.'}
		</p>
		<div class="error-actions">
			<a class="btn btn--primary" href="/">
				<Icon name="arrow-left" size={17} />
				Back to home
			</a>
			<a class="btn btn--ghost" href="/projects">Browse projects</a>
		</div>
	</div>
</section>

<style>
	.error-section {
		display: grid;
		place-items: center;
		min-height: min(65vh, 640px);
		padding-block: clamp(3rem, 8vw, 7rem);
	}

	.error-inner {
		display: grid;
		justify-items: start;
		gap: 1rem;
		max-width: 760px;
	}

	.error-code {
		color: var(--mint);
		font-family: var(--font-display);
		font-size: clamp(6rem, 16vw, 12rem);
		font-style: italic;
		font-weight: 300;
		letter-spacing: -0.06em;
		line-height: 0.7;
		opacity: 0.5;
	}

	h1 {
		font-family: var(--font-display);
		font-size: clamp(2.8rem, 5.5vw, 5.2rem);
		font-weight: 400;
		line-height: 0.98;
		letter-spacing: -0.035em;
	}

	.error-copy {
		max-width: 52ch;
		margin-top: 0.2rem;
		color: var(--text-soft);
		line-height: 1.78;
	}

	.error-actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		margin-top: 0.8rem;
	}
</style>
