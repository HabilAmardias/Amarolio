<script lang="ts">
	import { onMount, tick } from 'svelte';
	import Seo from '#lib/components/Seo.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import AppHeader from '#lib/components/app/AppHeader.svelte';
	import TransactionList from '#lib/components/app/TransactionList.svelte';
	import TransactionDialog from '#lib/components/app/TransactionDialog.svelte';
	import ConfirmDialog from '#lib/components/app/ConfirmDialog.svelte';
	import { finance } from '#lib/stores/finance.svelte';
	import { toast } from '#lib/stores/toast.svelte';
	import { TRANSACTION_PAGE_SIZES } from '#lib/api/finance';
	import type { Transaction } from '#lib/api/types';
	import { formatMoney } from '#lib/utils/format';

	let dialogOpen = $state(false);
	let editing = $state<Transaction | null>(null);
	let confirmTarget = $state<Transaction | null>(null);
	let dialogTrigger: HTMLElement | null = null;
	let confirmTrigger: HTMLElement | null = null;

	const phase = $derived(finance.phase);
	const ready = $derived(phase === 'ready');

	onMount(() => {
		void initialize();
	});

	async function initialize() {
		await finance.ensureLoaded();

		if (finance.phase === 'ready' && !finance.pageLoaded) {
			await finance.loadTransactionsPage(0);
		}
	}

	function restoreFocus(trigger: HTMLElement | null) {
		const target =
			trigger && document.contains(trigger)
				? trigger
				: document.getElementById('add-transaction-btn');

		target?.focus();
	}

	function openCreate(trigger: HTMLElement | null = null) {
		if (finance.mutating || finance.pageLoading || !finance.pageLoaded || finance.pageError) return;
		editing = null;
		dialogTrigger = trigger ?? document.getElementById('add-transaction-btn');
		dialogOpen = true;
	}

	function openEdit(transaction: Transaction, trigger: HTMLElement | null) {
		if (finance.mutating) return;
		editing = transaction;
		dialogTrigger = trigger;
		dialogOpen = true;
	}

	async function closeDialog() {
		const trigger = dialogTrigger;
		dialogOpen = false;
		editing = null;
		dialogTrigger = null;
		await tick();
		restoreFocus(trigger);
	}

	async function save(input: {
		amount: number;
		transaction_category_id: string | null;
		description: string;
	}) {
		if (editing) {
			await finance.editTransaction(editing.id, input);
			toast.success('Transaction updated.');
		} else {
			await finance.addTransaction(input);
			toast.success('Transaction added.');
		}

		await closeDialog();
	}

	function openDelete(transaction: Transaction, trigger: HTMLElement | null) {
		if (finance.mutating) return;
		confirmTarget = transaction;
		confirmTrigger = trigger;
	}

	async function closeConfirm() {
		const trigger = confirmTrigger;
		confirmTarget = null;
		confirmTrigger = null;
		await tick();
		restoreFocus(trigger);
	}

	async function confirmDelete() {
		if (!confirmTarget) return;

		await finance.removeTransaction(confirmTarget.id);
		toast.success('Transaction deleted.');
		await closeConfirm();
	}

	async function changePageSize(event: Event) {
		const size = Number((event.currentTarget as HTMLSelectElement).value);
		await finance.setTransactionPageSize(size);
	}
</script>

<Seo title="Transactions — Amarfin" description="Your private Amarfin transactions." noindex />

<AppHeader username={finance.user?.username ?? '…'} />

