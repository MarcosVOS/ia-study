// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { arrangement } from '#lib/testing/arrangement.js';
import { modals, pressEsc, stubDialog } from '#lib/testing/dialog.js';
import { deferred, description, json, problem, stubFetch, user } from '#lib/testing/http.js';
import { loadPage } from '#lib/navigation.js';
import Page from './+page.svelte';

vi.mock('#lib/navigation.js', () => ({ loadPage: vi.fn() }));

stubDialog();

beforeEach(() => history.replaceState({}, '', '/conta'));
afterEach(() => {
	vi.unstubAllGlobals();
	vi.mocked(loadPage).mockClear();
});

const ready = () => screen.findByText(`E-mail: ${user.email}`);
const action = () => screen.getByRole('button', { name: 'Excluir conta de vez' }) as HTMLButtonElement;

// Opens M-08 and requires it to have been opened as a modal, not merely shown.
async function openModal(): Promise<HTMLDialogElement> {
	const before = modals.length;
	await fireEvent.click(screen.getByRole('button', { name: 'Excluir conta' }));
	const dialog = document.querySelector('dialog') as HTMLDialogElement;
	await waitFor(() => expect(dialog.open).toBe(true));
	expect(modals.slice(before), 'opened with showModal').toEqual([dialog]);
	return dialog;
}

