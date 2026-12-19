<script lang="ts">
	import Footer from '#lib/components/Footer.svelte';
	import Nav from '#lib/components/Nav.svelte';
	import type { LayoutProps } from './$types';

	let { data, children }: LayoutProps = $props();
</script>

<Nav signedIn={data.signedIn} />

<main id="main">
	{@render children()}
</main>

<Footer year={data.year} />
