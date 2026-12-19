<script lang="ts">
	import { site } from '#lib/config/site';

	interface Props {
		title: string;
	}

	let { title }: Props = $props();

	const fullTitle = $derived(`${title} · ${site.name}`);
</script>

<svelte:head>
	<title>{fullTitle}</title>
	<meta name="description" content={site.description} />
	<meta name="robots" content="noindex, nofollow" />
</svelte:head>
