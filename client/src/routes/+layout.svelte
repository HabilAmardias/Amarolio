<script lang="ts">
	import '@fontsource-variable/manrope/wght.css';
	import '@fontsource-variable/newsreader/wght.css';
	import '@fontsource-variable/newsreader/wght-italic.css';
	import '#lib/styles/tokens.css';
	import '#lib/styles/app.css';
	import ContactCta from '#lib/components/ContactCta.svelte';
	import SiteFooter from '#lib/components/SiteFooter.svelte';
	import SiteHeader from '#lib/components/SiteHeader.svelte';
	import { profile } from '#lib/data/profile';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
</script>

<svelte:head>
	<meta name="author" content={profile.name} />
</svelte:head>

<div class="site-atmosphere" aria-hidden="true"></div>
<a class="skip-link" href="#main-content">Skip to main content</a>

<SiteHeader />

<main id="main-content" tabindex="-1">
	{@render children()}
	<ContactCta />
</main>

<SiteFooter year={data.year} />
