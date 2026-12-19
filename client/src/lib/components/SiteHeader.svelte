<script lang="ts">
	import { page } from '$app/state';
	import Brand from '#lib/components/Brand.svelte';
	import Icon from '#lib/components/Icon.svelte';

	const navLinks = [
		{ href: '/', label: 'Home' },
		{ href: '/projects', label: 'Projects' },
		{ href: '/experience', label: 'Experience' },
		{ href: '/#skills', label: 'Skills' }
	];

	const pathname = $derived(page.url.pathname);

	function isActive(href: string): boolean {
		if (href === '/') return pathname === '/';
		if (href.startsWith('/#')) return false;
		return pathname === href || pathname.startsWith(`${href}/`);
	}

	function closeMobileMenu(event: MouseEvent) {
		const details = (event.currentTarget as HTMLAnchorElement).closest('details');
		if (details) details.open = false;
	}
</script>

<header class="site-header">
	<div class="container">
		<div class="header-shell glass">
			<Brand />

			<nav class="desktop-nav" aria-label="Primary navigation">
				{#each navLinks as link (link.href)}
					<a
						class="nav-link"
						href={link.href}
						aria-current={isActive(link.href) ? 'page' : undefined}
					>
						{link.label}
					</a>
				{/each}
			</nav>

			<a class="header-cta btn btn--quiet" href="#contact">
				Say hello
				<Icon name="arrow-up-right" size={15} />
			</a>

			<details class="mobile-menu">
				<summary>
					<span class="visually-hidden">Navigation menu</span>
					<span class="menu-glyph" aria-hidden="true">
						<span></span>
						<span></span>
					</span>
				</summary>

				<nav class="mobile-panel glass" aria-label="Mobile navigation">
					{#each navLinks as link (link.href)}
						<a
							class="mobile-link"
							href={link.href}
							aria-current={isActive(link.href) ? 'page' : undefined}
							onclick={closeMobileMenu}
						>
							<span>{link.label}</span>
							<Icon name="arrow-right" size={15} />
						</a>
					{/each}
					<a class="btn btn--primary mobile-cta" href="#contact" onclick={closeMobileMenu}>
						Say hello
						<Icon name="arrow-up-right" size={15} />
					</a>
				</nav>
			</details>
		</div>
	</div>
</header>

<style>
	.site-header {
		position: sticky;
		top: 0;
		z-index: 50;
		padding-top: 0.85rem;
	}

	.header-shell {
		position: relative;
		display: flex;
		align-items: center;
		gap: 1rem;
		min-height: 64px;
		padding: 0.42rem 0.5rem 0.42rem 0.75rem;
		border-radius: 999px;
		background: rgba(8, 24, 20, 0.67);
	}

	.desktop-nav {
		display: flex;
		align-items: center;
		gap: 0.1rem;
		margin-left: auto;
	}

	.nav-link {
		display: inline-flex;
		align-items: center;
		min-height: 42px;
		padding: 0.55rem 0.83rem;
		border-radius: 999px;
		color: var(--text-soft);
		font-size: 0.82rem;
		font-weight: 600;
		letter-spacing: -0.005em;
		transition:
			color 200ms ease,
			background-color 200ms ease;
	}

	.nav-link:hover {
		color: var(--text);
		background: rgba(217, 240, 232, 0.065);
	}

	.nav-link[aria-current='page'] {
		color: var(--text);
		background: rgba(183, 227, 211, 0.105);
		box-shadow: inset 0 0 0 1px rgba(199, 231, 219, 0.12);
	}

	.header-cta {
		min-height: 44px;
		padding: 0.55rem 1rem;
		font-size: 0.79rem;
	}

	.mobile-menu {
		display: none;
		margin-left: auto;
	}

	.mobile-menu summary {
		display: grid;
		place-items: center;
		width: 46px;
		height: 46px;
		cursor: pointer;
		list-style: none;
		border: 1px solid var(--glass-border);
		border-radius: 50%;
		color: var(--text);
		background: rgba(216, 238, 230, 0.05);
		transition:
			background-color 200ms ease,
			border-color 200ms ease;
	}

	.mobile-menu summary::-webkit-details-marker {
		display: none;
	}

	.mobile-menu summary:hover {
		border-color: var(--glass-border-strong);
		background: rgba(216, 238, 230, 0.09);
	}

	.menu-glyph {
		display: grid;
		gap: 6px;
		width: 18px;
	}

	.menu-glyph span {
		display: block;
		height: 1.5px;
		border-radius: 99px;
		background: currentColor;
		transition: transform 220ms var(--ease-out);
	}

	.mobile-menu[open] .menu-glyph span:first-child {
		transform: translateY(3.75px) rotate(45deg);
	}

	.mobile-menu[open] .menu-glyph span:last-child {
		transform: translateY(-3.75px) rotate(-45deg);
	}

	.mobile-panel {
		position: absolute;
		top: calc(100% + 0.6rem);
		right: 0;
		display: grid;
		gap: 0.25rem;
		width: min(310px, calc(100vw - 2rem));
		padding: 0.65rem;
		border-radius: 24px;
		background: rgba(7, 22, 18, 0.985);
		box-shadow: 0 24px 60px rgba(0, 0, 0, 0.45);
	}

	.mobile-menu:not([open]) .mobile-panel {
		display: none;
	}

	.mobile-link {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		min-height: 46px;
		padding: 0.55rem 0.85rem;
		border-radius: 14px;
		color: var(--text-soft);
		font-size: 0.94rem;
		font-weight: 600;
	}

	.mobile-link:hover,
	.mobile-link[aria-current='page'] {
		color: var(--text);
		background: rgba(183, 227, 211, 0.09);
	}

	.mobile-cta {
		margin-top: 0.35rem;
	}

	@media (max-width: 920px) {
		.desktop-nav,
		.header-cta {
			display: none;
		}

		.mobile-menu {
			display: block;
		}
	}

	@media (max-width: 480px) {
		.site-header {
			padding-top: 0.65rem;
		}

		.header-shell {
			min-height: 60px;
			gap: 0.5rem;
		}
	}
</style>
