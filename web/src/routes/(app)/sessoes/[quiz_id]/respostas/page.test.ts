// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { arrangement } from '#lib/testing/arrangement.js';
import { deferred, json, problem, stubFetch } from '#lib/testing/http.js';
import Page from './+page.svelte';

// T-12 Detalhe da sessão (US-19): o que o aluno respondeu, com o gabarito, a explicação
// e a citação. A composição é da frame 16:1121; o carregamento, o vazio, a falha e o não
// encontrado seguem o desenho que T-07 tem em 78:1083 e 80:1168, e as frames próprias
// são a dívida do item 0027.

const quizId = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4d01';
const subjectId = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01';

/**
 * Uma questão da sessão: errada, certa, reportada ou sem resposta.
 *
 * A reportada carrega resposta gravada, que é o caso para o qual a regra existe: a
 * resposta a uma questão reportada não conta e não aparece (RF-36). Uma reportada sem
 * resposta já sairia por não ter resposta, e então o filtro do reporte não decidiria
 * nada neste teste.
 */
function question(n: number, state: 'wrong' | 'correct' | 'reported' | 'unanswered') {
	const chosen = `0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f${n}1`;
	const key = `0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f${n}2`;
	const answered = state !== 'unanswered';
	return {
		id: `0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4e0${n}`,
		position: n,
		statement: `Pergunta ${n}?`,
		options: [
			{ id: chosen, label: 'A', text: 'Usabilidade' },
			{ id: key, label: 'B', text: 'Manutenibilidade' },
			{ id: `${key}-c`, label: 'C', text: 'Portabilidade' },
			{ id: `${key}-d`, label: 'D', text: 'Confiabilidade' }
		],
		reported: state === 'reported',
		answer: answered
			? {
					option_id: state === 'wrong' ? chosen : key,
					is_correct: state !== 'wrong',
					answer_key_option_id: key,
					explanation: `A manutenibilidade da pergunta ${n} reúne modificabilidade.`,
					citation: { document_name: 'aula-02-qualidade.pdf', page_number: 14 }
				}
			: null
	};
}

function quiz(questions: ReturnType<typeof question>[], over: Record<string, unknown> = {}) {
	return {
		id: quizId,
		kind: 'new',
		status: 'completed',
		created_at: '2026-10-22T12:00:00Z',
		answered_count: 9,
		correct_count: 7,
		subject: { id: subjectId, name: 'Gestão e Qualidade de Software' },
		requested_count: 10,
		questions,
		...over
	};
}

const state = vi.hoisted(() => ({ search: '' }));

