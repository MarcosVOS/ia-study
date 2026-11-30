<script lang="ts">
	// M-04 Sessão em andamento (US-13, RF-25): the gate that stops a second session. It
	// opens from "Nova sessão" when the subject already has one in progress or one being
	// prepared, which is why the screen never calls the route in those two states.
	//
	// A native <dialog>, like every other modal of this product, so the top layer, the
	// backdrop, the focus containment and Esc come from the browser, and "Cancelar" holds
	// the initial focus.
	//
	// The in-progress variant is frame 16:908 of the "Modais" page: the title, the
	// sentence of what is left, "Retomar sessão" as the primary action, "Encerrar e criar
	// outra" beneath it and "Cancelar" as a link. The variant for a session being prepared
	// is not drawn and follows docs/wireframes.md M-04, which gives it "Acompanhar" and
	// "Cancelar" only.
	//
	// Item 0019 gave the two actions of the in-progress variant their destinations: the
	// session screen, and M-05, which the screen opens in this modal's place.
	import { onMount, tick } from 'svelte';
	import { resolve } from '$app/paths';
	import type { QuizProgress } from '#lib/api/client.js';

	interface Props {
		subjectId: string;
		/**
		 * The session in progress, or undefined when what occupies the subject is a
		 * preparation: the two are the two variants of this modal.
		 */
		session?: QuizProgress;
		/** Closes this modal and opens M-05, which is where the session is ended. */
		end?: () => void;
		onclose: () => void;
	}

	let { subjectId, session, end, onclose }: Props = $props();

	const id = $props.id();
	let dialog = $state<HTMLDialogElement>();
	let cancelButton = $state<HTMLButtonElement>();

	onMount(async () => {
		dialog?.showModal();
		await tick();
		cancelButton?.focus();
	});
</script>

<dialog class="modal" bind:this={dialog} aria-labelledby="{id}-title" onclose={onclose}>
	<div class="modal-body">
		{#if session}
			<h2 class="heading-h2" id="{id}-title">Já existe uma sessão em andamento</h2>
			<p class="body-m secondary">
				Faltam {session.remaining_count} de {session.question_count} questões. Retome ou encerre antes
				de criar outra.
			</p>
			<footer class="modal-actions stacked">
				<!-- "Retomar" leads to T-09, which opens on the first question with no
				     answer, and "Encerrar e criar outra" hands over to M-05 (US-16, US-17). -->
				<a
					class="button button-primary"
					href={resolve('/(app)/sessoes/[quiz_id]', { quiz_id: session.id })}
					>Retomar sessão</a
				>
				<button
					class="button button-secondary"
					type="button"
					onclick={() => {
						// Fecha antes de passar a vez: duas modais abertas de uma vez
						// deixariam o foco preso na que o aluno já deixou para trás.
						dialog?.close();
						end?.();
					}}
				>
					Encerrar e criar outra
				</button>
				<button class="button button-ghost" type="button" bind:this={cancelButton} onclick={() => dialog?.close()}>
					Cancelar
				</button>
			</footer>
		{:else}
			<h2 class="heading-h2" id="{id}-title">A sessão está sendo preparada</h2>
			<p class="body-m secondary">
				As questões estão sendo geradas. Você pode acompanhar ou voltar depois.
			</p>
			<footer class="modal-actions stacked">
				<a
					class="button button-primary"
					href={resolve('/(app)/disciplinas/[subject_id]/preparando', { subject_id: subjectId })}
					>Acompanhar</a
				>
				<button class="button button-ghost" type="button" bind:this={cancelButton} onclick={() => dialog?.close()}>
					Cancelar
				</button>
			</footer>
		{/if}
	</div>
</dialog>

<style>
	/* Frame 16:908 stacks the actions, widest first, instead of the side-by-side pair of
	   the confirmations: there are three of them and they are not a choice between two. */
	.stacked {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
</style>
