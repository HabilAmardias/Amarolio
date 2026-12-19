<script lang="ts">
	import { onMount } from 'svelte';
	import Seo from '#lib/components/Seo.svelte';
	import Brand from '#lib/components/Brand.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { site } from '#lib/config/site';
	import { redirectToLogin } from '#lib/auth/redirect';

	let target = $state(`${site.url}/categories`);

	onMount(() => {
		target = `${window.location.origin}/categories`;
		redirectToLogin(target);
	});
</script>

<Seo title="Signing in" />

<div class="auth-page">
	<div class="container auth-inner">
		<Brand href="/categories" />
		<div class="panel auth-card">
			<span class="icon" aria-hidden="true"><Icon name="loading" size={24} class="spin" /></span>
			<h1>Taking you to Amarolio Account</h1>
			<p>
				The console uses the same Amarolio sign-in as the public site. You will be returned to
				the category console automatically.
			</p>
			<a class="btn btn--primary" href={target}>Continue now</a>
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
		max-width: 460px;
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
