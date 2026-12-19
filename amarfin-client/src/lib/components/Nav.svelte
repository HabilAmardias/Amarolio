<script lang="ts">
	import Brand from '#lib/components/Brand.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { navigation } from '#lib/config/site';

	interface Props {
		signedIn: boolean;
	}

	let { signedIn }: Props = $props();
	let open = $state(false);
</script>

<svelte:window
	onkeydown={(event) => {
		if (event.key === 'Escape') open = false;
	}}
/>

<header class="site-header">
	<div class="container header-inner">
		<Brand />

		<nav class="desktop-nav" aria-label="Primary">
			<ul>
				{#each navigation as item (item.href)}
					<li><a href={item.href}>{item.label}</a></li>
				{/each}
			</ul>
		</nav>

		<div class="header-actions">
			{#if signedIn}
				<a class="btn btn--primary btn--sm" href="/app">
					<span>Open dashboard</span>
					<Icon name="arrow-right" size={16} />
				</a>
			{:else}
				<a class="btn btn--quiet btn--sm" href="/login">Sign in</a>
				<a class="btn btn--primary btn--sm" href="/app">Start tracking</a>
			{/if}
		</div>

		<button
			class="menu-toggle"
			type="button"
			aria-expanded={open}
			aria-controls="mobile-nav"
			aria-label={open ? 'Close menu' : 'Open menu'}
			onclick={() => (open = !open)}
		>
			<Icon name={open ? 'close' : 'menu'} size={22} />
		</button>
	</div>

	{#if open}
		<div class="mobile-nav" id="mobile-nav">
			<nav aria-label="Mobile">
				<ul>
					{#each navigation as item (item.href)}
						<li><a href={item.href} onclick={() => (open = false)}>{item.label}</a></li>
					{/each}
				</ul>
			</nav>
			<div class="mobile-actions">
				{#if signedIn}
					<a class="btn btn--primary" href="/app">Open dashboard</a>
				{:else}
					<a class="btn btn--quiet" href="/login">Sign in</a>
					<a class="btn btn--primary" href="/app">Start tracking</a>
				{/if}
			</div>
		</div>
	{/if}
</header>

<style>
	.site-header {
		position: sticky;
		top: 0;
		z-index: 50;
		background: var(--color-background);
		border-bottom: 1px solid var(--color-border);
	}

	.header-inner {
		display: flex;
		align-items: center;
		gap: var(--space-lg);
		min-height: var(--header-height);
	}

	.desktop-nav {
		margin-inline: auto;
	}

	.desktop-nav ul {
		display: flex;
		align-items: center;
		gap: 4px;
	}

	.desktop-nav a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 8px 14px;
		border-radius: var(--radius-md);
		color: var(--color-foreground-soft);
		font-size: 0.92rem;
		font-weight: 600;
		text-decoration: none;
		transition:
			background-color var(--duration-base) var(--ease-soft),
			color var(--duration-base) var(--ease-soft);
	}

	.desktop-nav a:hover {
		background: var(--color-primary-soft);
		color: var(--color-primary-strong);
	}

	.header-actions {
		display: flex;
		align-items: center;
		gap: var(--space-sm);
	}

	.menu-toggle {
		display: none;
		width: 44px;
		height: 44px;
		place-items: center;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
		box-shadow: var(--shadow-raised);
		color: var(--color-foreground);
	}

	.menu-toggle:active {
		box-shadow: var(--shadow-inset);
	}

	.mobile-nav {
		border-top: 1px solid var(--color-border);
		background: var(--color-surface);
		padding: var(--space-md) 0 var(--space-lg);
	}

	.mobile-nav ul {
		display: grid;
		gap: 2px;
		width: min(100% - 40px, var(--container));
		margin-inline: auto;
	}

	.mobile-nav a {
		display: flex;
		align-items: center;
		min-height: 48px;
		padding: 8px 12px;
		border-radius: var(--radius-md);
		color: var(--color-foreground);
		font-weight: 600;
		text-decoration: none;
	}

	.mobile-nav a:hover {
		background: var(--color-primary-soft);
	}

	.mobile-actions {
		display: grid;
		gap: var(--space-sm);
		width: min(100% - 40px, var(--container));
		margin: var(--space-md) auto 0;
	}

	@media (max-width: 900px) {
		.desktop-nav,
		.header-actions {
			display: none;
		}

		.menu-toggle {
			display: grid;
			margin-left: auto;
		}
	}
</style>
