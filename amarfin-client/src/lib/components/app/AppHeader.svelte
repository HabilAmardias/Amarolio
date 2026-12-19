<script lang="ts">
	import { page } from '$app/state';
	import Brand from '#lib/components/Brand.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { redirectToLogout } from '#lib/auth/redirect';

	interface Props {
		username: string;
	}

	let { username }: Props = $props();

	const initial = $derived(username ? username.slice(0, 1).toUpperCase() : '?');
	const pathname = $derived(page.url.pathname);

	const links = [
		{ href: '/app', label: 'Dashboard' },
		{ href: '/transactions', label: 'Transactions' }
	];
</script>

<header class="app-header">
	<div class="container row">
		<Brand size="sm" href="/app" />

		<nav class="links" aria-label="Workspace">
			{#each links as link (link.href)}
				{@const active = pathname === link.href}
				<a
					href={link.href}
					aria-current={active ? 'page' : undefined}
					class={active ? 'active' : ''}
				>
					{link.label}
				</a>
			{/each}
		</nav>

		<div class="user">
			<span class="avatar" aria-hidden="true">{initial}</span>
			<span class="who">
				<span class="who-label">Signed in</span>
				<strong>{username}</strong>
			</span>
			<button
				class="btn btn--quiet btn--sm"
				type="button"
				aria-label="Sign out"
				onclick={() => redirectToLogout()}
			>
				<Icon name="logout" size={16} />
				<span>Sign out</span>
			</button>
		</div>
	</div>
</header>

<style>
	.app-header {
		position: sticky;
		top: 0;
		z-index: 40;
		background: var(--color-background);
		border-bottom: 1px solid var(--color-border);
	}

	.row {
		display: flex;
		align-items: center;
		gap: var(--space-lg);
		min-height: var(--header-height);
	}

	.links {
		display: flex;
		gap: 4px;
		margin-inline: auto;
	}

	.links a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 8px 14px;
		border-radius: var(--radius-md);
		font-size: 0.9rem;
		font-weight: 600;
		color: var(--color-foreground-soft);
		text-decoration: none;
	}

	.links a:hover {
		background: var(--color-primary-soft);
		color: var(--color-primary-strong);
	}

	.links a[aria-current='page'] {
		color: var(--color-primary-strong);
		box-shadow: var(--shadow-inset);
		background: var(--color-background-deep);
	}

	.user {
		display: flex;
		align-items: center;
		gap: 10px;
	}

	.avatar {
		display: grid;
		place-items: center;
		width: 36px;
		height: 36px;
		border-radius: 50%;
		background: var(--color-primary);
		color: #ffffff;
		font-weight: 700;
		font-size: 0.95rem;
	}

	.who {
		display: grid;
		line-height: 1.2;
	}

	.who-label {
		font-size: 0.68rem;
		font-weight: 700;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--color-muted-foreground);
	}

	.who strong {
		font-size: 0.9rem;
		font-weight: 700;
		max-width: 16ch;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	@media (max-width: 860px) {
		.row {
			flex-wrap: wrap;
			gap: 4px 12px;
			padding-block: 8px 6px;
		}

		.links {
			order: 3;
			width: 100%;
			margin-inline: 0;
			justify-content: flex-start;
			padding-top: 4px;
			border-top: 1px solid var(--color-border);
		}

		.links a {
			flex: 1;
			justify-content: center;
		}

		.user {
			margin-left: auto;
		}

		.who {
			display: none;
		}
	}

	@media (max-width: 420px) {
		.user .btn span {
			display: none;
		}
	}
</style>
