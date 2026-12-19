<script lang="ts">
	import { onMount } from 'svelte';
	import Seo from '#lib/components/Seo.svelte';
	import Brand from '#lib/components/Brand.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { site } from '#lib/config/site';
	import { redirectToLogin } from '#lib/auth/redirect';

	let target = $state(`${site.url}/app`);

	onMount(() => {
		target = `${window.location.origin}/app`;
		redirectToLogin(target);
	});
</script>

<Seo
	title="Signing in — Amarfin"
	description="Continue to Amarolio Account to open your Amarfin dashboard."
	noindex
/>

<div class="auth-page">
	<div class="container auth-inner">
		<Brand />
		<div class="panel auth-card">
			<span class="spinner" aria-hidden="true"><Icon name="loading" size={26} class="spin" /></span>
			<h1>Taking you to Amarolio Account</h1>
			<p>
				Amarfin uses one secure sign-in for every Amarolio service. You will be brought
				straight back to your dashboard.
			</p>
			<a class="btn btn--primary" href={target}>Continue now</a>
			<p class="small">
				Not redirected? <a href="/">Return to the Amarfin home page</a>.
			</p>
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
		max-width: 480px;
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

	.small {
		font-size: 0.8rem;
		color: var(--color-muted-foreground);
	}
</style>
