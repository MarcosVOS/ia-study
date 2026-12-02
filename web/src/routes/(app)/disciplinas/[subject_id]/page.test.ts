// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { arrangement, regions } from '#lib/testing/arrangement.js';
import { modals, stubDialog } from '#lib/testing/dialog.js';
import { connectChannel, openChannel, stubEventSource } from '#lib/testing/events.js';
import { deferred, description, json, problem, stubFetch } from '#lib/testing/http.js';
import { reportVisible, stubIntersectionObserver } from '#lib/testing/observer.js';
import { stubXhr } from '#lib/testing/xhr.js';
import { goto } from '$app/navigation';
import { channel } from '#lib/events.svelte.js';
import { loadPage } from '#lib/navigation.js';
import { notice } from '#lib/notice.svelte.js';
import Page from './+page.svelte';

const subject = {
	id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01',
	name: 'Gestão e Qualidade de Software',
	document_count: 0,
	quiz_count: 0,
	quiz_in_progress: null,
	quiz_preparation: null
};

/** The PDFs of the subject, as the collection answers them (US-11). */
const noDocuments = { items: [], next_cursor: null };

function document_(name: string, over: Partial<Record<string, unknown>> = {}) {
	return {
		id: `0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c${(90 + name.length).toString(16)}`,
		name,
		status: 'processing',
		rejection_reason: null,
		page_count: null,
		created_at: '2026-11-17T10:00:00Z',
		...over
	};
}

/** The two answers T-06 reads when it opens: the subject, then its PDFs. */
function screenAnswers(docs: unknown = noDocuments, sub: unknown = subject) {
	return [json(200, sub), json(200, docs)] as const;
}

