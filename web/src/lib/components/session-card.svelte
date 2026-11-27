<script lang="ts">
	// The session block of T-06 (frame 9:334, instance 9:388), in the three states a
	// preparation reaches: being prepared, failed and exhausted material. The session in
	// progress itself, with "Retomar" and "Encerrar sessão", arrives with item 0019, which
	// owns those two actions.
	//
	// The `SessionCard` set of the design system draws Preparing and Failed; it has no
	// Exhausted variant, so that state follows docs/wireframes.md T-06, which says it
	// carries the same three ways out as T-08 (the plan's open question).
	import { resolve } from '$app/paths';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import loader from '#lib/assets/icons/loader.svg';
	import type { QuizPreparation } from '#lib/api/client.js';

	interface Props {
		/** The subject the block belongs to, for the links out of it. */
		subjectId: string;
		/** The preparation the subject carries, which decides the state (RF-22, RF-23). */
		preparation: QuizPreparation;
		/** Starts the same preparation again, after a failure. */
		retry: () => Promise<{ ok: boolean }>;
		/** Closes the notice, which removes the preparation (RF-22). */
		close: () => Promise<{ ok: boolean }>;
	}

	let { subjectId, preparation, retry, close }: Props = $props();

	let pending = $state(false);
	let message = $state('');

	/** The variant of the design system's set this state is drawn with (L-001). */
	const status = $derived(preparation.status);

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
	{#if status === 'running'}
		<div class="head">
			<img class="spinning" src={loader} alt="" width="20" height="20" aria-hidden="true" />
			<h2 class="heading-h3">Preparando a sessão</h2>
		</div>
		<p class="body-m secondary" role="status">
			{preparation.requested_count} questões estão sendo geradas.
		</p>
		<a
			class="button button-primary"
			href={resolve('/(app)/disciplinas/[subject_id]/preparando', { subject_id: subjectId })}
			>Acompanhar</a
		>
	{:else if status === 'failed'}
		<div class="head">
			<img src={alertCircle} alt="" width="20" height="20" aria-hidden="true" />
			<h2 class="heading-h3">Não foi possível preparar a sessão</h2>
		</div>
		<div class="actions">
			<button
				class="button button-primary"
				type="button"
				disabled={pending}
				onclick={() => run(retry, 'Não foi possível tentar de novo')}
			>
				Tentar de novo
			</button>
			<button
				class="button button-ghost"
				type="button"
				disabled={pending}
				onclick={() => run(close, 'Não foi possível fechar')}
			>
				Fechar
			</button>
		</div>
	{:else}
		<div class="head">
			<img src={alertCircle} alt="" width="20" height="20" aria-hidden="true" />
			<h2 class="heading-h3">Você já respondeu tudo o que estes PDFs rendem</h2>
		</div>
		<div class="actions">
			<button class="button button-primary" type="button" disabled>Refazer as que errei</button>
			<p class="body-s secondary hint">nenhuma questão a refazer</p>
			<a
				class="button button-secondary"
				href={resolve('/(app)/disciplinas/[subject_id]/nova-sessao', { subject_id: subjectId })}
				>Escolher outros PDFs</a
			>
			<button
				class="button button-ghost"
				type="button"
				disabled={pending}
				onclick={() => run(close, 'Não foi possível fechar')}
			>
				Fechar
			</button>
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
	.session-card {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		padding: var(--space-6);
		background: var(--color-bg-surface);
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-lg);
	}

	.head {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}

	.head h2 {
		margin: 0;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-3);
	}

	.hint {
		margin: 0;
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
