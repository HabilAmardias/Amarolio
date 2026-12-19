<script lang="ts">
	import { site } from '#lib/site';

	let {
		title,
		description = site.description,
		path = '/',
		type = 'website',
		image = site.ogImage,
		imageAlt = site.ogImageAlt,
		noindex = false,
		jsonLd = []
	}: {
		title: string;
		description?: string;
		path?: string;
		type?: 'website' | 'profile' | 'article';
		image?: string;
		imageAlt?: string;
		noindex?: boolean;
		jsonLd?: Record<string, unknown>[];
	} = $props();

	const canonical = $derived(`${site.url}${path}`);
	const imageUrl = $derived(image.startsWith('http') ? image : `${site.url}${image}`);
	const jsonLdItems = $derived(
		jsonLd.map((item) => JSON.stringify(item).replace(/</g, '\\u003c'))
	);
</script>

<svelte:head>
	<title>{title}</title>
	<meta name="description" content={description} />
	<meta name="robots" content={noindex ? 'noindex, follow' : 'index, follow'} />
	<link rel="canonical" href={canonical} />

	<meta property="og:type" content={type} />
	<meta property="og:site_name" content={site.name} />
	<meta property="og:title" content={title} />
	<meta property="og:description" content={description} />
	<meta property="og:url" content={canonical} />
	<meta property="og:image" content={imageUrl} />
	<meta property="og:image:width" content="1200" />
	<meta property="og:image:height" content="630" />
	<meta property="og:image:alt" content={imageAlt} />
	<meta property="og:locale" content={site.locale} />

	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content={title} />
	<meta name="twitter:description" content={description} />
	<meta name="twitter:image" content={imageUrl} />
	<meta name="twitter:image:alt" content={imageAlt} />

	{#each jsonLdItems as item, index (index)}
		<svelte:element this={'script'} type="application/ld+json">{item}</svelte:element>
	{/each}
</svelte:head>
