// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { arrangement } from '#lib/testing/arrangement.js';
import { deferred, json, problem, stubFetch } from '#lib/testing/http.js';
import Page from './+page.svelte';

// T-10 Resultado (US-14): acertos sobre as questões respondidas, com as reportadas fora
// da conta. A composição é da frame 10:980; o carregamento, a falha e o caso sem erro
// seguem o mesmo desenho que T-07 tem em 78:1083 e 80:1168, e as frames próprias são a
// dívida do item 0027.

const quizId = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4d01';
const subjectId = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01';

/** Uma questão respondida: certa, errada, ou reportada e fora da conta. */
function question(n: number, state: 'correct' | 'wrong' | 'reported') {
	const key = `0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f${n}1`;
	return {
		id: `0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4e0${n}`,
		position: n,
		statement: `Pergunta ${n}?`,
		options: [{ id: key, label: 'A', text: 'Usabilidade' }],
		reported: state === 'reported',
		answer:
			state === 'reported'
				? null
				: {
						option_id: key,
						is_correct: state === 'correct',
						answer_key_option_id: key,
						explanation: 'Porque sim.',
						citation: { document_name: 'aula-01.pdf', page_number: 1 }
					}
	};
}

function quiz(questions: ReturnType<typeof question>[]) {
	return {
		id: quizId,
		kind: 'new',
		status: 'completed',
		created_at: '2026-11-29T10:00:00Z',
		answered_count: questions.filter((q) => q.answer).length,
		correct_count: questions.filter((q) => q.answer?.is_correct).length,
		subject: { id: subjectId, name: 'Gestão e Qualidade de Software' },
		requested_count: 10,
		questions
	};
}

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('$app/state', () => ({ page: { params: { quiz_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4d01' } } }));

afterEach(() => vi.unstubAllGlobals());

it('T-10 is arranged as the design draws it', async () => {
	// Dois acertos, um erro e uma reportada: 2 de 3, porque a reportada não conta.
	stubFetch(
		json(200, quiz([question(1, 'correct'), question(2, 'correct'), question(3, 'wrong'), question(4, 'reported')]))
	);
	const { container } = render(Page);
	await screen.findByText(/acertos nas questões respondidas/);

	// Frame 10:980, em ordem de documento.
	expect(arrangement(container.ownerDocument.body)).toEqual([
		'a Gestão e Qualidade de Software [chevron-left]',
		'p Sessão concluída',
		'h1 2 de 3',
		'p acertos nas questões respondidas',
		'p 2 acertos 1 erro 1 reportada (não conta)',
		'button-primary Refazer as que errei [rotate-ccw]',
		'button-secondary Ver respostas',
		'button-ghost Voltar à disciplina'
	]);
});

it('T-10 counts only the questions that were answered', async () => {
	stubFetch(
		json(200, quiz([question(1, 'correct'), question(2, 'wrong'), question(3, 'reported')]))
	);
	render(Page);
	await screen.findByText(/acertos nas questões respondidas/);

	// O denominador são as respondidas, e a reportada fica fora dele e da linha (AC 28).
	expect(screen.getByRole('heading', { level: 1 }).textContent?.replace(/\s+/g, ' ')).toContain('1 de 2');
	expect(screen.getByText(/1 reportada \(não conta\)/)).toBeTruthy();
});

it('T-10 waits for the result', async () => {
	const pending = deferred();
	stubFetch(pending.promise);
	const { container } = render(Page);
	await waitFor(() => expect(screen.getByRole('status')).toBeTruthy());
	expect(screen.getByRole('status').textContent).toContain('Carregando');
	expect(container.querySelectorAll('.waiting-row').length).toBeGreaterThan(0);
	pending.resolve(json(200, quiz([question(1, 'correct')])));
});

it('T-10 reports a read that failed', async () => {
	stubFetch(problem(500, 'internal_error'), json(200, quiz([question(1, 'correct')])));
	render(Page);
	const alert = await screen.findByRole('alert');
	expect(alert.textContent).toContain('Não foi possível carregar');

	await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
	await screen.findByText(/Você acertou todas/);
});

it('T-10 says the student got them all right', async () => {
	stubFetch(json(200, quiz([question(1, 'correct'), question(2, 'correct')])));
	render(Page);
	await screen.findByText('Você acertou todas');

	// Sem erro não há o que refazer: a saída principal passa a ser uma sessão nova
	// (AC 31), e "Refazer as que errei" não aparece.
	expect(screen.queryByRole('button', { name: /Refazer as que errei/ })).toBeNull();
	const action = screen.getByRole('link', { name: /Nova sessão/ });
	expect(action.className).toContain('button-primary');
	expect(action.getAttribute('href')).toBe(`/disciplinas/${subjectId}/nova-sessao`);
});

it('T-10 opens the answers of the session', async () => {
	stubFetch(json(200, quiz([question(1, 'wrong')])));
	render(Page);
	await screen.findByText(/acertos nas questões respondidas/);

	// "Ver respostas" leva a T-12 desta sessão, e avisa de onde o aluno veio para o "<"
	// de lá voltar para cá. M-07 chega com o item 0023, e até lá fica desabilitada.
	expect(screen.getByRole('link', { name: 'Ver respostas' }).getAttribute('href')).toBe(
		`/sessoes/${quizId}/respostas?de=resultado`
	);
	expect((screen.getByRole('button', { name: /Refazer as que errei/ }) as HTMLButtonElement).disabled).toBe(true);
	expect(screen.getByRole('link', { name: 'Voltar à disciplina' }).getAttribute('href')).toBe(
		`/disciplinas/${subjectId}`
	);
});

// ---- questões reportadas (item 0020) ----------------------------------------

/** Uma questão respondida e depois reportada: a resposta fica, mas não conta (RF-36). */
function reportedAfterAnswering(n: number) {
	return { ...question(n, 'correct'), reported: true };
}

it('T-10 leaves the reported questions out of the count', async () => {
	// Um acerto que conta, um acerto reportado que não conta e uma reportada sem
	// resposta: 1 de 1, com 2 reportadas na linha (AC 22, RF-36).
	stubFetch(
		json(200, quiz([question(1, 'correct'), reportedAfterAnswering(2), question(3, 'reported')]))
	);
	const { container } = render(Page);
	await screen.findByText(/acertos nas questões respondidas/);

	expect(arrangement(container.ownerDocument.body)).toEqual([
		'a Gestão e Qualidade de Software [chevron-left]',
		'p Sessão concluída',
		'h1 Você acertou todas',
		'p 1 de 1 acertos nas questões respondidas',
		'p 1 acerto 0 erros 2 reportadas (não conta)',
		'button-primary Nova sessão [plus]',
		'button-secondary Ver respostas',
		'button-ghost Voltar à disciplina'
	]);
});

it('T-10 says nothing was answered', async () => {
	// Reportadas todas as questões, a sessão conclui sem nenhuma resposta: dizer "Você
	// acertou todas" a quem não respondeu nada seria falso (AC 23).
	stubFetch(json(200, quiz([question(1, 'reported'), question(2, 'reported')])));
	const { container } = render(Page);
	await screen.findByRole('heading', { name: 'Nenhuma questão respondida' });

	expect(arrangement(container.ownerDocument.body)).toEqual([
		'a Gestão e Qualidade de Software [chevron-left]',
		'p Sessão concluída',
		'h1 Nenhuma questão respondida',
		'p As questões desta sessão foram reportadas e não contam.',
		'p 0 acertos 0 erros 2 reportadas (não conta)',
		'button-primary Nova sessão [plus]',
		'button-secondary Ver respostas',
		'button-ghost Voltar à disciplina'
	]);
	// E nada de "Refazer as que errei": não há erro a refazer.
	expect(screen.queryByRole('button', { name: /Refazer as que errei/ })).toBeNull();
});
