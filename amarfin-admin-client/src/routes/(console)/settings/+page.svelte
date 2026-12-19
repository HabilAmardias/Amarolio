<script lang="ts">
	import { onMount } from 'svelte';
	import Seo from '#lib/components/Seo.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { site } from '#lib/config/site';
	import { admin } from '#lib/stores/admin.svelte';
	import { redirectToLogout } from '#lib/auth/redirect';
	import { getTimezone } from '#lib/utils/format';

	onMount(() => {
		admin.load();
	});

	const initial = $derived(admin.user?.username?.slice(0, 1).toUpperCase() ?? '?');
	const timezone = getTimezone();
</script>

<Seo title="Settings" />

<header class="page-head">
	<div>
		<p class="eyebrow">Console</p>
		<h1>Settings</h1>
		<p class="sub">Session, endpoints and the current admin privilege scope.</p>
	</div>
</header>

<div class="grid">
	<section class="panel" aria-labelledby="account-title">
		<header class="panel-head">
			<h2 id="account-title">Account</h2>
			<Icon name="shield" size={18} />
		</header>

		<div class="profile">
			<span class="avatar" aria-hidden="true">{initial}</span>
			<div>
				<strong>{admin.user?.username ?? 'Loading…'}</strong>
				<p class="pill">Amarolio Account session</p>
			</div>
		</div>

		<p class="copy">
			Amarfin never stores your password. The console reads only the session cookie issued by
			Amarolio Account, and access tokens refresh quietly while you work.
		</p>

		<div class="actions">
			<a class="btn" href="{site.authUrl}/account">
				<Icon name="arrow-up-right" size={15} />
				Manage account
			</a>
			<button
				class="btn btn--danger"
				type="button"
				onclick={() => redirectToLogout()}
			>
				<Icon name="logout" size={15} />
				Sign out
			</button>
		</div>
	</section>

	<section class="panel" aria-labelledby="env-title">
		<header class="panel-head">
			<h2 id="env-title">Environment</h2>
			<Icon name="globe" size={18} />
		</header>

		<dl class="facts">
			<div>
				<dt>API gateway</dt>
				<dd>{site.apiUrl}</dd>
			</div>
			<div>
				<dt>Auth client</dt>
				<dd>{site.authUrl}</dd>
			</div>
			<div>
				<dt>Public site</dt>
				<dd>{site.publicUrl}</dd>
			</div>
			<div>
				<dt>Console origin</dt>
				<dd>{site.url}</dd>
			</div>
			<div>
				<dt>Timezone</dt>
				<dd>{timezone}</dd>
			</div>
			<div>
				<dt>Category paging</dt>
				<dd>26 per request (gateway maximum)</dd>
			</div>
			<div>
				<dt>Privilege scope</dt>
				<dd>Category create, read, rename, delete</dd>
			</div>
			<div>
				<dt>Rendering</dt>
				<dd>Client-side only (SPA)</dd>
			</div>
			<div>
				<dt>Support</dt>
				<dd><a href="mailto:{site.email}">{site.email}</a></dd>
			</div>
		</dl>
	</section>

	<section class="panel about" aria-labelledby="about-title">
		<header class="panel-head">
			<h2 id="about-title">About this console</h2>
			<Icon name="leaf" size={18} />
		</header>
		<p class="copy">
			Amarfin Admin manages the transaction-category taxonomy: create, read, rename and delete.
			The current admin privilege set does not include transaction records or period totals,
			so this console never requests them. The public site handles marketing and the personal
			dashboard.
		</p>
		<div class="actions">
			<a class="btn" href={site.publicUrl} rel="noopener">
				<Icon name="arrow-up-right" size={15} />
				Open public site
			</a>
			<a class="btn btn--quiet" href="/categories">Back to categories</a>
		</div>
	</section>
</div>

<style>
	.page-head {
		margin-bottom: var(--space-lg);
	}

	.page-head h1 {
		margin-top: 2px;
		font-size: clamp(1.7rem, 1.3rem + 1.4vw, 2.3rem);
	}

	.sub {
		margin-top: 6px;
		font-size: 0.84rem;
		color: var(--color-muted-foreground);
	}

	.grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: var(--space-md);
		align-items: start;
	}

	.panel {
		display: grid;
		gap: var(--space-md);
	}

	.panel-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		color: var(--color-muted-foreground);
	}

	.panel-head h2 {
		font-size: 1.2rem;
	}

	.profile {
		display: flex;
		align-items: center;
		gap: 14px;
	}

	.avatar {
		display: grid;
		place-items: center;
		width: 54px;
		height: 54px;
		flex: none;
		border-radius: 50%;
		background: var(--color-primary);
		color: #ffffff;
		font-family: var(--font-display);
		font-size: 1.4rem;
		font-weight: 600;
	}

	.profile strong {
		font-size: 1.05rem;
	}

	.copy {
		font-size: 0.89rem;
		color: var(--color-foreground-soft);
	}

	.pill {
		display: flex;
		width: fit-content;
		margin-top: 6px;
		padding: 2px 10px;
		border-radius: var(--radius-pill);
		background: var(--color-primary-soft);
		color: var(--color-primary-strong);
		font-size: 0.7rem;
		font-weight: 700;
		letter-spacing: 0.04em;
	}

	.facts {
		display: grid;
		gap: 8px;
	}

	.facts div {
		display: grid;
		grid-template-columns: 130px minmax(0, 1fr);
		gap: 10px;
		padding: 8px 0;
		border-bottom: 1px solid var(--color-border);
	}

	.facts div:last-child {
		border-bottom: 0;
	}

	dt {
		font-size: 0.78rem;
		font-weight: 700;
		color: var(--color-muted-foreground);
	}

	dd {
		margin: 0;
		font-size: 0.84rem;
		overflow-wrap: anywhere;
		font-variant-numeric: tabular-nums;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-sm);
	}

	.about {
		grid-column: 1 / -1;
	}

	@media (max-width: 900px) {
		.grid {
			grid-template-columns: 1fr;
		}

		.facts div {
			grid-template-columns: 110px minmax(0, 1fr);
		}
	}
</style>
