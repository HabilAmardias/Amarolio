<script lang="ts">
	import { onMount } from 'svelte';
	import Seo from '#lib/components/Seo.svelte';
	import Icon from '#lib/components/Icon.svelte';
	import { admin } from '#lib/stores/admin.svelte';
	import type { TransactionCategory } from '#lib/api/types';
	import { errorMessage } from '#lib/utils/format';

	let newName = $state('');
	let editingId = $state<string | null>(null);
	let editingName = $state('');
	let pendingDelete = $state<string | null>(null);
	let notice = $state('');
	let error = $state('');
	let working = $state(false);

	onMount(() => {
		admin.load();
	});

	const phase = $derived(admin.phase);
	const busy = $derived(admin.mutating || working);

	function validName(value: string): boolean {
		return /^[A-Za-z ]{3,255}$/.test(value.trim());
	}

	async function create(event: SubmitEvent) {
		event.preventDefault();
		const name = newName.trim();

		if (!validName(name)) {
			error = 'Use at least 3 letters or spaces — numbers and symbols are rejected by the API.';
			return;
		}

		error = '';
		working = true;

		try {
			await admin.addCategory(name);
			newName = '';
			notice = 'Category created.';
		} catch (cause) {
			error = errorMessage(cause);
		} finally {
			working = false;
		}
	}

	function startEdit(category: TransactionCategory) {
		editingId = category.id;
		editingName = category.category_name;
		pendingDelete = null;
		error = '';
	}

	async function saveEdit(id: string) {
		const name = editingName.trim();

		if (!validName(name)) {
			error = 'Use at least 3 letters or spaces — numbers and symbols are rejected by the API.';
			return;
		}

		error = '';
		working = true;

		try {
			await admin.renameCategory(id, name);
			editingId = null;
			notice = 'Category renamed.';
		} catch (cause) {
			error = errorMessage(cause);
		} finally {
			working = false;
		}
	}

	async function confirmDelete(id: string) {
		error = '';
		working = true;

		try {
			await admin.removeCategory(id);
			pendingDelete = null;
			notice = 'Category deleted.';
		} catch (cause) {
			error = errorMessage(cause);
		} finally {
			working = false;
		}
	}
</script>

<Seo title="Categories" />

<header class="page-head">
	<div>
		<p class="eyebrow">Taxonomy</p>
		<h1>Categories</h1>
		<p class="sub">
			{admin.categoryCount} categories · create, rename, or retire them here
		</p>
	</div>
</header>

