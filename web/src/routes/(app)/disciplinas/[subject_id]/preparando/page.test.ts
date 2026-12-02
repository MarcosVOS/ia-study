// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { arrangement, regions } from '#lib/testing/arrangement.js';
import { connectChannel, stubEventSource } from '#lib/testing/events.js';
import { json, problem, stubFetch } from '#lib/testing/http.js';
import { goto } from '$app/navigation';
import Page from './+page.svelte';

// T-08 Preparando a sessão (US-13): what the student watches while the questions are
// generated, and what it says when the generation ended without one. Its three states are
// frames 10:588 (running), 10:638 (exhausted) and 74:1008 (failed); none of them draws a
// "Fechar", which belongs to the notice T-06 shows once the student has left this screen.

const subjectId = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01';
const preparationId = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c77';
const documentIds = [
	'0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c91',
	'0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c92',
	'0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c93'
];

function subject(over: Record<string, unknown> = {}) {
	return {
		id: subjectId,
		name: 'Gestão e Qualidade de Software',
		document_count: 3,
		quiz_count: 0,
		quiz_in_progress: null,
		quiz_preparation: null,
		...over
	};
}

function preparation(status: string, requested = 10) {
	return { id: preparationId, status, requested_count: requested, document_ids: documentIds };
}

const session = {
	id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c55',
	kind: 'new',
	question_count: 10,
	answered_count: 0,
	remaining_count: 10
};

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('$app/state', () => ({ page: { params: { subject_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01' } } }));

stubEventSource();

afterEach(() => {
	vi.unstubAllGlobals();
	vi.mocked(goto).mockClear();
});

it('T-08 says what is being prepared', async () => {
	stubFetch(json(200, subject({ quiz_preparation: preparation('running') })));

	// Frame 10:588: how many questions, from how many PDFs, the bar, and that the student
	// may leave the screen (AC 42).
	const { container } = render(Page);
	await screen.findByRole('heading', { name: 'Preparando 10 questões' });
	expect(screen.getByRole('status').textContent?.replace(/\s+/g, ' ')).toContain('a partir de 3 PDFs');
	// The bar the frame draws, indeterminate because the generation reports no fraction.
	const bar = container.ownerDocument.querySelector('progress') as HTMLProgressElement;
	expect(bar).toBeTruthy();
	expect(bar.hasAttribute('value')).toBe(false);
	expect(screen.getByText(/Você pode sair desta tela/)).toBeTruthy();
	expect(screen.getByRole('link', { name: 'Voltar à disciplina' })).toBeTruthy();
});

it('T-08 is arranged as the design draws it', async () => {
	stubFetch(json(200, subject({ quiz_preparation: preparation('running') })));
	const running = render(Page);
	await screen.findByRole('heading', { name: 'Preparando 10 questões' });
	// Frame 10:588, in document order.
	expect(arrangement(running.container.ownerDocument.body)).toEqual([
		'a Gestão e Qualidade de Software [chevron-left]',
		'h1 Preparando 10 questões',
		'p a partir de 3 PDFs. Leva alguns segundos.',
		'progress',
		'p Você pode sair desta tela; a sessão aparece em andamento na disciplina quando ficar pronta.',
		'button-secondary Voltar à disciplina [chevron-left]'
	]);
	running.unmount();

	stubFetch(json(200, subject({ quiz_preparation: preparation('exhausted') })));
	const exhausted = render(Page);
	await screen.findByRole('heading', { name: 'Você já respondeu tudo o que estes PDFs rendem' });
	// Frame 10:638: the three ways out in the order of their usefulness, each with the
	// icon the frame gives it, and no "Fechar" — the frame draws none.
	expect(arrangement(exhausted.container.ownerDocument.body)).toEqual([
		'a Gestão e Qualidade de Software [chevron-left]',
		'h1 Você já respondeu tudo o que estes PDFs rendem',
		'button-primary Refazer as que errei [rotate-ccw]',
		'p nenhuma questão a refazer',
		'button-secondary Escolher outros PDFs',
		'button-secondary Enviar mais material [upload]'
	]);
});

it('T-08 follows the session that was created', async () => {
	// The event says the preparation ended; the read it provokes finds the preparation
	// gone and a session in its place, and the student is taken to it (AC 43; item 0018
	// replaces this with T-09 on the first question).
	const source = connectChannel();
	stubFetch(
		json(200, subject({ quiz_preparation: preparation('running') })),
		json(200, subject({ quiz_in_progress: session }))
	);
	render(Page);
	await screen.findByRole('heading', { name: 'Preparando 10 questões' });
	expect(vi.mocked(goto)).not.toHaveBeenCalled();

	source.send('quiz_preparation.updated', { subject_id: subjectId });
	await waitFor(() =>
		expect(vi.mocked(goto)).toHaveBeenCalledWith(`/disciplinas/${subjectId}`)
	);
});

it('T-08 offers three ways out of exhausted material', async () => {
	stubFetch(json(200, subject({ quiz_preparation: preparation('exhausted') })));
	render(Page);
	await screen.findByRole('heading', { name: 'Você já respondeu tudo o que estes PDFs rendem' });

	// The three ways out of AC 44, with the first disabled until item 0023 creates the
	// count and M-07 behind it.
	const refazer = screen.getByRole('button', { name: 'Refazer as que errei' }) as HTMLButtonElement;
	expect(refazer.disabled).toBe(true);
	expect(screen.getByText('nenhuma questão a refazer')).toBeTruthy();
	expect(screen.getByRole('link', { name: 'Escolher outros PDFs' }).getAttribute('href')).toBe(
		`/disciplinas/${subjectId}/nova-sessao`
	);
	expect(screen.getByRole('link', { name: 'Enviar mais material' }).getAttribute('href')).toBe(
		`/disciplinas/${subjectId}`
	);
});

it('T-08 reports a generation that failed', async () => {
	stubFetch(json(200, subject({ quiz_preparation: preparation('failed') })));
	render(Page);
	await screen.findByRole('heading', { name: 'Não foi possível preparar a sessão' });
	// Frame 74:1008: the mark, the sentence and "Tentar de novo" with its icon. Dismissing
	// the preparation is T-06's "Fechar", not this screen's.
	const retry = screen.getByRole('button', { name: 'Tentar de novo' });
	expect(retry.querySelector('img')?.dataset.icon).toBe('rotate-ccw');
	expect(screen.queryByRole('button', { name: 'Fechar' })).toBeNull();
});

it('T-08 tries the same preparation again', async () => {
	const sent = stubFetch(
		json(200, subject({ quiz_preparation: preparation('failed', 20) })),
		json(202, preparation('running', 20)),
		json(200, subject({ quiz_preparation: preparation('running', 20) }))
	);
	render(Page);
	await screen.findByRole('heading', { name: 'Não foi possível preparar a sessão' });

	await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
	await waitFor(() => expect(sent.length).toBeGreaterThanOrEqual(2));
	// The same PDFs and the same amount the preparation kept, which is what makes
	// "Tentar de novo" the same request (AC 45, RF-22).
	const body = JSON.parse(await sent[1].clone().text()) as {
		document_ids: string[];
		requested_count: number;
	};
	expect(sent[1].method).toBe('POST');
	expect(body.document_ids).toEqual(documentIds);
	expect(body.requested_count).toBe(20);
	await screen.findByRole('heading', { name: 'Preparando 20 questões' });
});

it('T-08 goes back to choosing PDFs', async () => {
	stubFetch(json(200, subject({ quiz_preparation: preparation('exhausted') })));
	render(Page);
	await screen.findByRole('heading', { name: 'Você já respondeu tudo o que estes PDFs rendem' });
	// A link and not a button, so the browser's own navigation carries it (AC 46).
	expect(screen.getByRole('link', { name: 'Escolher outros PDFs' }).getAttribute('href')).toBe(
		`/disciplinas/${subjectId}/nova-sessao`
	);
});

it('T-08 goes back to the subject for more material', async () => {
	stubFetch(json(200, subject({ quiz_preparation: preparation('exhausted') })));
	render(Page);
	await screen.findByRole('heading', { name: 'Você já respondeu tudo o que estes PDFs rendem' });
	expect(screen.getByRole('link', { name: 'Enviar mais material' }).getAttribute('href')).toBe(
		`/disciplinas/${subjectId}`
	);
});

it('T-08 reports a retry it could not start', async () => {
	stubFetch(
		json(200, subject({ quiz_preparation: preparation('failed') })),
		problem(409, 'quiz_preparation_running')
	);
	render(Page);
	await screen.findByRole('heading', { name: 'Não foi possível preparar a sessão' });
	// A refused retry says so on the screen the student is already on, and takes them
	// nowhere.
	await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
	const alert = await screen.findByRole('alert');
	expect(alert.textContent).toBeTruthy();
	expect(vi.mocked(goto)).not.toHaveBeenCalled();
});

it('T-08 reads the subject on every connection', async () => {
	// A preparation that ended while the channel was down is shown on the next
	// connection, because every connection reads the subject again (AC 48, ADR-0018).
	const sent = stubFetch(
		json(200, subject({ quiz_preparation: preparation('running') })),
		json(200, subject({ quiz_preparation: preparation('exhausted') })),
		json(200, subject({ quiz_preparation: preparation('exhausted') }))
	);
	render(Page);
	await screen.findByRole('heading', { name: 'Preparando 10 questões' });

	connectChannel();
	await screen.findByRole('heading', { name: 'Você já respondeu tudo o que estes PDFs rendem' });
	expect(sent.length).toBeGreaterThanOrEqual(2);
});

it('T-08 hears the preparation end', async () => {
	const source = connectChannel();
	stubFetch(
		json(200, subject({ quiz_preparation: preparation('running') })),
		json(200, subject({ quiz_preparation: preparation('failed') }))
	);
	render(Page);
	await screen.findByRole('heading', { name: 'Preparando 10 questões' });

	// The event is a notice: the screen reads the subject and shows what it answers.
	source.send('quiz_preparation.updated', { subject_id: subjectId });
	await screen.findByRole('heading', { name: 'Não foi possível preparar a sessão' });
});

it('T-08 offers no retry when no PDF is left', async () => {
	// Apagar PDF can take every PDF the preparation chose (US-12, item 0021), and
	// "Tentar de novo" sends exactly those. With none left the ways out are the ones the
	// other two states already draw: choosing other PDFs (frame 10:638) and going back
	// (frame 10:588). The state has no frame of its own and is owed by item 0027.
	stubFetch(json(200, subject({ quiz_preparation: { ...preparation('failed'), document_ids: [] } })));
	render(Page);
	const heading = await screen.findByRole('heading', { name: 'Não foi possível preparar a sessão' });
	const state = heading.closest('section') as HTMLElement;

	expect(screen.queryByRole('button', { name: 'Tentar de novo' })).toBeNull();
	expect(arrangement(state)).toEqual([
		'h1 Não foi possível preparar a sessão',
		'p Os PDFs escolhidos foram apagados.',
		'button-primary Escolher outros PDFs',
		'button-secondary Voltar à disciplina [chevron-left]'
	]);
	// The composition, which a flat arrangement cannot tell apart: the mark, the title
	// and then the ways out inside their own column, as `10:638` and `10:588` draw them.
	// Without this the same elements loose in the section pass every line above.
	expect(regions(state)).toEqual(['mark', 'heading-h2', 'ways-out']);
	expect(regions(state.querySelector('.ways-out') as HTMLElement)).toEqual([
		'body-m',
		'button',
		'button'
	]);
	// The mark the other two states open with. Its size is the `.mark` class's, which is
	// the design system's to decide and not this screen's.
	expect(state.querySelector('.mark img')).toBeTruthy();
	expect(screen.getByRole('link', { name: 'Escolher outros PDFs' }).getAttribute('href')).toBe(
		`/disciplinas/${subjectId}/nova-sessao`
	);
	expect(screen.getByRole('link', { name: /Voltar à disciplina/ }).getAttribute('href')).toBe(
		`/disciplinas/${subjectId}`
	);
});

it('T-08 reads the subject again when the preparation ends with no PDF', async () => {
	const source = connectChannel();
	stubFetch(
		json(200, subject({ quiz_preparation: preparation('running') })),
		json(200, subject({ quiz_preparation: { ...preparation('failed'), document_ids: [] } }))
	);
	render(Page);
	await screen.findByRole('heading', { name: 'Preparando 10 questões' });

	// The deletion of the last chosen PDF publishes the event in its own transaction
	// (AC 16), and this screen reads the subject and shows what it answers - no reload.
	source.send('quiz_preparation.updated', { subject_id: subjectId });
	await screen.findByRole('heading', { name: 'Não foi possível preparar a sessão' });
	expect(screen.queryByRole('button', { name: 'Tentar de novo' })).toBeNull();
	expect(screen.getByRole('link', { name: 'Escolher outros PDFs' })).toBeTruthy();
});
