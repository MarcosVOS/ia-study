<script lang="ts">
	// The session block of T-06 (frame 9:334, instance 9:388), in the four states it has:
	// the session in progress, and the three a preparation reaches - being prepared,
	// failed and exhausted material.
	//
	// The `SessionCard` set of the design system draws one variant per state: `In
	// progress`, `Preparing`, `Failed` and `Exhausted`. Each variant is a title, a line
	// beneath it and the actions in one row, the ghost ones first and the primary one
	// last, which is the arrangement below; `In progress` carries the progress bar under
	// its line and is the only one drawn on the accent surface.
	import { resolve } from '$app/paths';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import loader from '#lib/assets/icons/loader.svg';
	import play from '#lib/assets/icons/play.svg';
	import rotateCcw from '#lib/assets/icons/rotate-ccw.svg';
	import type { QuizPreparation, QuizProgress } from '#lib/api/client.js';

	interface Props {
		/** The subject the block belongs to, for the links out of it. */
		subjectId: string;
		/**
		 * The session in progress, when the block is that variant. A subject never has
		 * a session in progress and a preparation running at once (invariant 8).
		 */
		session?: QuizProgress;
		/** The preparation the subject carries, which decides the state (RF-22, RF-23). */
		preparation?: QuizPreparation;
		/** Starts the same preparation again, after a failure. Comes with `preparation`. */
		retry?: () => Promise<{ ok: boolean }>;
		/** Closes the notice, which removes the preparation (RF-22). */
		close?: () => Promise<{ ok: boolean }>;
		/** Opens M-05, which is where the session is ended (US-17). */
		end?: () => void;
	}

	let { subjectId, session, preparation, retry, close, end }: Props = $props();

	let pending = $state(false);
	let message = $state('');

	/** The variant of the design system's set this state is drawn with (L-001). */
	const status = $derived(session ? 'in_progress' : preparation!.status);
	/**
	 * Whether "Tentar de novo" has anything to send. It sends the PDFs the preparation
	 * chose, and apagar PDF can take every one of them (US-12, item 0021): with none
	 * left the only way forward is choosing other PDFs, so the action that cannot work
	 * is not offered.
	 */
	const retryable = $derived((preparation?.document_ids.length ?? 0) > 0);
	/** What the title names after the dot: the kind of session the student is in. */
	const kind = $derived(session?.kind === 'retry' ? 'refazer' : 'nova');

	async function run(action: () => Promise<{ ok: boolean }>, failure: string): Promise<void> {
		if (pending) return;
		pending = true;
		message = '';
		try {
			const { ok } = await action();
			if (!ok) message = failure;
		} catch {
			message = failure;
		} finally {
			pending = false;
		}
	}
</script>