<main id="main" class="container workspace">
	<section class="page-head" aria-labelledby="page-title">
		<div>
			<p class="eyebrow">Records</p>
			<h1 id="page-title">Transactions</h1>
			<p class="page-sub">
				{#if ready}
					Page {finance.currentPageNumber} · {finance.pageEntries.length} shown
				{:else}
					Your income and spending
				{/if}
			</p>
		</div>

		<button
			id="add-transaction-btn"
			class="btn btn--primary"
			type="button"
			onclick={(event) => openCreate(event.currentTarget)}
			disabled={!ready ||
				!finance.pageLoaded ||
				finance.pageLoading ||
				Boolean(finance.pageError) ||
				dialogOpen ||
				confirmTarget !== null ||
				finance.mutating}
		>
			<Icon name="plus" size={17} />
			Add transaction
		</button>
	</section>

	{#if phase === 'loading' || phase === 'idle'}
		<div class="skeletons" aria-busy="true" aria-label="Loading your transactions">
			<span class="skeleton skeleton-toolbar"></span>
			<span class="skeleton skeleton-list"></span>
			<span class="skeleton skeleton-list"></span>
		</div>
	{:else if phase === 'anonymous'}
		<div class="panel state-panel" role="status">
			<span class="state-icon" aria-hidden="true">
				<Icon name="loading" size={22} class="spin" />
			</span>
			<div>
				<h2>Taking you to Amarolio Account…</h2>
				<p>Sign in once and you will come straight back to your transactions.</p>
			</div>
			<a class="btn btn--primary" href="/login">Continue to sign in</a>
		</div>
	{:else if phase === 'error'}
		<div class="panel state-panel" role="alert">
			<span class="state-icon state-icon--danger" aria-hidden="true">
				<Icon name="alert" size={22} />
			</span>
			<div>
				<h2>We could not load your transactions</h2>
			</div>
			<button class="btn btn--primary" type="button" onclick={() => finance.load()}>
				<Icon name="refresh" size={16} />
				Try again
			</button>
		</div>
	{:else}
		<div class="toolbar">
			<div class="rows-field">
				<label class="label" for="page-size">Rows per page</label>
				<select
					id="page-size"
					class="select"
					value={finance.pageSize}
					onchange={changePageSize}
					disabled={finance.pageLoading || finance.mutating}
				>
					{#each TRANSACTION_PAGE_SIZES as size (size)}
						<option value={size}>{size}</option>
					{/each}
				</select>
			</div>

			<nav class="pager" aria-label="Transaction pages">
				<button
					class="btn btn--quiet btn--sm"
					type="button"
					disabled={!finance.hasPreviousPage || finance.pageLoading || finance.mutating}
					onclick={() => finance.previousTransactionsPage()}
				>
					<Icon name="chevron" size={16} class="chevron-prev" />
					Previous
				</button>

				<span class="page-number" aria-live="polite">Page {finance.currentPageNumber}</span>

				<button
					class="btn btn--quiet btn--sm"
					type="button"
					disabled={!finance.hasNextPage || finance.pageLoading || finance.mutating}
					onclick={() => finance.nextTransactionsPage()}
				>
					Next
					<Icon name="chevron" size={16} class="chevron-next" />
				</button>
			</nav>
		</div>

		{#if finance.pageError}
			<div class="panel state-panel error-panel" role="alert">
				<span class="state-icon state-icon--danger" aria-hidden="true">
					<Icon name="alert" size={22} />
				</span>
				<div>
					<h2>We could not load this page</h2>
				</div>
				<button
					class="btn btn--primary"
					type="button"
					onclick={() => finance.loadTransactionsPage(finance.pageIndex)}
				>
					<Icon name="refresh" size={16} />
					Try again
				</button>
			</div>
		{:else if !finance.pageLoaded || finance.pageLoading}
			<div class="panel loading-panel" role="status" aria-live="polite">
				<Icon name="loading" size={22} class="spin" />
				<span>Loading transactions…</span>
			</div>
		{:else}
			<TransactionList
				transactions={finance.pageEntries}
				busy={finance.mutating}
				onEdit={openEdit}
				onDelete={openDelete}
				onAdd={() => openCreate()}
			/>
		{/if}

		{#if dialogOpen}
			{#key editing?.id ?? 'new'}
				<TransactionDialog
					mode={editing ? 'edit' : 'create'}
					initial={editing}
					categories={finance.categories}
					busy={finance.mutating}
					onSave={save}
					onClose={closeDialog}
				/>
			{/key}
		{/if}

		{#if confirmTarget}
			<ConfirmDialog
				title="Delete transaction?"
				description={`Delete “${confirmTarget.description}” (${formatMoney(confirmTarget.amount)})? This cannot be undone.`}
				confirmLabel="Delete transaction"
				busyLabel="Deleting…"
				onConfirm={confirmDelete}
				onClose={closeConfirm}
			/>
		{/if}
	{/if}
</main>

<style>
	.workspace {
		padding-block: var(--space-xl) var(--space-3xl);
		display: grid;
		gap: var(--space-lg);
	}

	.page-head {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: space-between;
		gap: var(--space-md);
	}

	.page-head h1 {
		margin-top: 4px;
		font-size: clamp(1.8rem, 1.3rem + 1.8vw, 2.6rem);
	}

	.page-sub {
		margin-top: 6px;
		font-size: 0.86rem;
		color: var(--color-muted-foreground);
	}

	.toolbar {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: space-between;
		gap: var(--space-md);
		padding: 12px 16px;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-lg);
		background: var(--color-surface);
		box-shadow: var(--shadow-raised);
	}

	.rows-field {
		display: grid;
		gap: 4px;
	}

	.rows-field .select {
		min-width: 92px;
	}

	.pager {
		display: flex;
		align-items: center;
		gap: 8px;
	}

	.pager .btn {
		min-height: 44px;
	}

	.page-number {
		min-width: 64px;
		text-align: center;
		font-size: 0.82rem;
		font-weight: 600;
		color: var(--color-foreground-soft);
	}

	.pager :global(.chevron-prev) {
		transform: rotate(90deg);
	}

	.pager :global(.chevron-next) {
		transform: rotate(-90deg);
	}

	.loading-panel {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 10px;
		min-height: 180px;
		font-size: 0.9rem;
		color: var(--color-foreground-soft);
	}

	.state-panel {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-md);
	}

	.state-panel h2 {
		font-size: 1.3rem;
	}

	.state-panel p {
		margin-top: 4px;
		font-size: 0.9rem;
		color: var(--color-foreground-soft);
		max-width: 52ch;
	}

	.error-panel {
		border-color: #e4c6bf;
	}

	.state-icon {
		display: grid;
		place-items: center;
		width: 48px;
		height: 48px;
		flex: none;
		border-radius: 14px;
		background: var(--color-primary-soft);
		color: var(--color-primary-strong);
	}

	.state-icon--danger {
		background: #f6e8e4;
		color: var(--color-destructive);
	}

	.skeletons {
		display: grid;
		gap: var(--space-md);
	}

	.skeleton-toolbar {
		height: 76px;
		border-radius: var(--radius-lg);
	}

	.skeleton-list {
		height: 240px;
		border-radius: var(--radius-lg);
	}

	@media (max-width: 620px) {
		.toolbar {
			align-items: stretch;
		}

		.rows-field {
			width: 100%;
		}

		.rows-field .select {
			width: 100%;
		}

		.pager {
			width: 100%;
			justify-content: space-between;
		}
	}
</style>
