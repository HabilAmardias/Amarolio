<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import Brand from '#lib/components/Brand.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import Seo from '#lib/components/Seo.svelte';

	onMount(() => {
		goto('/categories', { replaceState: true });
	});
</script>

<Seo title="Opening console" />

<div class="splash">
	<div class="container splash-inner">
		<Brand />
		<div class="panel card">
			<span class="icon" aria-hidden="true"><Icon name="loading" size={22} class="spin" /></span>
			<h1>Opening the category console</h1>
			<p>Loading the category workspace. If nothing happens, use the link below.</p>
			<a class="btn btn--primary" href="/categories">Open categories</a>
		</div>
	</div>
</div>

<style>
	.splash {
		display: grid;
		place-items: center;
		min-height: 100vh;
		padding-block: var(--space-2xl);
	}

	.splash-inner {
		display: grid;
		justify-items: center;
		gap: var(--space-lg);
	}

	.card {
		display: grid;
		justify-items: center;
		gap: 10px;
		text-align: center;
		max-width: 440px;
	}

	h1 {
		font-size: clamp(1.5rem, 1.2rem + 1vw, 1.9rem);
	}

	p {
		font-size: 0.9rem;
		color: var(--color-foreground-soft);
	}

	.icon {
		display: grid;
		place-items: center;
		width: 48px;
		height: 48px;
		border-radius: 14px;
		background: var(--color-primary-soft);
		color: var(--color-primary-strong);
	}
</style>