<section class="session-card" data-status={status} aria-label="Sessão da disciplina">
	{#if session}
		<div class="text">
			<h2 class="heading-h3">Sessão em andamento · {kind}</h2>
			<p class="body-s secondary">
				{session.answered_count} de {session.question_count} respondidas, faltam {session.remaining_count}
			</p>
			<!-- A barra anda com as respondidas, na mesma proporção da linha acima. -->
			<progress class="progress" max={session.question_count} value={session.answered_count}
			></progress>
		</div>
		<div class="actions">
			<button class="button button-ghost" type="button" onclick={end}>Encerrar sessão</button>
			<a
				class="button button-primary"
				href={resolve('/(app)/sessoes/[quiz_id]', { quiz_id: session.id })}
			>
				<img src={play} data-icon="play" alt="" width="16" height="16" aria-hidden="true" />Retomar</a
			>
		</div>
	{:else if status === 'running'}
		<div class="text">
			<div class="head">
				<img class="spinning" src={loader} alt="" width="20" height="20" aria-hidden="true" />
				<h2 class="heading-h3">Preparando a sessão…</h2>
			</div>
			<p class="body-m secondary" role="status">
				As questões estão sendo geradas a partir dos seus PDFs.
			</p>
		</div>
		<div class="actions">
			<a
				class="button button-secondary"
				href={resolve('/(app)/disciplinas/[subject_id]/preparando', { subject_id: subjectId })}
				>Acompanhar</a
			>
		</div>
	{:else if status === 'failed'}
		<div class="text">
			<h2 class="heading-h3 danger">Não foi possível preparar a sessão</h2>
			<p class="body-m secondary">
				{retryable
					? 'Nenhuma questão foi gerada. Tente de novo.'
					: 'Os PDFs escolhidos foram apagados.'}
			</p>
		</div>
		<div class="actions">
			<button
				class="button button-ghost"
				type="button"
				disabled={pending}
				onclick={() => run(close!, 'Não foi possível fechar')}
			>
				Fechar
			</button>
			{#if retryable}
				<button
					class="button button-primary"
					type="button"
					disabled={pending}
					onclick={() => run(retry!, 'Não foi possível tentar de novo')}
				>
					<img src={rotateCcw} data-icon="rotate-ccw" alt="" width="16" height="16" aria-hidden="true" />Tentar
					de novo
				</button>
			{:else}
				<!-- The way out the Exhausted variant already draws: with no PDF left the
				     student chooses others, which is T-07 (US-13). -->
				<a
					class="button button-secondary"
					href={resolve('/(app)/disciplinas/[subject_id]/nova-sessao', { subject_id: subjectId })}
					>Escolher outros PDFs</a
				>
			{/if}
		</div>
	{:else}
		<div class="text">
			<h2 class="heading-h3">Você já respondeu tudo o que estes PDFs rendem</h2>
			<!-- The line the variant puts under the title, which is also what says why
			     "Refazer as que errei" is disabled until item 0023 creates the count. -->
			<p class="body-s secondary">nenhuma questão a refazer</p>
		</div>
		<div class="actions">
			<button
				class="button button-ghost"
				type="button"
				disabled={pending}
				onclick={() => run(close!, 'Não foi possível fechar')}
			>
				Fechar
			</button>
			<a
				class="button button-secondary"
				href={resolve('/(app)/disciplinas/[subject_id]/nova-sessao', { subject_id: subjectId })}
				>Escolher outros PDFs</a
			>
			<button class="button button-primary" type="button" disabled>Refazer as que errei</button>
		</div>
	{/if}

	{#if message}
		<p class="alert alert-danger" role="alert">
			<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span>{message}</span
			>
		</p>
	{/if}
</section>

<style>
	/* Every variant of the set is one row: the mark and the text on the left, the actions
	   pushed to the right, with the card growing taller only when it must wrap. */
	/* The In progress variant is the one drawn on the accent surface, with the accent
	   border: it is the session itself, not a notice about one that never started. */
	.session-card[data-status='in_progress'] {
		background: var(--color-bg-accent-subtle);
		border-color: var(--color-border-accent);
	}

	/* Under the counts line, as the variant draws it, and no wider than the text side.
	   Same bar as T-09's, which is the one the design system has. */
	.progress {
		width: 100%;
		max-width: 280px;
		height: 6px;
		accent-color: var(--color-bg-accent);
	}

	.session-card {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2) var(--space-4);
		/* The set pads 24 at the sides and 20 above and below (node 83:1276), which is
		   the step the scale already has; the remaining 2 px against its 92 is the border
		   CSS adds to the box and Figma draws inside the frame. */
		padding: var(--space-5) var(--space-6);
		background: var(--color-bg-surface);
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-lg);
	}

	/* The text side of the row: the title, and the line the variant puts under it. It
	   takes the space the actions do not, and only a card too narrow for both wraps. */
	.text {
		display: flex;
		flex: 1 1 320px;
		flex-direction: column;
		gap: var(--space-1);
	}

	.head {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}


	h2,
	p {
		margin: 0;
	}

	/* The Failed variant writes its title in the danger colour; the other two do not. */
	.danger {
		color: var(--color-text-danger);
	}

	/* The actions sit at the right end of the same row, ghost first and primary last. */
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-3);
		margin-left: auto;
	}

	.spinning {
		animation: spin 1s linear infinite;
	}

	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.spinning {
			animation: none;
		}
	}
</style>
