<script lang="ts">
	import ExperienceItem from '#lib/components/ExperienceItem.svelte';
	import EducationCard from '#lib/components/EducationCard.svelte';
	import Hero from '#lib/components/Hero.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import ProjectCard from '#lib/components/ProjectCard.svelte';
	import SectionHeading from '#lib/components/SectionHeading.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import { experiences } from '#lib/data/experience';
	import { profile } from '#lib/data/profile';
	import { featuredProjects, projects } from '#lib/data/projects';
	import { skillGroups } from '#lib/data/skills';
	import { site } from '#lib/site';

	const [leadProject, ...secondaryProjects] = featuredProjects;
	const jsonLd: Record<string, unknown>[] = [
		{
			'@context': 'https://schema.org',
			'@type': 'WebSite',
			name: site.name,
			url: site.url,
			description: site.description,
			inLanguage: 'en'
		},
		{
			'@context': 'https://schema.org',
			'@type': 'ProfilePage',
			url: site.url,
			name: `${profile.name} · Portfolio`,
			mainEntity: {
				'@type': 'Person',
				name: profile.name,
				url: site.url,
				jobTitle: profile.headline,
				description: profile.intro,
				email: profile.email,
				alumniOf: {
					'@type': 'CollegeOrUniversity',
					name: 'Universitas Indonesia'
				},
				worksFor: {
					'@type': 'Organization',
					name: 'Bank Rakyat Indonesia (Persero) Tbk'
				},
				sameAs: profile.socials
					.filter((social) => social.href.startsWith('http'))
					.map((social) => social.href),
				knowsAbout: skillGroups.flatMap((group) => group.items)
			}
		}
	];
</script>

<Seo
	title={`${profile.name} | Application security & software engineer`}
	description={site.description}
	path="/"
	type="profile"
	{jsonLd}
/>

<Hero />

<section id="work" class="section" aria-labelledby="work-title">
	<div class="container">
		<SectionHeading
			eyebrow="01 / Selected work"
			title="Featured projects"
			headingId="work-title"
			description="Four builds that show the range: a shared platform, two product apps, and a Vision Transformer experiment. Each case study covers the problem, the build, and what I took away from it."
		/>

		<div class="featured-stack">
			{#if leadProject}
				<ProjectCard project={leadProject} spotlight />
			{/if}

			<div class="featured-grid">
				{#each secondaryProjects as project (project.slug)}
					<ProjectCard {project} />
				{/each}
			</div>
		</div>

		<div class="section-foot">
			<a class="section-link" href="/projects">
				All {projects.length} projects
				<Icon name="arrow-right" size={16} />
			</a>
		</div>
	</div>
</section>

<section id="experience" class="section" aria-labelledby="experience-title">
	<div class="container">
		<SectionHeading
			eyebrow="02 / Experience"
			title="Where I have worked"
			headingId="experience-title"
			description="Three roles across banking security, internal finance systems, and full-time engineering training. Here's the short version."
		/>

		<div class="experience-layout">
			<ol class="experience-list">
				{#each experiences as experience, index (experience.id)}
					<li>
						<ExperienceItem {experience} {index} />
					</li>
				{/each}
			</ol>

			<aside class="experience-aside" aria-label="Education">
				<EducationCard />
			</aside>
		</div>

		<div class="section-foot">
			<a class="section-link" href="/experience">
				Read the full experience
				<Icon name="arrow-right" size={16} />
			</a>
		</div>
	</div>
</section>

<section id="skills" class="section" aria-labelledby="skills-title">
	<div class="container">
		<SectionHeading
			eyebrow="03 / Skills"
			title="Skills"
			headingId="skills-title"
			description="Tools grouped by the kind of work they help me do. No scores; just the things I have used and can talk through."
		/>

		<div class="skills-grid">
			{#each skillGroups as group (group.title)}
				<article class="skill-card glass">
					<div class="skill-head">
						<span class="skill-icon" aria-hidden="true">
							<Icon name={group.icon} size={20} />
						</span>
						<h3>{group.title}</h3>
					</div>
					<p class="skill-description">{group.description}</p>
					<ul class="skill-list">
						{#each group.items as item (item)}
							<li class="skill-item">
								<span class="skill-plus" aria-hidden="true">+</span>
								{item}
							</li>
						{/each}
					</ul>
				</article>
			{/each}
		</div>
	</div>
</section>

<style>
	.featured-stack {
		display: grid;
		gap: 1.25rem;
	}

	.featured-grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 1.25rem;
	}

	.section-foot {
		display: flex;
		justify-content: flex-end;
		margin-top: 2rem;
	}

	.skills-grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 1.25rem;
	}

	.skill-card {
		display: grid;
		align-content: start;
		gap: 1rem;
		padding: clamp(1.35rem, 2.6vw, 2.15rem);
		border-radius: var(--radius-lg);
		transition:
			border-color 250ms ease,
			transform 250ms var(--ease-out);
	}

	.skill-card:hover {
		border-color: var(--glass-border-strong);
		transform: translateY(-3px);
	}

	.skill-head {
		display: flex;
		align-items: center;
		gap: 0.8rem;
	}

	.skill-icon {
		display: grid;
		flex: 0 0 auto;
		place-items: center;
		width: 44px;
		height: 44px;
		border: 1px solid var(--glass-border);
		border-radius: 14px;
		background: rgba(220, 241, 233, 0.055);
		color: var(--mint);
	}

	h3 {
		font-family: var(--font-display);
		font-size: clamp(1.65rem, 2.5vw, 2.2rem);
		font-weight: 400;
		line-height: 1.05;
		letter-spacing: -0.022em;
	}

	.skill-description {
		max-width: 53ch;
		color: var(--text-soft);
		font-size: 0.89rem;
		line-height: 1.7;
	}

	.skill-list {
		display: flex;
		flex-wrap: wrap;
		gap: 0.48rem;
		margin-top: 0.2rem;
		padding: 0;
		list-style: none;
	}

	.skill-item {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
		padding: 0.44rem 0.7rem 0.44rem 0.57rem;
		border: 1px solid rgba(220, 241, 233, 0.11);
		border-radius: 10px;
		background: rgba(220, 241, 233, 0.035);
		color: var(--text-soft);
		font-size: 0.76rem;
		font-weight: 600;
		line-height: 1.4;
		transition:
			background-color 200ms ease,
			border-color 200ms ease,
			color 200ms ease;
	}

	.skill-item:hover {
		border-color: rgba(220, 241, 233, 0.22);
		background: rgba(220, 241, 233, 0.07);
		color: var(--text);
	}

	.skill-plus {
		color: var(--mint);
		font-family: var(--font-mono);
		font-size: 0.72rem;
		line-height: 1;
	}

	@media (max-width: 1020px) {
		.featured-grid {
			grid-template-columns: 1fr;
		}
	}

	@media (max-width: 760px) {
		.skills-grid {
			grid-template-columns: 1fr;
		}

		.section-foot {
			justify-content: flex-start;
		}
	}
</style>
