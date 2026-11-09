<script lang="ts">
	// M-01 Nome da disciplina (item 0009 door 5): the same modal creates from T-05 and
	// renames from T-06, as docs/wireframes.md draws one modal for both. A native
	// <dialog>, like M-08, so the top layer, the backdrop, the focus containment and Esc
	// come from the browser. It is rendered while it is open, so the field of the next
	// one is built empty instead of being emptied by hand.
	import { onMount, tick } from 'svelte';
	import type { Problem } from '#lib/api/client.js';
	import { errorMessages, toUserError } from '#lib/api/errors.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import loader from '#lib/assets/icons/loader.svg';

	interface Props {
		/** "Nova disciplina" when creating, "Renomear" when renaming. */
		title: string;
		/** The name the field opens with: empty to create, the current one to rename. */
		initialName?: string;
		/** Sends the name. The screen owns the route and what a success changes on it. */
		save: (name: string) => Promise<{ ok: boolean; error?: Problem }>;
		/** The modal is closed: the screen stops rendering it. */
		onclose: () => void;
	}

	let { title, initialName = '', save, onclose }: Props = $props();

	const id = $props.id();
	let dialog = $state<HTMLDialogElement>();
	let input = $state<HTMLInputElement>();
	// Deliberately the initial value: the modal is mounted when it opens, so the field
	// starts from the name it was opened with and the student owns it from then on.
	// svelte-ignore state_referenced_locally
	let name = $state(initialName);
	let pending = $state(false);
	let fieldError = $state('');
	let message = $state('');

	onMount(async () => {
		dialog?.showModal();
		await tick();
		input?.focus();
	});

	// The field's rule is the API's: a name of only spaces is as empty as no name, and
	// the length is counted in code points, the way the domain counts it.
	const empty = $derived(name.trim() === '');

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (empty || pending) return;
		pending = true;
		fieldError = '';
		message = '';
		try {
			const { ok, error } = await save(name);
			if (ok) {
				dialog?.close();
				return;
			}
			// A repeated name belongs on the field: it is the typed name that is refused,
			// and the student fixes it where they typed it (C51).
			if (error?.code === 'subject_name_taken') {
				fieldError = errorMessages.subject_name_taken;
			} else if (error?.code === 'validation_failed') {
				fieldError = toUserError(error).fields.name ?? errorMessages.validation_failed;
			} else {
				message = toUserError(error).message;
			}
			input?.focus();
		} catch (e) {
			message = toUserError(e).message;
		} finally {
			pending = false;
		}
	}
</script>

<!-- close fires for "Cancelar", for Esc and for a successful save, so the screen hears
     every way out of the modal in one place. -->
<dialog class="modal" bind:this={dialog} aria-labelledby="{id}-title" onclose={onclose}>
	<form class="modal-body" onsubmit={submit} novalidate>
		<h2 class="heading-h2" id="{id}-title">{title}</h2>
		{#if message}
			<p class="alert alert-danger" role="alert">
				<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span>{message}</span>
			</p>
		{/if}
		<div class="field">
			<label class="field-label" for="{id}-name">Nome</label>
			<div class="field-control">
				<input
					id="{id}-name"
					name="name"
					type="text"
					autocomplete="off"
					spellcheck="false"
					bind:this={input}
					bind:value={name}
					oninput={() => (fieldError = '')}
					aria-invalid={fieldError ? 'true' : undefined}
					aria-describedby={fieldError ? `${id}-error` : undefined}
				/>
			</div>
			{#if fieldError}<p class="field-error" id="{id}-error">{fieldError}</p>{/if}
		</div>
		<footer class="modal-actions">
			<button class="button button-secondary" type="button" onclick={() => dialog?.close()}>Cancelar</button>
			<button class="button button-primary" type="submit" disabled={empty || pending} aria-busy={pending}>
				{#if pending}<img class="spinner" src={loader} alt="" width="20" height="20" aria-hidden="true" />{/if}
				Salvar
			</button>
		</footer>
	</form>
</dialog>
