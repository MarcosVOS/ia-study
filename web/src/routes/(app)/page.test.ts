// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { arrangement } from '#lib/testing/arrangement.js';
import { modals, stubDialog } from '#lib/testing/dialog.js';
import { deferred, json, problem, stubFetch } from '#lib/testing/http.js';
import { reportVisible, stubIntersectionObserver } from '#lib/testing/observer.js';
import { NOTICE_MS, notice } from '#lib/notice.svelte.js';
import Page from './+page.svelte';

stubDialog();
stubIntersectionObserver();

const gestao = { id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01', name: 'Gestão e Qualidade de Software' };
const banco = { id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c02', name: 'Banco de Dados' };
const redes = { id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c03', name: 'Redes de Computadores' };

const list = (items: { id: string; name: string }[], next: string | null = null) =>
	json(200, { items, next_cursor: next });

beforeEach(() => history.replaceState({}, '', '/'));
afterEach(() => {
	vi.unstubAllGlobals();
	vi.useRealTimers();
	notice.clear();
	document.querySelectorAll('dialog').forEach((d) => d.remove());
});

const rows = () => screen.getAllByRole('link').map((a) => a.textContent?.trim());
const search = () => screen.getByLabelText('Buscar disciplina') as HTMLInputElement;
const query = (r: Request) => new URL(r.url).search;
const waitingRows = () => document.querySelectorAll('.waiting-row').length;

describe('T-05 Disciplinas', () => {
	it('shows the loading state', async () => {
		const pending = deferred();
		const requests = stubFetch(pending.promise);
		render(Page);

		await waitFor(() => expect(waitingRows()).toBeGreaterThan(0));
		expect(screen.queryByRole('link')).toBeNull();
		expect(requests).toHaveLength(1);

		pending.resolve(list([banco]));
		await screen.findByRole('link', { name: banco.name });
		// The screen asked once; nothing re-asks on its own.
		expect(requests).toHaveLength(1);
		expect(waitingRows()).toBe(0);
	});

	it('retries after a failure', async () => {
		for (const first of [problem(500, 'internal_error'), () => Promise.reject(new TypeError('Failed to fetch'))]) {
			const requests = stubFetch(first, list([banco]));
			const { unmount } = render(Page);

			const alert = await screen.findByRole('alert');
			expect(alert.textContent).toBe('Não foi possível carregar');
			expect(screen.queryByRole('link')).toBeNull();

			await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
			await screen.findByRole('link', { name: banco.name });
			expect(requests).toHaveLength(2);

			unmount();
			vi.unstubAllGlobals();
		}
	});

	it('invites the first subject', async () => {
		stubFetch(list([]));
		render(Page);

		await screen.findByText('1. Crie uma disciplina');
		expect(screen.getByText('2. Envie os PDFs da matéria')).toBeTruthy();
		expect(screen.getByText('3. Pratique com questões tiradas deles')).toBeTruthy();
		// No search to run over nothing, and no second way to create.
		expect(screen.queryByLabelText('Buscar disciplina')).toBeNull();
		expect(screen.queryByRole('button', { name: '+ Nova disciplina' })).toBeNull();

		// The one entry point opens M-01 to create (C49).
		const before = modals.length;
		await fireEvent.click(screen.getByRole('button', { name: '+ Criar primeira disciplina' }));
		await waitFor(() => expect(modals.length).toBe(before + 1));
		expect(screen.getByRole('heading', { level: 2, name: 'Nova disciplina' })).toBeTruthy();
	});

	it('lists the subjects', async () => {
		stubFetch(list([banco, gestao, redes]));
		render(Page);

		await screen.findByRole('link', { name: banco.name });
		expect(screen.getByRole('heading', { level: 1, name: 'Disciplinas' })).toBeTruthy();
		expect(screen.getByRole('button', { name: '+ Nova disciplina' })).toBeTruthy();
		expect(search()).toBeTruthy();

		// One row per subject, in the order the API answered, each the whole hit target.
		expect(rows()).toEqual([banco.name, gestao.name, redes.name]);
		for (const subject of [banco, gestao, redes]) {
			const row = screen.getByRole('link', { name: subject.name });
			expect(row.getAttribute('href')).toBe(`/disciplinas/${subject.id}`);
		}

		// The PDF count and the "sessão em andamento" mark arrive with items 0011 and 0017.
		const card = screen.getByRole('link', { name: banco.name }).closest('ul') as HTMLElement;
		expect(card.textContent).not.toMatch(/PDF|sessão/i);
	});

	it('searches and clears the search', async () => {
		const requests = stubFetch(list([banco, gestao]), list([]), list([banco, gestao]));
		render(Page);
		await screen.findByRole('link', { name: banco.name });

		await fireEvent.input(search(), { target: { value: 'redes' } });
		await waitFor(() => expect(requests).toHaveLength(2));
		expect(query(requests[1])).toBe('?q=redes');

		await screen.findByText("Nada encontrado para 'redes'");
		expect(screen.queryByRole('link')).toBeNull();

		await fireEvent.click(screen.getByRole('button', { name: 'Limpar busca' }));
		await waitFor(() => expect(requests).toHaveLength(3));
		expect(query(requests[2])).toBe('');
		expect(search().value).toBe('');
		await screen.findByRole('link', { name: banco.name });
		expect(rows()).toEqual([banco.name, gestao.name]);
	});

	it('appends the next page', async () => {
		const requests = stubFetch(list([banco], 'cursor-1'), list([gestao], null));
		render(Page);
		await screen.findByRole('link', { name: banco.name });

		reportVisible();
		await waitFor(() => expect(requests).toHaveLength(2));
		expect(query(requests[1])).toBe('?cursor=cursor-1');

		await screen.findByRole('link', { name: gestao.name });
		expect(rows()).toEqual([banco.name, gestao.name]);

		// The last page carried no cursor, so reaching the end asks for nothing more.
		reportVisible();
		expect(requests).toHaveLength(2);
	});

	it('appends the next page of a search', async () => {
		const requests = stubFetch(list([banco, gestao]), list([gestao], 'cursor-1'), list([redes], null));
		render(Page);
		await screen.findByRole('link', { name: banco.name });

		await fireEvent.input(search(), { target: { value: 'de' } });
		await waitFor(() => expect(requests).toHaveLength(2));
		await screen.findByRole('link', { name: gestao.name });

		// The next page belongs to the search that opened the list: a cursor replayed
		// without its q is answered 400 invalid_cursor, and the list would stop growing.
		reportVisible();
		await waitFor(() => expect(requests).toHaveLength(3));
		const sent = new URL(requests[2].url).searchParams;
		expect(sent.get('q')).toBe('de');
		expect(sent.get('cursor')).toBe('cursor-1');

		await screen.findByRole('link', { name: redes.name });
	});

	it('creates a subject', async () => {
		vi.useFakeTimers({ shouldAdvanceTime: true });
		const requests = stubFetch(list([banco]), json(201, gestao));
		render(Page);
		await screen.findByRole('link', { name: banco.name });

		const before = modals.length;
		await fireEvent.click(screen.getByRole('button', { name: '+ Nova disciplina' }));
		await waitFor(() => expect(modals.length).toBe(before + 1));

		await fireEvent.input(screen.getByLabelText('Nome'), { target: { value: gestao.name } });
		await fireEvent.click(screen.getByRole('button', { name: 'Salvar' }));

		await waitFor(() => expect(requests).toHaveLength(2));
		expect(`${requests[1].method} ${new URL(requests[1].url).pathname}`).toBe('POST /api/subjects');

		// The modal is gone and the new row is there, in the order of the list.
		await waitFor(() => expect(document.querySelector('dialog')?.open).toBeFalsy());
		await screen.findByRole('link', { name: gestao.name });
		expect(rows()).toEqual([banco.name, gestao.name]);

		const row = screen.getByRole('link', { name: gestao.name });
		expect(row.classList.contains('highlighted')).toBe(true);
		expect(notice.text).toBe('Disciplina criada');

		// Both the mark and the notice go away on their own.
		await vi.advanceTimersByTimeAsync(NOTICE_MS);
		await waitFor(() => expect(row.classList.contains('highlighted')).toBe(false));
		expect(notice.text).toBe('');
	});

	it('follows the wireframe drawing', async () => {
		// Loading: the heading and the waiting rows the drawing's "Carregando" state asks for.
		const pending = deferred();
		stubFetch(pending.promise);
		const loading = render(Page);
		await waitFor(() => expect(waitingRows()).toBeGreaterThan(0));
		expect(arrangement(document.body)).toEqual(['h1 Disciplinas']);
		pending.resolve(list([]));
		await screen.findByText('1. Crie uma disciplina');

		// Empty: the three steps and the one button, centred, with no search.
		expect(arrangement(document.body)).toEqual([
			'h1 Disciplinas',
			'h2 Comece em três passos',
			'p 1. Crie uma disciplina',
			'p 2. Envie os PDFs da matéria',
			'p 3. Pratique com questões tiradas deles',
			'button-primary + Criar primeira disciplina'
		]);
		loading.unmount();
		vi.unstubAllGlobals();

		// Sucesso: the title row, the search, then one row per subject.
		stubFetch(list([banco, gestao]));
		const ready = render(Page);
		await screen.findByRole('link', { name: banco.name });
		expect(arrangement(document.body)).toEqual([
			'h1 Disciplinas',
			'button-primary + Nova disciplina',
			'field Buscar disciplina',
			`a ${banco.name}`,
			`a ${gestao.name}`
		]);
		ready.unmount();
		vi.unstubAllGlobals();

		// Erro: the message and the way to try again.
		stubFetch(problem(500, 'internal_error'));
		const failed = render(Page);
		await screen.findByRole('alert');
		expect(arrangement(document.body)).toEqual(['h1 Disciplinas', 'button-primary Tentar de novo']);
		failed.unmount();
		vi.unstubAllGlobals();

		// Busca sem resultado: the search stays, with the message and "Limpar busca".
		stubFetch(list([banco]), list([]));
		render(Page);
		await screen.findByRole('link', { name: banco.name });
		await fireEvent.input(search(), { target: { value: 'redes' } });
		await screen.findByText("Nada encontrado para 'redes'");
		expect(arrangement(document.body)).toEqual([
			'h1 Disciplinas',
			'button-primary + Nova disciplina',
			'field Buscar disciplina',
			"p Nada encontrado para 'redes'",
			'button-secondary Limpar busca'
		]);
	});

	// M-01 is drawn in docs/wireframes.md as the title, the "Nome" field, then
	// "Cancelar" and "Salvar" - the same composition whichever screen opens it.
	it('follows the M-01 drawing', async () => {
		stubFetch(list([banco]));
		render(Page);
		await screen.findByRole('link', { name: banco.name });

		const before = modals.length;
		await fireEvent.click(screen.getByRole('button', { name: '+ Nova disciplina' }));
		await waitFor(() => expect(modals.length).toBe(before + 1));

		const dialog = document.querySelector('dialog') as HTMLDialogElement;
		expect(arrangement(dialog)).toEqual([
			'h2 Nova disciplina',
			'field Nome',
			'button-secondary Cancelar',
			'button-primary Salvar'
		]);
	});
});
