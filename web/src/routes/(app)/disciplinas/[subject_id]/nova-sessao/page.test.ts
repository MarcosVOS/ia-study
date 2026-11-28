// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { arrangement } from '#lib/testing/arrangement.js';
import { deferred, json, problem, stubFetch } from '#lib/testing/http.js';
import { goto } from '$app/navigation';
import Page from './+page.svelte';

// T-07 Nova sessão (US-13): the choice of the PDFs and of how many questions, and the
// confirmation that starts the preparation. Each state has its own frame: 10:501 with the
// list, 78:1083 while it is read, 79:1134 with no ready PDF, 75:1041 with none checked and
// 80:1168 when the read failed.

const subjectId = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01';

const subject = {
	id: subjectId,
	name: 'Gestão e Qualidade de Software',
	document_count: 3,
	quiz_count: 0,
	quiz_in_progress: null,
	quiz_preparation: null
};

function document_(name: string, over: Record<string, unknown> = {}) {
	return {
		id: `0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c${(90 + name.length).toString(16)}`,
		name,
		status: 'ready',
		rejection_reason: null,
		page_count: 24,
		created_at: '2026-11-26T10:00:00Z',
		...over
	};
}

const ready = [
	document_('aula-01-introducao.pdf', { page_count: 24 }),
	document_('aula-02-qualidade.pdf', { page_count: 31 }),
	document_('aula-03-metricas.pdf', { page_count: 18 })
];

