<script lang="ts">
	// T-12 Detalhe da sessão (US-19): o que o aluno respondeu, questão por questão, com o
	// gabarito, a explicação e a citação. A composição é da frame 16:1121; o
	// carregamento, o vazio, a falha e o não encontrado seguem a forma que 78:1083 e
	// 80:1168 já deram aos mesmos estados, e as frames próprias são a dívida do item 0027.
	//
	// Erros vêm abertos e acertos fechados, com "Ver explicação": o aluno revisa primeiro
	// o que errou sem rolar por tudo (docs/wireframes.md T-12).
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import chevronLeft from '#lib/assets/icons/chevron-left.svg';
	import fileText from '#lib/assets/icons/file-text.svg';
	import type { Quiz, QuizQuestion } from '#lib/api/client.js';

	const id = page.params.quiz_id ?? '';
	/** De onde o aluno veio: T-10 avisa, e o "<" volta para lá (docs/wireframes.md). */
	const fromResult = $derived(page.url.searchParams.get('de') === 'resultado');

	let view = $state<'loading' | 'failed' | 'not-found' | 'ready'>('loading');
	let quiz = $state<Quiz>();
	/** As questões certas cuja explicação o aluno abriu. */
	let opened = $state<string[]>([]);

	// RF-36: a questão reportada e a resposta a ela saem do histórico, e a questão sem
	// resposta nunca esteve nele.
	const answered = $derived(
		(quiz?.questions ?? []).filter((q) => q.answer && !q.reported)
	);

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

	/** A data que o aluno reconhece: a do relógio dele, em pt-BR (frame 16:1121). */
	function day(iso: string): string {
		return new Date(iso).toLocaleDateString('pt-BR');
	}

	function label(question: QuizQuestion): string {
		return question.options.find((o) => o.id === question.answer?.option_id)?.label ?? '';
	}

	function text(question: QuizQuestion): string {
		return question.options.find((o) => o.id === question.answer?.option_id)?.text ?? '';
	}

	$effect(() => {
		void read();
	});
</script>

