<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import ProjectArtwork from '#lib/components/ProjectArtwork.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import { categoryLabels } from '#lib/data/projects';
	import { profile } from '#lib/data/profile';
	import { site } from '#lib/site';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const project = $derived(data.project);
	const nextProject = $derived(data.next);
	const metaDescription = $derived(
		project.summary.length > 158 ? `${project.summary.slice(0, 155).trimEnd()}…` : project.summary
	);

	const jsonLd = $derived<Record<string, unknown>[]>([
		{
			'@context': 'https://schema.org',
			'@type': 'CreativeWork',
			name: project.title,
			description: project.summary,
			url: `${site.url}/projects/${project.slug}`,
			creator: {
				'@type': 'Person',
				name: profile.name,
				url: site.url
			},
			about: categoryLabels[project.category],
			keywords: project.stack.join(', ')
		},
		{
			'@context': 'https://schema.org',
			'@type': 'BreadcrumbList',
			itemListElement: [
				{
					'@type': 'ListItem',
					position: 1,
					name: 'Home',
					item: `${site.url}/`
				},
				{
					'@type': 'ListItem',
					position: 2,
					name: 'Projects',
					item: `${site.url}/projects`
				},
				{
					'@type': 'ListItem',
					position: 3,
					name: project.title,
					item: `${site.url}/projects/${project.slug}`
				}
			]
		}
	]);
</script>

<Seo
	title={`${project.seoTitle ?? project.title} · ${profile.name}`}
	description={metaDescription}
	path={`/projects/${project.slug}`}
	type="article"
	{jsonLd}
/>

