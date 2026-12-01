// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { arrangement, regions } from '#lib/testing/arrangement.js';
import { deferred, json, problem, stubFetch } from '#lib/testing/http.js';
import Page from './+page.svelte';

// T-11 Histórico (US-19): as sessões da disciplina, da mais recente para a mais antiga.
// A composição é da frame 16:1012; o carregamento, o vazio, a falha e o não encontrado
// seguem o desenho que T-07 tem em 78:1083 e 80:1168, e as frames próprias são a dívida
// do item 0027.

const subjectId = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01';

const subject = {
	id: subjectId,
	name: 'Gestão e Qualidade de Software',
	document_count: 2,
	quiz_count: 3,
	retry_question_count: 0,
	quiz_in_progress: null,
	quiz_preparation: null
};

/** Uma sessão do histórico, como a lista a responde. */
function quiz(n: number, over: Partial<Record<string, unknown>> = {}) {
	return {
		id: `0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4d0${n}`,
		kind: 'new',
		status: 'completed',
		created_at: `2026-10-2${n}T12:00:00Z`,
		answered_count: 4,
		correct_count: 3,
		...over
	};
}

vi.mock('$app/state', () => ({
	page: { params: { subject_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01' } }
}));

afterEach(() => vi.unstubAllGlobals());

it('T-11 is arranged as the design draws it', async () => {
	stubFetch(
		json(200, subject),
		json(200, {
			items: [
				quiz(4, { status: 'in_progress', answered_count: 4, correct_count: 3 }),
				quiz(3, { kind: 'retry', answered_count: 6, correct_count: 5 }),
				quiz(2, { answered_count: 9, correct_count: 7 })
			],
			next_cursor: null
		})
	);
	const { container } = render(Page);
	await screen.findByText(/3 acertos de 4 respondidas/);

	// Frame 16:1012, em ordem de documento.
	expect(arrangement(container.ownerDocument.body)).toEqual([
		'a Gestão e Qualidade de Software [chevron-left]',
		'h1 Histórico',
		'a 24/10/2026 nova em andamento 3 acertos de 4 respondidas',
		'button-primary Retomar [play]',
		'a 23/10/2026 refazer concluída 5 acertos de 6 respondidas ›',
		'a 22/10/2026 nova concluída 7 acertos de 9 respondidas ›'
	]);

	// O arranjo é plano e não distingue uma linha de duas regiões de duas linhas
	// empilhadas (arrangement.ts), e a frame desenha o texto à esquerda e, à direita, a
	// ação ou a seta.
	const rows = [...container.querySelectorAll<HTMLElement>('.quiz-row')];
	expect(rows.map((row) => regions(row))).toEqual([
		['quiz-link', 'button'],
		['quiz-link'],
		['quiz-link']
	]);
	expect(regions(rows[0].querySelector('.quiz-link') as HTMLElement)).toEqual(['quiz-text']);
	expect(regions(rows[1].querySelector('.quiz-link') as HTMLElement)).toEqual([
		'quiz-text',
		'chevron'
	]);
});

it('T-11 offers Retomar only on the session in progress', async () => {
	stubFetch(
		json(200, subject),
		json(200, {
			items: [quiz(4, { status: 'in_progress' }), quiz(3), quiz(2)],
			next_cursor: null
		})
	);
	const { container } = render(Page);
	await screen.findByText(/24\/10\/2026/);

	expect(screen.getAllByRole('link', { name: /Retomar/ })).toHaveLength(1);
	expect(screen.getAllByText('concluída')).toHaveLength(2);
	expect(screen.getAllByText('em andamento')).toHaveLength(1);

	// A sessão em andamento traz a ação e nenhuma seta; as concluídas, a seta e nenhuma
	// ação (frame 16:1012).
	const rows = [...container.querySelectorAll<HTMLElement>('.quiz-row')];
	expect(
		rows.map((row) => [!!row.querySelector('.button'), !!row.querySelector('.chevron')])
	).toEqual([
		[true, false],
		[false, true],
		[false, true]
	]);
});

it('T-11 links each row to its session', async () => {
	stubFetch(
		json(200, subject),
		json(200, { items: [quiz(4, { status: 'in_progress' }), quiz(2)], next_cursor: null })
	);
	render(Page);
	await screen.findByText(/24\/10\/2026/);

	// A linha abre o detalhe; "Retomar" leva à sessão em andamento.
	const open = screen.getByRole('link', { name: /24\/10\/2026/ });
	expect(open.getAttribute('href')).toBe(`/sessoes/${quiz(4).id}/respostas`);
	expect(screen.getByRole('link', { name: /Retomar/ }).getAttribute('href')).toBe(
		`/sessoes/${quiz(4).id}`
	);
	const older = screen.getByRole('link', { name: /22\/10\/2026/ });
	expect(older.getAttribute('href')).toBe(`/sessoes/${quiz(2).id}/respostas`);
});

it('T-11 appends the next page', async () => {
	// O observer do paginated-list não dispara no jsdom: a segunda página é pedida
	// quando o sentinela entra em cena, e aqui o teste o faz entrar.
	const observers: (() => void)[] = [];
	vi.stubGlobal(
		'IntersectionObserver',
		class {
			constructor(callback: (entries: { isIntersecting: boolean }[]) => void) {
				observers.push(() => callback([{ isIntersecting: true }]));
			}
			observe() {}
			disconnect() {}
		}
	);
	const requests = stubFetch(
		json(200, subject),
		json(200, { items: [quiz(4)], next_cursor: 'cursor-da-segunda' }),
		json(200, { items: [quiz(2)], next_cursor: null })
	);
	render(Page);
	await screen.findByText(/24\/10\/2026/);

	observers.forEach((fire) => fire());
	await screen.findByText(/22\/10\/2026/);

	// A segunda página foi pedida com o cursor que a primeira respondeu, e as duas
	// sessões ficam na tela.
	expect(requests[2].url).toContain('cursor=cursor-da-segunda');
	expect(screen.getByText(/24\/10\/2026/)).toBeTruthy();
});

it('T-11 waits for the first page', async () => {
	const pending = deferred();
	stubFetch(json(200, subject), pending.promise);
	const { container } = render(Page);

	await waitFor(() => expect(screen.getByLabelText('Carregando as sessões')).toBeTruthy());
	expect(container.querySelectorAll('.waiting-row').length).toBeGreaterThan(0);
	pending.resolve(json(200, { items: [quiz(2)], next_cursor: null }));
});

it('T-11 invites the first session', async () => {
	stubFetch(json(200, subject), json(200, { items: [], next_cursor: null }));
	render(Page);

	await screen.findByText('Crie sua primeira sessão');
	const start = screen.getByRole('link', { name: /Nova sessão/ });
	expect(start.getAttribute('href')).toBe(`/disciplinas/${subjectId}/nova-sessao`);
});

it('T-11 offers a retry when the page fails to load', async () => {
	stubFetch(json(200, subject), json(500, { code: 'internal_error' }));
	render(Page);

	await screen.findByText('Não foi possível carregar');
	// "Tentar de novo" relê a mesma página.
	const requests = stubFetch(
		json(200, subject),
		json(200, { items: [quiz(2)], next_cursor: null })
	);
	await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
	await screen.findByText(/22\/10\/2026/);
	expect(requests.some((r) => r.url.includes(`/subjects/${subjectId}/quizzes`))).toBe(true);
});

it('T-11 shows not found', async () => {
	stubFetch(problem(404, 'not_found'), problem(404, 'not_found'));
	render(Page);

	await screen.findByText('Não encontrado');
	expect(screen.getByText('Esta disciplina não existe.')).toBeTruthy();
});