<div class="answers">
	{#if fromResult}
		<a class="back" href={resolve('/(app)/sessoes/[quiz_id]/resultado', { quiz_id: id })}>
			<img src={chevronLeft} data-icon="chevron-left" alt="" width="16" height="16" aria-hidden="true" />Resultado
		</a>
	{:else if quiz}
		<a
			class="back"
			href={resolve('/(app)/disciplinas/[subject_id]/historico', { subject_id: quiz.subject.id })}
		>
			<img src={chevronLeft} data-icon="chevron-left" alt="" width="16" height="16" aria-hidden="true" />Histórico</a
		>
	{:else}
		<a class="back" href={resolve('/(app)')}>
			<img src={chevronLeft} data-icon="chevron-left" alt="" width="16" height="16" aria-hidden="true" />Disciplinas</a
		>
	{/if}

	{#if view === 'loading'}
		<ul class="list" aria-label="Carregando as respostas">
			{#each [...Array(3).keys()] as index (index)}
				<li class="list-row" aria-hidden="true"><span class="waiting-row"></span></li>
			{/each}
		</ul>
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
	{:else if quiz}
		<h1 class="heading-h2">
			Sessão de {day(quiz.created_at)} · {quiz.kind === 'retry' ? 'Refazer' : 'Nova'} · {quiz.correct_count}
			acertos de {quiz.answered_count}
		</h1>

		{#if answered.length === 0}
			<p class="body-m secondary">Nenhuma questão respondida ainda</p>
		{:else}
			{#each answered as question (question.id)}
				{@const right = question.answer?.is_correct}
				{@const open = !right || opened.includes(question.id)}
				<section class="question" aria-label="Questão {question.position}">
					<span class="badge {right ? 'badge-success' : 'badge-danger'}">
						{right ? 'Acertou' : 'Errou'}
					</span>
					<h2 class="heading-h3 statement">{question.position}. {question.statement}</h2>

					{#if right && !open}
						<p class="body-m closed">
							<span>Sua resposta: {label(question)}. {text(question)}</span>
							<button
								class="see"
								type="button"
								onclick={() => (opened = [...opened, question.id])}
							>
								Ver explicação
							</button>
						</p>
					{:else}
						<ul class="options" aria-label="Alternativas">
							{#each question.options as option (option.id)}
								{@const chosen = option.id === question.answer?.option_id}
								{@const key = option.id === question.answer?.answer_key_option_id}
								<li
									class="option"
									data-state={key ? 'key' : chosen ? 'wrong' : 'other'}
								>
									<span class="letter" aria-hidden="true">{option.label}</span>
									<span class="text">{option.text}</span>
									{#if key}
										<span class="mark body-s">{chosen ? 'Sua resposta' : 'Resposta certa'} ✓</span>
									{:else if chosen}
										<span class="mark body-s">Sua resposta ✗</span>
									{/if}
								</li>
							{/each}
						</ul>

						{#if question.answer?.explanation}
							<section class="why" aria-label="Por que a resposta certa é essa">
								<h3 class="label-m why-title">Explicação</h3>
								<p class="body-m">{question.answer.explanation}</p>
								{#if question.answer.citation}
									<p class="body-s secondary source">
										<img src={fileText} data-icon="file-text" alt="" width="16" height="16" aria-hidden="true" />{question
											.answer.citation.document_name} · página {question.answer.citation.page_number}
									</p>
								{/if}
							</section>
						{/if}
					{/if}
				</section>
			{/each}
		{/if}
	{/if}
</div>

<style>
	.answers {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-4);
	}

	h1 {
		margin: 0;
	}

	.back {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
	}

	.secondary {
		color: var(--color-text-secondary);
	}

	/* Uma questão é a marca, o enunciado e, abaixo, o que o aluno respondeu: aberta com
	   as alternativas e a explicação, fechada com uma linha só (frame 16:1121). */
	.question {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-3);
		width: 100%;
		padding: var(--space-6);
		background: var(--color-bg-surface);
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-md);
	}

	.statement {
		margin: 0;
		max-width: 60ch;
	}

	.closed {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		width: 100%;
		margin: 0;
	}

	.see {
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--color-text-accent);
		font: inherit;
		cursor: pointer;
	}

	.see:hover {
		text-decoration: underline;
	}

	.options {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		width: 100%;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	/* A mesma composição de alternativa de T-09, sem a interação: no histórico nada é
	   respondido de novo. */
	.option {
		display: flex;
		align-items: center;
		gap: var(--space-4);
		width: 100%;
		padding: var(--space-4) var(--space-6);
		background: var(--color-bg-surface);
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-md);
	}

	.letter {
		display: grid;
		place-items: center;
		width: 28px;
		height: 28px;
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-full);
	}

	.option[data-state='key'] .letter {
		background: var(--color-bg-success);
		border-color: var(--color-bg-success);
		color: var(--color-text-on-accent);
	}

	.option[data-state='wrong'] .letter {
		background: var(--color-bg-danger);
		border-color: var(--color-bg-danger);
		color: var(--color-text-on-accent);
	}

	.mark {
		font-weight: 500;
	}

	.option[data-state='key'] .mark {
		color: var(--color-text-success);
	}

	.option[data-state='wrong'] .mark {
		color: var(--color-text-danger);
	}

	.text {
		flex: 1 1 auto;
	}

	.option[data-state='key'] {
		border-color: var(--color-border-success);
		background: var(--color-bg-success-subtle);
	}

	.option[data-state='wrong'] {
		border-color: var(--color-border-danger);
		background: var(--color-bg-danger-subtle);
	}

	.option[data-state='other'] {
		color: var(--color-text-muted);
	}

	.why {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		width: 100%;
		padding: var(--space-6);
		background: var(--color-bg-subtle);
		border-radius: var(--radius-md);
	}

	.why-title {
		margin: 0;
		text-transform: uppercase;
		color: var(--color-text-accent);
	}

	.why p {
		margin: 0;
	}

	.source {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		margin: 0;
	}
</style>
