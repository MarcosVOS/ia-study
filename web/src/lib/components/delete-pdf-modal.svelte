<script lang="ts">
	// M-03 Apagar PDF (item 0013): the confirmation of US-12, as docs/wireframes.md draws
	// it. A native <dialog>, like M-01 and M-08, so the top layer, the backdrop, the focus
	// containment and Esc come from the browser; "Cancelar" holds the initial focus and
	// the destructive action sits to its right, which is the convention of every
	// confirmation of this product.
	import { onMount, tick } from 'svelte';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import loader from '#lib/assets/icons/loader.svg';

	interface Props {
		/** The PDF's name, which the question quotes. */
		name: string;
		/** Deletes it. The screen owns the route and what a success changes on it. */
		confirm: () => Promise<{ ok: boolean }>;
		/** The modal is closed: the screen stops rendering it. */
		onclose: () => void;
	}

	let { name, confirm, onclose }: Props = $props();

	const id = $props.id();
	let dialog = $state<HTMLDialogElement>();
	let cancelButton = $state<HTMLButtonElement>();
	let pending = $state(false);
	let message = $state('');

	onMount(async () => {
		dialog?.showModal();
		await tick();
		// Cancelar, never the destructive action: a stray Enter closes the modal instead
		// of deleting a PDF.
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
			Somem as questões geradas dele e as respostas a elas, que saem do histórico. Não pode ser
			desfeito.
		</p>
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
				{message ? 'Tentar de novo' : 'Apagar PDF'}
			</button>
		</footer>
	</div>
</dialog>
