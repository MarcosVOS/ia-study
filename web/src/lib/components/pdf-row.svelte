<script lang="ts">
	// PdfRow (Figma 6:135): one PDF of T-06 in each of the four states it passes through.
	// Ready carries the page count, Uploading the progress of the file being sent,
	// Processing the extraction and its badge, Rejected the reason and its badge. The "⋯"
	// of a ready row and the "Fechar" of a rejected one are drawn in the design and belong
	// to item 0013, which creates the route behind them.
	import fileText from '#lib/assets/icons/file-text.svg';
	import fileWarning from '#lib/assets/icons/file-warning.svg';
	import loader from '#lib/assets/icons/loader.svg';

	interface Props {
		name: string;
		state: 'ready' | 'uploading' | 'processing' | 'rejected';
		/** What the row says under the name. */
		detail: string;
		/** How much of the file has been sent, from 0 to 1; only while uploading. */
		progress?: number;
	}

	let { name, state, detail, progress = 0 }: Props = $props();

	const percent = $derived(Math.round(progress * 100));
</script>

<div class="pdf-row">
	<span class="file-icon" class:danger={state === 'rejected'}>
		<img
			src={state === 'rejected' ? fileWarning : fileText}
			alt=""
			width="18"
			height="18"
			aria-hidden="true"
		/>
	</span>
	<span class="text">
		<span class="name body-m-strong">{name}</span>
		<span class="detail body-s" class:danger={state === 'rejected'}>{detail}</span>
	</span>
	{#if state === 'uploading'}
		<progress class="progress" max="1" value={progress} aria-label="Progresso do envio de {name}"
		></progress>
		<span class="percent mono-s">{percent}%</span>
	{:else if state === 'processing'}
		<img class="spinner" src={loader} alt="" width="18" height="18" aria-hidden="true" />
		<span class="badge badge-warning">processando</span>
	{:else if state === 'rejected'}
		<span class="badge badge-danger">recusado</span>
	{/if}
</div>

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
</style>
