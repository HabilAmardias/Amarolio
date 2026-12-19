<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { errorMessage } from '#lib/utils/format';
	import { toast } from '#lib/stores/toast.svelte';

	interface Props {
		title: string;
		description: string;
		confirmLabel: string;
		busyLabel: string;
		onConfirm: () => Promise<void>;
		onClose: () => void;
	}

	let { title, description, confirmLabel, busyLabel, onConfirm, onClose }: Props = $props();

	let busy = $state(false);
	let cancelButton: HTMLButtonElement | null = $state(null);
	let dialogElement: HTMLDivElement | null = $state(null);

	onMount(() => {
		cancelButton?.focus();
	});

	$effect(() => {
		const previous = document.body.style.overflow;
		document.body.style.overflow = 'hidden';

		return () => {
			document.body.style.overflow = previous;
		};
	});

	function handleKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			if (!busy) {
				event.preventDefault();
				onClose();
			}
			return;
		}

		if (event.key !== 'Tab' || !dialogElement) return;

		const focusable = dialogElement.querySelectorAll<HTMLElement>(
			'button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), a[href]'
		);

		if (focusable.length === 0) return;

		const first = focusable[0];
		const last = focusable[focusable.length - 1];

		if (event.shiftKey && document.activeElement === first) {
			event.preventDefault();
			last.focus();
		} else if (!event.shiftKey && document.activeElement === last) {
			event.preventDefault();
			first.focus();
		}
	}

	async function confirm() {
		busy = true;

		try {
			await onConfirm();
		} catch (cause) {
			toast.error(errorMessage(cause));
		} finally {
			busy = false;
		}
	}
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="layer">
	<button
		class="backdrop"
		type="button"
		aria-label="Close dialog"
		onclick={onClose}
		disabled={busy}
	></button>

	<div
		class="dialog"
		role="alertdialog"
		aria-modal="true"
		aria-labelledby="confirm-dialog-title"
		aria-describedby="confirm-dialog-description"
		bind:this={dialogElement}
	>
		<header class="dialog-head">
			<div>
				<p class="eyebrow">Confirm</p>
				<h2 id="confirm-dialog-title">{title}</h2>
			</div>
			<span class="icon" aria-hidden="true"><Icon name="trash" size={18} /></span>
		</header>

		<p id="confirm-dialog-description" class="description">{description}</p>

		<footer class="actions">
			<button
				class="btn btn--quiet"
				type="button"
				bind:this={cancelButton}
				onclick={onClose}
				disabled={busy}
			>
				Keep it
			</button>
			<button class="btn btn--danger" type="button" onclick={confirm} disabled={busy}>
				{#if busy}
					<Icon name="loading" size={16} class="spin" />
					{busyLabel}
				{:else}
					<Icon name="trash" size={16} />
					{confirmLabel}
				{/if}
			</button>
		</footer>
	</div>
</div>

<style>
	.layer {
		position: fixed;
		inset: 0;
		z-index: 95;
		display: grid;
		place-items: center;
		padding: 16px;
	}

	.backdrop {
		position: absolute;
		inset: 0;
		border: 0;
		background: rgba(30, 42, 38, 0.38);
		backdrop-filter: blur(4px);
		cursor: pointer;
	}

	.dialog {
		position: relative;
		width: min(100%, 460px);
		display: grid;
		gap: var(--space-md);
		padding: clamp(20px, 3vw, 28px);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-xl);
		background: var(--color-surface);
		box-shadow: var(--shadow-floating);
	}

	.dialog-head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 12px;
	}

	.dialog-head h2 {
		margin-top: 2px;
		font-size: 1.3rem;
	}

	.icon {
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		flex: none;
		border-radius: 12px;
		background: #f6e8e4;
		color: var(--color-destructive);
	}

	.description {
		font-size: 0.92rem;
		color: var(--color-foreground-soft);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: var(--space-sm);
		padding-top: var(--space-sm);
		border-top: 1px solid var(--color-border);
	}
</style>
