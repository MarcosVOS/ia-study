<script lang="ts">
	// T-09 Questão (US-14, US-15): o aluno responde uma questão por vez, na ordem da
	// sessão, e descobre na hora se acertou. A composição dos três estados desenhados é
	// das frames 10:709 (antes de responder), 10:896 (depois de um acerto) e 10:791
	// (depois de um erro); o carregamento e as duas falhas seguem a forma que as frames
	// 78:1083 e 80:1168 deram aos mesmos estados em T-07, e as frames próprias são a
	// dívida do item 0027.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import EndSessionModal from '#lib/components/end-session-modal.svelte';
	import ReportQuestionModal from '#lib/components/report-question-modal.svelte';
	import { notice } from '#lib/notice.svelte.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import chevronLeft from '#lib/assets/icons/chevron-left.svg';
	import fileText from '#lib/assets/icons/file-text.svg';
	import type { Quiz, QuizQuestion } from '#lib/api/client.js';

	const id = page.params.quiz_id ?? '';

	let view = $state<'loading' | 'failed' | 'not-found' | 'ready'>('loading');
	let quiz = $state<Quiz>();
	/** A alternativa marcada, antes de confirmar. */
	let chosen = $state<string>();
	let writing = $state(false);
	/** O que a gravação respondeu, quando não gravou a resposta. */
	let failure = $state<string>();
	let nextButton = $state<HTMLElement>();
	/** O menu "⋯", longe de "Confirmar" para não ser clicado no ritmo das respostas. */
	let menuOpen = $state(false);
	/** M-05, aberta pelo menu: encerrar é uma saída da sessão, não uma resposta. */
	let endOpen = $state(false);
	/** M-06 aberta sobre a questão da tela, respondida ou não (US-18). */
	let reporting = $state(false);

	/** As questões que o aluno ainda vê: uma reportada sai da sessão (invariante 18). */
	const shown = $derived((quiz?.questions ?? []).filter((q) => !q.reported));
	/** A questão aberta é a primeira sem resposta; respondidas todas, não há nenhuma. */
	const current = $derived<QuizQuestion | undefined>(shown.find((q) => !q.answer));
	/** Depois de responder, a questão respondida continua na tela até "Próxima". */
	let showing = $state<QuizQuestion>();
	const open = $derived(showing ?? current);
	/**
	 * "Questão 3 de 10" conta entre as não reportadas (docs/api-map.md), e conta a
	 * questão que está na tela: responder não adianta o contador, que só anda quando o
	 * aluno segue para a próxima (frames 10:791 e 10:896).
	 */
	const position = $derived(
		open ? shown.findIndex((q) => q.id === open.id) + 1 : shown.length
	);
	const locked = $derived(Boolean(showing?.answer));
	const last = $derived(Boolean(showing) && !current);
	/** O que M-05 conta: as respondidas e, pelo resto, as que voltam a ser inéditas. */
	const answered = $derived(shown.filter((q) => q.answer).length);

	async function read(): Promise<void> {
		const answer = await api.GET('/quizzes/{quiz_id}', { params: { path: { quiz_id: id } } });
		if (answer.error) {
			view = answer.response.status === 404 ? 'not-found' : 'failed';
			return;
		}
		quiz = answer.data;
		view = 'ready';
		// Uma sessão já concluída não tem questão para abrir: o lugar dela é T-10.
		if (quiz.status === 'completed' && !showing) {
			await goto(resolve('/(app)/sessoes/[quiz_id]/resultado', { quiz_id: id }));
		}
	}

	/** "Confirmar": grava a resposta e mostra a correção (RF-27, RF-28). */
	async function confirm(): Promise<void> {
		if (!current || !chosen || writing) return;
		writing = true;
		failure = undefined;
		const answer = await api.POST('/quiz_questions/{quiz_question_id}/answer', {
			params: { path: { quiz_question_id: current.id } },
			body: { option_id: chosen }
		});
		writing = false;
		if (answer.error) {
			// A alternativa escolhida fica: "Tentar de novo" é a mesma confirmação, e o
			// aluno não escolhe de novo o que já escolheu (AC 22).
			failure = 'Não foi possível gravar a resposta';
			return;
		}
		// A resposta vem da confirmação e a sessão não é relida (docs/api-map.md).
		showing = { ...current, answer: answer.data };
		quiz = quiz && {
			...quiz,
			status: answer.data.quiz_status,
			questions: quiz.questions.map((q) => (q.id === current.id ? showing! : q))
		};
		chosen = undefined;
	}

	/**
	 * "Encerrar sessão" de M-05 (US-17): encerrada, a sessão não tem mais questão para
	 * abrir, e o aluno volta à disciplina com o aviso. A modal é dona da falha.
	 */
	async function end(): Promise<{ ok: boolean }> {
		const { response } = await api.PATCH('/quizzes/{quiz_id}', {
			params: { path: { quiz_id: id } },
			body: { status: 'completed' }
		});
		if (!response.ok) return { ok: false };
		notice.show('Sessão encerrada');
		await goto(resolve('/(app)/disciplinas/[subject_id]', { subject_id: quiz!.subject.id }));
		return { ok: true };
	}

	/**
	 * M-06 confirmada: a questão sai da sessão e nunca mais aparece (RF-33, RF-36). A
	 * sessão não é relida - o que a tela precisa saber é que esta questão foi reportada e
	 * em que estado a sessão ficou, e a resposta do reporte traz o segundo.
	 */
	async function confirmReport(reason: string): Promise<{ ok: boolean }> {
		const target = open;
		if (!target) return { ok: false };
		const answer = await api.POST('/quiz_questions/{quiz_question_id}/report', {
			params: { path: { quiz_question_id: target.id } },
			body: { reason: reason as 'wrong_answer_key' | 'out_of_material' | 'confusing' }
		});
		if (answer.error) return { ok: false };
		quiz = quiz && {
			...quiz,
			status: answer.data.quiz_status,
			questions: quiz.questions.map((q) => (q.id === target.id ? { ...q, reported: true } : q))
		};
		showing = undefined;
		chosen = undefined;
		failure = undefined;
		notice.show('Questão reportada');
		// Reportada a última sem resposta, não sobra questão: o lugar do aluno é T-10.
		if (!current) await goto(resolve('/(app)/sessoes/[quiz_id]/resultado', { quiz_id: id }));
		return { ok: true };
	}

	/** "Próxima": segue para a questão seguinte, ou para o resultado na última. */
	async function next(): Promise<void> {
		showing = undefined;
		if (!current) await goto(resolve('/(app)/sessoes/[quiz_id]/resultado', { quiz_id: id }));
	}

	/** 1 a 4 e A a D escolhem a alternativa; Enter confirma e, depois, avança. */
	function onkey(event: KeyboardEvent): void {
		if (event.key === 'Enter') {
			if (locked) void next();
			else void confirm();
			return;
		}
		if (locked || !open) return;
		const digit = '1234'.indexOf(event.key);
		const letter = 'ABCD'.indexOf(event.key.toUpperCase());
		const index = digit >= 0 ? digit : letter;
		if (index >= 0 && index < open.options.length) chosen = open.options[index].id;
	}

	$effect(() => {
		void read();
	});
	// Depois da resposta o foco vai para "Próxima", que é o que Enter avança.
	$effect(() => {
		if (locked) nextButton?.focus();
	});
