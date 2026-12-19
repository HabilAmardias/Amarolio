<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import Brand from '#lib/components/Brand.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { navigation, site } from '#lib/config/site';
	import { admin } from '#lib/stores/admin.svelte';
	import { redirectToLogout } from '#lib/auth/redirect';

	let { children } = $props();

	let open = $state(false);

	onMount(() => {
		admin.load();
	});

	const current = $derived(
		navigation.find(
			(item) =>
				page.url.pathname === item.href || page.url.pathname.startsWith(`${item.href}/`)
		) ?? navigation[0]
	);

	const initial = $derived(admin.user?.username?.slice(0, 1).toUpperCase() ?? '?');
</script>

<svelte:window
	onkeydown={(event) => {
		if (event.key === 'Escape') open = false;
	}}
/>

<div class="shell">
	{#if open}
		<button
			class="scrim"
			type="button"
			aria-label="Close navigation"
			onclick={() => (open = false)}
		></button>
	{/if}

	<div class="sidebar-col">
		<aside id="console-sidebar" class={['sidebar', open && 'open']} aria-label="Console sidebar">
		<div class="sidebar-top">
			<Brand href="/categories" />
			<span class="console-tag">Console</span>
		</div>

		<nav class="nav" aria-label="Console">
			{#each navigation as item (item.href)}
				{@const active = item.href === current.href}
				<a
					href={item.href}
					aria-current={active ? 'page' : undefined}
					class={active ? 'active' : ''}
					onclick={() => (open = false)}
				>
					<Icon name={item.icon} size={18} />
					<span>{item.label}</span>
				</a>
			{/each}
		</nav>

		<div class="sidebar-foot">
			<div class="account">
				<span class="avatar" aria-hidden="true">{initial}</span>
				<span class="account-copy">
					<span class="account-label">Signed in</span>
					<strong>{admin.user?.username ?? 'Loading…'}</strong>
				</span>
				<button
					class="icon-btn"
					type="button"
					aria-label="Sign out"
					title="Sign out"
					onclick={() => redirectToLogout()}
				>
					<Icon name="logout" size={16} />
				</button>
			</div>

			<a class="public-link" href={site.publicUrl} rel="noopener">
				<Icon name="arrow-up-right" size={14} />
				View public site
			</a>
		</div>
		</aside>
	</div>

	<div class="main">
		<header class="topbar">
			<button
				class="menu-btn"
				type="button"
				aria-expanded={open}
				aria-controls="console-sidebar"
				aria-label={open ? 'Close navigation' : 'Open navigation'}
				onclick={() => (open = !open)}
			>
				<Icon name={open ? 'close' : 'menu'} size={20} />
			</button>

			<p class="crumb">
				<span>Amarfin Admin</span>
				<Icon name="chevron" size={14} />
				<strong>{current.label}</strong>
			</p>

			<div class="topbar-actions">
				<span class="status">
					<span class="dot" aria-hidden="true"></span>
					Live session
				</span>
				<a class="btn btn--sm" href={site.publicUrl} rel="noopener">
					<Icon name="globe" size={15} />
					Public site
				</a>
			</div>
		</header>

		<main id="main" class="content">
			{@render children()}
		</main>
	</div>
</div>

<style>
	.shell {
		display: grid;
		grid-template-columns: var(--sidebar-width) minmax(0, 1fr);
		min-height: 100vh;
	}

	.sidebar {
		position: sticky;
		top: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-lg);
		height: 100vh;
		padding: var(--space-lg) var(--space-md);
		z-index: 50;
	}

	.sidebar-col {
		background: var(--color-surface);
		border-right: 1px solid var(--color-border);
	}

	.sidebar-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		padding-inline: 6px;
	}

	.console-tag {
		font-size: 0.62rem;
		font-weight: 800;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		color: var(--color-muted-foreground);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-pill);
		padding: 2px 8px;
	}

	.nav {
		display: grid;
		gap: 4px;
		align-content: start;
		flex: 1;
	}

	.nav a {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 44px;
		padding: 8px 12px;
		border-radius: var(--radius-md);
		color: var(--color-foreground-soft);
		font-size: 0.9rem;
		font-weight: 600;
		text-decoration: none;
		transition:
			background-color var(--duration-base) var(--ease-soft),
			color var(--duration-base) var(--ease-soft),
			box-shadow var(--duration-base) var(--ease-soft);
	}

	.nav a:hover {
		background: var(--color-background);
		color: var(--color-foreground);
	}

	.nav a.active {
		background: var(--color-background);
		color: var(--color-primary-strong);
		box-shadow: var(--shadow-inset);
	}

	.sidebar-foot {
		display: grid;
		gap: 10px;
	}

	.account {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 10px;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
	}

	.avatar {
		display: grid;
		place-items: center;
		width: 34px;
		height: 34px;
		flex: none;
		border-radius: 50%;
		background: var(--color-primary);
		color: #ffffff;
		font-weight: 700;
		font-size: 0.9rem;
	}

	.account-copy {
		display: grid;
		min-width: 0;
		line-height: 1.2;
	}

	.account-label {
		font-size: 0.62rem;
		font-weight: 800;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--color-muted-foreground);
	}

	.account-copy strong {
		font-size: 0.85rem;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.icon-btn {
		display: grid;
		place-items: center;
		width: 36px;
		height: 36px;
		margin-left: auto;
		flex: none;
		border: 1px solid var(--color-border);
		border-radius: 10px;
		background: var(--color-surface);
		color: var(--color-foreground-soft);
	}

	.icon-btn:hover {
		color: var(--color-destructive);
	}

	.public-link {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font-size: 0.78rem;
		font-weight: 600;
		color: var(--color-muted-foreground);
		text-decoration: none;
		padding: 4px 6px;
		border-radius: 6px;
	}

	.public-link:hover {
		color: var(--color-primary-strong);
	}

	.main {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}

	.topbar {
		position: sticky;
		top: 0;
		z-index: 30;
		display: flex;
		align-items: center;
		gap: var(--space-md);
		min-height: 64px;
		padding: 10px clamp(16px, 3vw, 32px);
		border-bottom: 1px solid var(--color-border);
		background: var(--color-background);
	}

	.crumb {
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 0.82rem;
		color: var(--color-muted-foreground);
		min-width: 0;
	}

	.crumb strong {
		color: var(--color-foreground);
		font-size: 0.85rem;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.topbar-actions {
		display: flex;
		align-items: center;
		gap: 10px;
		margin-left: auto;
	}

	.status {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font-size: 0.72rem;
		font-weight: 700;
		color: var(--color-foreground-soft);
		padding: 4px 10px;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-pill);
		background: var(--color-surface);
	}

	.dot {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--color-income);
	}

	.menu-btn {
		display: none;
		width: 40px;
		height: 40px;
		place-items: center;
		border: 1px solid var(--color-border);
		border-radius: 10px;
		background: var(--color-surface);
		color: var(--color-foreground);
		flex: none;
	}

	.content {
		flex: 1;
		padding: clamp(16px, 3vw, 32px);
		min-width: 0;
	}

	.scrim {
		position: fixed;
		inset: 0;
		z-index: 45;
		border: 0;
		background: rgba(30, 42, 38, 0.35);
		cursor: pointer;
	}

	@media (max-width: 900px) {
		.shell {
			grid-template-columns: 1fr;
		}

		.sidebar-col {
			background: none;
			border-right: 0;
		}

		.sidebar {
			position: fixed;
			left: 0;
			top: 0;
			width: min(84vw, 300px);
			background: var(--color-surface);
			border-right: 1px solid var(--color-border);
			transform: translateX(-102%);
			transition: transform 240ms var(--ease-soft);
			box-shadow: var(--shadow-floating);
		}

		.sidebar.open {
			transform: translateX(0);
		}

		.menu-btn {
			display: grid;
		}

		.status {
			display: none;
		}
	}

	@media (max-width: 560px) {
		.topbar-actions .btn {
			padding-inline: 12px;
		}

		.crumb span,
		.crumb :global(svg) {
			display: none;
		}
	}
</style>
