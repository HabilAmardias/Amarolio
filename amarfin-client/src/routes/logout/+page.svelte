<script lang="ts">
	import { onMount } from 'svelte';
	import Seo from '#lib/components/Seo.svelte';
	import Brand from '#lib/components/Brand.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { site } from '#lib/config/site';
	import { redirectToLogout } from '#lib/auth/redirect';

	let target = $state(`${site.url}/`);

	onMount(() => {
		target = `${window.location.origin}/`;
		redirectToLogout();
	});
</script>

<Seo title="Signing out — Amarfin" description="Sign out of your Amarolio account." noindex />

<div class="auth-page">
	<div class="container auth-inner">
		<Brand />
		<div class="panel auth-card">
			<span class="spinner" aria-hidden="true"><Icon name="logout" size={24} /></span>
			<h1>Signing you out</h1>
			<p>Your Amarolio session is being closed. You will land back on the Amarfin home page.</p>
			<a class="btn btn--primary" href={target}>Continue</a>
		</div>
	</div>
</div>

<style>
	.auth-page {
		display: grid;
		place-items: center;
		min-height: 100vh;
		padding-block: var(--space-2xl);
	}

	.auth-inner {
		display: grid;
		justify-items: center;
		gap: var(--space-lg);
	}

	.auth-card {
		display: grid;
		justify-items: center;
		gap: var(--space-md);
		text-align: center;
		max-width: 460px;
	}

	.auth-card h1 {
		font-size: clamp(1.5rem, 1.2rem + 1vw, 2rem);
	}

	.auth-card p {
		color: var(--color-foreground-soft);
		font-size: 0.94rem;
	}

	.spinner {
		display: grid;
		place-items: center;
		width: 52px;
		height: 52px;
		border-radius: 16px;
		background: var(--color-primary-soft);
		color: var(--color-primary-strong);
	}
</style>