vi.mock('#lib/navigation.js', () => ({ loadPage: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('$app/state', () => ({ page: { params: { subject_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01' } } }));

stubDialog();
stubEventSource();
stubIntersectionObserver();

beforeEach(() => history.replaceState({}, '', `/disciplinas/${subject.id}`));
afterEach(() => {
	vi.unstubAllGlobals();
	vi.mocked(loadPage).mockClear();
	vi.mocked(goto).mockClear();
	notice.clear();
	document.querySelectorAll('dialog').forEach((d) => d.remove());
});

/** A PDF the student picked, as the browser hands it to the screen. */
function file(name: string): File {
	return new File(['%PDF-1.7 ...'], name, { type: 'application/pdf' });
}

/** Chooses files in the picker of the screen, which is what the two buttons open. */
function choose(files: File[]): void {
	const picker = document.querySelector('input[type="file"]') as HTMLInputElement;
	Object.defineProperty(picker, 'files', { value: files, configurable: true });
	picker.dispatchEvent(new Event('change', { bubbles: true }));
}

const heading = () => screen.getByRole('heading', { level: 1 });
const menuButton = () => screen.getByRole('button', { name: 'Ações da disciplina' });

/** Opens the "⋯" menu and chooses "Renomear", as a student does. */
async function chooseRename(): Promise<void> {
	const before = modals.length;
	await fireEvent.click(menuButton());
	await fireEvent.click(await screen.findByRole('button', { name: 'Renomear' }));
	await waitFor(() => expect(modals.length).toBe(before + 1));
}

describe('T-06 Disciplina', () => {
	it('shows the loading state', async () => {
		const pending = deferred();
		const requests = stubFetch(pending.promise, json(200, noDocuments));
		render(Page);

		expect(screen.getByRole('status').textContent).toBe('Carregando…');
		expect(screen.queryByText(subject.name)).toBeNull();
		expect(screen.queryByRole('heading', { level: 1 })).toBeNull();
		expect(requests).toHaveLength(1);
		expect(new URL(requests[0].url).pathname).toBe(`/api/subjects/${subject.id}`);

		pending.resolve(json(200, subject));
		await screen.findByRole('heading', { level: 1, name: subject.name });
		// The PDFs are read after the subject, so the screen of a missing subject asks
		// for nothing else.
		await waitFor(() => expect(requests).toHaveLength(2));
		expect(new URL(requests[1].url).pathname).toBe(`/api/subjects/${subject.id}/documents`);
	});

	it('shows the subject', async () => {
		stubFetch(...screenAnswers());
		render(Page);

		await screen.findByRole('heading', { level: 1, name: subject.name });
		const back = screen.getByRole('link', { name: 'Disciplinas' });
		expect(back.getAttribute('href')).toBe('/');

		// The "⋯" menu holds the two actions docs/wireframes.md gives the disciplina.
		const menu = menuButton();
		expect(menu.textContent?.trim()).toBe('⋯');
		expect(menu.getAttribute('aria-expanded')).toBe('false');
		await fireEvent.click(menu);
		expect(menu.getAttribute('aria-expanded')).toBe('true');
		const entries = screen.getByRole('list', { name: 'Ações da disciplina' });
		expect([...entries.querySelectorAll('button')].map((b) => b.textContent?.trim())).toEqual([
			'Renomear',
			'Apagar disciplina'
		]);

		// The session, "Praticar" and history blocks arrive with later items; the PDFs are
		// this item's.
		expect(document.body.textContent).not.toMatch(/Praticar|Nova sessão|Histórico|Retomar/);
	});

	it('shows not found', async () => {
		stubFetch(problem(404, 'not_found'));
		render(Page);

		await screen.findByRole('heading', { level: 1, name: 'Não encontrado' });
		expect(screen.queryByText(subject.name)).toBeNull();
		expect(screen.queryByRole('button', { name: 'Ações da disciplina' })).toBeNull();
		expect(screen.getByRole('link', { name: 'Disciplinas' }).getAttribute('href')).toBe('/');
		// Nothing says whether it is another student's subject or one that never existed.
		expect(document.body.textContent).not.toMatch(/outro|permiss|aluno/i);
	});

	it('retries after a failure', async () => {
		for (const first of [problem(500, 'internal_error'), () => Promise.reject(new TypeError('Failed to fetch'))]) {
			const requests = stubFetch(first, ...screenAnswers());
			const { unmount } = render(Page);

			const alert = await screen.findByRole('alert');
			expect(alert.textContent).toBe('Não foi possível carregar');
			expect(screen.queryByRole('heading', { level: 1 })).toBeNull();

			await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
			await screen.findByRole('heading', { level: 1, name: subject.name });
			await waitFor(() => expect(requests).toHaveLength(3));

			unmount();
			vi.unstubAllGlobals();
		}
	});

	it('renders nothing when unauthenticated', async () => {
		stubFetch(problem(401, 'unauthenticated'));
		render(Page);

		await waitFor(() =>
			expect(loadPage).toHaveBeenCalledWith(`/entrar?next=%2Fdisciplinas%2F${subject.id}`)
		);
		expect(screen.queryByRole('heading', { level: 1 })).toBeNull();
		expect(screen.queryByRole('button', { name: 'Ações da disciplina' })).toBeNull();
	});

	it('opens M-01 to rename', async () => {
		stubFetch(...screenAnswers());
		render(Page);
		await screen.findByRole('heading', { level: 1, name: subject.name });

		await chooseRename();
		expect(screen.getByRole('heading', { level: 2, name: 'Renomear' })).toBeTruthy();

		// The same component as the create, with the field already holding the name.
		const field = screen.getByLabelText('Nome') as HTMLInputElement;
		expect(field.value).toBe(subject.name);
		await waitFor(() => expect(document.activeElement).toBe(field));
	});

	it('renames the subject', async () => {
		const renamed = { ...subject, name: 'Qualidade de Software' };
		const requests = stubFetch(...screenAnswers(), json(200, renamed));
		const first = render(Page);
		await screen.findByRole('heading', { level: 1, name: subject.name });

		await chooseRename();
		await fireEvent.input(screen.getByLabelText('Nome'), { target: { value: renamed.name } });
		await fireEvent.click(screen.getByRole('button', { name: 'Salvar' }));

		await waitFor(() => expect(requests).toHaveLength(3));
		expect(`${requests[2].method} ${new URL(requests[2].url).pathname}`).toBe(
			`PATCH /api/subjects/${subject.id}`
		);
		await waitFor(() => expect(document.querySelector('dialog')?.open).toBeFalsy());
		await screen.findByRole('heading', { level: 1, name: renamed.name });
		expect(notice.text).toBe('Disciplina renomeada');

		// The other half of the same claim: a refused rename keeps M-01 open with its
		// message, and the heading still shows the name the subject still has. The
		// screen above goes first, so each case queries one screen and not two.
		first.unmount();
		document.querySelectorAll('dialog').forEach((d) => d.remove());
		// The notice the rename above wrote is module state: clear it, or the refusals
		// would be measured against a leftover instead of against their own silence.
		notice.clear();
		const refusals = [
			{ answer: problem(409, 'subject_name_taken'), message: 'Você já tem uma disciplina com este nome.' },
			{
				answer: problem(422, 'validation_failed', [{ field: 'name', code: 'too_long' }]),
				message: 'Texto longo demais.'
			}
		];

		for (const { answer, message } of refusals) {
			vi.unstubAllGlobals();
			stubFetch(...screenAnswers(), answer);
			const { unmount } = render(Page);
			await screen.findByRole('heading', { level: 1, name: subject.name });

			await chooseRename();
			await fireEvent.input(screen.getByLabelText('Nome'), { target: { value: 'Banco de Dados' } });
			await fireEvent.click(screen.getByRole('button', { name: 'Salvar' }));

			const field = screen.getByLabelText('Nome');
			await waitFor(() => expect(description(field), message).toBe(message));
			const open = document.querySelector('dialog[open]') as HTMLDialogElement;
			expect(open, message).toBeTruthy();
			expect(open.querySelector('h2')?.textContent?.trim(), message).toBe('Renomear');
			// The screen behind the modal keeps the old name, and nothing was announced.
			expect(heading().textContent?.trim(), message).toBe(subject.name);
			expect(notice.text, message).toBe('');

			unmount();
			document.querySelectorAll('dialog').forEach((d) => d.remove());
		}
	});


	// The PDFs of the subject (US-10, US-11). The test names carry the screen, because
	// the proofs of .specs/features/documents/checks.md select them by name.

	it('T-06 shows each PDF by status', async () => {
		const items = [
			document_('aula-01.pdf', { status: 'ready', page_count: 24 }),
			document_('aula-02-uma.pdf', { status: 'ready', page_count: 1 }),
			document_('aula-03.pdf'),
			document_('aula-04.pdf', { status: 'rejected', rejection_reason: 'scanned' })
		];
		stubFetch(...screenAnswers({ items, next_cursor: null }, { ...subject, document_count: 4 }));
		render(Page);

		await screen.findByRole('heading', { level: 2, name: 'PDFs' });
		const list = await screen.findByRole('list', { name: 'PDFs' });
		const rows = [...list.querySelectorAll('li')].map((li) => ({
			name: li.querySelector('.name')?.textContent?.trim(),
			detail: li.querySelector('.detail')?.textContent?.trim(),
			badge: li.querySelector('.badge')?.textContent?.trim(),
			danger: li.querySelector('.file-icon')?.classList.contains('danger') ?? false,
			mark: li.querySelector('.file-icon img') ? 'file icon' : 'none'
		}));
		expect(rows).toEqual([
			{
				name: 'aula-04.pdf',
				detail: 'Recusado: PDF escaneado. Só PDFs com texto selecionável.',
				badge: 'recusado',
				danger: true,
				mark: 'file icon'
			},
			{ name: 'aula-01.pdf', detail: '24 páginas', badge: undefined, danger: false, mark: 'file icon' },
			{
				name: 'aula-02-uma.pdf',
				detail: '1 página',
				badge: undefined,
				danger: false,
				mark: 'file icon'
			},
			{
				name: 'aula-03.pdf',
				detail: 'Extraindo o texto do PDF',
				badge: 'processando',
				danger: false,
				mark: 'file icon'
			}
		]);
		// The refused row is marked with another icon, not the same one tinted.
		const icons = [...list.querySelectorAll('li .file-icon img')].map((el) => el.getAttribute('src'));
		expect(new Set(icons).size, 'the refused row uses the file icon of a ready one').toBe(2);
		// Processing turns the loader beside the badge (state Processing of PdfRow).
		expect(list.querySelectorAll('li .spinner')).toHaveLength(1);
	});

	// The five reasons of RF-14, each with the sentence of docs/wireframes.md: a student
	// who cannot see why the PDF was refused has nothing to do about it.
	it('T-06 names every refusal reason', async () => {
		const reasons = [
			['scanned', 'PDF escaneado. Só PDFs com texto selecionável.'],
			['corrupted', 'PDF corrompido. Envie o arquivo de novo.'],
			['password_protected', 'PDF protegido por senha. Envie uma cópia sem senha.'],
			['too_many_pages', 'PDF com mais de 300 páginas. Divida o arquivo.'],
			['processing_failed', 'Não foi possível processar. Envie de novo.']
		] as const;
		const items = reasons.map(([reason], i) =>
			document_(`aula-0${i + 1}.pdf`, { status: 'rejected', rejection_reason: reason })
		);
		stubFetch(...screenAnswers({ items, next_cursor: null }, { ...subject, document_count: 5 }));
		render(Page);

		const list = await screen.findByRole('list', { name: 'PDFs' });
		const states = [...list.querySelectorAll('li .detail')].map((el) =>
			(el.textContent ?? '').replace(/\s+/g, ' ').trim()
		);
		expect(states).toEqual(reasons.map(([, message]) => `Recusado: ${message}`));
		// Every refused row carries the badge and the danger mark of state Rejected.
		expect([...list.querySelectorAll('li .badge')].map((el) => el.textContent?.trim())).toEqual(
			reasons.map(() => 'recusado')
		);
		expect(list.querySelectorAll('li .file-icon.danger')).toHaveLength(reasons.length);
	});

	it('T-06 lifts the rejected PDFs', async () => {
		// Out of the alphabetical order of RF-19: what needs the student's attention is
		// first, and the rest keeps the order the API answered.
		const items = [
			document_('a-pronto.pdf', { status: 'ready', page_count: 2 }),
			document_('b-recusado.pdf', { status: 'rejected', rejection_reason: 'corrupted' }),
			document_('c-processando.pdf')
		];
		stubFetch(...screenAnswers({ items, next_cursor: null }, { ...subject, document_count: 3 }));
		render(Page);

		const list = await screen.findByRole('list', { name: 'PDFs' });
		const names = [...list.querySelectorAll('li .name')].map((el) => el.textContent?.trim());
		expect(names).toEqual(['b-recusado.pdf', 'a-pronto.pdf', 'c-processando.pdf']);
	});

	it('T-06 invites the first PDF', async () => {
		stubFetch(...screenAnswers());
		render(Page);

		const title = await screen.findByRole('heading', {
			level: 3,
			name: 'Envie o primeiro PDF da disciplina'
		});
		// The parts of the dropzone, in the order frame 31:1333 draws them.
		const zone = title.closest('.dropzone') as HTMLElement;
		expect(zone).toBeTruthy();
		expect([...zone.children].map((el) => el.tagName.toLowerCase())).toEqual([
			'img',
			'h3',
			'p',
			'button',
			'p'
		]);
		expect([...zone.querySelectorAll('p')].map((el) => el.textContent?.trim())).toEqual([
			'As questões são tiradas dele. Arraste os arquivos para cá ou',
			'Só PDFs com texto selecionável (não escaneados).'
		]);
		expect(zone.querySelector('button')?.textContent?.trim()).toBe('Escolher PDFs');
		// Neither the search nor the header: there is nothing to search yet.
		expect(screen.queryByLabelText('Buscar PDF')).toBeNull();
		expect(screen.queryByRole('button', { name: 'Enviar PDFs' })).toBeNull();
		expect(screen.queryByRole('list', { name: 'PDFs' })).toBeNull();
	});

	it('T-06 shows waiting lines while the PDFs load', async () => {
		const pending = deferred();
		stubFetch(json(200, subject), pending.promise);
		render(Page);

		const waiting = await screen.findByRole('list', { name: 'Carregando os PDFs' });
		expect(waiting.querySelectorAll('li')).toHaveLength(3);
		expect(screen.queryByRole('list', { name: 'PDFs' })).toBeNull();

		pending.resolve(json(200, { items: [document_('aula-01.pdf')], next_cursor: null }));
		await screen.findByRole('list', { name: 'PDFs' });
		expect(screen.queryByRole('list', { name: 'Carregando os PDFs' })).toBeNull();
	});

	it('T-06 offers a retry when the PDFs fail to load', async () => {
		const requests = stubFetch(
			json(200, subject),
			problem(500, 'internal_error'),
			json(200, { items: [document_('aula-01.pdf')], next_cursor: null })
		);
		render(Page);

		const alert = await screen.findByRole('alert');
		expect(alert.textContent).toBe('Não foi possível carregar');
		// The subject itself is on the screen: only its PDFs failed.
		expect(heading().textContent?.trim()).toBe(subject.name);

		await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
		await screen.findByRole('list', { name: 'PDFs' });
		expect(requests).toHaveLength(3);
		expect(screen.queryByRole('alert')).toBeNull();
	});

	it('T-06 reports an empty search', async () => {
		const items = [document_('aula-01.pdf', { status: 'ready', page_count: 2 })];
		stubFetch(
			...screenAnswers({ items, next_cursor: null }, { ...subject, document_count: 1 }),
			json(200, noDocuments),
			json(200, { items, next_cursor: null })
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });

		await fireEvent.input(screen.getByLabelText('Buscar PDF'), { target: { value: 'prova' } });
		await screen.findByText("Nada encontrado para 'prova'");
		expect(screen.queryByRole('list', { name: 'PDFs' })).toBeNull();

		await fireEvent.click(screen.getByRole('button', { name: 'Limpar busca' }));
		await screen.findByRole('list', { name: 'PDFs' });
		expect((screen.getByLabelText('Buscar PDF') as HTMLInputElement).value).toBe('');
	});

	it('T-06 shows one progress line per file', async () => {
		const items = [document_('aula-01.pdf', { status: 'ready', page_count: 2 })];
		stubFetch(...screenAnswers({ items, next_cursor: null }, { ...subject, document_count: 1 }));
		const uploads = stubXhr();
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });

		choose([file('aula-02.pdf'), file('aula-03.pdf')]);
		// One list on the screen, with the uploads as its first rows (frame 9:334).
		await waitFor(() => expect(screen.getAllByRole('list', { name: 'PDFs' })).toHaveLength(1));
		const lines = screen.getByRole('list', { name: 'PDFs' });
		expect([...lines.querySelectorAll('li .name')].map((el) => el.textContent?.trim())).toEqual([
			'aula-02.pdf',
			'aula-03.pdf',
			'aula-01.pdf'
		]);
		expect([...lines.querySelectorAll('li .detail')].slice(0, 2).map((el) => el.textContent?.trim())).toEqual([
			'Enviando…',
			'Enviando…'
		]);
		expect(uploads).toHaveLength(2);
		expect(uploads[0].url).toBe(`http://localhost:3000/api/subjects/${subject.id}/documents`);
		expect(uploads[0].file?.name).toBe('aula-02.pdf');

		// The bar of each file follows its own upload, and the percentage beside it says
		// how much was sent (state Uploading of PdfRow).
		uploads[0].progress(0.7);
		await waitFor(() => {
			const bars = screen.getAllByRole('progressbar') as HTMLProgressElement[];
			expect(bars[0].value).toBeCloseTo(0.7);
			expect(bars[1].value).toBe(0);
		});
		expect([...lines.querySelectorAll('li .percent')].map((el) => el.textContent?.trim())).toEqual([
			'70%',
			'0%'
		]);

		// Answered: the upload row gives way to the PDF's own row, as processing.
		uploads[0].respond(201, document_('aula-02.pdf'));
		await waitFor(() => {
			const rows = [...screen.getByRole('list', { name: 'PDFs' }).querySelectorAll('li')].map((li) => ({
				name: li.querySelector('.name')?.textContent?.trim(),
				detail: li.querySelector('.detail')?.textContent?.trim()
			}));
			expect(rows).toEqual([
				{ name: 'aula-03.pdf', detail: 'Enviando…' },
				{ name: 'aula-01.pdf', detail: '2 páginas' },
				{ name: 'aula-02.pdf', detail: 'Extraindo o texto do PDF' }
			]);
		});
	});

	it('T-06 reports why an upload was refused', async () => {
		const refusals = [
			{ status: 415, code: 'not_a_pdf', message: 'O arquivo enviado não é um PDF.' },
			{ status: 413, code: 'file_too_large', message: 'O PDF passa do tamanho máximo permitido.' },
			{ status: 409, code: 'document_name_taken', message: 'Já existe um PDF com este nome nesta disciplina.' }
		];
		for (const refusal of refusals) {
			vi.unstubAllGlobals();
			notice.clear();
			stubFetch(...screenAnswers());
			const uploads = stubXhr();
			const { unmount } = render(Page);
			await screen.findByRole('button', { name: 'Escolher PDFs' });

			choose([file('aula-01.pdf')]);
			await waitFor(() => expect(uploads).toHaveLength(1));
			uploads[0].respond(refusal.status, {
				type: `/errors/${refusal.code}`,
				title: 't',
				status: refusal.status,
				code: refusal.code,
				request_id: 'x'
			});

			await waitFor(() => expect(notice.text, refusal.code).toBe(refusal.message));
			expect(screen.queryByRole('list', { name: 'PDFs' }), refusal.code).toBeNull();
			unmount();
		}
	});

	it('T-06 reports an interrupted upload', async () => {
		stubFetch(...screenAnswers());
		const uploads = stubXhr();
		render(Page);
		await screen.findByRole('button', { name: 'Escolher PDFs' });

		choose([file('aula-01.pdf')]);
		await waitFor(() => expect(uploads).toHaveLength(1));
		uploads[0].progress(0.4);
		uploads[0].drop();

		await waitFor(() => expect(notice.text).toBe('O envio falhou, tente de novo.'));
		expect(screen.queryByRole('list', { name: 'PDFs' })).toBeNull();
	});

	it('T-06 uploads at most three files at a time', async () => {
		stubFetch(...screenAnswers());
		const uploads = stubXhr();
		render(Page);
		await screen.findByRole('button', { name: 'Escolher PDFs' });

		choose([1, 2, 3, 4, 5, 6].map((n) => file(`aula-0${n}.pdf`)));
		// Six lines, because the student chose six files; three requests, because the
		// other three wait their turn (the plan's upload assumption).
		const lines = await screen.findByRole('list', { name: 'PDFs' });
		expect(lines.querySelectorAll('li')).toHaveLength(6);
		await waitFor(() => expect(uploads).toHaveLength(3));

		// The fourth starts when one of the three answers, and never before.
		uploads[0].respond(201, document_('aula-01.pdf'));
		await waitFor(() => expect(uploads).toHaveLength(4));
		expect(uploads[3].file?.name).toBe('aula-04.pdf');
	});

	it('T-06 draws a subject with no PDF as the design does', async () => {
		stubFetch(...screenAnswers());
		render(Page);
		await screen.findByRole('heading', { level: 3, name: 'Envie o primeiro PDF da disciplina' });

		// Frame 31:1333: the content is the back link, the title row and the dropzone.
		const content = document.querySelector('.subject') as HTMLElement;
		const blocks = [...content.children].map((el) => el.tagName.toLowerCase() + '.' + el.className.split(' ')[0]);
		expect(blocks).toEqual(['a.back', 'header.title-row', 'section.documents']);
		const block = content.querySelector('.documents') as HTMLElement;
		expect([...block.children].map((el) => el.className.split(' ')[0])).toEqual([
			'visually-hidden',
			'dropzone'
		]);
		// The design draws no PDFs heading over a subject that has none.
		expect(screen.queryByRole('heading', { level: 2 })).toBeNull();
	});

	it('T-06 draws a subject with PDFs as the design does', async () => {
		const items = [
			document_('aula-01.pdf', { status: 'ready', page_count: 24 }),
			document_('aula-02.pdf', { status: 'rejected', rejection_reason: 'scanned' })
		];
		stubFetch(...screenAnswers({ items, next_cursor: null }, { ...subject, document_count: 2 }));
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });

		// Frame 9:334: the PDFs heading with the count beside it and the button, then the
		// search field, then the compact dropzone, then one list.
		const block = document.querySelector('.documents') as HTMLElement;
		expect([...block.children].map((el) => el.className.split(' ')[0])).toEqual([
			'title-row',
			'visually-hidden',
			'field',
			'dropzone',
			'list'
		]);
		const header = block.querySelector('.title-row') as HTMLElement;
		expect([...header.children].map((el) => el.textContent?.trim())).toEqual([
			'PDFs',
			'2',
			'Enviar PDFs'
		]);
		expect(header.querySelector('h2')?.textContent?.trim()).toBe('PDFs');
		// Frame 9:334 draws "Enviar PDFs" bordered with the upload icon, not as the
		// primary of the screen.
		const send = header.querySelector('button') as HTMLButtonElement;
		expect(send.className).toContain('button-secondary');
		expect(send.querySelector('img')).toBeTruthy();
		// The compact dropzone carries the icon and the sentence of the design.
		const zone = block.querySelector('.dropzone') as HTMLElement;
		expect(zone.querySelector('img')).toBeTruthy();
		expect(zone.textContent?.trim()).toBe('Solte os PDFs aqui. Só PDFs com texto selecionável.');
		// The rejected PDF comes first, out of the alphabetical order (item 0011).
		expect([...block.querySelectorAll('li .name')].map((el) => el.textContent?.trim())).toEqual([
			'aula-02.pdf',
			'aula-01.pdf'
		]);
	});

	it('T-06 opens the history of the subject', async () => {
		const items = [document_('aula-01.pdf', { status: 'ready', page_count: 24 })];
		stubFetch(...screenAnswers({ items, next_cursor: null }, { ...subject, document_count: 1 }));
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });

		// Frame 9:334: a entrada do histórico fica no bloco "Praticar" e leva a T-11.
		const practice = document.querySelector('.practice') as HTMLElement;
		const history = screen.getByRole('link', { name: 'Histórico de sessões' });
		expect(practice.contains(history)).toBe(true);
		expect(history.getAttribute('href')).toBe(`/disciplinas/${subject.id}/historico`);
	});

	it('follows the wireframe drawing', async () => {
		// Carregando: the way back and the waiting title, with no name.
		const pending = deferred();
		stubFetch(pending.promise, json(200, noDocuments));
		const loading = render(Page);
		expect(arrangement(document.body)).toEqual(['a Disciplinas [icon]', 'p Carregando…']);

		pending.resolve(json(200, subject));
		await screen.findByRole('heading', { level: 1, name: subject.name });

		// Sucesso with no PDF: frame 31:1333 - the way back, the name, the "⋯" menu and
		// the dropzone, which carries the only button of the block.
		await waitFor(() =>
			expect(arrangement(document.body)).toEqual([
				'a Disciplinas [icon]',
				`h1 ${subject.name}`,
				'button-secondary ⋯',
				'p As questões são tiradas dele. Arraste os arquivos para cá ou',
				'button-primary Escolher PDFs',
				'p Só PDFs com texto selecionável (não escaneados).'
			])
		);
		loading.unmount();
		vi.unstubAllGlobals();

		// Sucesso with PDFs: frame 9:334 - the heading and its count, the bordered
		// "Enviar PDFs", the search, the compact dropzone, then the list, whose refused
		// row carries "Fechar" and whose ready row carries the "⋯" (item 0013).
		stubFetch(
			...screenAnswers(
				{
					items: [
						document_('aula-01.pdf', { status: 'ready', page_count: 24 }),
						document_('aula-02.pdf', { status: 'rejected', rejection_reason: 'scanned' })
					],
					next_cursor: null
				},
				{ ...subject, document_count: 2 }
			)
		);
		const withPdfs = render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		expect(arrangement(document.body)).toEqual([
			'a Disciplinas [icon]',
			`h1 ${subject.name}`,
			'button-secondary ⋯',
			// The "Praticar" block of item 0017, which frame 9:334 draws above the PDFs,
			// with "Nova sessão" secondary and carrying the plus, and the entry to the
			// history under it (item 0022). "Refazer as que errei" is item 0023.
			'h2 Praticar',
			'button-secondary Nova sessão [plus]',
			'a Histórico de sessões',
			'h2 PDFs',
			'button-secondary Enviar PDFs [icon]',
			'field Buscar PDF',
			'button Solte os PDFs aqui. Só PDFs com texto selecionável. [icon]',
			'button-ghost Fechar [icon]',
			'button-ghost ⋯'
		]);
		withPdfs.unmount();
		vi.unstubAllGlobals();

		// Não encontrado.
		stubFetch(problem(404, 'not_found'));
		const missing = render(Page);
		await screen.findByRole('heading', { level: 1, name: 'Não encontrado' });
		expect(arrangement(document.body)).toEqual([
			'a Disciplinas [icon]',
			'h1 Não encontrado',
			'p Esta disciplina não existe.'
		]);
		missing.unmount();
		vi.unstubAllGlobals();

		// Erro.
		stubFetch(problem(500, 'internal_error'));
		render(Page);
		await screen.findByRole('alert');
		expect(arrangement(document.body)).toEqual([
			'a Disciplinas [icon]',
			'button-primary Tentar de novo'
		]);
	});

	// The channel of ADR-0018. The event says what changed; the row shows what the read
	// answers, and the list is read again on every connection, so a change that happened
	// while the channel was down reaches the screen too.

	/** The row of one PDF, as frame 9:334 draws it. */
	function pdfRow(): { detail?: string; badge?: string; danger: boolean; spinner: boolean } {
		const li = screen.getByRole('list', { name: 'PDFs' }).querySelector('li') as HTMLElement;
		return {
			detail: li.querySelector('.detail')?.textContent?.trim(),
			badge: li.querySelector('.badge')?.textContent?.trim(),
			danger: li.querySelector('.file-icon')?.classList.contains('danger') ?? false,
			spinner: li.querySelector('.spinner') !== null
		};
	}

	it('T-06 reads the PDF the channel says changed', async () => {
		const processing = document_('aula-01.pdf');
		const ready = { ...processing, status: 'ready', page_count: 24 };
		const requests = stubFetch(
			...screenAnswers({ items: [processing], next_cursor: null }, { ...subject, document_count: 1 }),
			// The re-read of every connection (AC 14).
			json(200, { items: [processing], next_cursor: null }),
			json(200, ready)
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		const source = connectChannel();
		await waitFor(() => expect(requests).toHaveLength(3));

		source.send('document.updated', { id: processing.id, subject_id: subject.id, status: 'ready' });

		await waitFor(() => expect(requests).toHaveLength(4));
		expect(new URL(requests[3].url).pathname).toBe(`/api/documents/${processing.id}`);
		await waitFor(() => expect(pdfRow().detail).toBe('24 páginas'));
	});

	it('T-06 shows the page count when a PDF becomes ready', async () => {
		const processing = document_('aula-01.pdf');
		const requests = stubFetch(
			...screenAnswers({ items: [processing], next_cursor: null }, { ...subject, document_count: 1 }),
			json(200, { items: [processing], next_cursor: null }),
			json(200, { ...processing, status: 'ready', page_count: 24 })
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		const source = connectChannel();
		await waitFor(() => expect(requests).toHaveLength(3));
		expect(pdfRow()).toEqual({
			detail: 'Extraindo o texto do PDF',
			badge: 'processando',
			danger: false,
			spinner: true
		});

		source.send('document.updated', { id: processing.id, subject_id: subject.id, status: 'ready' });

		// The ready row of frame 9:334: the page count, and no mark of processing left.
		await waitFor(() =>
			expect(pdfRow()).toEqual({ detail: '24 páginas', badge: undefined, danger: false, spinner: false })
		);
	});

	it('T-06 shows the refusal when a PDF is rejected', async () => {
		const processing = document_('aula-01.pdf');
		const rejected = { ...processing, status: 'rejected', rejection_reason: 'scanned' };
		const requests = stubFetch(
			...screenAnswers({ items: [processing], next_cursor: null }, { ...subject, document_count: 1 }),
			json(200, { items: [processing], next_cursor: null }),
			json(200, rejected)
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		const source = connectChannel();
		await waitFor(() => expect(requests).toHaveLength(3));

		source.send('document.updated', { id: processing.id, subject_id: subject.id, status: 'rejected' });

		// The rejected row of frame 9:334: the badge, the reason of RF-14 and the mark.
		await waitFor(() =>
			expect(pdfRow()).toEqual({
				detail: 'Recusado: PDF escaneado. Só PDFs com texto selecionável.',
				badge: 'recusado',
				danger: true,
				spinner: false
			})
		);
	});

	it('T-06 updates a row on a page it has scrolled to', async () => {
		const first = document_('aula-01.pdf', { status: 'ready', page_count: 2 });
		// Another length, because document_ derives the id from the name's: two names of
		// the same length would share an id, and the replacement would hit the other row.
		const second = document_('aula-02-metricas.pdf');
		const requests = stubFetch(
			...screenAnswers({ items: [first], next_cursor: 'c1' }, { ...subject, document_count: 2 }),
			json(200, { items: [second], next_cursor: null }),
			json(200, { ...second, status: 'ready', page_count: 7 })
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		// The student reaches the end of the first page, so the second one is appended:
		// those rows belong to the list and not to the screen, which is why the screen
		// cannot change them on its own.
		reportVisible();
		await waitFor(() => expect(requests).toHaveLength(3));
		await screen.findByText('aula-02-metricas.pdf');
		// The channel is open with the pages already scrolled: an event now must reach a
		// row of the second page, and a re-read of the first page would lose it.
		const source = openChannel();

		source.send('document.updated', { id: second.id, subject_id: subject.id, status: 'ready' });

		await waitFor(() => {
			const rows = [...screen.getByRole('list', { name: 'PDFs' }).querySelectorAll('li')].map((li) => [
				li.querySelector('.name')?.textContent?.trim(),
				li.querySelector('.detail')?.textContent?.trim()
			]);
			expect(rows).toEqual([
				['aula-01.pdf', '2 páginas'],
				['aula-02-metricas.pdf', '7 páginas']
			]);
		});
	});

	it('T-06 adds no row for a PDF it has not loaded', async () => {
		const loaded = document_('aula-01.pdf', { status: 'ready', page_count: 2 });
		// Another length, because document_ derives the id from the name's.
		const elsewhere = document_('aula-07-outro-envio.pdf', { status: 'ready', page_count: 9 });
		const requests = stubFetch(
			...screenAnswers({ items: [loaded], next_cursor: null }, { ...subject, document_count: 1 }),
			json(200, { items: [loaded], next_cursor: null }),
			json(200, elsewhere)
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		const source = connectChannel();
		await waitFor(() => expect(requests).toHaveLength(3));

		// A PDF of this subject that another tab sent: the list holds keyset pages and
		// has no position for it, so a row added here would sit in an order no cursor
		// accounts for (the plan's assumption). It arrives with the next read instead.
		source.send('document.updated', { id: elsewhere.id, subject_id: subject.id, status: 'ready' });

		await waitFor(() => expect(requests).toHaveLength(4));
		await new Promise((resolve) => setTimeout(resolve, 20));
		const rows = [...screen.getByRole('list', { name: 'PDFs' }).querySelectorAll('li')].map((li) =>
			li.querySelector('.name')?.textContent?.trim()
		);
		expect(rows).toEqual(['aula-01.pdf']);
	});

	it('T-06 ignores an event of another subject', async () => {
		const processing = document_('aula-01.pdf');
		const requests = stubFetch(
			...screenAnswers({ items: [processing], next_cursor: null }, { ...subject, document_count: 1 }),
			json(200, { items: [processing], next_cursor: null })
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		const source = connectChannel();
		await waitFor(() => expect(requests).toHaveLength(3));

		source.send('document.updated', {
			id: processing.id,
			subject_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4cff',
			status: 'ready'
		});

		// Nothing is asked for, and the row is the one it was.
		await new Promise((resolve) => setTimeout(resolve, 20));
		expect(requests).toHaveLength(3);
		expect(pdfRow().detail).toBe('Extraindo o texto do PDF');
	});

	it('T-06 keeps the row when the read after an event fails', async () => {
		const processing = document_('aula-01.pdf');
		for (const failure of [problem(500, 'internal_error'), () => Promise.reject(new TypeError('Failed to fetch'))]) {
			const requests = stubFetch(
				...screenAnswers({ items: [processing], next_cursor: null }, { ...subject, document_count: 1 }),
				json(200, { items: [processing], next_cursor: null }),
				failure
			);
			const screenUnderTest = render(Page);
			await screen.findByRole('list', { name: 'PDFs' });
			const source = connectChannel();
			await waitFor(() => expect(requests).toHaveLength(3));

			source.send('document.updated', { id: processing.id, subject_id: subject.id, status: 'ready' });

			await waitFor(() => expect(requests).toHaveLength(4));
			// The student asked for nothing, so there is nothing to tell them: the row
			// keeps what it shows and the next event repairs it.
			expect(pdfRow().detail).toBe('Extraindo o texto do PDF');
			expect(screen.queryByRole('alert')).toBeNull();
			expect(notice.text).toBe('');
			screenUnderTest.unmount();
			channel.close();
			vi.unstubAllGlobals();
		}
	});

	it('T-06 shows the same state when an event repeats', async () => {
		const processing = document_('aula-01.pdf');
		const ready = { ...processing, status: 'ready', page_count: 24 };
		const requests = stubFetch(
			...screenAnswers({ items: [processing], next_cursor: null }, { ...subject, document_count: 1 }),
			json(200, { items: [processing], next_cursor: null }),
			json(200, ready),
			json(200, ready)
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		const source = connectChannel();
		await waitFor(() => expect(requests).toHaveLength(3));

		const event = { id: processing.id, subject_id: subject.id, status: 'ready' };
		source.send('document.updated', event);
		await waitFor(() => expect(pdfRow().detail).toBe('24 páginas'));
		source.send('document.updated', event);

		await waitFor(() => expect(requests).toHaveLength(5));
		expect(pdfRow().detail).toBe('24 páginas');
		expect(screen.getByRole('list', { name: 'PDFs' }).querySelectorAll('li')).toHaveLength(1);
	});

	it('T-06 re-reads its PDFs whenever the channel opens', async () => {
		const processing = document_('aula-01.pdf');
		const ready = { ...processing, status: 'ready', page_count: 24 };
		const requests = stubFetch(
			...screenAnswers({ items: [processing], next_cursor: null }, { ...subject, document_count: 1 }),
			json(200, { items: [ready], next_cursor: null }),
			json(200, { items: [ready], next_cursor: null })
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		const source = connectChannel();

		// The PDF became ready while the channel was still connecting: the read on
		// connecting is what puts it on the screen, with no event at all.
		await waitFor(() => expect(requests).toHaveLength(3));
		expect(new URL(requests[2].url).pathname).toBe(`/api/subjects/${subject.id}/documents`);
		await waitFor(() => expect(pdfRow().detail).toBe('24 páginas'));

		// And on every reconnection, because what changed meanwhile was never announced.
		source.drop();
		source.connect();
		await waitFor(() => expect(requests).toHaveLength(4));
	});

	it('T-06 carries the search term into the re-read', async () => {
		const found = document_('prova-final.pdf', { status: 'ready', page_count: 3 });
		const requests = stubFetch(
			...screenAnswers({ items: [found], next_cursor: null }, { ...subject, document_count: 1 }),
			json(200, { items: [found], next_cursor: null }),
			json(200, { items: [found], next_cursor: null })
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		await fireEvent.input(screen.getByLabelText('Buscar PDF'), { target: { value: 'prova' } });
		await waitFor(() => expect(requests).toHaveLength(3));

		connectChannel();

		await waitFor(() => expect(requests).toHaveLength(4));
		expect(new URL(requests[3].url).searchParams.get('q')).toBe('prova');
	});

	it('T-06 re-reads its PDFs on focus while the channel is down', async () => {
		const processing = document_('aula-01.pdf');
		const requests = stubFetch(
			...screenAnswers({ items: [processing], next_cursor: null }, { ...subject, document_count: 1 }),
			json(200, { items: [{ ...processing, status: 'ready', page_count: 24 }], next_cursor: null })
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		// The channel never connected: the screen does not wait for an event that is not
		// coming (ADR-0018).
		channel.open();

		await fireEvent.focus(window);

		await waitFor(() => expect(requests).toHaveLength(3));
		expect(new URL(requests[2].url).pathname).toBe(`/api/subjects/${subject.id}/documents`);
		await waitFor(() => expect(pdfRow().detail).toBe('24 páginas'));
	});

	it('T-06 does not re-read on focus while the channel is open', async () => {
		const ready = document_('aula-01.pdf', { status: 'ready', page_count: 24 });
		const requests = stubFetch(
			...screenAnswers({ items: [ready], next_cursor: null }, { ...subject, document_count: 1 }),
			json(200, { items: [ready], next_cursor: null })
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		connectChannel();
		await waitFor(() => expect(requests).toHaveLength(3));

		await fireEvent.focus(window);

		// The channel is carrying the events, so the focus asks for nothing.
		await new Promise((resolve) => setTimeout(resolve, 20));
		expect(requests).toHaveLength(3);
	});

	// Apagar PDF (US-12) and the "Fechar" of a refused one (US-10): the row goes from the
	// list, and what the header counts is read again from the subject.

	/** The 204 of a delete, which carries no body. */
	const deleted = () => new Response(null, { status: 204 });

	/** Opens the "⋯" of a row and chooses "Apagar PDF", as a student does. */
	async function chooseDelete(name: string): Promise<void> {
		const before = modals.length;
		await fireEvent.click(screen.getByRole('button', { name: `Ações de ${name}` }));
		await fireEvent.click(await screen.findByRole('button', { name: 'Apagar PDF' }));
		await waitFor(() => expect(modals.length).toBe(before + 1));
	}

	const rowNames = () =>
		[...screen.getByRole('list', { name: 'PDFs' }).querySelectorAll('li .name')].map((el) =>
			el.textContent?.trim()
		);

	it('T-06 asks before deleting a PDF', async () => {
		const items = [document_('aula-01.pdf', { status: 'ready', page_count: 24 })];
		const requests = stubFetch(...screenAnswers({ items, next_cursor: null }, { ...subject, document_count: 1 }));
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });

		await chooseDelete('aula-01.pdf');

		// The question names the PDF, and the modal says what goes with it.
		const modal = modals[0];
		const said = modal.textContent?.replace(/\s+/g, ' ') ?? '';
		expect(said).toContain('Apagar "aula-01.pdf"?');
		expect(said).toContain('Não pode ser desfeito');
		// Cancelar first and focused, the destructive action to its right.
		const buttons = [...modal.querySelectorAll('.modal-actions button')].map((b) => b.textContent?.trim());
		expect(buttons).toEqual(['Cancelar', 'Apagar PDF']);
		expect(document.activeElement?.textContent?.trim()).toBe('Cancelar');

		// Nothing was asked of the API, and Cancelar leaves the PDF where it is.
		expect(requests).toHaveLength(2);
		await fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));
		await waitFor(() => expect(screen.queryByText('Apagar "aula-01.pdf"?')).toBeNull());
		expect(requests).toHaveLength(2);
		expect(rowNames()).toEqual(['aula-01.pdf']);
	});

	it('T-06 removes the PDF it deleted', async () => {
		const gone = document_('aula-01.pdf', { status: 'ready', page_count: 24 });
		const kept = document_('aula-02-metricas.pdf', { status: 'ready', page_count: 7 });
		const requests = stubFetch(
			...screenAnswers({ items: [gone, kept], next_cursor: null }, { ...subject, document_count: 2 }),
			deleted(),
			// The count in the header is the subject's, so the screen reads it again.
			json(200, { ...subject, document_count: 1 })
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		expect(screen.getByRole('heading', { level: 2, name: 'PDFs' }).parentElement?.querySelector('.count')?.textContent).toBe('2');

		await chooseDelete('aula-01.pdf');
		await fireEvent.click(screen.getByRole('button', { name: 'Apagar PDF' }));

		await waitFor(() => expect(requests).toHaveLength(4));
		expect(requests[2].method).toBe('DELETE');
		expect(new URL(requests[2].url).pathname).toBe(`/api/documents/${gone.id}`);
		await waitFor(() => expect(rowNames()).toEqual(['aula-02-metricas.pdf']));
		await waitFor(() =>
			expect(
				screen.getByRole('heading', { level: 2, name: 'PDFs' }).parentElement?.querySelector('.count')?.textContent
			).toBe('1')
		);
		expect(notice.text).toBe('PDF apagado');
	});

	// M-03's loading state in docs/wireframes.md: "Botão desabilitado enquanto apaga",
	// which is what keeps a second click from sending a second delete.
	it('T-06 disables the delete while it is in flight', async () => {
		const items = [document_('aula-01.pdf', { status: 'ready', page_count: 24 })];
		const pending = deferred();
		const requests = stubFetch(
			...screenAnswers({ items, next_cursor: null }, { ...subject, document_count: 1 }),
			pending.promise,
			json(200, { ...subject, document_count: 0 }),
			json(200, noDocuments)
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		await chooseDelete('aula-01.pdf');

		const confirm = screen.getByRole('button', { name: 'Apagar PDF' });
		await fireEvent.click(confirm);

		await waitFor(() => expect(confirm.getAttribute('aria-busy')).toBe('true'));
		expect((confirm as HTMLButtonElement).disabled).toBe(true);
		// A second click while it is in flight sends nothing more.
		await fireEvent.click(confirm);
		expect(requests).toHaveLength(3);

		pending.resolve(new Response(null, { status: 204 }));
		await waitFor(() => expect(modals[0].open).toBe(false));
	});

	it('T-06 reports a delete that failed', async () => {
		const items = [document_('aula-01.pdf', { status: 'ready', page_count: 24 })];
		const requests = stubFetch(
			...screenAnswers({ items, next_cursor: null }, { ...subject, document_count: 1 }),
			problem(500, 'internal_error'),
			deleted(),
			json(200, { ...subject, document_count: 0 }),
			json(200, noDocuments)
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });

		await chooseDelete('aula-01.pdf');
		await fireEvent.click(screen.getByRole('button', { name: 'Apagar PDF' }));

		// The modal stays open with the failure, and the row is still there.
		await screen.findByText('Não foi possível apagar');
		expect(modals[0].open).toBe(true);
		expect(rowNames()).toEqual(['aula-01.pdf']);
		expect(notice.text).toBe('');

		// "Tentar de novo" sends it again, and this time it goes.
		await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
		await waitFor(() => expect(requests).toHaveLength(5));
		await waitFor(() => expect(modals[0].open).toBe(false));
	});

	it('T-06 closes a refused PDF without asking', async () => {
		const refused = document_('aula-01.pdf', { status: 'rejected', rejection_reason: 'scanned' });
		const kept = document_('aula-02-metricas.pdf', { status: 'ready', page_count: 7 });
		const requests = stubFetch(
			...screenAnswers({ items: [refused, kept], next_cursor: null }, { ...subject, document_count: 2 }),
			deleted(),
			json(200, { ...subject, document_count: 1 })
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });

		await fireEvent.click(screen.getByRole('button', { name: 'Fechar' }));

		// No modal: a refused PDF has nothing for the student to lose.
		expect(modals).toHaveLength(0);
		await waitFor(() => expect(requests).toHaveLength(4));
		expect(requests[2].method).toBe('DELETE');
		expect(new URL(requests[2].url).pathname).toBe(`/api/documents/${refused.id}`);
		await waitFor(() => expect(rowNames()).toEqual(['aula-02-metricas.pdf']));
	});

	it('T-06 invites the first PDF after the last one goes', async () => {
		const only = document_('aula-01.pdf', { status: 'ready', page_count: 24 });
		const requests = stubFetch(
			...screenAnswers({ items: [only], next_cursor: null }, { ...subject, document_count: 1 }),
			deleted(),
			// The subject has no PDF left, which is what turns the screen around.
			json(200, { ...subject, document_count: 0 }),
			json(200, noDocuments)
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });

		await chooseDelete('aula-01.pdf');
		await fireEvent.click(screen.getByRole('button', { name: 'Apagar PDF' }));

		await screen.findByText('Envie o primeiro PDF da disciplina');
		expect(requests).toHaveLength(5);
		expect(screen.queryByRole('list', { name: 'PDFs' })).toBeNull();
		expect(screen.queryByRole('heading', { level: 2, name: 'PDFs' })).toBeNull();
		expect(screen.queryByLabelText('Buscar PDF')).toBeNull();
		expect(screen.getByRole('button', { name: 'Escolher PDFs' })).toBeTruthy();
	});

	it('T-06 removes a row from a page it has scrolled to', async () => {
		const first = document_('aula-01.pdf', { status: 'ready', page_count: 2 });
		const second = document_('aula-02-metricas.pdf', { status: 'ready', page_count: 7 });
		const requests = stubFetch(
			...screenAnswers({ items: [first], next_cursor: 'c1' }, { ...subject, document_count: 2 }),
			json(200, { items: [second], next_cursor: null }),
			deleted(),
			json(200, { ...subject, document_count: 1 })
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		reportVisible();
		await screen.findByText('aula-02-metricas.pdf');

		await chooseDelete('aula-02-metricas.pdf');
		await fireEvent.click(screen.getByRole('button', { name: 'Apagar PDF' }));

		// The row of the second page is the list's, and it leaves it without the pages
		// the student already walked being thrown away.
		await waitFor(() => expect(rowNames()).toEqual(['aula-01.pdf']));
		expect(requests).toHaveLength(5);
	});
	// Apagar disciplina (US-09): the "⋯" asks through M-02, which counts what goes, and a
	// confirmed delete takes the student to T-05 without that disciplina.

	/** Opens the "⋯" and chooses "Apagar disciplina", as a student does. */
	async function chooseDeleteSubject(): Promise<void> {
		const before = modals.length;
		await fireEvent.click(menuButton());
		await fireEvent.click(await screen.findByRole('button', { name: 'Apagar disciplina' }));
		await waitFor(() => expect(modals.length).toBe(before + 1));
	}

	const modalText = () => modals[0]?.textContent?.replace(/\s+/g, ' ').trim() ?? '';

	it('T-06 offers Apagar disciplina in the menu', async () => {
		stubFetch(...screenAnswers());
		render(Page);
		await screen.findByRole('heading', { level: 1, name: subject.name });

		await fireEvent.click(menuButton());

		// Both actions of docs/wireframes.md, in the order the menu draws them.
		const items = [...document.querySelectorAll('.menu-items button')].map((b) => b.textContent?.trim());
		expect(items).toEqual(['Renomear', 'Apagar disciplina']);
	});

	it('T-06 asks before deleting the subject', async () => {
		const requests = stubFetch(
			...screenAnswers(noDocuments, { ...subject, document_count: 5 }),
			json(200, { ...subject, document_count: 5 })
		);
		render(Page);
		await screen.findByRole('heading', { level: 1, name: subject.name });

		await chooseDeleteSubject();

		// The question names the disciplina, the count comes from the subject read again
		// as the modal opens, and the way out of it is Renomear.
		await waitFor(() => expect(modalText()).toContain('5 PDFs'));
		expect(modalText()).toContain(`Apagar "${subject.name}"?`);
		expect(modalText()).toContain('questões, respostas e reportes');
		expect(modalText()).toContain('Não pode ser desfeito');
		expect(modalText()).toContain('Para só corrigir o nome, use Renomear');
		expect(requests).toHaveLength(3);
		expect(`${requests[2].method} ${new URL(requests[2].url).pathname}`).toBe(
			`GET /api/subjects/${subject.id}`
		);

		// Cancelar first and focused, the destructive action to its right.
		const buttons = [...modals[0].querySelectorAll('.modal-actions button')].map((b) => b.textContent?.trim());
		expect(buttons).toEqual(['Cancelar', 'Apagar disciplina']);
		expect(document.activeElement?.textContent?.trim()).toBe('Cancelar');

		// Nothing was deleted, and Cancelar leaves the disciplina where it is.
		await fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));
		await waitFor(() => expect(screen.queryByText(`Apagar "${subject.name}"?`)).toBeNull());
		expect(requests).toHaveLength(3);
		expect(vi.mocked(goto)).not.toHaveBeenCalled();
	});

	it('T-06 keeps the count when the re-read fails', async () => {
		stubFetch(
			...screenAnswers(noDocuments, { ...subject, document_count: 3 }),
			problem(500, 'internal_error')
		);
		render(Page);
		await screen.findByRole('heading', { level: 1, name: subject.name });

		await chooseDeleteSubject();

		// The read that failed changes nothing: the modal quotes the count the screen
		// already held, because the student asked to delete and not to refresh.
		await waitFor(() => expect(modalText()).toContain('3 PDFs'));
		expect(document.querySelector('.waiting-count')).toBeNull();
	});

	it('T-06 lands on T-05 after deleting the subject', async () => {
		const requests = stubFetch(
			...screenAnswers(noDocuments, { ...subject, document_count: 2 }),
			json(200, { ...subject, document_count: 2 }),
			deleted()
		);
		render(Page);
		await screen.findByRole('heading', { level: 1, name: subject.name });

		await chooseDeleteSubject();
		await fireEvent.click(screen.getByRole('button', { name: 'Apagar disciplina' }));

		await waitFor(() => expect(requests).toHaveLength(4));
		expect(`${requests[3].method} ${new URL(requests[3].url).pathname}`).toBe(
			`DELETE /api/subjects/${subject.id}`
		);
		// T-05 of docs/wireframes.md, reached without a page load, so the notice that
		// lives in the layout is still there to be read.
		await waitFor(() => expect(vi.mocked(goto)).toHaveBeenCalledWith('/'));
		expect(notice.text).toBe('Disciplina apagada');
		await waitFor(() => expect(modals[0].open).toBe(false));
	});

	it('T-06 reports a subject delete that failed', async () => {
		const requests = stubFetch(
			...screenAnswers(noDocuments, { ...subject, document_count: 2 }),
			json(200, { ...subject, document_count: 2 }),
			problem(500, 'internal_error'),
			deleted()
		);
		render(Page);
		await screen.findByRole('heading', { level: 1, name: subject.name });

		await chooseDeleteSubject();
		await fireEvent.click(screen.getByRole('button', { name: 'Apagar disciplina' }));

		// The modal stays open with the failure, and the student stays on T-06.
		await screen.findByText('Não foi possível apagar');
		expect(modals[0].open).toBe(true);
		expect(screen.getByRole('heading', { level: 1, name: subject.name })).toBeTruthy();
		expect(vi.mocked(goto)).not.toHaveBeenCalled();
		expect(notice.text).toBe('');

		// "Tentar de novo" sends it again, and this time it goes.
		await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
		await waitFor(() => expect(requests).toHaveLength(5));
		await waitFor(() => expect(vi.mocked(goto)).toHaveBeenCalledWith('/'));
	});

	// M-02's loading state in docs/wireframes.md: "botão desabilitado enquanto apaga",
	// which is what keeps a second Enter from sending a second delete.
	it('T-06 disables the subject delete while it is in flight', async () => {
		const pending = deferred();
		const requests = stubFetch(
			...screenAnswers(noDocuments, { ...subject, document_count: 2 }),
			json(200, { ...subject, document_count: 2 }),
			pending.promise
		);
		render(Page);
		await screen.findByRole('heading', { level: 1, name: subject.name });
		await chooseDeleteSubject();

		const confirm = screen.getByRole('button', { name: 'Apagar disciplina' });
		await fireEvent.click(confirm);

		await waitFor(() => expect(confirm.getAttribute('aria-busy')).toBe('true'));
		expect((confirm as HTMLButtonElement).disabled).toBe(true);
		// A second click while it is in flight sends nothing more.
		await fireEvent.click(confirm);
		expect(requests).toHaveLength(4);

		pending.resolve(new Response(null, { status: 204 }));
		await waitFor(() => expect(modals[0].open).toBe(false));
	});

	// ---- the preparation of a session (item 0017) --------------------------------

	/** A preparation of the subject, as the API answers it inside the Subject. */
	function preparation(status: string, requested = 10) {
		return {
			id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c77',
			status,
			requested_count: requested,
			document_ids: ['0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c91']
		};
	}

	/** The session in progress of a subject, with the counts T-06 and M-04 show. */
	const inProgress = {
		id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c55',
		kind: 'new',
		question_count: 10,
		answered_count: 4,
		remaining_count: 6
	};

	/** One ready PDF, which is what the "Praticar" block waits for. */
	const onePdf = { items: [document_('aula-01.pdf', { status: 'ready', page_count: 24 })], next_cursor: null };

	it('T-06 shows the preparation under way', async () => {
		stubFetch(
			...screenAnswers(onePdf, { ...subject, document_count: 1, quiz_preparation: preparation('running') })
		);
		render(Page);
		// The session block in the place frame 9:334 draws it, with the shortcut to T-08
		// (AC 49).
		const block = await screen.findByRole('region', { name: 'Sessão da disciplina' });
		expect(block.dataset.status).toBe('running');
		expect(block.textContent).toContain('Preparando a sessão');
		expect(screen.getByRole('link', { name: 'Acompanhar' }).getAttribute('href')).toBe(
			`/disciplinas/${subject.id}/preparando`
		);
	});

	it('T-06 hears the preparation fail', async () => {
		stubFetch(
			...screenAnswers(onePdf, { ...subject, document_count: 1, quiz_preparation: preparation('running') }),
			// The re-read of every connection: the PDFs, and the subject, because a
			// preparation is there to have ended while the channel was down.
			json(200, onePdf),
			json(200, { ...subject, document_count: 1, quiz_preparation: preparation('running') }),
			json(200, { ...subject, document_count: 1, quiz_preparation: preparation('failed') })
		);
		render(Page);
		await screen.findByRole('region', { name: 'Sessão da disciplina' });
		const source = connectChannel();

		// The event is a notice: the screen reads the subject and shows what it answers,
		// without the page being reloaded (AC 50).
		source.send('quiz_preparation.updated', { subject_id: subject.id });
		await waitFor(() =>
			expect(screen.getByRole('region', { name: 'Sessão da disciplina' }).textContent).toContain(
				'Não foi possível preparar a sessão'
			)
		);
		expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeTruthy();
		expect(vi.mocked(loadPage)).not.toHaveBeenCalled();
	});

	it('T-06 hears the material run out', async () => {
		stubFetch(
			...screenAnswers(onePdf, { ...subject, document_count: 1, quiz_preparation: preparation('running') }),
			json(200, onePdf),
			json(200, { ...subject, document_count: 1, quiz_preparation: preparation('running') }),
			json(200, { ...subject, document_count: 1, quiz_preparation: preparation('exhausted') })
		);
		render(Page);
		await screen.findByRole('region', { name: 'Sessão da disciplina' });
		const source = connectChannel();

		source.send('quiz_preparation.updated', { subject_id: subject.id });
		// The same three ways out of T-08 (AC 51).
		await waitFor(() =>
			expect(screen.getByRole('button', { name: 'Refazer as que errei' })).toBeTruthy()
		);
		expect(screen.getByRole('link', { name: 'Escolher outros PDFs' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Fechar' })).toBeTruthy();
	});

	it('T-06 closes the preparation notice', async () => {
		const requests = stubFetch(
			...screenAnswers(onePdf, { ...subject, document_count: 1, quiz_preparation: preparation('failed') }),
			new Response(null, { status: 204 }),
			json(200, { ...subject, document_count: 1 })
		);
		render(Page);
		await screen.findByRole('region', { name: 'Sessão da disciplina' });

		await fireEvent.click(screen.getByRole('button', { name: 'Fechar' }));
		await waitFor(() =>
			expect(screen.queryByRole('region', { name: 'Sessão da disciplina' })).toBeNull()
		);
		// The notice goes by removing the preparation, which is the route of the contract.
		const closing = requests.find((r) => r.method === 'DELETE');
		expect(closing).toBeTruthy();
		expect(new URL(closing!.url).pathname).toBe(
			'/api/quiz_preparations/0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c77'
		);
	});

	it('T-06 reports a notice it could not close', async () => {
		stubFetch(
			...screenAnswers(onePdf, { ...subject, document_count: 1, quiz_preparation: preparation('failed') }),
			problem(409, 'quiz_preparation_running')
		);
		render(Page);
		await screen.findByRole('region', { name: 'Sessão da disciplina' });

		await fireEvent.click(screen.getByRole('button', { name: 'Fechar' }));
		const alert = await screen.findByRole('alert');
		expect(alert.textContent).toContain('Não foi possível fechar');
		// And the notice is still there, because nothing was removed.
		expect(screen.getByRole('region', { name: 'Sessão da disciplina' })).toBeTruthy();
	});

	it('T-06 leads to a new session', async () => {
		stubFetch(...screenAnswers(onePdf, { ...subject, document_count: 1 }));
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });

		// With neither a session nor a preparation, "Nova sessão" leads straight to T-07
		// (AC 52). Frame 9:334 draws it as a secondary action carrying the plus, next to
		// "Refazer as que errei": the screen's primary action is sending PDFs.
		const action = screen.getByRole('link', { name: 'Nova sessão' });
		expect(action.className).toContain('button-secondary');
		expect(action.querySelector('img')?.dataset.icon).toBe('plus');
		expect(action.getAttribute('href')).toBe(`/disciplinas/${subject.id}/nova-sessao`);
	});

	it('M-04 offers to follow the preparation', async () => {
		const requests = stubFetch(
			...screenAnswers(onePdf, { ...subject, document_count: 1, quiz_preparation: preparation('running') })
		);
		render(Page);
		await screen.findByRole('region', { name: 'Sessão da disciplina' });

		// With a preparation running, "Nova sessão" opens the gate instead of T-07, and
		// the route is never called (AC 53, RF-25).
		await fireEvent.click(screen.getByRole('button', { name: 'Nova sessão' }));
		await waitFor(() => expect(modals.length).toBeGreaterThan(0));
		const dialog = document.querySelector('dialog')!;
		expect(dialog.textContent).toContain('A sessão está sendo preparada');
		// Inside the dialog, because the session block carries an "Acompanhar" of its own.
		expect(arrangement(dialog as HTMLElement)).toEqual([
			'h2 A sessão está sendo preparada',
			'p As questões estão sendo geradas. Você pode acompanhar ou voltar depois.',
			'button-primary Acompanhar',
			'button-ghost Cancelar'
		]);
		expect(document.activeElement).toBe(within(dialog).getByRole('button', { name: 'Cancelar' }));
		expect(requests.some((r) => r.method === 'POST')).toBe(false);
	});

	it('M-04 names what is left of the session', async () => {
		const requests = stubFetch(
			...screenAnswers(onePdf, { ...subject, document_count: 1, quiz_in_progress: inProgress })
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });

		await fireEvent.click(screen.getByRole('button', { name: 'Nova sessão' }));
		await waitFor(() => expect(modals.length).toBeGreaterThan(0));
		const dialog = document.querySelector('dialog')!;
		// Frame 16:908: the title, the sentence of what is left, and the three actions
		// with "Cancelar" holding the initial focus (AC 54).
		expect(dialog.textContent).toContain('Já existe uma sessão em andamento');
		expect(dialog.textContent?.replace(/\s+/g, ' ')).toContain('Faltam 6 de 10 questões');
		expect(arrangement(dialog as HTMLElement)).toEqual([
			'h2 Já existe uma sessão em andamento',
			'p Faltam 6 de 10 questões. Retome ou encerre antes de criar outra.',
			'button-primary Retomar sessão',
			'button-secondary Encerrar e criar outra',
			'button-ghost Cancelar'
		]);
		expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Cancelar' }));
		expect(requests.some((r) => r.method === 'POST')).toBe(false);
	});

	it('T-06 holds back Praticar until a PDF is there', async () => {
		stubFetch(...screenAnswers());
		const withoutPdfs = render(Page);
		await screen.findByRole('heading', { level: 1, name: subject.name });
		// Frame 31:1333: only the invitation, with no "Praticar" block above it (AC 56).
		expect(screen.queryByRole('heading', { name: 'Praticar' })).toBeNull();
		withoutPdfs.unmount();
		vi.unstubAllGlobals();

		stubFetch(...screenAnswers(onePdf, { ...subject, document_count: 1 }));
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		expect(screen.getByRole('heading', { name: 'Praticar' })).toBeTruthy();
	});

	it('T-06 draws the subject menu button as the design draws it', async () => {
		stubFetch(...screenAnswers());
		render(Page);
		await screen.findByRole('heading', { level: 1, name: subject.name });

		// Frame 9:334 draws the "⋯" of the title row as a square with the surface fill
		// and the border of a secondary action, not as a transparent ghost.
		const button = menuButton();
		expect(button.className).toContain('button-secondary');
		expect(button.className).not.toContain('button-ghost');
		expect(button.textContent?.trim()).toBe('⋯');
	});

	// ---- retomar e encerrar a sessão (item 0019, US-16 e US-17) -----------------

	/** A disciplina com a sessão de 4 de 10 respondidas em andamento. */
	const withSession = { ...subject, document_count: 1, quiz_in_progress: inProgress };

	/** Abre a tela com a sessão em andamento e espera o bloco dela. */
	async function openWithSession(...answers: (Response | Promise<Response>)[]): Promise<Request[]> {
		const requests = stubFetch(...screenAnswers(onePdf, withSession), ...answers);
		render(Page);
		await screen.findByRole('region', { name: 'Sessão da disciplina' });
		return requests;
	}

	/** Abre M-05 pelo bloco da sessão. */
	async function endFromBlock(): Promise<HTMLDialogElement> {
		const before = modals.length;
		await fireEvent.click(screen.getByRole('button', { name: 'Encerrar sessão' }));
		await waitFor(() => expect(modals.length).toBe(before + 1));
		return modals[modals.length - 1];
	}

	it('T-06 shows the session in progress', async () => {
		await openWithSession();

		// A variante In progress do set SessionCard, com o tipo da sessão no título e as
		// contagens que a API responde (AC 18).
		const block = screen.getByRole('region', { name: 'Sessão da disciplina' });
		expect(block.dataset.status).toBe('in_progress');
		expect(block.textContent?.replace(/\s+/g, ' ')).toContain('Sessão em andamento · nova');
		expect(block.textContent?.replace(/\s+/g, ' ')).toContain('4 de 10 respondidas, faltam 6');
		// Frame 9:334 põe o bloco entre o título da disciplina e "Praticar": é a sessão
		// que o aluno tem, antes das ações que criam outra.
		const screenRegions = [...(document.querySelector('.subject') as HTMLElement).children].map(
			(el) => el.className.split(' ')[0]
		);
		expect(screenRegions.slice(0, 4)).toEqual(['back', 'title-row', 'session-card', 'practice']);
	});

	it('T-06 arranges the session block as the design draws it', async () => {
		await openWithSession();

		// Frame 9:334, instância 9:388: o título, a linha de contagem, a barra, e as
		// ações à direita com a fantasma antes da primária (AC 18, L-001).
		const block = screen.getByRole('region', { name: 'Sessão da disciplina' });
		expect(arrangement(block)).toEqual([
			'h2 Sessão em andamento · nova',
			'p 4 de 10 respondidas, faltam 6',
			'progress',
			'button-ghost Encerrar sessão',
			'button-primary Retomar [play]'
		]);
	});

	it('T-06 draws the session bar on what is answered', async () => {
		await openWithSession();

		// A barra marca as respondidas sobre as questões da sessão, que é a mesma
		// proporção da linha ao lado (AC 19).
		const bar = document.querySelector('progress') as HTMLProgressElement;
		expect(bar.max).toBe(10);
		expect(bar.value).toBe(4);
	});

	it('T-06 resumes the session', async () => {
		await openWithSession();

		// "Retomar" leva a T-09, que abre na primeira questão sem resposta (AC 20).
		const resume = screen.getByRole('link', { name: 'Retomar' });
		expect(resume.getAttribute('href')).toBe(`/sessoes/${inProgress.id}`);
		expect(resume.className).toContain('button-primary');
	});

	it('T-06 ends the session from the block', async () => {
		const requests = await openWithSession(
			new Response(null, { status: 204 }),
			json(200, { ...subject, document_count: 1 })
		);

		const dialog = await endFromBlock();
		expect(dialog.textContent?.replace(/\s+/g, ' ')).toContain('Você respondeu 4 de 10');
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Encerrar sessão' }));

		// Encerrada, a sessão sai da tela e o aviso diz o que aconteceu (AC 21).
		await waitFor(() =>
			expect(screen.queryByRole('region', { name: 'Sessão da disciplina' })).toBeNull()
		);
		const ending = requests.find((r) => r.method === 'PATCH');
		expect(new URL(ending!.url).pathname).toBe(`/api/quizzes/${inProgress.id}`);
		expect(await ending!.clone().json()).toEqual({ status: 'completed' });
		expect(notice.text).toBe('Sessão encerrada');
		// O aluno fica em T-06: encerrar pelo bloco não leva a lugar nenhum.
		expect(vi.mocked(goto)).not.toHaveBeenCalled();
	});

	it('T-06 shows no session block without a session', async () => {
		stubFetch(...screenAnswers(onePdf, { ...subject, document_count: 1 }));
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });

		// Sem sessão em andamento nem preparação, o bloco não aparece (AC 22).
		expect(screen.queryByRole('region', { name: 'Sessão da disciplina' })).toBeNull();
		expect(screen.getByRole('link', { name: 'Nova sessão' }).getAttribute('href')).toBe(
			`/disciplinas/${subject.id}/nova-sessao`
		);
	});

	it('M-04 offers both ways out of the session', async () => {
		await openWithSession();

		await fireEvent.click(screen.getByRole('button', { name: 'Nova sessão' }));
		await waitFor(() => expect(modals.length).toBeGreaterThan(0));
		const dialog = modals[modals.length - 1];

		// Frame 16:908, agora com as duas saídas habilitadas (AC 23).
		expect(arrangement(dialog)).toEqual([
			'h2 Já existe uma sessão em andamento',
			'p Faltam 6 de 10 questões. Retome ou encerre antes de criar outra.',
			'button-primary Retomar sessão',
			'button-secondary Encerrar e criar outra',
			'button-ghost Cancelar'
		]);
		// A frame empilha as três ações, a mais larga primeiro, em vez da linha de duas
		// que M-05 e as confirmações desenham: não é uma escolha entre duas.
		const actions = dialog.querySelector('.modal-actions') as HTMLElement;
		expect(actions.className).toContain('stacked');
		expect(regions(actions)).toEqual(['button', 'button', 'button']);
	});

	it('M-04 resumes the session', async () => {
		await openWithSession();

		await fireEvent.click(screen.getByRole('button', { name: 'Nova sessão' }));
		await waitFor(() => expect(modals.length).toBeGreaterThan(0));

		// "Retomar sessão" leva à mesma tela que o bloco (AC 24).
		const resume = within(modals[modals.length - 1]).getByRole('link', { name: 'Retomar sessão' });
		expect(resume.getAttribute('href')).toBe(`/sessoes/${inProgress.id}`);
	});

	it('M-04 ends the session and goes on to T-07', async () => {
		const requests = await openWithSession(new Response(null, { status: 204 }));

		await fireEvent.click(screen.getByRole('button', { name: 'Nova sessão' }));
		await waitFor(() => expect(modals.length).toBeGreaterThan(0));
		const gate = modals[modals.length - 1];
		await fireEvent.click(within(gate).getByRole('button', { name: 'Encerrar e criar outra' }));

		// M-05 abre no lugar de M-04, e o encerramento confirmado segue para T-07, sem
		// passar de novo por T-06 (AC 25).
		await waitFor(() => expect(gate.open).toBe(false));
		const dialog = modals[modals.length - 1];
		await fireEvent.click(within(dialog).getByRole('button', { name: 'Encerrar sessão' }));

		await waitFor(() =>
			expect(vi.mocked(goto)).toHaveBeenCalledWith(`/disciplinas/${subject.id}/nova-sessao`)
		);
		expect(requests.some((r) => r.method === 'PATCH')).toBe(true);
		expect(notice.text).toBe('Sessão encerrada');
	});

	// C29 of item 0021: apagar um PDF leva as questões dele da sessão, então a tela relê
	// a disciplina e o bloco mostra o que a API passa a responder - as contagens novas,
	// ou nenhum bloco quando a sessão foi apagada (US-12, docs/api-map.md#pdfs).
	it('T-06 shows the session block the deletion left', async () => {
		const gone = document_('aula-01.pdf', { status: 'ready', page_count: 24 });
		const last = document_('aula-02-metricas.pdf', { status: 'ready', page_count: 7 });
		const withSession = { ...subject, document_count: 2, quiz_in_progress: inProgress };
		stubFetch(
			...screenAnswers({ items: [gone, last], next_cursor: null }, withSession),
			deleted(),
			// Four questions came from the PDF that went: the session carries on with the
			// six that are left, renumbered by the API (invariante 11).
			json(200, {
				...subject,
				document_count: 1,
				quiz_in_progress: { ...inProgress, question_count: 6, answered_count: 4, remaining_count: 2 }
			}),
			deleted(),
			// The last PDF goes and nothing is left of the session, so it was deleted.
			json(200, { ...subject, document_count: 0 }),
			json(200, noDocuments)
		);
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });
		expect(
			(await screen.findByRole('region', { name: 'Sessão da disciplina' })).textContent
		).toContain('4 de 10 respondidas, faltam 6');

		await chooseDelete('aula-01.pdf');
		await fireEvent.click(screen.getByRole('button', { name: 'Apagar PDF' }));

		await waitFor(() =>
			expect(screen.getByRole('region', { name: 'Sessão da disciplina' }).textContent).toContain(
				'4 de 6 respondidas, faltam 2'
			)
		);

		await chooseDelete('aula-02-metricas.pdf');
		await fireEvent.click(screen.getByRole('button', { name: 'Apagar PDF' }));

		await waitFor(() =>
			expect(screen.queryByRole('region', { name: 'Sessão da disciplina' })).toBeNull()
		);
	});

	// C30: a deleção que falha não mexe em nada - a linha fica, o bloco da sessão fica
	// como estava, e M-03 continua aberta com a saída que o wireframe pede.
	it('T-06 keeps M-03 open when the delete fails', async () => {
		const items = [document_('aula-01.pdf', { status: 'ready', page_count: 24 })];
		const withSession = { ...subject, document_count: 1, quiz_in_progress: inProgress };
		stubFetch(...screenAnswers({ items, next_cursor: null }, withSession), problem(500, 'internal_error'));
		render(Page);
		await screen.findByRole('list', { name: 'PDFs' });

		await chooseDelete('aula-01.pdf');
		await fireEvent.click(screen.getByRole('button', { name: 'Apagar PDF' }));

		await screen.findByText('Não foi possível apagar');
		expect(modals[0].open).toBe(true);
		expect(screen.getByRole('button', { name: 'Tentar de novo' })).toBeTruthy();
		expect(rowNames()).toEqual(['aula-01.pdf']);
		// The session block still says what it said: nothing was adjusted.
		expect(screen.getByRole('region', { name: 'Sessão da disciplina' }).textContent).toContain(
			'4 de 10 respondidas, faltam 6'
		);
	});
});
