<script lang="ts">
	// PdfRow (Figma 6:135): one PDF of T-06 in each of the four states it passes through.
	// Ready carries the page count, Uploading the progress of the file being sent,
	// Processing the extraction and its badge, Rejected the reason and its badge. The "⋯"
	// of a ready row and the "Fechar" of a rejected one are the actions of item 0013: the
	// screen owns what they do, and only the two states the design draws them on get them.
	import fileText from '#lib/assets/icons/file-text.svg';
	import fileWarning from '#lib/assets/icons/file-warning.svg';
	import loader from '#lib/assets/icons/loader.svg';
	import x from '#lib/assets/icons/x.svg';

	interface Props {
		name: string;
		state: 'ready' | 'uploading' | 'processing' | 'rejected';
		/** What the row says under the name. */
		detail: string;
		/** How much of the file has been sent, from 0 to 1; only while uploading. */
		progress?: number;
		/** Asks to delete this PDF: the "⋯" of a ready row offers it (M-03, US-12). */
		remove?: () => void;
		/** Takes a refused PDF off the list: its "Fechar" calls it (US-10). */
		close?: () => void;
	}

	// Bound under another name because a local `state` would make every `$state` rune in
	// this component read as a store subscription (svelte.dev/e/store_rune_conflict).
	let { name, state: rowState, detail, progress = 0, remove, close }: Props = $props();

	const percent = $derived(Math.round(progress * 100));
	let menuOpen = $state(false);
</script>

<div class="pdf-row">
	<span class="file-icon" class:danger={rowState === 'rejected'}>
		<img
			src={rowState === 'rejected' ? fileWarning : fileText}
			alt=""
			width="18"
			height="18"
			aria-hidden="true"
		/>
	</span>
	<span class="text">
		<span class="name body-m-strong">{name}</span>
		<span class="detail body-s" class:danger={rowState === 'rejected'}>{detail}</span>
	</span>
	{#if rowState === 'uploading'}
		<progress class="progress" max="1" value={progress} aria-label="Progresso do envio de {name}"
		></progress>
		<span class="percent mono-s">{percent}%</span>
	{:else if rowState === 'processing'}
		<img class="spinner" src={loader} alt="" width="18" height="18" aria-hidden="true" />
		<span class="badge badge-warning">processando</span>
	{:else if rowState === 'rejected'}
		<span class="badge badge-danger">recusado</span>
	{/if}
	{#if rowState === 'ready' && remove}
		<div class="menu">
			<button
				class="button button-ghost"
				type="button"
				aria-label="Ações de {name}"
				aria-expanded={menuOpen}
				onclick={() => (menuOpen = !menuOpen)}
			>
				⋯
			</button>
			{#if menuOpen}
				<ul class="menu-items" aria-label="Ações de {name}">
					<li>
						<button
							class="menu-item label-m"
							type="button"
							onclick={() => {
								menuOpen = false;
								remove?.();
							}}>Apagar PDF</button
						>
					</li>
				</ul>
			{/if}
		</div>
	{:else if rowState === 'rejected' && close}
		<button class="button button-ghost" type="button" onclick={close}>
			<img src={x} alt="" width="20" height="20" aria-hidden="true" />Fechar
		</button>
	{/if}
</div>

<svelte:window onkeydown={(event) => event.key === 'Escape' && (menuOpen = false)} />

<style>
	.pdf-row {
		display: flex;
		align-items: center;
		gap: var(--space-4);
		width: 100%;
		padding: var(--space-3) var(--space-5);
	}
	.file-icon {
		display: flex;
		flex: none;
		align-items: center;
		justify-content: center;
		width: var(--size-file-icon);
		height: var(--size-file-icon);
		border-radius: var(--radius-sm);
		background: var(--color-bg-subtle);
	}
	.file-icon.danger {
		background: var(--color-bg-danger-subtle);
	}
	.text {
		display: flex;
		/* A long filename wraps inside the row instead of pushing the state out of it. */
		min-width: 0;
		flex-direction: column;
		gap: var(--space-0-5);
		overflow-wrap: anywhere;
	}
	.name {
		color: var(--color-text-primary);
	}
	.detail {
		color: var(--color-text-muted);
	}
	.detail.danger {
		color: var(--color-text-danger);
	}
	.progress {
		flex: none;
		width: var(--size-progress-md);
		height: var(--space-2);
		margin-left: auto;
	}
	.percent {
		flex: none;
		color: var(--color-text-secondary);
	}
	.spinner {
		flex: none;
		margin-left: auto;
	}
	/* The badge sits at the end of the row, whatever comes before it. */
	.badge {
		margin-left: auto;
	}
	.progress ~ .percent,
	.spinner ~ .badge {
		margin-left: 0;
	}
	/* The actions close the row, after the badge of the state that has one. */
	.menu,
	.badge ~ .button {
		flex: none;
		margin-left: var(--space-4);
	}
	.menu {
		position: relative;
		margin-left: auto;
	}
	.badge ~ .menu {
		margin-left: var(--space-4);
	}
	.menu-items {
		position: absolute;
		right: 0;
		z-index: 1;
		margin: var(--space-1) 0 0;
		padding: var(--space-1);
		list-style: none;
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-md);
		background: var(--color-bg-surface);
	}
	.menu-item {
		display: block;
		width: 100%;
		padding: var(--space-2) var(--space-3);
		border: 0;
		border-radius: var(--radius-sm);
		background: transparent;
		color: var(--color-text-primary);
		text-align: left;
		white-space: nowrap;
		cursor: pointer;
	}
	.menu-item:hover {
		background: var(--color-bg-surface-hover);
	}
</style>
