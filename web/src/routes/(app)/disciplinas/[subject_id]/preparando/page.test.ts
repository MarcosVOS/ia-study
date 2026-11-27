// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { arrangement } from '#lib/testing/arrangement.js';
import { connectChannel, stubEventSource } from '#lib/testing/events.js';
import { json, problem, stubFetch } from '#lib/testing/http.js';
import { goto } from '$app/navigation';
import Page from './+page.svelte';

// T-08 Preparando a sessão (US-13): what the student watches while the questions are
// generated, and what it says when the generation ended without one. The composition of
// the two drawn states is frames 10:588 (running) and 10:638 (exhausted); the failed state
// has no frame and follows docs/wireframes.md T-08 (the plan's open question).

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
	render(Page);

	// Frame 10:588: how many questions, from how many PDFs, and that the student may
	// leave the screen (AC 42).
	await screen.findByRole('heading', { name: 'Preparando 10 questões' });
	expect(screen.getByRole('status').textContent?.replace(/\s+/g, ' ')).toContain('a partir de 3 PDFs');
	expect(screen.getByText(/Você pode sair desta tela/)).toBeTruthy();
	expect(screen.getByRole('link', { name: 'Voltar à disciplina' })).toBeTruthy();
});

it('T-08 is arranged as the design draws it', async () => {
	stubFetch(json(200, subject({ quiz_preparation: preparation('running') })));
	const running = render(Page);
	await screen.findByRole('heading', { name: 'Preparando 10 questões' });
	// Frame 10:588, in document order.
	expect(arrangement(running.container.ownerDocument.body)).toEqual([
		'a Gestão e Qualidade de Software',
		'h1 Preparando 10 questões',
		'p a partir de 3 PDFs. Leva alguns segundos.',
		'p Você pode sair desta tela; a sessão aparece em andamento na disciplina quando ficar pronta.',
		'button-secondary Voltar à disciplina'
	]);
	running.unmount();

	stubFetch(json(200, subject({ quiz_preparation: preparation('exhausted') })));
	const exhausted = render(Page);
	await screen.findByRole('heading', { name: 'Você já respondeu tudo o que estes PDFs rendem' });
	// Frame 10:638: the three ways out in the order of their usefulness, then "Fechar".
	expect(arrangement(exhausted.container.ownerDocument.body)).toEqual([
		'a Gestão e Qualidade de Software',
		'h1 Você já respondeu tudo o que estes PDFs rendem',
		'button-primary Refazer as que errei',
		'p nenhuma questão a refazer',
		'button-secondary Escolher outros PDFs',
		'button-secondary Enviar mais material',
		'button-ghost Fechar'
	]);
});

it('T-08 follows the session that was created', async () => {
	// The preparation is gone and the subject holds a session: the student is taken to
	// it (AC 43; item 0018 replaces this with T-09 on the first question).
	stubFetch(json(200, subject({ quiz_in_progress: session })));
	render(Page);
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
	expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeTruthy();
	expect(screen.getByRole('button', { name: 'Fechar' })).toBeTruthy();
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

it('T-08 closes the notice it could not close', async () => {
	stubFetch(
		json(200, subject({ quiz_preparation: preparation('failed') })),
		problem(409, 'quiz_preparation_running')
	);
	render(Page);
	await screen.findByRole('heading', { name: 'Não foi possível preparar a sessão' });
	await fireEvent.click(screen.getByRole('button', { name: 'Fechar' }));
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
