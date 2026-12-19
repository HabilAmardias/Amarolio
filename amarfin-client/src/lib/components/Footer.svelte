<script lang="ts">
	import Brand from '#lib/components/Brand.svelte';
	import { site } from '#lib/config/site';

	interface Props {
		year: number;
	}

	let { year }: Props = $props();
</script>

<footer class="site-footer">
	<div class="container footer-grid">
		<div class="footer-brand">
			<Brand />
			<p>
				A quiet, clear view of your money. Track income, spending and the categories that
				shape your month.
			</p>
		</div>

		<nav aria-label="Product">
			<h2 class="footer-title">Product</h2>
			<ul>
				<li><a href="/#features">Features</a></li>
				<li><a href="/#how-it-works">How it works</a></li>
				<li><a href="/#faq">FAQ</a></li>
				<li><a href="/app">Open dashboard</a></li>
			</ul>
		</nav>

		<nav aria-label="Account">
			<h2 class="footer-title">Account</h2>
			<ul>
				<li><a href="/login">Sign in</a></li>
				<li><a href="{site.authUrl}/register">Create account</a></li>
				<li><a href="{site.authUrl}/account">Account settings</a></li>
				<li><a href="{site.authUrl}/forgot-password">Reset password</a></li>
			</ul>
		</nav>

		<nav aria-label="Amarolio">
			<h2 class="footer-title">Amarolio</h2>
			<ul>
				<li><a href="https://amarolio.id" rel="noopener">amarolio.id</a></li>
				<li><a href="https://amary.amarolio.id" rel="noopener">Amary</a></li>
				<li><a href="mailto:{site.email}">Contact</a></li>
			</ul>
		</nav>
	</div>

	<div class="container footer-bottom">
		<p>&copy; {year} Amarfin. Part of the Amarolio family.</p>
		<p class="footer-note">Built for calm, careful money habits.</p>
	</div>
</footer>

<style>
	.site-footer {
		margin-top: var(--space-section);
		padding-top: var(--space-2xl);
		border-top: 1px solid var(--color-border);
		background: var(--color-background-deep);
	}

	.footer-grid {
		display: grid;
		grid-template-columns: minmax(240px, 1.6fr) repeat(3, minmax(140px, 1fr));
		gap: var(--space-xl);
		padding-bottom: var(--space-2xl);
	}

	.footer-brand p {
		margin-top: var(--space-md);
		max-width: 34ch;
		color: var(--color-foreground-soft);
		font-size: 0.95rem;
	}

	.footer-title {
		margin-bottom: var(--space-sm);
		font-family: var(--font-sans);
		font-size: 0.78rem;
		font-weight: 800;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		color: var(--color-muted-foreground);
	}

	ul {
		display: grid;
		gap: 2px;
	}

	a {
		display: inline-flex;
		align-items: center;
		min-height: 36px;
		color: var(--color-foreground-soft);
		font-size: 0.92rem;
		text-decoration: none;
		border-radius: 6px;
	}

	a:hover {
		color: var(--color-primary-strong);
		text-decoration: underline;
		text-underline-offset: 3px;
	}

	.footer-bottom {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-sm);
		padding-block: var(--space-lg);
		border-top: 1px solid var(--color-border-strong);
		font-size: 0.82rem;
		color: var(--color-muted-foreground);
	}

	.footer-note {
		color: var(--color-foreground-soft);
	}

	@media (max-width: 900px) {
		.footer-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}

		.footer-brand {
			grid-column: 1 / -1;
		}
	}

	@media (max-width: 560px) {
		.footer-grid {
			grid-template-columns: 1fr;
			gap: var(--space-lg);
		}
	}
</style>
