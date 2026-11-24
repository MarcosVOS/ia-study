<script lang="ts">
	// M-02 Apagar disciplina (item 0014): the confirmation of US-09, as docs/wireframes.md
	// draws it. A native <dialog>, like M-03, M-01 and M-08, so the top layer, the
	// backdrop, the focus containment and Esc come from the browser; "Cancelar" holds the
	// initial focus and the destructive action sits to its right, which is the convention
	// of every confirmation of this product.
	import { onMount, tick } from 'svelte';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import loader from '#lib/assets/icons/loader.svg';

	interface Props {
		/** The subject's name, which the question quotes. */
		name: string;
		/**
		 * How many PDFs go with it, which the sentence counts. Undefined while the screen
		 * is reading the subject again, and then the count waits instead of guessing.
		 */
		documentCount: number | undefined;
		/** Deletes it. The screen owns the route and where a success takes the student. */
		confirm: () => Promise<{ ok: boolean }>;
		/** The modal is closed: the screen stops rendering it. */
		onclose: () => void;
	}

	let { name, documentCount, confirm, onclose }: Props = $props();

	const id = $props.id();
	let dialog = $state<HTMLDialogElement>();
	let cancelButton = $state<HTMLButtonElement>();
	let pending = $state(false);
	let message = $state('');

	// The sessions are named without a number: quizzes arrive with item 0017, and
	// writing "0 sessões" would be a count the system cannot know yet (the plan's M-02
	// assumption). With no PDF, the count clause is dropped instead of reading "0 PDFs".
	const pdfs = $derived(documentCount === 1 ? '1 PDF' : `${documentCount} PDFs`);

	onMount(async () => {
		dialog?.showModal();
		await tick();
		// Cancelar, never the destructive action: a stray Enter closes the modal instead
		// of deleting a disciplina.
		cancelButton?.focus();
	});

	async function remove() {
		if (pending) return;
		pending = true;
		message = '';
		try {
			const { ok } = await confirm();
			if (ok) {
				dialog?.close();
				return;
			}
			message = 'Não foi possível apagar';
		} catch {
			message = 'Não foi possível apagar';
		} finally {
			pending = false;
		}
	}
</script>

<dialog class="modal" bind:this={dialog} aria-labelledby="{id}-title" onclose={onclose}>
	<div class="modal-body">
		<h2 class="heading-h2" id="{id}-title">Apagar "{name}"?</h2>
		<p class="body-m secondary">
			{#if documentCount === undefined}
				Vão sumir <span class="waiting-count" aria-hidden="true"></span>
				<span class="visually-hidden">contando os PDFs</span>
				e as sessões, com as questões, respostas e reportes. Não pode ser desfeito.
			{:else if documentCount === 0}
				Vão sumir as sessões, com as questões, respostas e reportes. Não pode ser desfeito.
			{:else}
				Vão sumir {pdfs} e as sessões, com as questões, respostas e reportes. Não pode ser desfeito.
			{/if}
		</p>
		<p class="body-m secondary">Para só corrigir o nome, use Renomear.</p>
		{#if message}
			<p class="alert alert-danger" role="alert">
				<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span
					>{message}</span
				>
			</p>
		{/if}
		<footer class="modal-actions">
			<button
				class="button button-secondary"
				type="button"
				bind:this={cancelButton}
				onclick={() => dialog?.close()}
			>
				Cancelar
			</button>
			<button
				class="button button-secondary"
				type="button"
				disabled={pending}
				aria-busy={pending}
				onclick={remove}
			>
				{#if pending}
					<img class="spinner" src={loader} alt="" width="20" height="20" aria-hidden="true" />
				{/if}
				{message ? 'Tentar de novo' : 'Apagar disciplina'}
			</button>
		</footer>
	</div>
</dialog>

<style>
	/* A name with no space in it wraps instead of running out of the modal, the way the
	   title of T-06 already does. */
	h2 {
		overflow-wrap: anywhere;
	}
	/* The count is read again when the modal opens, and a waiting line holds its place
	   so the sentence does not change length under the student's eyes. */
	.waiting-count {
		display: inline-block;
		width: 4ch;
		height: 1em;
		border-radius: var(--radius-xs);
		background: var(--color-bg-surface-hover);
		vertical-align: text-bottom;
	}
</style>