</script>

<svelte:window onkeydown={onkey} />

<div class="question-screen">
	<div class="back-row">
		{#if quiz}
			<a class="back" href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: quiz.subject.id })}>
				<img src={chevronLeft} data-icon="chevron-left" alt="" width="16" height="16" aria-hidden="true" />{quiz
					.subject.name}
				<span class="body-s secondary saved">(progresso salvo)</span>
			</a>
		{:else}
			<a class="back" href={resolve('/(app)')}>
				<img src={chevronLeft} data-icon="chevron-left" alt="" width="16" height="16" aria-hidden="true" />Disciplina
				<span class="body-s secondary saved">(progresso salvo)</span>
			</a>
		{/if}
		<!-- Frames 10:709, 10:791 e 10:896 desenham o "⋯" no fim desta linha. "Questão
		     com problema" abre M-06, antes ou depois de responder, e "Encerrar sessão"
		     abre M-05 (docs/wireframes.md). -->
		<div class="menu">
			<button
				class="button button-ghost menu-button"
				type="button"
				aria-label="Ações da sessão"
				aria-expanded={menuOpen}
				onclick={() => (menuOpen = !menuOpen)}
			>
				⋯
			</button>
			{#if menuOpen}
				<ul class="menu-items" aria-label="Ações da sessão">
					<li>
						<button
							class="menu-item label-m"
							type="button"
							onclick={() => {
								menuOpen = false;
								reporting = true;
							}}
						>
							Questão com problema
						</button>
					</li>
					<li>
						<button
							class="menu-item label-m"
							type="button"
							onclick={() => {
								menuOpen = false;
								endOpen = true;
							}}
						>
							Encerrar sessão
						</button>
					</li>
				</ul>
			{/if}
		</div>
	</div>

	{#if view === 'loading'}
		<!-- As linhas de espera da T-07 enquanto a sessão é lida (AC 5). -->
		<div class="card" aria-busy="true">
			<span class="waiting-row" aria-hidden="true"></span>
			<span class="waiting-row" aria-hidden="true"></span>
			<p class="body-s secondary" role="status">Carregando a questão</p>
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
	{:else if open}
		<p class="body-s secondary counter">Questão {position} de {shown.length}</p>
		<progress class="progress" max={shown.length} value={position - 1}></progress>

		<h1 class="heading-h2 statement">{open.statement}</h1>

		<ul class="options" aria-label="Alternativas">
			{#each open.options as option (option.id)}
				{@const answer = showing?.answer}
				{@const isChosen = answer ? answer.option_id === option.id : chosen === option.id}
				{@const isKey = answer?.answer_key_option_id === option.id}
				<li>
					<button
						class="option"
						type="button"
						disabled={locked}
						aria-pressed={isChosen}
						data-state={!answer ? (isChosen ? 'chosen' : 'open') : isKey ? 'key' : isChosen ? 'wrong' : 'other'}
						onclick={() => (chosen = option.id)}
					>
						<span class="letter" aria-hidden="true">{option.label}</span>
						<span class="text">{option.text}</span>
						{#if answer && isKey}
							<span class="mark body-s">{answer.is_correct ? 'Você acertou' : 'Resposta certa'} ✓</span>
						{:else if answer && isChosen}
							<span class="mark body-s">Sua resposta ✗</span>
						{/if}
					</button>
				</li>
			{/each}
		</ul>

		{#if showing?.answer && !showing.answer.is_correct && showing.answer.explanation}
			<!-- RF-29: a explicação com a citação só aparece no erro (frame 10:791). -->
			<section class="why" aria-label="Por que a resposta certa é essa">
				<h2 class="label-m why-title">
					Por que é {showing.options.find((o) => o.id === showing?.answer?.answer_key_option_id)?.label}
				</h2>
				<p class="body-m">{showing.answer.explanation}</p>
				{#if showing.answer.citation}
					<p class="body-s secondary source">
						<img src={fileText} data-icon="file-text" alt="" width="16" height="16" aria-hidden="true" />Fonte:
						{showing.answer.citation.document_name} · página {showing.answer.citation.page_number}
					</p>
				{/if}
			</section>
		{/if}

		{#if failure}
			<p class="alert alert-danger" role="alert">
				<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span>{failure}</span>
			</p>
			<p class="retry">
				<button class="button button-secondary" type="button" disabled={writing} onclick={confirm}>
					Tentar de novo
				</button>
			</p>
		{/if}

		<footer class="actions">
			{#if locked}
				<button class="button button-primary" type="button" bind:this={nextButton} onclick={next}>
					{last ? 'Ver resultado' : 'Próxima →'}
				</button>
			{:else}
				<button
					class="button button-primary"
					type="button"
					disabled={!chosen || writing}
					onclick={confirm}
				>
					Confirmar
				</button>
			{/if}
		</footer>
	{/if}
</div>

{#if endOpen && quiz}
	<EndSessionModal
		answeredCount={answered}
		remainingCount={shown.length - answered}
		confirm={end}
		onclose={() => (endOpen = false)}
	/>
{/if}

{#if reporting && open}
	<ReportQuestionModal confirm={confirmReport} onclose={() => (reporting = false)} />
{/if}

<style>
	.question-screen {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.back-row {
		display: flex;
		align-items: center;
		gap: var(--space-4);
	}

	.back-row .back {
		flex: 1 1 auto;
	}

	.saved {
		margin-left: var(--space-2);
	}

	.menu {
		position: relative;
		flex: none;
	}

	/* As frames 10:709, 10:791 e 10:896 desenham os pontos soltos, sem caixa: o mesmo
	   "⋯" das linhas de PDF de T-06, e não o botão com borda que a disciplina usa. */
	.menu-button {
		width: var(--size-control-md);
		padding: 0;
		color: var(--color-text-muted);
	}

	.menu-items {
		position: absolute;
		right: 0;
		z-index: 1;
		margin: var(--space-1) 0 0;
		padding: var(--space-1);
		list-style: none;
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-md);
		background: var(--color-bg-surface);
	}

	.menu-item {
		display: block;
		width: 100%;
		padding: var(--space-2) var(--space-3);
		border: 0;
		border-radius: var(--radius-sm);
		background: transparent;
		color: var(--color-text-primary);
		text-align: left;
		white-space: nowrap;
	}

	.counter,
	.statement,
	.why p {
		margin: 0;
	}

	.progress {
		width: 100%;
		height: 6px;
		accent-color: var(--color-bg-accent);
	}

	.statement {
		max-width: 60ch;
	}

	.options {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	/* A alternativa inteira é clicável, não só o círculo (docs/wireframes.md T-09). */
	.option {
		display: flex;
		align-items: center;
		gap: var(--space-4);
		width: 100%;
		padding: var(--space-4) var(--space-6);
		background: var(--color-bg-surface);
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-md);
		font: inherit;
		text-align: left;
		cursor: pointer;
	}

	.option:disabled {
		cursor: default;
	}

	/* O círculo da letra, que o AnswerOption preenche no estado em que a alternativa
	   deixa de ser neutra. */
	.letter {
		display: grid;
		place-items: center;
		width: 28px;
		height: 28px;
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-full);
	}

	.option[data-state='chosen'] .letter {
		background: var(--color-bg-accent);
		border-color: var(--color-bg-accent);
		color: var(--color-text-on-accent);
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

	/* Certo e errado não dependem só da cor: levam ✓ ou ✗ e o texto ao lado. */
	.option[data-state='chosen'] {
		background: var(--color-bg-accent-subtle);
		border-color: var(--color-border-accent);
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
		padding: var(--space-6);
		background: var(--color-bg-subtle);
		border-radius: var(--radius-md);
	}

	.why-title {
		margin: 0;
		text-transform: uppercase;
		color: var(--color-text-accent);
	}

	.source {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		margin: 0;
	}

	.retry {
		margin: 0;
	}

	.actions {
		display: flex;
		justify-content: flex-end;
	}
</style>
