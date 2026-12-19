<script lang="ts">
	import { icons, type IconName } from '#lib/icon-paths';

	interface Props {
		name: IconName;
		size?: number;
		strokeWidth?: number;
		class?: string;
	}

	let { name, size = 20, strokeWidth = 1.75, class: className = '' }: Props = $props();
</script>

<svg
	width={size}
	height={size}
	viewBox="0 0 24 24"
	fill="none"
	stroke="currentColor"
	stroke-width={strokeWidth}
	stroke-linecap="round"
	stroke-linejoin="round"
	aria-hidden="true"
	focusable="false"
	class={className}
>
	{#each icons[name] as shape (shape.d ?? `${shape.cx}-${shape.cy}-${shape.r}`)}
		{#if shape.d}
			<path d={shape.d} />
		{:else}
			<circle cx={shape.cx} cy={shape.cy} r={shape.r} />
		{/if}
	{/each}
</svg>
