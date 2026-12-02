<script lang="ts">
	// T-08 Preparando a sessão (US-13): what the student watches while the worker generates
	// the questions, and what it says when the generation ended without a session. Leaving
	// this screen does not interrupt the preparation (RF-22): the event of ADR-0018 says
	// when it ended, and the subject carries the result afterwards.
	//
	// The composition of its three states is frames 10:588 (running), 10:638 (exhausted)
	// and 74:1008 (failed). None of them carries a "Fechar": the preparation is dismissed
	// from T-06, which is where the notice lives once the student has left this screen.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import { toUserError } from '#lib/api/errors.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import chevronLeft from '#lib/assets/icons/chevron-left.svg';
	import loader from '#lib/assets/icons/loader.svg';
	import rotateCcw from '#lib/assets/icons/rotate-ccw.svg';
	import upload from '#lib/assets/icons/upload.svg';
	import { channel } from '#lib/events.svelte.js';
	import type { Subject } from '#lib/api/client.js';

	const id = page.params.subject_id ?? '';

	let view = $state<'loading' | 'failed' | 'not-found' | 'ready'>('loading');
	let subject = $state<Subject>();
	/** What the retry answered, when it did not start the preparation again. */
	let failure = $state<string>();
	let retrying = $state(false);

	const preparation = $derived(subject?.quiz_preparation ?? null);
	/**
	 * Whether "Tentar de novo" has anything to send. It sends the PDFs the preparation
	 * chose, and apagar PDF can take every one of them (US-12, item 0021): with none
	 * left the only way forward is choosing other PDFs.
	 */
	const retryable = $derived((preparation?.document_ids.length ?? 0) > 0);

	/** Reads the subject, which is where the state of the preparation lives (ADR-0018). */
	async function read(): Promise<void> {
		const answer = await api.GET('/subjects/{subject_id}', { params: { path: { subject_id: id } } });
		if (answer.error) {
			view = answer.response.status === 404 ? 'not-found' : 'failed';
			return;
		}
		subject = answer.data;
		view = 'ready';
		// The session was born: the student goes to the subject, which shows it. Item 0018
		// replaces this with T-09, opened on the first question.
		if (!answer.data.quiz_preparation && answer.data.quiz_in_progress) {
			await goto(resolve('/(app)/disciplinas/[subject_id]', { subject_id: id }));
		}
	}

	/** "Tentar de novo" is the same request, with the PDFs the preparation kept (RF-22). */
	async function retry(): Promise<void> {
		if (!preparation || retrying) return;
		retrying = true;
		failure = undefined;
		const answer = await api.POST('/subjects/{subject_id}/quiz_preparations', {
			params: { path: { subject_id: id } },
			body: {
				document_ids: preparation.document_ids,
				requested_count: preparation.requested_count
			}
		});
		retrying = false;
		if (answer.error) {
			failure = toUserError(answer.error).message;
			return;
		}
		await read();
	}

	$effect(() => {
		void read();
	});

	// Every connection reads the subject again, so a preparation that ended while the
	// channel was down is still shown (AC 48, ADR-0018).
	$effect(() =>
		channel.quizPreparation((event) => {
			if (event.subject_id === id) void read();
		})
	);
	// Every connection reads again, so a preparation that ended while the channel was
	// down is still shown (AC 48).
	$effect(() => channel.opened(() => void read()));
</script>

