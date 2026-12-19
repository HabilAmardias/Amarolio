<script lang="ts">
	import EducationCard from '#lib/components/EducationCard.svelte';
	import ExperienceItem from '#lib/components/ExperienceItem.svelte';
	import SectionHeading from '#lib/components/SectionHeading.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import { experiences } from '#lib/data/experience';
	import { profile } from '#lib/data/profile';
	import { site } from '#lib/site';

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
					name: 'Experience',
					item: `${site.url}/experience`
				}
			]
		}
	];
</script>

<Seo
	title={`Experience | ${profile.name}`}
	description="Muhammad Habil Amardias's experience across application security at Bank BRI, system development at Indomobil Finance, and training at Sea Labs Indonesia."
	path="/experience"
	{jsonLd}
/>

<section class="page-hero" aria-labelledby="experience-page-title">
	<div class="container">
		<SectionHeading
			eyebrow="Career so far"
			title="Experience"
			headingId="experience-page-title"
			level={1}
			description="I have worked in application security, internal finance systems, and full-time engineering training. This is the longer version of the path, with the work behind each role."
		/>
	</div>
</section>

<section class="experience-section" aria-label="Work experience">
	<div class="container experience-layout">
		<ol class="experience-list">
			{#each experiences as experience, index (experience.id)}
				<li>
					<ExperienceItem {experience} {index} detailed headingLevel={2} />
				</li>
			{/each}
		</ol>

		<aside class="experience-aside" aria-label="Education">
			<EducationCard />
		</aside>
	</div>
</section>

<style>
	.experience-section {
		padding-bottom: clamp(2rem, 4vw, 4rem);
	}
</style>
