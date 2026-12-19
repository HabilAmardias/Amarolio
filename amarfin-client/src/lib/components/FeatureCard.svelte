<script lang="ts">
	import Icon from '#lib/components/Icon.svelte';
	import type { IconName } from '#lib/icon-paths';

	interface Props {
		icon: IconName;
		title: string;
		body: string;
		tint?: 'sage' | 'clay';
	}

	let { icon, title, body, tint = 'sage' }: Props = $props();
</script>

<article class="feature card card--interactive">
	<span class={['icon', tint === 'clay' && 'clay']}>
		<Icon name={icon} size={22} />
	</span>
	<h3>{title}</h3>
	<p>{body}</p>
</article>

<style>
	.feature {
		display: grid;
		gap: 10px;
		align-content: start;
		padding: var(--space-lg);
		height: 100%;
	}

	.icon {
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		border-radius: 14px;
		background: var(--color-primary-soft);
		color: var(--color-primary-strong);
		box-shadow:
			-2px -2px 6px rgba(255, 255, 255, 0.9),
			3px 3px 8px rgba(46, 58, 52, 0.1);
	}

	.icon.clay {
		background: #f3e3da;
		color: #8b4527;
	}

	h3 {
		margin-top: 2px;
	}

	p {
		color: var(--color-foreground-soft);
		font-size: 0.95rem;
		line-height: 1.6;
	}
</style>