describe('T-13 Conta', () => {
	it('shows the loading state', async () => {
		const pending = deferred();
		const requests = stubFetch(pending.promise);
		render(Page);
		expect(screen.getByRole('status').textContent).toBe('Carregando…');
		expect(screen.queryByText(`E-mail: ${user.email}`)).toBeNull();
		expect(requests).toHaveLength(1);
		pending.resolve(json(200, user));
		await ready();
		expect(requests).toHaveLength(1);
	});

	it('retries after a failure', async () => {
		for (const first of [problem(500, 'internal_error'), () => Promise.reject(new TypeError('Failed to fetch'))]) {
			stubFetch(first, json(200, user));
			const { unmount } = render(Page);
			const alert = await screen.findByRole('alert');
			expect(alert.textContent).toBe('Não foi possível carregar. Tente de novo.');
			await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
			await ready();
			unmount();
			vi.unstubAllGlobals();
		}
	});

	it('renders nothing when unauthenticated', async () => {
		stubFetch(problem(401, 'unauthenticated'));
		render(Page);
		await waitFor(() => expect(loadPage).toHaveBeenCalledWith('/entrar?next=%2Fconta'));
		expect(screen.queryByText(`E-mail: ${user.email}`)).toBeNull();
		expect(screen.queryByRole('button', { name: 'Excluir conta' })).toBeNull();
	});

	it('shows the account', async () => {
		stubFetch(json(200, user));
		render(Page);
		await ready();
		expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Conta');
		expect(screen.getByRole('button', { name: 'Sair' })).toBeTruthy();
		expect(screen.getByRole('heading', { name: 'Excluir conta', level: 2 })).toBeTruthy();
		expect(screen.getByText('Apaga todos os seus dados. Não pode ser desfeito.')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Excluir conta' })).toBeTruthy();
	});
});

describe('M-08 Excluir conta', () => {
	it('opens M-08', async () => {
		stubFetch(json(200, user));
		render(Page);
		await ready();
		const dialog = await openModal();

		expect(dialog.querySelector('h2')?.textContent).toBe('Excluir conta');
		expect(screen.getByText('Vão ser apagados: disciplinas, PDFs, questões, sessões, respostas e reportes.')).toBeTruthy();
		expect(screen.getByText('Não pode ser desfeito.')).toBeTruthy();

		const input = screen.getByLabelText('Digite sua senha para confirmar') as HTMLInputElement;
		expect(input.type).toBe('password');
		await fireEvent.click(screen.getByRole('button', { name: 'Mostrar' }));
		expect(input.type).toBe('text');

		// Cancelar before the destructive action, and the focus starts on Cancelar.
		const buttons = [...dialog.querySelectorAll('footer button')].map((b) => b.textContent?.trim());
		expect(buttons).toEqual(['Cancelar', 'Excluir conta de vez']);
		expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Cancelar' }));
	});

	it('keeps the action disabled until a password is typed', async () => {
		stubFetch(json(200, user));
		render(Page);
		await ready();
		await openModal();
		expect(action().disabled).toBe(true);
		await fireEvent.input(screen.getByLabelText('Digite sua senha para confirmar'), { target: { value: 'a' } });
		expect(action().disabled).toBe(false);
	});

	it('disables the action while deleting', async () => {
		stubFetch(json(200, user));
		const requests = stubFetch(json(200, user));
		render(Page);
		await ready();
		await openModal();
		await fireEvent.input(screen.getByLabelText('Digite sua senha para confirmar'), { target: { value: 'senha-certa' } });

		const pending = deferred();
		vi.stubGlobal(
			'fetch',
			vi.fn(async (input: Request) => {
				requests.push(input);
				return pending.promise;
			})
		);
		await fireEvent.click(action());
		await waitFor(() => expect(action().disabled).toBe(true));
		const sent = requests.length;
		await fireEvent.click(action());
		expect(requests).toHaveLength(sent);
		pending.resolve(new Response(null, { status: 204 }));
	});

	it('cancelling changes nothing', async () => {
		stubFetch(json(200, user));
		render(Page);
		await ready();
		const dialog = await openModal();
		const typed = () => screen.getByLabelText('Digite sua senha para confirmar') as HTMLInputElement;

		await fireEvent.input(typed(), { target: { value: 'senha-certa' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));
		await waitFor(() => expect(dialog.open).toBe(false));

		await openModal();
		expect(typed().value).toBe('');
		await fireEvent.input(typed(), { target: { value: 'outra' } });
		pressEsc(dialog);
		await waitFor(() => expect(dialog.open).toBe(false));

		await openModal();
		expect(typed().value).toBe('');
		await ready();
		expect(loadPage).not.toHaveBeenCalled();
	});

	it('shows a wrong password and then deletes', async () => {
		stubFetch(
			json(200, user),
			problem(422, 'validation_failed', [{ field: 'password', code: 'invalid_password' }]),
			new Response(null, { status: 204 })
		);
		render(Page);
		await ready();
		const dialog = await openModal();
		const input = screen.getByLabelText('Digite sua senha para confirmar') as HTMLInputElement;

		await fireEvent.input(input, { target: { value: 'senha-errada' } });
		await fireEvent.click(action());
		await waitFor(() => expect(description(input)).toContain('Senha incorreta.'));
		expect(input.getAttribute('aria-invalid')).toBe('true');
		expect(dialog.open).toBe(true);
		expect(loadPage).not.toHaveBeenCalled();
		await ready();

		await fireEvent.input(input, { target: { value: 'senha-certa' } });
		await fireEvent.click(action());
		await waitFor(() => expect(loadPage).toHaveBeenCalledWith('/entrar'));
	});

	it('shows a failure that is not the password', async () => {
		stubFetch(json(200, user), problem(500, 'internal_error'), () => Promise.reject(new TypeError('Failed to fetch')));
		render(Page);
		await ready();
		const dialog = await openModal();
		const input = screen.getByLabelText('Digite sua senha para confirmar') as HTMLInputElement;

		for (let i = 0; i < 2; i++) {
			await fireEvent.input(input, { target: { value: 'senha-certa' } });
			await fireEvent.click(action());
			const alert = await waitFor(() => {
				const el = dialog.querySelector('[role=alert]');
				expect(el, 'no alert in the dialog').toBeTruthy();
				return el as HTMLElement;
			});
			expect(alert.textContent?.trim()).toBeTruthy();
			expect(description(input)).not.toContain('Senha incorreta.');
			expect(dialog.open).toBe(true);
			expect(loadPage).not.toHaveBeenCalled();
			expect(action().disabled).toBe(false);
		}
	});

	// "Teclado: Enter envia o formulário" (docs/wireframes.md, Convenções de interface).
	// The browser submits implicitly when the field sits in a form with a submit button.
	it('submits with Enter', async () => {
		stubFetch(json(200, user));
		render(Page);
		await ready();
		const dialog = await openModal();
		const input = screen.getByLabelText('Digite sua senha para confirmar') as HTMLInputElement;
		const form = dialog.querySelector('form') as HTMLFormElement;
		expect(input.form).toBe(form);
		expect(form.querySelectorAll('button[type="submit"]')).toHaveLength(1);

		// Pressing Enter cannot be driven here: jsdom does no implicit submission, and a
		// synthetic KeyboardEvent is untrusted. requestSubmit() exercises the same
		// submission path; what it does not settle is the default button's disabled state,
		// which no-argument requestSubmit() ignores and implicit submission honours.
		const requests = stubFetch(new Response(null, { status: 204 }));
		await fireEvent.input(input, { target: { value: 'senha-certa' } });
		form.requestSubmit();
		await waitFor(() => expect(requests).toHaveLength(1));
		expect(new URL(requests[0].url).pathname).toBe('/api/users/me/deletion');
	});

	it('follows the wireframe drawings', async () => {
		stubFetch(json(200, user));
		render(Page);
		await ready();
		// T-13, in the order docs/wireframes.md draws it.
		expect(arrangement(document.querySelector('.account') as HTMLElement)).toEqual([
			'h1 Conta',
			`p E-mail: ${user.email}`,
			'button-secondary Sair',
			'h2 Excluir conta',
			'p Apaga todos os seus dados. Não pode ser desfeito.',
			'button-secondary Excluir conta'
		]);
		const dialog = await openModal();
		expect(arrangement(dialog)).toEqual([
			'h2 Excluir conta',
			'p Vão ser apagados: disciplinas, PDFs, questões, sessões, respostas e reportes.',
			'p Não pode ser desfeito.',
			'field Digite sua senha para confirmar',
			'button-secondary Cancelar',
			'button-secondary Excluir conta de vez'
		]);
	});
});
