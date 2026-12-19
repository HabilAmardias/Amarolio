<script lang="ts">
	import AdminShell from '#lib/components/AdminShell.svelte';

	let { children } = $props();
</script>

<AdminShell>
	{@render children()}
</AdminShell>
