<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import type { Experience } from '#lib/types';

	let {
		experience,
		index,
		detailed = false,
		headingLevel = 3
	}: {
		experience: Experience;
		index: number;
		detailed?: boolean;
		headingLevel?: 2 | 3;
	} = $props();
</script>

<article class="experience glass" aria-labelledby={`${experience.id}-title`}>
	<span class="experience-number" aria-hidden="true">{String(index + 1).padStart(2, '0')}</span>

	<div class="experience-main">
		<div class="experience-heading">
			<p class="company-row">
				<span class="company">{experience.company}</span>
				{#if experience.current}
					<span class="current-badge">
						<span class="status-dot" aria-hidden="true"></span>
						Current
					</span>
				{/if}
			</p>
			{#if headingLevel === 2}
				<h2 id={`${experience.id}-title`} class="experience-title">{experience.role}</h2>
			{:else}
				<h3 id={`${experience.id}-title`} class="experience-title">{experience.role}</h3>
			{/if}
			{#if experience.team}
				<p class="team">{experience.team}</p>
			{/if}
		</div>

		<div class="experience-when">
			<span>
				<Icon name="calendar" size={14} />
				{experience.period}
			</span>
			<span>
				<Icon name="map-pin" size={14} />
				{experience.location}
			</span>
		</div>

		<p class="experience-summary">{experience.summary}</p>

		{#if detailed}
			<ul class="experience-highlights">
				{#each experience.highlights as highlight (highlight)}
					<li>
						<span class="bullet" aria-hidden="true">
							<Icon name="check" size={14} strokeWidth={2} />
						</span>
						<span>{highlight}</span>
					</li>
				{/each}
			</ul>
		{/if}

		<ul class="experience-tags" aria-label="Focus areas">
			{#each experience.tags as tag (tag)}
				<li class="tag">{tag}</li>
			{/each}
		</ul>
	</div>
</article>

<style>
	.experience {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr);
		gap: 1.15rem;
		padding: clamp(1.35rem, 2.8vw, 2.25rem);
		border-radius: var(--radius-lg);
		transition:
			border-color 250ms ease,
			transform 250ms var(--ease-out);
	}

	.experience:hover {
		border-color: var(--glass-border-strong);
		transform: translateY(-2px);
	}

	.experience-number {
		padding-top: 0.38rem;
		color: var(--mint);
		font-family: var(--font-mono);
		font-size: 0.62rem;
		letter-spacing: 0.1em;
	}

	.experience-main {
		min-width: 0;
	}

	.experience-heading {
		display: grid;
		gap: 0.35rem;
	}

	.company-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem 0.8rem;
	}

	.company {
		color: var(--text-soft);
		font-size: 0.78rem;
		font-weight: 650;
		letter-spacing: 0.005em;
	}

	.current-badge {
		display: inline-flex;
		align-items: center;
		gap: 0.38rem;
		padding: 0.19rem 0.55rem;
		border: 1px solid rgba(183, 227, 211, 0.2);
		border-radius: 999px;
		background: rgba(183, 227, 211, 0.065);
		color: var(--mint);
		font-family: var(--font-mono);
		font-size: 0.57rem;
		letter-spacing: 0.1em;
		line-height: 1.35;
		text-transform: uppercase;
	}

	.status-dot {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: var(--mint);
		box-shadow: 0 0 0 3px rgba(183, 227, 211, 0.1);
	}

	.experience-title {
		max-width: 34ch;
		font-family: var(--font-display);
		font-size: clamp(1.65rem, 2.8vw, 2.35rem);
		font-weight: 400;
		line-height: 1.08;
		letter-spacing: -0.022em;
		text-wrap: balance;
	}

	.team {
		color: var(--text-faint);
		font-size: 0.79rem;
		line-height: 1.6;
	}

	.experience-when {
		display: flex;
		flex-wrap: wrap;
		gap: 0.35rem 1.1rem;
		margin-top: 0.95rem;
		color: var(--text-faint);
		font-size: 0.74rem;
		font-weight: 600;
	}

	.experience-when span {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
	}

	.experience-summary {
		max-width: 68ch;
		margin-top: 1rem;
		color: var(--text-soft);
		font-size: 0.93rem;
		line-height: 1.75;
	}

	.experience-highlights {
		display: grid;
		gap: 0.65rem;
		max-width: 75ch;
		margin-top: 1.2rem;
		padding: 0;
		list-style: none;
	}

	.experience-highlights li {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr);
		gap: 0.65rem;
		align-items: start;
		color: var(--text-soft);
		font-size: 0.89rem;
		line-height: 1.68;
	}

	.bullet {
		display: grid;
		place-items: center;
		width: 20px;
		height: 20px;
		margin-top: 0.18rem;
		border-radius: 50%;
		color: var(--mint);
		background: rgba(183, 227, 211, 0.08);
	}

	.experience-tags {
		display: flex;
		flex-wrap: wrap;
		gap: 0.45rem;
		margin-top: 1.2rem;
		padding: 0;
		list-style: none;
	}

	@media (max-width: 640px) {
		.experience {
			grid-template-columns: 1fr;
			gap: 0.85rem;
		}

		.experience-number {
			padding-top: 0;
		}
	}
</style>