<div class="preparing">
	<a class="back" href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: id })}>
		<img src={chevronLeft} data-icon="chevron-left" alt="" width="16" height="16" aria-hidden="true" />{subject?.name ??
			'Disciplina'}
	</a>

	{#if view === 'loading'}
		<span class="waiting-title" aria-hidden="true"></span>
		<p class="visually-hidden" role="status">Carregando…</p>
	{:else if view === 'not-found'}
		<h1>Não encontrado</h1>
		<p class="body-m secondary">Esta disciplina não existe.</p>
	{:else if view === 'failed'}
		<p class="alert alert-danger" role="alert">
			<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span
				>Não foi possível carregar</span
			>
		</p>
		<button class="button button-primary" type="button" onclick={read}>Tentar de novo</button>
	{:else if preparation?.status === 'running'}
		<!-- Frame 10:588: the mark, what is being prepared, and the note that the student
		     may leave the screen. -->
		<section class="state">
			<span class="mark" aria-hidden="true">
				<img class="spinning" src={loader} alt="" width="26" height="26" />
			</span>
			<h1 class="heading-h2">Preparando {preparation.requested_count} questões</h1>
			<p class="body-m secondary" role="status">
				a partir de {preparation.document_ids.length}
				{preparation.document_ids.length === 1 ? 'PDF' : 'PDFs'}. Leva alguns segundos.
			</p>
			<!-- The bar the frame draws under that line. The generation reports no
			     progress, so it is indeterminate: it says the work is under way, and
			     promises no fraction it cannot know. -->
			<progress class="progress" aria-hidden="true"></progress>
			<p class="body-m secondary leave">
				Você pode sair desta tela; a sessão aparece em andamento na disciplina quando ficar
				pronta.
			</p>
			<a class="button button-secondary" href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: id })}>
				<img src={chevronLeft} data-icon="chevron-left" alt="" width="16" height="16" aria-hidden="true" />Voltar à
				disciplina</a
			>
		</section>
	{:else if preparation?.status === 'exhausted'}
		<!-- Frame 10:638: the three ways out, in the order of their usefulness. "Refazer as
		     que errei" waits for item 0023, which creates the count and M-07, so it is
		     disabled here, which is what the wireframe already prescribes with nothing to
		     refazer. -->
		<section class="state">
			<span class="mark" aria-hidden="true">
				<img src={alertCircle} alt="" width="26" height="26" />
			</span>
			<h1 class="heading-h2">Você já respondeu tudo o que estes PDFs rendem</h1>
			<div class="ways-out">
				<button class="button button-primary" type="button" disabled>
					<img src={rotateCcw} data-icon="rotate-ccw" alt="" width="16" height="16" aria-hidden="true" />Refazer as que
					errei
				</button>
				<p class="body-s secondary hint">nenhuma questão a refazer</p>
				<a
					class="button button-secondary"
					href={resolve('/(app)/disciplinas/[subject_id]/nova-sessao', { subject_id: id })}
					>Escolher outros PDFs</a
				>
				<a class="button button-secondary" href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: id })}>
					<img src={upload} data-icon="upload" alt="" width="16" height="16" aria-hidden="true" />Enviar mais
					material</a
				>
			</div>
		</section>
	{:else if preparation?.status === 'failed'}
		<section class="state">
			<span class="mark" aria-hidden="true">
				<img src={alertCircle} alt="" width="26" height="26" />
			</span>
			<h1 class="heading-h2">Não foi possível preparar a sessão</h1>
			<div class="ways-out">
				{#if retryable}
					<button class="button button-primary" type="button" disabled={retrying} onclick={retry}>
						<img src={rotateCcw} data-icon="rotate-ccw" alt="" width="16" height="16" aria-hidden="true" />Tentar de novo
					</button>
				{:else}
					<!-- Every chosen PDF was deleted (US-12): there is nothing to send again, so
					     the ways out are the ones the other two states already draw - choosing
					     other PDFs, as frame 10:638 does, and going back, as frame 10:588 does. -->
					<p class="body-m secondary">Os PDFs escolhidos foram apagados.</p>
					<a
						class="button button-primary"
						href={resolve('/(app)/disciplinas/[subject_id]/nova-sessao', { subject_id: id })}
						>Escolher outros PDFs</a
					>
					<a
						class="button button-secondary"
						href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: id })}
					>
						<img src={chevronLeft} data-icon="chevron-left" alt="" width="16" height="16" aria-hidden="true" />Voltar à
						disciplina</a
					>
				{/if}
			</div>
		</section>
	{:else}
		<!-- No preparation and no session: nothing is being prepared here any more. -->
		<section class="state">
			<h1 class="heading-h2">Nenhuma sessão sendo preparada</h1>
			<a class="button button-primary" href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: id })}>Voltar à disciplina</a>
		</section>
	{/if}

	{#if failure}
		<p class="alert alert-danger" role="alert">
			<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span>{failure}</span>
		</p>
	{/if}
</div>

<style>
	.preparing {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.state {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-4);
		padding: var(--space-16) var(--space-8);
		text-align: center;
	}

	.mark {
		display: grid;
		place-items: center;
		width: 56px;
		height: 56px;
		background: var(--color-bg-subtle);
		border-radius: var(--radius-full);
	}

	.leave {
		max-width: 420px;
	}

	/* The waiting line that stands in for the title while the subject is read. The rule
	   lives here because Svelte scopes styles to the component that writes the markup. */
	.waiting-title {
		display: block;
		width: 45%;
		height: var(--space-8);
		border-radius: var(--radius-xs);
		background: var(--color-bg-surface-hover);
	}

	/* The bar frame 10:588 draws: indeterminate, because the generation reports no
	   fraction, and 320px wide like the ways out beneath it. */
	.progress {
		width: 320px;
		height: 6px;
		accent-color: var(--color-bg-accent);
	}

	.hint {
		margin: 0;
	}

	.ways-out {
		display: flex;
		flex-direction: column;
		align-items: stretch;
		gap: var(--space-3);
		width: 320px;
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
