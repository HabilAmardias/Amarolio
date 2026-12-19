<script lang="ts">
	interface Props {
		href?: string;
		size?: 'sm' | 'md';
		inverted?: boolean;
	}

	let { href = '/', size = 'md', inverted = false }: Props = $props();
</script>

<a class={['brand', `brand--${size}`, inverted && 'inverted']} {href} aria-label="Amarfin home">
	<span class="mark" aria-hidden="true">
		<svg viewBox="0 0 64 64" role="presentation" focusable="false">
			<rect x="1" y="1" width="62" height="62" rx="18" fill="currentColor" opacity="0.08"></rect>
			<path
				d="M21 41c0-9.4 4.9-15 11-15s11 5.6 11 15"
				fill="none"
				stroke="currentColor"
				stroke-width="4.5"
				stroke-linecap="round"></path>
			<circle cx="32" cy="43" r="2.8" fill="currentColor"></circle>
		</svg>
	</span>
	<span class="wordmark">amarfin</span>
</a>

<style>
	.brand {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		color: var(--color-foreground);
		text-decoration: none;
		border-radius: var(--radius-md);
	}

	.brand:focus-visible {
		outline: none;
		box-shadow: var(--ring-focus);
	}

	.brand:hover {
		color: var(--color-foreground);
	}

	.mark {
		display: grid;
		place-items: center;
		width: 38px;
		height: 38px;
		color: var(--color-primary);
		background: var(--color-surface);
		border-radius: 12px;
		box-shadow:
			-3px -3px 8px rgba(255, 255, 255, 0.9),
			4px 4px 10px rgba(46, 58, 52, 0.12);
	}

	.mark svg {
		width: 32px;
		height: 32px;
	}

	.wordmark {
		font-family: var(--font-display);
		font-size: 1.32rem;
		font-weight: 600;
		letter-spacing: -0.02em;
		line-height: 1;
	}

	.brand--sm .mark {
		width: 30px;
		height: 30px;
		border-radius: 9px;
	}

	.brand--sm .mark svg {
		width: 26px;
		height: 26px;
	}

	.brand--sm .wordmark {
		font-size: 1.08rem;
	}

	.inverted {
		color: var(--color-background);
	}

	.inverted .mark {
		color: var(--color-primary-soft);
		background: rgba(255, 255, 255, 0.12);
		box-shadow: none;
	}
</style>