{#if notice}
	<div class="notice" role="status">
		<Icon name="check" size={15} />
		<p>{notice}</p>
		<button
			class="btn btn--quiet btn--sm"
			type="button"
			aria-label="Dismiss message"
			onclick={() => (notice = '')}
		>
			<Icon name="close" size={14} />
		</button>
	</div>
{/if}

{#if error}
	<p class="error-text" role="alert">{error}</p>
{/if}

{#if phase === 'loading' || phase === 'idle'}
	<span class="skeleton table-skeleton" aria-busy="true" aria-label="Loading categories"></span>
{:else if phase === 'anonymous'}
	<div class="panel state" role="status">
		<span class="state-icon" aria-hidden="true"><Icon name="loading" size={20} class="spin" /></span>
		<div>
			<h2>Taking you to Amarolio Account…</h2>
			<p>Sign in once and you will come straight back to the category console.</p>
		</div>
		<a class="btn" href="/login">Continue</a>
	</div>
{:else if phase === 'error'}
	<div class="panel state" role="alert">
		<span class="state-icon danger" aria-hidden="true"><Icon name="alert" size={20} /></span>
		<div>
			<h2>Could not load categories</h2>
			<p>{admin.errorMessage}</p>
		</div>
		<button class="btn" type="button" onclick={() => admin.load(true)}>
			<Icon name="refresh" size={15} />
			Retry
		</button>
	</div>
{:else}
	<div class="layout">
		<section class="panel create" aria-labelledby="create-title">
			<h2 id="create-title">New category</h2>
			<p>Letters and spaces only. Spaces are stored as underscores.</p>

			<form onsubmit={create}>
				<div class="field">
					<label class="label" for="category-name">Category name</label>
					<input
						id="category-name"
						class="input"
						type="text"
						maxlength="255"
						pattern={'[A-Za-z ]{3,255}'}
						title="At least 3 letters or spaces"
						placeholder="Pets, rent, savings…"
						bind:value={newName}
						disabled={busy}
					/>
					<span class="hint">3–255 characters; spaces become underscores.</span>
				</div>
				<button class="btn btn--primary" type="submit" disabled={busy}>
					<Icon name="plus" size={15} />
					Create category
				</button>
			</form>
		</section>

		<section class="panel table-panel" aria-labelledby="list-title">
			<header class="table-head">
				<div>
					<h2 id="list-title">All categories</h2>
					<p>Every category, ready to rename or delete.</p>
				</div>
				<Icon name="tags" size={18} />
			</header>

			<div class="table-wrap">
				<table>
					<caption class="sr-only">Transaction categories</caption>
					<thead>
						<tr>
							<th scope="col">Category</th>
							<th scope="col"><span class="sr-only">Actions</span></th>
						</tr>
					</thead>
					<tbody>
						{#each admin.categories as category (category.id)}
							<tr>
								{#if editingId === category.id}
									<td>
										<label class="sr-only" for="rename-{category.id}">Rename category</label>
										<input
											id="rename-{category.id}"
											class="input"
											type="text"
											maxlength="255"
											pattern={'[A-Za-z ]{3,255}'}
											title="At least 3 letters or spaces"
											bind:value={editingName}
											disabled={busy}
										/>
									</td>
									<td class="actions">
										<button
											class="btn btn--primary btn--sm"
											type="button"
											disabled={busy}
											onclick={() => saveEdit(category.id)}
										>
											Save
										</button>
										<button
											class="btn btn--quiet btn--sm"
											type="button"
											disabled={busy}
											onclick={() => (editingId = null)}
										>
											Cancel
										</button>
									</td>
								{:else if pendingDelete === category.id}
									<td>
										<span class="danger-copy">Delete “{category.category_name}”?</span>
									</td>
									<td class="actions">
										<button
											class="btn btn--danger btn--sm"
											type="button"
											disabled={busy}
											onclick={() => confirmDelete(category.id)}
										>
											{busy ? 'Deleting…' : 'Confirm'}
										</button>
										<button
											class="btn btn--quiet btn--sm"
											type="button"
											disabled={busy}
											onclick={() => (pendingDelete = null)}
										>
											Keep
										</button>
									</td>
								{:else}
									<td><span class="cat-name">{category.category_name}</span></td>
									<td class="actions">
										<button
											class="icon-btn"
											type="button"
											aria-label="Rename {category.category_name}"
											title="Rename"
											onclick={() => startEdit(category)}
										>
											<Icon name="pencil" size={15} />
										</button>
										<button
											class="icon-btn danger"
											type="button"
											aria-label="Delete {category.category_name}"
											title="Delete"
											onclick={() => {
												pendingDelete = category.id;
												error = '';
											}}
										>
											<Icon name="trash" size={15} />
										</button>
									</td>
								{/if}
							</tr>
						{/each}
					</tbody>
				</table>
			</div>

			{#if admin.categories.length === 0}
				<div class="empty">
					<p>No categories yet. Create the first one above.</p>
				</div>
			{/if}
		</section>
	</div>
{/if}

<style>
	.page-head {
		margin-bottom: var(--space-lg);
	}

	.page-head h1 {
		margin-top: 2px;
		font-size: clamp(1.7rem, 1.3rem + 1.4vw, 2.3rem);
	}

	.sub {
		margin-top: 6px;
		font-size: 0.84rem;
		color: var(--color-muted-foreground);
	}

	.notice {
		display: flex;
		align-items: center;
		gap: 8px;
		margin-bottom: var(--space-md);
		padding: 8px 8px 8px 14px;
		border: 1px solid #c9dfd3;
		border-radius: var(--radius-md);
		background: #e9f3ed;
		color: #1f5c43;
	}

	.notice p {
		flex: 1;
		font-size: 0.85rem;
		font-weight: 600;
	}

	.layout {
		display: grid;
		grid-template-columns: minmax(260px, 0.85fr) minmax(0, 2fr);
		gap: var(--space-md);
		align-items: start;
	}

	.create {
		display: grid;
		gap: 10px;
		position: sticky;
		top: 88px;
	}

	.create h2 {
		font-size: 1.2rem;
	}

	.create p {
		font-size: 0.84rem;
		color: var(--color-foreground-soft);
	}

	.create form {
		display: grid;
		gap: var(--space-md);
		margin-top: 4px;
	}

	.create .btn {
		justify-self: start;
	}

	.table-panel {
		display: grid;
		gap: var(--space-md);
		min-width: 0;
	}

	.table-head {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 12px;
		color: var(--color-muted-foreground);
	}

	.table-head h2 {
		font-size: 1.2rem;
	}

	.table-head p {
		margin-top: 2px;
		font-size: 0.8rem;
	}

	.table-wrap {
		overflow-x: auto;
	}

	table {
		min-width: 420px;
	}

	.cat-name {
		text-transform: capitalize;
		font-weight: 600;
	}

	.actions {
		display: flex;
		justify-content: flex-end;
		gap: 4px;
		text-align: right;
	}

	.danger-copy {
		font-size: 0.85rem;
		font-weight: 600;
		color: var(--color-destructive);
	}

	.icon-btn {
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		border: 1px solid var(--color-border);
		border-radius: 9px;
		background: var(--color-surface);
		color: var(--color-foreground-soft);
	}

	.icon-btn:hover {
		color: var(--color-primary-strong);
	}

	.icon-btn.danger:hover {
		color: var(--color-destructive);
	}

	.empty {
		padding: var(--space-md);
		border-radius: var(--radius-md);
		background: var(--color-background);
		box-shadow: var(--shadow-inset);
		font-size: 0.88rem;
		color: var(--color-foreground-soft);
	}

	.state {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-md);
	}

	.state h2 {
		font-size: 1.25rem;
	}

	.state p {
		margin-top: 4px;
		font-size: 0.88rem;
		color: var(--color-foreground-soft);
	}

	.state-icon {
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		flex: none;
		border-radius: 12px;
		background: var(--color-primary-soft);
		color: var(--color-primary-strong);
	}

	.state-icon.danger {
		background: #f6e8e4;
		color: var(--color-destructive);
	}

	.table-skeleton {
		display: block;
		height: 400px;
		border-radius: var(--radius-lg);
	}

	@media (max-width: 1000px) {
		.layout {
			grid-template-columns: 1fr;
		}

		.create {
			position: static;
		}
	}

	@media (max-width: 640px) {
		table {
			min-width: 0;
		}

		th,
		td {
			padding: 10px 12px;
		}
	}
</style>
