<script lang="ts">
	// T-11 Histórico (US-19): as sessões da disciplina, da mais recente para a mais
	// antiga, por páginas (ADR-0014). A composição é da frame 16:1012; o carregamento, o
	// vazio, a falha e o não encontrado seguem a forma que 78:1083 e 80:1168 já deram aos
	// mesmos estados, e as frames próprias são a dívida do item 0027.
	//
	// O nome da disciplina do caminho de volta vem da rota da disciplina, porque a
	// sessão da lista não o carrega (o plano registra essa decisão).
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import chevronLeft from '#lib/assets/icons/chevron-left.svg';
	import play from '#lib/assets/icons/play.svg';
	import plus from '#lib/assets/icons/plus.svg';
	import PaginatedList from '#lib/components/paginated-list.svelte';
	import type { QuizList, QuizSummary } from '#lib/api/client.js';

	const id = page.params.subject_id ?? '';

	let view = $state<'loading' | 'failed' | 'not-found' | 'ready'>('loading');
	let name = $state('');
	let first = $state<QuizList>({ items: [], next_cursor: null });

	async function read(): Promise<void> {
		view = 'loading';
		const [subject, quizzes] = await Promise.all([
			api.GET('/subjects/{subject_id}', { params: { path: { subject_id: id } } }),
			api.GET('/subjects/{subject_id}/quizzes', { params: { path: { subject_id: id } } })
		]);
		// Um 401 é do cliente da API, que leva ao login (RF-05).
		if (subject.response.status === 404 || quizzes.response.status === 404) {
			view = 'not-found';
			return;
		}
		if (subject.error || !subject.data || quizzes.error || !quizzes.data) {
			view = 'failed';
			return;
		}
		name = subject.data.name;
		first = quizzes.data;
		view = 'ready';
	}

	async function fetchPage(cursor: string): Promise<QuizList> {
		const { data, response } = await api.GET('/subjects/{subject_id}/quizzes', {
			params: { path: { subject_id: id }, query: { cursor } }
		});
		if (!response.ok || !data) throw new Error('page failed');
		return data;
	}

	/** A data que o aluno reconhece: a do relógio dele, em pt-BR (frame 16:1012). */
	function day(iso: string): string {
		return new Date(iso).toLocaleDateString('pt-BR');
	}

	const empty = $derived(view === 'ready' && first.items.length === 0);

	$effect(() => {
		void read();
	});
</script>

<div class="history">
	<a class="back" href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: id })}>
		<img src={chevronLeft} data-icon="chevron-left" alt="" width="16" height="16" aria-hidden="true" />{name ||
			'Disciplina'}
	</a>

	{#if view === 'not-found'}
		<h1>Não encontrado</h1>
		<p class="body-m secondary">Esta disciplina não existe.</p>
	{:else}
		<h1>Histórico</h1>

		{#if view === 'failed'}
			<p class="alert alert-danger" role="alert">
				<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span
					>Não foi possível carregar</span
				>
			</p>
			<button class="button button-primary" type="button" onclick={read}>Tentar de novo</button>
		{:else if view === 'loading'}
			<ul class="list" aria-label="Carregando as sessões">
				{#each [...Array(3).keys()] as index (index)}
					<li class="list-row" aria-hidden="true"><span class="waiting-row"></span></li>
				{/each}
			</ul>
		{:else if empty}
			<section class="start" aria-labelledby="start-title">
				<h2 class="heading-h2" id="start-title">Crie sua primeira sessão</h2>
				<p class="body-m secondary">As questões saem dos PDFs que você enviou.</p>
				<a
					class="button button-primary"
					href={resolve('/(app)/disciplinas/[subject_id]/nova-sessao', { subject_id: id })}
				>
					<img src={plus} data-icon="plus" alt="" width="16" height="16" aria-hidden="true" />Nova sessão</a
				>
			</section>
		{:else}
			<PaginatedList {first} {fetchPage} label="Sessões" row={quizRow} waiting={waitingRow} />
		{/if}
	{/if}
</div>

{#snippet quizRow(quiz: QuizSummary)}
	<div class="quiz-row" class:open={quiz.status === 'in_progress'}>
		<a class="quiz-link" href={resolve('/(app)/sessoes/[quiz_id]/respostas', { quiz_id: quiz.id })}>
			<span class="quiz-text">
				<span class="head">
					<span class="body-m">{day(quiz.created_at)}</span>
					<span class="badge badge-neutral">{quiz.kind === 'retry' ? 'refazer' : 'nova'}</span>
					{#if quiz.status === 'in_progress'}
						<span class="badge badge-accent">em andamento</span>
					{:else}
						<span class="badge badge-success">concluída</span>
					{/if}
				</span>
				<span class="body-s secondary"
					>{quiz.correct_count} acertos de {quiz.answered_count} respondidas</span
				>
			</span>
			{#if quiz.status !== 'in_progress'}
				<!-- A seta que a frame desenha na ponta da linha que abre o detalhe. É um
				     elemento, e não um `::after`, para que a tela possa ser comparada com
				     a frame: um seletor alcança o que a frame desenha. -->
				<span class="chevron" aria-hidden="true">›</span>
			{/if}
		</a>
		{#if quiz.status === 'in_progress'}
			<a
				class="button button-primary"
				href={resolve('/(app)/sessoes/[quiz_id]', { quiz_id: quiz.id })}
			>
				<img src={play} data-icon="play" alt="" width="16" height="16" aria-hidden="true" />Retomar</a
			>
		{/if}
	</div>
{/snippet}

{#snippet waitingRow()}
	<span class="waiting-row"></span>
{/snippet}

<style>
	.history {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-4);
	}

	h1 {
		margin: 0;
	}

	/* A linha é o par de linhas de texto à esquerda e, à direita, a ação da sessão em
	   andamento ou a seta que abre o detalhe (frame 16:1012). A seta tem a mesma cor
	   que a `row-link` do sistema de design dá à dela. */
	.quiz-row {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding-right: var(--space-4);
	}

	.quiz-link {
		display: flex;
		flex: 1;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-4);
		color: var(--color-text-primary);
	}

	.quiz-link:hover {
		text-decoration: none;
	}

	/* As duas linhas de texto da esquerda: a data com as marcas, e os acertos abaixo. */
	.quiz-text {
		display: flex;
		flex: 1;
		flex-direction: column;
		gap: var(--space-1);
	}

	.chevron {
		flex: none;
		color: var(--color-text-muted);
	}

	.head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}

	.start {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		padding: var(--space-16) var(--space-4);
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-md);
		background: var(--color-bg-surface);
	}

	.start .button {
		margin-top: var(--space-3);
	}
</style>
