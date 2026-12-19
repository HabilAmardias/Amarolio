<script lang="ts">
	let {
		eyebrow,
		title,
		description,
		headingId,
		level = 2
	}: {
		eyebrow: string;
		title: string;
		description?: string;
		headingId: string;
		level?: 1 | 2;
	} = $props();
</script>

<header class="section-heading">
	<p class="eyebrow">{eyebrow}</p>
	{#if level === 1}
		<h1 id={headingId}>{title}</h1>
	{:else}
		<h2 id={headingId}>{title}</h2>
	{/if}
	{#if description}
		<p class="section-lede">{description}</p>
	{/if}
</header>

<style>
	.section-heading {
		display: grid;
		gap: 0.95rem;
		max-width: 760px;
		margin-bottom: clamp(2.25rem, 4.6vw, 4rem);
	}

	h1,
	h2 {
		font-family: var(--font-display);
		font-weight: 400;
		letter-spacing: -0.032em;
		text-wrap: balance;
	}

	h1 {
		font-size: clamp(3.2rem, 6.5vw, 5.9rem);
		line-height: 0.98;
	}

	h2 {
		font-size: clamp(2.5rem, 4.3vw, 4.25rem);
		line-height: 1.02;
	}

	.section-lede {
		max-width: 60ch;
		color: var(--text-soft);
		font-size: clamp(1rem, 1.35vw, 1.075rem);
		line-height: 1.75;
	}
</style>
