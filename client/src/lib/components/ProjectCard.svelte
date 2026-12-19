<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import ProjectArtwork from '#lib/components/ProjectArtwork.svelte';
	import { categoryLabels } from '#lib/data/projects';
	import type { Project } from '#lib/types';

	let {
		project,
		spotlight = false,
		headingLevel = 3
	}: { project: Project; spotlight?: boolean; headingLevel?: 2 | 3 } = $props();

	let visibleStack = $derived(project.stack.slice(0, spotlight ? 6 : 3));
</script>

<article
	class={['project-card glass', { 'project-card--spotlight': spotlight }]}
	style:--accent={project.accent}
>
	<div class="project-art">
		<ProjectArtwork {project} />
	</div>

	<div class="project-copy">
		<p class="project-meta">{categoryLabels[project.category]}</p>
		{#if headingLevel === 2}
			<h2 class="project-title">
				<a
					class="project-title-link"
					href={`/projects/${project.slug}`}
					aria-label={`Read the ${project.title} case study`}
				>
					{project.title}
				</a>
			</h2>
		{:else}
			<h3 class="project-title">
				<a
					class="project-title-link"
					href={`/projects/${project.slug}`}
					aria-label={`Read the ${project.title} case study`}
				>
					{project.title}
				</a>
			</h3>
		{/if}
		<p class="project-summary">{project.summary}</p>

		<ul class="project-tags" aria-label="Stack">
			{#each visibleStack as item (item)}
				<li class="tag">{item}</li>
			{/each}
		</ul>

		<span class="project-cta" aria-hidden="true">
			Read case study
			<Icon name="arrow-right" size={16} />
		</span>
	</div>
</article>

<style>
	.project-card {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: clamp(1.1rem, 1.8vw, 1.45rem);
		padding: clamp(0.68rem, 1.1vw, 0.95rem);
		border-radius: var(--radius-lg);
		transition:
			transform 300ms var(--ease-out),
			border-color 250ms ease,
			box-shadow 300ms ease;
	}

	.project-card:hover {
		border-color: var(--glass-border-strong);
		box-shadow:
			0 30px 80px -40px rgba(0, 0, 0, 0.75),
			inset 0 1px 0 rgba(255, 255, 255, 0.06);
		transform: translateY(-5px);
	}

	.project-card:focus-within {
		border-color: var(--mint);
		outline: 2px solid var(--mint);
		outline-offset: 4px;
	}

	.project-art {
		position: relative;
		overflow: hidden;
		aspect-ratio: 16 / 10;
		border-radius: 23px;
	}

	.project-art :global(.artwork) {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		aspect-ratio: auto;
		transition: transform 600ms var(--ease-out);
	}

	.project-card:hover .project-art :global(.artwork) {
		transform: scale(1.025);
	}

	.project-copy {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: 0.9rem;
		padding: 0.25rem clamp(0.35rem, 1vw, 0.85rem) clamp(0.7rem, 1.2vw, 0.95rem);
	}

	.project-meta {
		color: var(--accent);
		font-family: var(--font-mono);
		font-size: 0.62rem;
		font-weight: 500;
		letter-spacing: 0.12em;
		line-height: 1.4;
		text-transform: uppercase;
	}

	.project-title {
		font-family: var(--font-display);
		font-size: clamp(1.65rem, 2.2vw, 2.05rem);
		font-weight: 400;
		line-height: 1.06;
		letter-spacing: -0.025em;
		text-wrap: balance;
	}

	.project-title-link {
		border-radius: 6px;
		color: var(--text);
	}

	.project-title-link::after {
		position: absolute;
		inset: 0;
		z-index: 2;
		content: '';
	}

	.project-summary {
		max-width: 48ch;
		color: var(--text-soft);
		font-size: 0.9rem;
		line-height: 1.72;
	}

	.project-tags {
		display: flex;
		flex-wrap: wrap;
		gap: 0.4rem;
		margin-top: auto;
		padding: 0.35rem 0 0;
		list-style: none;
	}

	.project-cta {
		display: inline-flex;
		align-items: center;
		align-self: flex-start;
		gap: 0.45rem;
		min-height: 28px;
		color: var(--text);
		font-size: 0.75rem;
		font-weight: 650;
		letter-spacing: 0.005em;
	}

	.project-cta :global(svg) {
		transition: transform 220ms var(--ease-out);
	}

	.project-card:hover .project-cta :global(svg) {
		transform: translateX(4px);
	}

	.project-card--spotlight {
		display: grid;
		grid-template-columns: minmax(0, 1.04fr) minmax(0, 0.96fr);
		grid-template-areas: 'copy art';
		align-items: stretch;
		gap: clamp(1.5rem, 4vw, 4rem);
		padding: clamp(0.8rem, 1.5vw, 1.15rem);
	}

	.project-card--spotlight .project-copy {
		grid-area: copy;
		justify-content: center;
		gap: 1.15rem;
		padding: clamp(1.4rem, 2.8vw, 3.1rem) 0 clamp(1.4rem, 2.8vw, 3.1rem)
			clamp(1rem, 2.5vw, 2.3rem);
	}

	.project-card--spotlight .project-art {
		grid-area: art;
		min-height: 360px;
		aspect-ratio: auto;
	}

	.project-card--spotlight .project-title {
		font-size: clamp(2.75rem, 4.8vw, 4.8rem);
		line-height: 0.93;
		letter-spacing: -0.038em;
	}

	.project-card--spotlight .project-summary {
		max-width: 42ch;
		font-size: clamp(0.97rem, 1.35vw, 1.075rem);
		line-height: 1.76;
	}

	.project-card--spotlight .project-tags {
		margin-top: 0.2rem;
	}

	@media (max-width: 900px) {
		.project-card--spotlight {
			grid-template-columns: 1fr;
			grid-template-areas:
				'art'
				'copy';
			gap: 1.2rem;
		}

		.project-card--spotlight .project-art {
			min-height: 0;
			aspect-ratio: 16 / 10;
		}

		.project-card--spotlight .project-copy {
			gap: 0.9rem;
			padding: 0.25rem 0.55rem 0.9rem;
		}

		.project-card--spotlight .project-tags {
			margin-top: auto;
		}
	}
</style>
