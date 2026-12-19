<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import Seo from '#lib/components/Seo.svelte';

	onMount(() => {
		goto('/categories', { replaceState: true });
	});
</script>

<Seo title="Categories" />

<p class="redirecting">Opening the category console…</p>

<style>
	.redirecting {
		padding: var(--space-xl);
		color: var(--color-muted-foreground);
	}
</style>