vi.mock('$app/state', () => ({
	page: {
		params: { quiz_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4d01' },
		get url() {
			return new URL('http://localhost/sessoes/x/respostas' + state.search);
		}
	}
}));

afterEach(() => {
	vi.unstubAllGlobals();
	state.search = '';
});

it('T-12 is arranged as the design draws it', async () => {
	stubFetch(json(200, quiz([question(1, 'wrong'), question(2, 'correct')])));
	const { container } = render(Page);
	await screen.findByText(/1\. Pergunta 1\?/);

	// Frame 16:1121, em ordem de documento: o erro aberto com a explicação, o acerto
	// fechado com "Ver explicação".
	expect(arrangement(container.ownerDocument.body)).toEqual([
		'a Histórico [chevron-left]',
		'h1 Sessão de 22/10/2026 · Nova · 7 acertos de 9',
		'h2 1. Pergunta 1?',
		'p A manutenibilidade da pergunta 1 reúne modificabilidade.',
		'p aula-02-qualidade.pdf · página 14 [file-text]',
		'h2 2. Pergunta 2?',
		'p Sua resposta: B. Manutenibilidade Ver explicação',
		'button Ver explicação'
	]);

	// O arranjo é plano e varre h1, h2, p, campos, botões e links (arrangement.ts), então
	// não alcança nem a marca da questão nem o rótulo do painel, que a frame desenha.
	const question1 = container.querySelector('.question') as HTMLElement;
	expect(question1.querySelector('.badge')?.textContent?.trim()).toBe('Errou');
	expect(question1.querySelector('.why-title')?.textContent?.trim()).toBe('Explicação');
	// A questão é a marca, o enunciado, as alternativas e a explicação, nessa ordem.
	expect([...question1.children].map((el) => el.className.split(' ')[0])).toEqual([
		'badge',
		'heading-h3',
		'options',
		'why'
	]);
});

it('T-12 opens the question the student got wrong', async () => {
	stubFetch(json(200, quiz([question(1, 'wrong')])));
	const { container } = render(Page);
	await screen.findByText(/1\. Pergunta 1\?/);

	expect(screen.getByText('Errou')).toBeTruthy();
	// As quatro alternativas, com a escolhida e o gabarito marcados (frame 16:1121).
	const options = [...container.querySelectorAll('.option')].map(
		(el) => `${el.getAttribute('data-state')} ${(el.textContent ?? '').replace(/\s+/g, ' ').trim()}`
	);
	expect(options).toEqual([
		'wrong A Usabilidade Sua resposta ✗',
		'key B Manutenibilidade Resposta certa ✓',
		'other C Portabilidade',
		'other D Confiabilidade'
	]);
	expect(screen.getByText('A manutenibilidade da pergunta 1 reúne modificabilidade.')).toBeTruthy();
	expect(screen.getByText(/aula-02-qualidade\.pdf · página 14/)).toBeTruthy();
});

it('T-12 keeps the right answer closed', async () => {
	stubFetch(json(200, quiz([question(2, 'correct')])));
	render(Page);
	await screen.findByText(/2\. Pergunta 2\?/);

	expect(screen.getByText('Acertou')).toBeTruthy();
	expect(screen.getByText('Sua resposta: B. Manutenibilidade')).toBeTruthy();
	expect(screen.getByRole('button', { name: 'Ver explicação' })).toBeTruthy();
	// A explicação do acerto não está à vista antes de o aluno pedir.
	expect(screen.queryByText(/reúne modificabilidade/)).toBeNull();
});

it('T-12 opens the explanation of a right answer', async () => {
	stubFetch(json(200, quiz([question(2, 'correct')])));
	render(Page);
	await screen.findByText(/2\. Pergunta 2\?/);

	await fireEvent.click(screen.getByRole('button', { name: 'Ver explicação' }));

	expect(screen.getByText('A manutenibilidade da pergunta 2 reúne modificabilidade.')).toBeTruthy();
	expect(screen.getByText(/aula-02-qualidade\.pdf · página 14/)).toBeTruthy();
});

it('T-12 leaves the reported and the unanswered out', async () => {
	const reported = question(2, 'reported');
	stubFetch(json(200, quiz([question(1, 'wrong'), reported, question(3, 'unanswered')])));
	const { container } = render(Page);
	await screen.findByText(/1\. Pergunta 1\?/);

	// A reportada tem resposta gravada e mesmo assim sai: nem o enunciado, nem a
	// resposta dela, nem a marca de acerto que ela teria (RF-36, door 2).
	expect(reported.answer).not.toBeNull();
	expect(screen.queryByText(/2\. Pergunta 2\?/)).toBeNull();
	expect(screen.queryByText(/reúne modificabilidade\./)?.textContent).not.toContain('pergunta 2');
	expect(screen.queryByText('Acertou')).toBeNull();
	// A sem resposta nunca esteve no histórico.
	expect(screen.queryByText(/3\. Pergunta 3\?/)).toBeNull();
	expect(container.querySelectorAll('.question')).toHaveLength(1);
});

it('T-12 says nothing was answered yet', async () => {
	stubFetch(
		json(200, quiz([question(1, 'reported'), question(2, 'unanswered')], {
			status: 'in_progress',
			answered_count: 0,
			correct_count: 0
		}))
	);
	render(Page);

	await screen.findByText('Nenhuma questão respondida ainda');
});

it('T-12 waits for the session', async () => {
	const pending = deferred();
	stubFetch(pending.promise);
	const { container } = render(Page);

	await waitFor(() => expect(screen.getByLabelText('Carregando as respostas')).toBeTruthy());
	expect(container.querySelectorAll('.waiting-row').length).toBeGreaterThan(0);
	pending.resolve(json(200, quiz([question(1, 'wrong')])));
});

it('T-12 offers a retry when the session fails to load', async () => {
	stubFetch(json(500, { code: 'internal_error' }));
	render(Page);

	await screen.findByText('Não foi possível carregar');
	stubFetch(json(200, quiz([question(1, 'wrong')])));
	await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));

	await screen.findByText(/1\. Pergunta 1\?/);
});

it('T-12 shows not found', async () => {
	stubFetch(problem(404, 'not_found'));
	render(Page);

	await screen.findByText('Não encontrado');
	expect(screen.getByText('Esta sessão não existe.')).toBeTruthy();
});

it('T-12 goes back to the history', async () => {
	stubFetch(json(200, quiz([question(1, 'wrong')])));
	render(Page);
	await screen.findByText(/1\. Pergunta 1\?/);

	expect(screen.getByRole('link', { name: /Histórico/ }).getAttribute('href')).toBe(
		`/disciplinas/${subjectId}/historico`
	);
});

it('T-12 goes back to the result', async () => {
	// A volta é para a tela de onde o aluno veio: T-10 avisa pelo endereço.
	state.search = '?de=resultado';
	stubFetch(json(200, quiz([question(1, 'wrong')])));
	render(Page);
	await screen.findByText(/1\. Pergunta 1\?/);

	expect(screen.getByRole('link', { name: /Resultado/ }).getAttribute('href')).toBe(
		`/sessoes/${quizId}/resultado`
	);
});

it('T-12 shows a session still in progress', async () => {
	stubFetch(
		json(200, quiz([question(1, 'wrong'), question(2, 'unanswered')], {
			status: 'in_progress',
			answered_count: 1,
			correct_count: 0
		}))
	);
	const { container } = render(Page);
	await screen.findByText(/1\. Pergunta 1\?/);

	// Só a respondida, e nada para acionar sobre ela: nenhuma alternativa é um botão.
	expect(screen.queryByText(/2\. Pergunta 2\?/)).toBeNull();
	expect(container.querySelectorAll('.option button')).toHaveLength(0);
});
