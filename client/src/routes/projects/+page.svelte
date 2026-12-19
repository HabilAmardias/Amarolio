<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import ProjectCard from '#lib/components/ProjectCard.svelte';
	import SectionHeading from '#lib/components/SectionHeading.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import { projects as allProjects } from '#lib/data/projects';
	import { profile } from '#lib/data/profile';
	import { site } from '#lib/site';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const activeLabel = $derived(
		data.categories.find((category) => category.id === data.activeCategory)?.label ?? 'All work'
	);

	const jsonLd: Record<string, unknown>[] = [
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
				}
			]
		},
		{
			'@context': 'https://schema.org',
			'@type': 'ItemList',
			name: `Projects by ${profile.name}`,
			numberOfItems: allProjects.length,
			itemListElement: allProjects.map((project, index) => ({
				'@type': 'ListItem',
				position: index + 1,
				name: project.title,
				url: `${site.url}/projects/${project.slug}`
			}))
		}
	];
</script>

<Seo
	title={`Projects | ${profile.name}`}
	description="Selected projects by Muhammad Habil Amardias: the Amarolio platform, Amary, Amarfin, and a Vision Transformer experiment."
	path="/projects"
	{jsonLd}
/>

<section class="page-hero" aria-labelledby="projects-title">
	<div class="container">
		<SectionHeading
			eyebrow="The work"
			title="Projects"
			headingId="projects-title"
			level={1}
			description="Four builds in one place. Filter by the kind of work, then open a case study for the problem, the build, and what I took away from it."
		/>
	</div>
</section>

<section class="projects-section" aria-label="Project list">
	<div class="container">
		<div class="filter-row">
			<nav class="filter-bar" aria-label="Filter projects by category">
				{#each data.categories as filter (filter.id)}
					<a
						class="filter-chip"
						href={filter.id === 'all' ? '/projects' : `/projects?focus=${filter.id}`}
						aria-current={filter.id === data.activeCategory ? 'true' : undefined}
						data-sveltekit-noscroll
					>
						{filter.label}
						<span class="filter-count">{filter.count}</span>
					</a>
				{/each}
			</nav>

			<p class="results-line" aria-live="polite">
				Showing {data.projects.length} of {data.totalCount} · {activeLabel}
			</p>
		</div>

		{#if data.projects.length > 0}
			<div class="projects-grid">
				{#each data.projects as project (project.slug)}
					<ProjectCard {project} headingLevel={2} />
				{/each}
			</div>
		{:else}
			<div class="empty-state glass">
				<h2>No projects in this group yet.</h2>
				<p>Try all work instead.</p>
				<a class="section-link" href="/projects">
					View all projects
					<Icon name="arrow-right" size={16} />
				</a>
			</div>
		{/if}
	</div>
</section>

<style>
	.projects-section {
		padding-bottom: clamp(2rem, 4vw, 4rem);
	}

	.filter-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.8rem 1.5rem;
		margin-bottom: 1.8rem;
	}

	.filter-bar {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}

	.filter-chip {
		display: inline-flex;
		align-items: center;
		gap: 0.55rem;
		min-height: 44px;
		padding: 0.5rem 0.62rem 0.5rem 0.9rem;
		border: 1px solid var(--glass-border);
		border-radius: 999px;
		background: rgba(216, 240, 232, 0.04);
		color: var(--text-soft);
		font-size: 0.77rem;
		font-weight: 650;
		transition:
			background-color 200ms ease,
			border-color 200ms ease,
			color 200ms ease;
	}

	.filter-chip:hover {
		border-color: var(--glass-border-strong);
		background: rgba(216, 240, 232, 0.085);
		color: var(--text);
	}

	.filter-chip[aria-current='true'] {
		border-color: var(--mint);
		background: var(--mint);
		color: #071411;
	}

	.filter-count {
		display: inline-grid;
		place-items: center;
		min-width: 24px;
		height: 24px;
		padding-inline: 0.25rem;
		border-radius: 999px;
		background: rgba(220, 242, 234, 0.1);
		font-family: var(--font-mono);
		font-size: 0.61rem;
		line-height: 1;
	}

	.filter-chip[aria-current='true'] .filter-count {
		background: rgba(7, 20, 17, 0.11);
	}

	.results-line {
		color: var(--text-faint);
		font-family: var(--font-mono);
		font-size: 0.61rem;
		letter-spacing: 0.07em;
		text-transform: uppercase;
	}

	.projects-grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 1.35rem;
	}

	.empty-state {
		display: grid;
		justify-items: start;
		gap: 0.85rem;
		padding: clamp(1.5rem, 4vw, 3rem);
		border-radius: var(--radius-lg);
	}

	.empty-state h2 {
		font-family: var(--font-display);
		font-size: clamp(1.8rem, 3vw, 2.5rem);
		line-height: 1.05;
	}

	.empty-state p {
		color: var(--text-soft);
	}

	@media (max-width: 780px) {
		.projects-grid {
			grid-template-columns: 1fr;
		}
	}
</style>
