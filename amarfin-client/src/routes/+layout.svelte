<script lang="ts">
	import '@fontsource-variable/lora';
	import '@fontsource-variable/raleway';
	import '#lib/styles/tokens.css';
	import '#lib/styles/app.css';
	import ToastViewport from '#lib/components/ToastViewport.svelte';

	let { children } = $props();
</script>

<a class="skip-link" href="#main">Skip to main content</a>

{@render children()}

<ToastViewport />
