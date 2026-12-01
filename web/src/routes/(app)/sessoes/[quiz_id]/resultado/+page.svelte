<script lang="ts">
	// T-10 Resultado (US-14): quanto o aluno acertou na sessão que acabou de concluir. A
	// composição é da frame 10:980; o carregamento, a falha e o caso sem nenhum erro
	// seguem a forma que as frames 78:1083, 80:1168 e a própria 10:980 deram aos mesmos
	// estados, e as frames próprias são a dívida do item 0027.
	//
	// "Refazer as que errei" e "Ver respostas" chegam com os itens 0023 e 0022, que criam
	// M-07 e T-12; até lá aparecem desabilitados, como o item 0017 fez com as saídas que
	// ainda não existiam.
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import chevronLeft from '#lib/assets/icons/chevron-left.svg';
	import plus from '#lib/assets/icons/plus.svg';
	import rotateCcw from '#lib/assets/icons/rotate-ccw.svg';
	import type { Quiz } from '#lib/api/client.js';

	const id = page.params.quiz_id ?? '';

	let view = $state<'loading' | 'failed' | 'not-found' | 'ready'>('loading');
	let quiz = $state<Quiz>();

	/** As reportadas não contam, nem no total nem na conta (RF-30). */
	const reported = $derived((quiz?.questions ?? []).filter((q) => q.reported).length);
	const answered = $derived(
		(quiz?.questions ?? []).filter((q) => q.answer && !q.reported).length
	);
	const correct = $derived(
		(quiz?.questions ?? []).filter((q) => q.answer?.is_correct && !q.reported).length
	);
	const wrong = $derived(answered - correct);

	async function read(): Promise<void> {
		view = 'loading';
		const answer = await api.GET('/quizzes/{quiz_id}', { params: { path: { quiz_id: id } } });
		if (answer.error) {
			view = answer.response.status === 404 ? 'not-found' : 'failed';
			return;
		}
		quiz = answer.data;
		view = 'ready';
	}

	$effect(() => {
		void read();
	});
</script>

<div class="result-screen">
	{#if quiz}
		<a class="back" href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: quiz.subject.id })}>
			<img src={chevronLeft} data-icon="chevron-left" alt="" width="16" height="16" aria-hidden="true" />{quiz
				.subject.name}
		</a>
	{:else}
		<a class="back" href={resolve('/(app)')}>
			<img src={chevronLeft} data-icon="chevron-left" alt="" width="16" height="16" aria-hidden="true" />Disciplina
		</a>
	{/if}

	{#if view === 'loading'}
		<div class="card" aria-busy="true">
			<span class="waiting-row" aria-hidden="true"></span>
			<p class="body-s secondary" role="status">Carregando o resultado</p>
		</div>
	{:else if view === 'not-found'}
		<h1>Não encontrado</h1>
		<p class="body-m secondary">Esta sessão não existe.</p>
	{:else if view === 'failed'}
		<p class="alert alert-danger" role="alert">
			<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span
				>Não foi possível carregar</span
			>
		</p>
		<button class="button button-primary" type="button" onclick={read}>Tentar de novo</button>
	{:else}
		<section class="card result">
			<p class="label-s done">Sessão concluída</p>

			{#if answered === 0}
				<!-- A sessão que terminou sem nenhuma resposta não tem placar: dizer
				     "Você acertou todas" a quem reportou tudo seria falso (item 0020). -->
				<h1 class="heading-h2">Nenhuma questão respondida</h1>
				<p class="body-m secondary">
					{#if reported > 0}
						As questões desta sessão foram reportadas e não contam.
					{:else}
						A sessão foi encerrada antes da primeira resposta.
					{/if}
				</p>
			{:else if wrong === 0}
				<!-- Sem nenhum erro a tela não oferece refazer: não há o que refazer, e a
				     ação principal passa a ser uma sessão nova (AC 31). -->
				<h1 class="heading-h2">Você acertou todas</h1>
				<p class="body-m secondary">{correct} de {answered} acertos nas questões respondidas</p>
			{:else}
				<h1 class="score"><strong>{correct}</strong> <span class="of">de {answered}</span></h1>
				<p class="body-m secondary">acertos nas questões respondidas</p>
			{/if}

			<p class="body-s counts">
				<span class="right">{correct} {correct === 1 ? 'acerto' : 'acertos'}</span>
				<span class="miss">{wrong} {wrong === 1 ? 'erro' : 'erros'}</span>
				{#if reported > 0}
					<span class="secondary">{reported} reportada{reported === 1 ? '' : 's'} (não conta)</span>
				{/if}
			</p>

			<div class="ways-out">
				{#if wrong > 0}
					<!-- M-07 chega com o item 0023, que cria a conta de questões a refazer. -->
					<button class="button button-primary" type="button" disabled>
						<img src={rotateCcw} data-icon="rotate-ccw" alt="" width="16" height="16" aria-hidden="true" />Refazer
						as que errei
					</button>
				{:else}
					<a
						class="button button-primary"
						href={resolve('/(app)/disciplinas/[subject_id]/nova-sessao', {
							subject_id: quiz!.subject.id
						})}
					>
						<img src={plus} data-icon="plus" alt="" width="16" height="16" aria-hidden="true" />Nova sessão</a
					>
				{/if}
				<!-- T-12, com de=resultado para o "<" de lá voltar para esta tela. -->
				<a
					class="button button-secondary"
					href="{resolve('/(app)/sessoes/[quiz_id]/respostas', { quiz_id: id })}?de=resultado"
					>Ver respostas</a
				>
				<a
					class="button button-ghost"
					href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: quiz!.subject.id })}
					>Voltar à disciplina</a
				>
			</div>
		</section>
	{/if}
</div>

<style>
	.result-screen {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.result {
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-16) var(--space-8);
		text-align: center;
	}

	.done {
		margin: 0;
		text-transform: uppercase;
		color: var(--color-text-accent);
	}

	.score {
		margin: 0;
		font: 600 88px/92px var(--font-serif);
		letter-spacing: -1px;
	}

	.score .of {
		font-size: 32px;
	}

	.counts {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: var(--space-4);
		margin: 0;
	}

	.right {
		color: var(--color-text-success);
	}

	.miss {
		color: var(--color-text-danger);
	}

	.ways-out {
		display: flex;
		flex-direction: column;
		align-items: stretch;
		gap: var(--space-3);
		width: 320px;
		margin-top: var(--space-4);
	}
</style>
