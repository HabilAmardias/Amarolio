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

<Seo title="Signing out" />

<div class="auth-page">
	<div class="container auth-inner">
		<Brand />
		<div class="panel auth-card">
			<span class="icon" aria-hidden="true"><Icon name="logout" size={22} /></span>
			<h1>Signing you out</h1>
			<p>Closing the Amarolio session and returning you to the console splash.</p>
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
		gap: 10px;
		text-align: center;
		max-width: 440px;
	}

	h1 {
		font-size: clamp(1.4rem, 1.2rem + 1vw, 1.9rem);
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
