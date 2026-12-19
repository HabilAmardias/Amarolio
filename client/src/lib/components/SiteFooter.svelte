<script lang="ts">
	import Brand from '#lib/components/Brand.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { profile } from '#lib/data/profile';
	import { site } from '#lib/site';

	let { year }: { year: number } = $props();

	const socials = $derived(
		profile.socials.filter((social) => social.href !== `mailto:${profile.email}`)
	);
</script>

<footer class="site-footer">
	<div class="container footer-grid">
		<div class="footer-identity">
			<Brand />
			<p>
				Application security and software engineering by {profile.name}. Based in
				{profile.location}.
			</p>
		</div>

		<nav class="footer-nav" aria-label="Footer navigation">
			<a href="/projects">Projects</a>
			<a href="/experience">Experience</a>
			<a href="/#skills">Skills</a>
			<a href={`mailto:${profile.email}`}>Email</a>
		</nav>

		<div class="footer-socials">
			{#each socials as social (social.label)}
				<a
					class="icon-link"
					href={social.href}
					target={social.href.startsWith('http') ? '_blank' : undefined}
					rel={social.href.startsWith('http') ? 'noopener noreferrer' : undefined}
					aria-label={social.label}
				>
					<Icon name={social.icon} size={18} />
				</a>
			{/each}
		</div>
	</div>

	<div class="container footer-bottom">
		<p>© {year} {site.name}. All rights reserved.</p>
		<p>Built with SvelteKit. Rendered on the server, kept simple in the browser.</p>
	</div>
</footer>

<style>
	.site-footer {
		margin-top: clamp(3rem, 6vw, 5rem);
		padding-block: 2.5rem 1.75rem;
		border-top: 1px solid var(--glass-border);
		background: rgba(5, 15, 13, 0.32);
	}

	.footer-grid {
		display: grid;
		grid-template-columns: minmax(0, 1.3fr) minmax(150px, 0.5fr) auto;
		align-items: start;
		gap: 2rem;
	}

	.footer-identity {
		display: grid;
		gap: 1rem;
		justify-items: start;
	}

	.footer-identity p {
		max-width: 38ch;
		color: var(--text-soft);
		font-size: 0.86rem;
		line-height: 1.7;
	}

	.footer-nav {
		display: grid;
		justify-items: start;
		gap: 0.55rem;
	}

	.footer-nav a {
		display: inline-flex;
		align-items: center;
		min-height: 32px;
		color: var(--text-soft);
		font-size: 0.84rem;
		transition: color 200ms ease;
	}

	.footer-nav a:hover {
		color: var(--text);
	}

	.footer-socials {
		display: flex;
		flex-wrap: wrap;
		gap: 0.55rem;
		justify-content: flex-end;
	}

	.footer-bottom {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: 0.5rem 1.5rem;
		margin-top: 2.25rem;
		padding-top: 1.15rem;
		border-top: 1px solid rgba(222, 242, 235, 0.08);
		color: var(--text-faint);
		font-size: 0.75rem;
		line-height: 1.65;
	}

	@media (max-width: 760px) {
		.footer-grid {
			grid-template-columns: 1fr auto;
		}

		.footer-identity {
			grid-column: 1 / -1;
		}
	}

	@media (max-width: 480px) {
		.footer-nav {
			grid-template-columns: repeat(2, auto);
			gap: 0.15rem 1.25rem;
		}

		.footer-bottom {
			display: grid;
		}
	}
</style>
