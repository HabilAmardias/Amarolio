<script lang="ts">
	import { page } from '$app/state';
	import { site } from '#lib/config/site';

	interface Props {
		title: string;
		description: string;
		image?: string;
		type?: 'website' | 'article';
		jsonLd?: Record<string, unknown> | Record<string, unknown>[];
		noindex?: boolean;
	}

	let {
		title,
		description,
		image = '/og.png',
		type = 'website',
		jsonLd,
		noindex = false
	}: Props = $props();

	const canonical = $derived(`${site.url}${page.url.pathname === '/' ? '/' : page.url.pathname}`);
	const socialImage = $derived(image.startsWith('http') ? image : `${site.url}${image}`);

	const structuredData = $derived(
		jsonLd
			? JSON.stringify(jsonLd).replace(/</g, '\\u003c')
			: null
	);
</script>

<svelte:head>
	<title>{title}</title>
	<meta name="description" content={description} />
	<link rel="canonical" href={canonical} />

	{#if noindex}
		<meta name="robots" content="noindex, nofollow" />
	{:else}
		<meta name="robots" content="index, follow, max-image-preview:large" />
	{/if}

	<meta property="og:type" content={type} />
	<meta property="og:site_name" content={site.name} />
	<meta property="og:title" content={title} />
	<meta property="og:description" content={description} />
	<meta property="og:url" content={canonical} />
	<meta property="og:image" content={socialImage} />
	<meta property="og:image:width" content="1200" />
	<meta property="og:image:height" content="630" />
	<meta property="og:image:alt" content="Amarfin — a calm personal finance dashboard" />
	<meta property="og:locale" content="en_US" />

	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content={title} />
	<meta name="twitter:description" content={description} />
	<meta name="twitter:image" content={socialImage} />

	{#if structuredData}
		{@html `<script type="application/ld+json">${structuredData}</script>`}
	{/if}
</svelte:head>