<article class="case-study">
	<header class="case-hero">
		<div class="container">
			<nav class="breadcrumb" aria-label="Breadcrumb">
				<a href="/projects">
					<Icon name="arrow-left" size={13} />
					Projects
				</a>
				<span aria-hidden="true">/</span>
				<span aria-current="page">{project.title}</span>
			</nav>

			<div class="case-heading">
				<div class="case-copy">
					<p class="eyebrow">{categoryLabels[project.category]} / Case study</p>
					<h1>{project.title}</h1>
					<p class="case-lede">{project.summary}</p>

					{#if project.links.length > 0}
						<div class="case-links">
							{#each project.links as link (link.href)}
								<a
									class={`btn ${link.kind === 'live' ? 'btn--primary' : 'btn--ghost'}`}
									href={link.href}
									target="_blank"
									rel="noopener noreferrer"
								>
									<Icon
										name={link.kind === 'live' ? 'arrow-up-right' : 'github'}
										size={16}
									/>
									{link.label}
									<span class="visually-hidden"> (opens in a new tab)</span>
								</a>
							{/each}
						</div>
					{/if}
				</div>

				<div class="case-art">
					<ProjectArtwork {project} />
				</div>
			</div>
		</div>
	</header>

	<div class="container case-body">
		<div class="case-content">
			<section class="case-section" aria-labelledby="context-title">
				<p class="eyebrow">Context</p>
				<h2 id="context-title">The work</h2>
				<p class="case-prose">{project.context}</p>
			</section>

			<section class="case-section" aria-labelledby="build-title">
				<p class="eyebrow">Inside the build</p>
				<h2 id="build-title">What I built</h2>
				<div class="approach-list">
					{#each project.approach as point, index (point.title)}
						<article class="approach-item">
							<span class="approach-index" aria-hidden="true">
								{String(index + 1).padStart(2, '0')}
							</span>
							<div>
								<h3>{point.title}</h3>
								<p>{point.detail}</p>
							</div>
						</article>
					{/each}
				</div>
			</section>

			<section class="case-section" aria-label="Project highlights">
				<dl class="case-highlights glass">
					{#each project.highlights as highlight (highlight.label)}
						<div>
							<dt>{highlight.value}</dt>
							<dd>{highlight.label}</dd>
						</div>
					{/each}
				</dl>
			</section>

			<section class="case-reflection" aria-labelledby="reflection-title">
				<p class="eyebrow">Looking back</p>
				<h2 id="reflection-title">What I took away</h2>
				<p>{project.reflection}</p>
			</section>
		</div>

		<aside class="case-sidebar" aria-label="Project details">
			<div class="case-facts glass">
				<p class="eyebrow">At a glance</p>
				<dl class="case-dl">
					<div>
						<dt>Focus</dt>
						<dd>{project.focus}</dd>
					</div>
					<div>
						<dt>Category</dt>
						<dd>{categoryLabels[project.category]}</dd>
					</div>
				</dl>

				<div class="case-stack">
					<p class="stack-label">Stack</p>
					<ul class="stack-list">
						{#each project.stack as item (item)}
							<li class="tag">{item}</li>
						{/each}
					</ul>
				</div>

				<a class="back-link" href="/projects">
					<Icon name="arrow-left" size={15} />
					All projects
				</a>
			</div>
		</aside>
	</div>

	<nav class="container next-project" aria-label="Next project">
		<a class="next-card glass" href={`/projects/${nextProject.slug}`}>
			<span class="next-label">
				Next project
				<span class="next-arrow" aria-hidden="true">
					<Icon name="arrow-right" size={15} />
				</span>
			</span>
			<span class="next-title">{nextProject.title}</span>
		</a>
	</nav>
</article>

<style>
	.case-hero {
		padding-block: clamp(1.7rem, 3vw, 2.8rem) clamp(2.2rem, 4vw, 3.5rem);
	}

	.breadcrumb {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.55rem;
		margin-bottom: clamp(1.7rem, 3vw, 2.7rem);
		color: var(--text-faint);
		font-family: var(--font-mono);
		font-size: 0.64rem;
		letter-spacing: 0.06em;
		line-height: 1.5;
	}

	.breadcrumb a {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
		min-height: 44px;
		padding: 0.3rem 0.55rem;
		margin: -0.3rem -0.55rem;
		color: var(--text-soft);
		transition: color 200ms ease;
	}

	.breadcrumb a:hover {
		color: var(--mint);
	}

	.breadcrumb span[aria-current='page'] {
		max-width: 55ch;
		color: var(--text-soft);
	}

	.case-heading {
		display: grid;
		grid-template-columns: minmax(0, 1.05fr) minmax(0, 0.95fr);
		align-items: center;
		gap: clamp(2rem, 5vw, 5.25rem);
	}

	.case-copy {
		display: grid;
		gap: clamp(0.95rem, 1.7vw, 1.35rem);
		align-content: start;
	}

	h1 {
		max-width: 14ch;
		font-family: var(--font-display);
		font-size: clamp(2.9rem, 5.6vw, 5.8rem);
		font-weight: 400;
		line-height: 0.95;
		letter-spacing: -0.041em;
		text-wrap: balance;
	}

	.case-lede {
		max-width: 58ch;
		color: var(--text-soft);
		font-size: clamp(1rem, 1.5vw, 1.12rem);
		line-height: 1.8;
	}

	.case-links {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		margin-top: 0.25rem;
	}

	.case-art :global(.artwork) {
		aspect-ratio: 1 / 0.86;
	}

	.case-body {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(235px, 0.35fr);
		align-items: start;
		gap: clamp(2rem, 5vw, 5rem);
	}

	.case-content {
		display: grid;
		min-width: 0;
		gap: clamp(2.7rem, 5vw, 4.6rem);
	}

	.case-section {
		display: grid;
		gap: 0.85rem;
	}

	.case-section h2,
	.case-reflection h2 {
		font-family: var(--font-display);
		font-size: clamp(2rem, 3.3vw, 3.15rem);
		font-weight: 400;
		line-height: 1.04;
		letter-spacing: -0.028em;
	}

	.case-prose {
		max-width: 72ch;
		color: var(--text-soft);
		font-size: 0.98rem;
		line-height: 1.83;
	}

	.approach-list {
		margin-top: 0.45rem;
		border-top: 1px solid rgba(220, 241, 233, 0.11);
	}

	.approach-item {
		display: grid;
		grid-template-columns: 2rem minmax(0, 1fr);
		gap: 0.85rem;
		padding-block: 1.35rem;
		border-bottom: 1px solid rgba(220, 241, 233, 0.11);
	}

	.approach-index {
		padding-top: 0.36rem;
		color: var(--mint);
		font-family: var(--font-mono);
		font-size: 0.61rem;
		letter-spacing: 0.08em;
	}

	.approach-item h3 {
		margin-bottom: 0.35rem;
		font-family: var(--font-display);
		font-size: clamp(1.35rem, 2vw, 1.65rem);
		font-weight: 400;
		line-height: 1.18;
		letter-spacing: -0.02em;
	}

	.approach-item p {
		max-width: 68ch;
		color: var(--text-soft);
		font-size: 0.91rem;
		line-height: 1.78;
	}

	.case-highlights {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 1.3rem;
		padding: clamp(1.25rem, 2.5vw, 2rem);
		border-radius: var(--radius-lg);
	}

	.case-highlights div {
		display: grid;
		align-content: start;
		gap: 0.4rem;
	}

	.case-highlights div + div {
		padding-left: 1.3rem;
		border-left: 1px solid rgba(220, 241, 233, 0.12);
	}

	.case-highlights dt {
		font-family: var(--font-display);
		font-size: clamp(1.75rem, 2.8vw, 2.55rem);
		font-weight: 400;
		line-height: 1.02;
		letter-spacing: -0.022em;
	}

	.case-highlights dd {
		margin: 0;
		color: var(--text-faint);
		font-size: 0.69rem;
		line-height: 1.55;
	}

	.case-reflection {
		display: grid;
		gap: 0.85rem;
		padding-left: clamp(1.1rem, 2.5vw, 2rem);
		border-left: 1px solid rgba(183, 227, 211, 0.34);
	}

	.case-reflection .eyebrow::before {
		display: none;
	}

	.case-reflection p:last-child {
		max-width: 49ch;
		color: var(--text);
		font-family: var(--font-display);
		font-size: clamp(1.45rem, 2.55vw, 2.1rem);
		font-style: italic;
		font-weight: 350;
		line-height: 1.36;
		letter-spacing: -0.012em;
	}

	.case-sidebar {
		position: sticky;
		top: 6rem;
	}

	.case-facts {
		display: grid;
		gap: 1.25rem;
		padding: 1.45rem;
		border-radius: var(--radius-lg);
	}

	.case-dl {
		display: grid;
		gap: 0.8rem;
	}

	.case-dl div {
		display: grid;
		gap: 0.18rem;
	}

	.case-dl dt,
	.stack-label {
		color: var(--text-faint);
		font-family: var(--font-mono);
		font-size: 0.6rem;
		letter-spacing: 0.11em;
		line-height: 1.5;
		text-transform: uppercase;
	}

	.case-dl dd {
		margin: 0;
		color: var(--text-soft);
		font-size: 0.85rem;
		font-weight: 600;
		line-height: 1.5;
	}

	.stack-list {
		display: flex;
		flex-wrap: wrap;
		gap: 0.38rem;
		margin-top: 0.55rem;
		padding: 0;
		list-style: none;
	}

	.back-link {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
		min-height: 44px;
		padding-top: 1.05rem;
		border-top: 1px solid rgba(220, 241, 233, 0.1);
		color: var(--text-soft);
		font-size: 0.78rem;
		font-weight: 650;
		transition: color 200ms ease;
	}

	.back-link:hover {
		color: var(--mint);
	}

	.next-project {
		display: flex;
		justify-content: flex-end;
		margin-top: clamp(3rem, 7vw, 6rem);
	}

	.next-card {
		display: grid;
		gap: 0.65rem;
		width: min(100%, 590px);
		padding: clamp(1.4rem, 3vw, 2.35rem);
		border-radius: var(--radius-lg);
		transition:
			border-color 250ms ease,
			transform 250ms var(--ease-out);
	}

	.next-card:hover {
		border-color: var(--glass-border-strong);
		transform: translateY(-3px);
	}

	.next-label {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
		color: var(--mint);
		font-family: var(--font-mono);
		font-size: 0.62rem;
		letter-spacing: 0.11em;
		text-transform: uppercase;
	}

	.next-arrow {
		display: inline-grid;
		place-items: center;
		transition: transform 240ms var(--ease-out);
	}

	.next-card:hover .next-arrow {
		transform: translateX(4px);
	}

	.next-title {
		font-family: var(--font-display);
		font-size: clamp(1.9rem, 3vw, 2.85rem);
		font-weight: 400;
		line-height: 1.05;
		letter-spacing: -0.028em;
		text-wrap: balance;
	}

	@media (max-width: 960px) {
		.case-heading,
		.case-body {
			grid-template-columns: 1fr;
		}

		.case-art :global(.artwork) {
			aspect-ratio: 16 / 10;
		}

		.case-sidebar {
			position: static;
		}

		.case-facts {
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		}

		.case-facts > .eyebrow {
			grid-column: 1 / -1;
		}

		.case-stack {
			min-width: 0;
		}

		.back-link {
			grid-column: 1 / -1;
		}
	}

	@media (max-width: 620px) {
		.case-highlights {
			grid-template-columns: 1fr;
		}

		.case-highlights div + div {
			padding-top: 1rem;
			padding-left: 0;
			border-top: 1px solid rgba(220, 241, 233, 0.12);
			border-left: 0;
		}

		.case-facts {
			grid-template-columns: 1fr;
		}

		.case-facts > .eyebrow,
		.back-link {
			grid-column: auto;
		}

		.approach-item {
			grid-template-columns: 1.5rem minmax(0, 1fr);
			gap: 0.65rem;
		}

		.next-project {
			justify-content: stretch;
		}
	}
</style>