/** The two answers T-07 reads when it opens: the subject, then its PDFs. */
function answers(documents: unknown[] = ready, sub: unknown = subject) {
	return [json(200, sub), json(200, { items: documents, next_cursor: null })] as const;
}

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('$app/state', () => ({ page: { params: { subject_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01' } } }));

afterEach(() => {
	vi.unstubAllGlobals();
	vi.mocked(goto).mockClear();
});

/** Renders the screen and waits for the choice to be there. */
async function open(documents: unknown[] = ready, sub: unknown = subject): Promise<Request[]> {
	const sent = stubFetch(...answers(documents, sub));
	render(Page);
	await screen.findByRole('heading', { name: 'De quais PDFs?' });
	return sent;
}

function checkboxes(): HTMLInputElement[] {
	return screen.getAllByRole('checkbox') as HTMLInputElement[];
}

it('T-07 opens with every ready PDF chosen and 10 questions', async () => {
	await open();

	// Every ready PDF, checked, with its page count (AC 34).
	const boxes = checkboxes();
	expect(boxes).toHaveLength(3);
	expect(boxes.every((box) => box.checked)).toBe(true);
	for (const pdf of ready) expect(screen.getByText(pdf.name)).toBeTruthy();
	expect(screen.getByText('24 páginas')).toBeTruthy();
	expect(screen.getByText('31 páginas')).toBeTruthy();
	expect(screen.getByText('3 de 3 PDFs')).toBeTruthy();

	// Ten among the three amounts RF-20 allows.
	const amounts = screen.getAllByRole('radio') as HTMLInputElement[];
	expect(amounts.map((radio) => radio.value)).toEqual(['5', '10', '20']);
	expect(amounts.find((radio) => radio.checked)?.value).toBe('10');
	expect(screen.getByRole('button', { name: 'Criar sessão (10)' })).toBeTruthy();
});

it('T-07 is arranged as the design draws it', async () => {
	stubFetch(...answers());
	const { container } = render(Page);
	await screen.findByRole('heading', { name: 'De quais PDFs?' });
	// Frame 10:501, in document order: the back link, the title, the choice with its
	// toggle as a link, the amount, and the footer with "Cancelar" as a link and only
	// "Criar sessão" filled (L-025: the back link carries its icon).
	expect(arrangement(container.ownerDocument.body)).toEqual([
		'a Gestão e Qualidade de Software [chevron-left]',
		'h1 Nova sessão',
		'h2 De quais PDFs?',
		'button-ghost Desmarcar todos',
		'p 3 de 3 PDFs',
		'button-ghost Cancelar',
		'button-primary Criar sessão (10)'
	]);
});

it('T-07 waits for the PDFs', async () => {
	// The subject answered and the list has not: the card is there with waiting lines in
	// place of the rows, and nothing can be confirmed yet (AC 35).
	const pending = deferred();
	stubFetch(json(200, subject), pending.promise);
	const { container } = render(Page);
	await waitFor(() => expect(screen.getByRole('status')).toBeTruthy());
	expect(screen.getByRole('status').textContent).toContain('Carregando');
	expect(container.querySelectorAll('.waiting-row')).toHaveLength(3);
	expect(screen.queryByRole('checkbox')).toBeNull();
	pending.resolve(json(200, { items: ready, next_cursor: null }));
});

it('T-07 asks for a PDF before a session', async () => {
	// No ready PDF at all: there is nothing to generate from (AC 36).
	await waitFor(async () => {
		stubFetch(...answers([]));
		render(Page);
		await screen.findByText('Envie um PDF antes de criar uma sessão.');
	});
	expect(screen.queryByRole('button', { name: /Criar sessão/ })).toBeNull();
});

it('T-07 says to wait for the processing', async () => {
	stubFetch(...answers([document_('aula-09.pdf', { status: 'processing', page_count: null })]));
	render(Page);
	await screen.findByText('Envie um PDF antes de criar uma sessão.');
	expect(screen.getByText(/espere o processamento terminar/)).toBeTruthy();
});

it('T-07 refuses to create a session with no PDF', async () => {
	await open();
	const confirm = screen.getByRole('button', { name: 'Criar sessão (10)' }) as HTMLButtonElement;
	expect(confirm.disabled).toBe(false);

	// Unchecking every PDF leaves nothing to generate from (AC 37).
	for (const box of checkboxes()) await fireEvent.click(box);
	await waitFor(() => expect(confirm.disabled).toBe(true));
	expect(screen.getByText('marque pelo menos um PDF')).toBeTruthy();
	expect(screen.getByText('0 de 3 PDFs')).toBeTruthy();

	// And checking one again lets the student confirm.
	await fireEvent.click(checkboxes()[0]);
	await waitFor(() => expect(confirm.disabled).toBe(false));
	expect(screen.queryByText('marque pelo menos um PDF')).toBeNull();
});

it('T-07 reports a read that failed', async () => {
	// The subject answered and the list refused: the screen says so and offers to read
	// again (AC 38).
	stubFetch(json(200, subject), problem(500, 'internal_error'), ...answers());
	render(Page);
	const alert = await screen.findByRole('alert');
	expect(alert.textContent).toContain('Não foi possível carregar');

	await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
	await screen.findByRole('heading', { name: 'De quais PDFs?' });
});

it('T-07 marks and unmarks every PDF', async () => {
	await open();
	// "Desmarcar todos" while one is chosen, "Marcar todos" while none is (AC 39).
	await fireEvent.click(screen.getByRole('button', { name: 'Desmarcar todos' }));
	await waitFor(() => expect(screen.getByRole('button', { name: 'Marcar todos' })).toBeTruthy());
	expect(checkboxes().some((box) => box.checked)).toBe(false);

	await fireEvent.click(screen.getByRole('button', { name: 'Marcar todos' }));
	await waitFor(() => expect(screen.getByRole('button', { name: 'Desmarcar todos' })).toBeTruthy());
	expect(checkboxes().every((box) => box.checked)).toBe(true);
});

it('T-07 carries the chosen count into the button', async () => {
	await open();
	const amounts = screen.getAllByRole('radio') as HTMLInputElement[];
	await fireEvent.click(amounts[2]);
	await waitFor(() => expect(screen.getByRole('button', { name: 'Criar sessão (20)' })).toBeTruthy());
	await fireEvent.click(amounts[0]);
	await waitFor(() => expect(screen.getByRole('button', { name: 'Criar sessão (5)' })).toBeTruthy());
});

it('T-07 creates the preparation and goes to T-08', async () => {
	const sent = stubFetch(
		...answers(),
		json(202, {
			id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c77',
			status: 'running',
			requested_count: 20,
			document_ids: [ready[0].id, ready[2].id]
		})
	);
	render(Page);
	await screen.findByRole('heading', { name: 'De quais PDFs?' });

	// The second PDF is left out and 20 is chosen: what is posted is what was chosen.
	await fireEvent.click(checkboxes()[1]);
	await fireEvent.click((screen.getAllByRole('radio') as HTMLInputElement[])[2]);
	await fireEvent.click(screen.getByRole('button', { name: 'Criar sessão (20)' }));

	await waitFor(() => expect(sent).toHaveLength(3));
	const body = JSON.parse(await sent[2].clone().text()) as {
		document_ids: string[];
		requested_count: number;
	};
	expect(sent[2].method).toBe('POST');
	expect(sent[2].url).toContain(`/subjects/${subjectId}/quiz_preparations`);
	expect(body.requested_count).toBe(20);
	expect(body.document_ids).toEqual([ready[0].id, ready[2].id]);
	await waitFor(() =>
		expect(vi.mocked(goto)).toHaveBeenCalledWith(`/disciplinas/${subjectId}/preparando`)
	);
});

it('T-07 lists only the ready PDFs', async () => {
	await open([
		...ready,
		document_('aula-09.pdf', { status: 'processing', page_count: null }),
		document_('aula-08.pdf', { status: 'rejected', rejection_reason: 'scanned', page_count: null })
	]);
	// A PDF that is processing or refused cannot be chosen (AC 41, US-13).
	expect(checkboxes()).toHaveLength(3);
	expect(screen.queryByText('aula-09.pdf')).toBeNull();
	expect(screen.queryByText('aula-08.pdf')).toBeNull();
	expect(screen.getByText('3 de 3 PDFs')).toBeTruthy();
});
