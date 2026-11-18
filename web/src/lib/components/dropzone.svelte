<script lang="ts">
	// Dropzone (Figma 31:1239): the area that takes PDFs on T-06. "Compact" sits above the
	// list, "Empty" is the whole block of a subject with no PDF. Dropping is handled by the
	// screen, which owns the upload queue; the button inside is the way in for a keyboard,
	// which a drop target alone never gives.
	import upload from '#lib/assets/icons/upload.svg';

	interface Props {
		/** `empty` is the invitation of a subject with no PDF; `compact` sits above the list. */
		variant?: 'empty' | 'compact';
		/** Opens the file picker of the browser. */
		choose: () => void;
		/** True while files are being dragged over the screen. */
		over?: boolean;
	}

	let { variant = 'compact', choose, over = false }: Props = $props();
</script>

{#if variant === 'empty'}
	<div class="dropzone empty" class:over>
		<img src={upload} alt="" width="20" height="20" aria-hidden="true" />
		<h3 class="heading-h2">Envie o primeiro PDF da disciplina</h3>
		<p class="body-m">As questões são tiradas dele. Arraste os arquivos para cá ou</p>
		<button class="button button-primary" type="button" onclick={choose}>Escolher PDFs</button>
		<p class="body-s muted">Só PDFs com texto selecionável (não escaneados).</p>
	</div>
{:else}
	<button class="dropzone compact" class:over type="button" onclick={choose}>
		<img src={upload} alt="" width="20" height="20" aria-hidden="true" />
		<span class="body-m">Solte os PDFs aqui. Só PDFs com texto selecionável.</span>
	</button>
{/if}

<style>
	.dropzone {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 100%;
		border: 1.5px dashed var(--color-border-input);
		border-radius: var(--radius-lg);
		background: var(--color-bg-subtle);
		color: var(--color-text-secondary);
		transition-property: border-color, background-color;
		transition-duration: var(--duration-fast);
		transition-timing-function: var(--ease-out);
	}
	.empty {
		flex-direction: column;
		gap: var(--space-3);
		padding: var(--space-12) var(--space-8);
		text-align: center;
	}
	.compact {
		gap: var(--space-3);
		padding: var(--space-5) var(--space-6);
		font: inherit;
		cursor: pointer;
		touch-action: manipulation;
	}
	.compact:hover,
	.dropzone.over {
		border-color: var(--color-border-accent);
		background: var(--color-bg-accent-subtle);
	}
	.muted {
		color: var(--color-text-muted);
	}
	@media (prefers-reduced-motion: reduce) {
		.dropzone {
			transition-duration: 0ms;
		}
	}
</style>
