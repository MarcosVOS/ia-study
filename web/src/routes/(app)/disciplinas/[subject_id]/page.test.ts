// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { arrangement } from '#lib/testing/arrangement.js';
import { modals, stubDialog } from '#lib/testing/dialog.js';
import { deferred, description, json, problem, stubFetch } from '#lib/testing/http.js';
import { loadPage } from '#lib/navigation.js';
import { notice } from '#lib/notice.svelte.js';
import Page from './+page.svelte';

const subject = { id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01', name: 'Gestão e Qualidade de Software' };

vi.mock('#lib/navigation.js', () => ({ loadPage: vi.fn() }));
vi.mock('$app/state', () => ({ page: { params: { subject_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01' } } }));

stubDialog();

beforeEach(() => history.replaceState({}, '', `/disciplinas/${subject.id}`));
afterEach(() => {
	vi.unstubAllGlobals();
	vi.mocked(loadPage).mockClear();
	notice.clear();
	document.querySelectorAll('dialog').forEach((d) => d.remove());
});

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
		const requests = stubFetch(pending.promise);
		render(Page);

		expect(screen.getByRole('status').textContent).toBe('Carregando…');
		expect(screen.queryByText(subject.name)).toBeNull();
		expect(screen.queryByRole('heading', { level: 1 })).toBeNull();
		expect(requests).toHaveLength(1);
		expect(new URL(requests[0].url).pathname).toBe(`/api/subjects/${subject.id}`);

		pending.resolve(json(200, subject));
		await screen.findByRole('heading', { level: 1, name: subject.name });
		expect(requests).toHaveLength(1);
	});

	it('shows the subject', async () => {
		stubFetch(json(200, subject));
		render(Page);

		await screen.findByRole('heading', { level: 1, name: subject.name });
		const back = screen.getByRole('link', { name: 'Disciplinas' });
		expect(back.getAttribute('href')).toBe('/');

		// The "⋯" menu holds the rename only; "Apagar disciplina" arrives with item 0014.
		const menu = menuButton();
		expect(menu.textContent?.trim()).toBe('⋯');
		expect(menu.getAttribute('aria-expanded')).toBe('false');
		await fireEvent.click(menu);
		expect(menu.getAttribute('aria-expanded')).toBe('true');
		const entries = screen.getByRole('list', { name: 'Ações da disciplina' });
		expect([...entries.querySelectorAll('button')].map((b) => b.textContent?.trim())).toEqual(['Renomear']);

		// The session, "Praticar", PDF and history blocks arrive with later items.
		expect(document.body.textContent).not.toMatch(/Praticar|Nova sessão|PDFs|Histórico|Retomar/);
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
			const requests = stubFetch(first, json(200, subject));
			const { unmount } = render(Page);

			const alert = await screen.findByRole('alert');
			expect(alert.textContent).toBe('Não foi possível carregar');
			expect(screen.queryByRole('heading', { level: 1 })).toBeNull();

			await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
			await screen.findByRole('heading', { level: 1, name: subject.name });
			expect(requests).toHaveLength(2);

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
		stubFetch(json(200, subject));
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
		const requests = stubFetch(json(200, subject), json(200, renamed));
		const first = render(Page);
		await screen.findByRole('heading', { level: 1, name: subject.name });

		await chooseRename();
		await fireEvent.input(screen.getByLabelText('Nome'), { target: { value: renamed.name } });
		await fireEvent.click(screen.getByRole('button', { name: 'Salvar' }));

		await waitFor(() => expect(requests).toHaveLength(2));
		expect(`${requests[1].method} ${new URL(requests[1].url).pathname}`).toBe(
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
			stubFetch(json(200, subject), answer);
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

	it('follows the wireframe drawing', async () => {
		// Carregando: the way back and the waiting title, with no name.
		const pending = deferred();
		stubFetch(pending.promise);
		const loading = render(Page);
		expect(arrangement(document.body)).toEqual(['a Disciplinas', 'p Carregando…']);

		pending.resolve(json(200, subject));
		await screen.findByRole('heading', { level: 1, name: subject.name });

		// Sucesso: "< Disciplinas", the name as the title, the "⋯" menu.
		expect(arrangement(document.body)).toEqual([
			'a Disciplinas',
			`h1 ${subject.name}`,
			'button-ghost ⋯'
		]);
		loading.unmount();
		vi.unstubAllGlobals();

		// Não encontrado.
		stubFetch(problem(404, 'not_found'));
		const missing = render(Page);
		await screen.findByRole('heading', { level: 1, name: 'Não encontrado' });
		expect(arrangement(document.body)).toEqual([
			'a Disciplinas',
			'h1 Não encontrado',
			'p Esta disciplina não existe.'
		]);
		missing.unmount();
		vi.unstubAllGlobals();

		// Erro.
		stubFetch(problem(500, 'internal_error'));
		render(Page);
		await screen.findByRole('alert');
		expect(arrangement(document.body)).toEqual(['a Disciplinas', 'button-primary Tentar de novo']);
	});
});
