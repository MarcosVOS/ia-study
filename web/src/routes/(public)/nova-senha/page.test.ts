// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { goto } from '$app/navigation';
import { deferred, description, json, problem, stubFetch, user } from '#lib/testing/http.js';
import { arrangement } from '#lib/testing/arrangement.js';
import Page from './+page.svelte';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

beforeEach(() => history.replaceState({}, '', '/nova-senha#token=abc'));
afterEach(() => {
	vi.unstubAllGlobals();
	vi.mocked(goto).mockClear();
	vi.restoreAllMocks();
});

const noContent = () => new Response(null, { status: 204 });
const passwordInput = () => screen.getByLabelText('Senha nova') as HTMLInputElement;
const saveButton = () => screen.getByRole('button', { name: 'Salvar e entrar' }) as HTMLButtonElement;

async function save(password: string) {
	await fireEvent.input(passwordInput(), { target: { value: password } });
	await fireEvent.click(saveButton());
}

async function expectInvalidState() {
	await waitFor(() => expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Este link não vale mais'));
	expect(screen.getByText('O link expirou ou já foi usado. Peça outro para criar a senha nova.')).toBeTruthy();
	expect(screen.getByRole('link', { name: 'Pedir outro link' }).getAttribute('href')).toBe('/esqueci-a-senha');
	expect(screen.queryByLabelText('Senha nova')).toBeNull();
}

describe('T-04 Nova senha', () => {
	it('drops the token from the address and verifies it', async () => {
		const answer = deferred();
		const replace = vi.spyOn(history, 'replaceState');
		let addressAtFetch = '';
		const requests = stubFetch(() => {
			addressAtFetch = location.href;
			return answer.promise;
		});
		render(Page);
		await waitFor(() => expect(requests).toHaveLength(1));
		expect(replace).toHaveBeenCalled();
		expect(addressAtFetch).not.toContain('#');
		expect(addressAtFetch).not.toContain('abc');
		expect(location.hash).toBe('');
		expect(new URL(requests[0].url).pathname).toBe('/api/password_resets/verification');
		expect(await requests[0].json()).toEqual({ token: 'abc' });
		expect(screen.getByText('Verificando o link…')).toBeTruthy();
		expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Nova senha');
		answer.resolve(noContent());
		await waitFor(() => expect(screen.queryByText('Verificando o link…')).toBeNull());
	});

	it('shows the invalid link state', async () => {
		stubFetch(problem(404, 'password_reset_invalid'));
		const first = render(Page);
		await expectInvalidState();
		first.unmount();

		history.replaceState({}, '', '/nova-senha');
		const requests = stubFetch();
		render(Page);
		await expectInvalidState();
		expect(requests).toHaveLength(0);
	});

	it('retries after a load failure', async () => {
		const requests = stubFetch(
			json(500, { type: '/errors/internal_error', title: 't', status: 500, code: 'internal_error', request_id: 'x' }),
			() => Promise.reject(new TypeError('Failed to fetch')),
			noContent()
		);
		render(Page);
		const retry = await screen.findByRole('button', { name: 'Tentar de novo' });
		expect(screen.getByRole('alert').textContent).toBe('Não foi possível carregar. Tente de novo.');
		expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Nova senha');
		await fireEvent.click(retry);
		await waitFor(() => expect(requests).toHaveLength(2));
		await screen.findByRole('button', { name: 'Tentar de novo' });
		expect(screen.getByRole('alert').textContent).toBe('Não foi possível carregar. Tente de novo.');
		await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
		await waitFor(() => expect(requests).toHaveLength(3));
		expect(await requests[2].json()).toEqual({ token: 'abc' });
		await screen.findByLabelText('Senha nova');
	});

	it('renders the form', async () => {
		stubFetch(noContent());
		render(Page);
		await screen.findByLabelText('Senha nova');
		expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Nova senha');
		expect(screen.getByText('As outras sessões de login vão terminar.')).toBeTruthy();
		expect(passwordInput().type).toBe('password');
		expect(passwordInput().getAttribute('autocomplete')).toBe('new-password');
		expect(description(passwordInput())).toContain('pelo menos 8 caracteres');
		await fireEvent.click(screen.getByRole('button', { name: 'Mostrar' }));
		expect(passwordInput().type).toBe('text');
		expect(saveButton()).toBeTruthy();
	});

	it('goes to T-05 when saved', async () => {
		const requests = stubFetch(noContent(), json(201, user));
		render(Page);
		await screen.findByLabelText('Senha nova');
		await save('nova-senha');
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
		expect(new URL(requests[1].url).pathname).toBe('/api/password_resets/redemption');
		expect(await requests[1].json()).toEqual({ token: 'abc', password: 'nova-senha' });
	});

	it('shows the field error', async () => {
		const cases: [string, string][] = [
			['too_short', 'A senha precisa ter pelo menos 8 caracteres.'],
			['too_long', 'A senha pode ter até 128 caracteres.'],
			['required', 'Preencha este campo.']
		];
		for (const [code, want] of cases) {
			stubFetch(noContent(), problem(422, 'validation_failed', [{ field: 'password', code }]));
			const { unmount } = render(Page);
			await screen.findByLabelText('Senha nova');
			await save('x');
			await waitFor(() => expect(description(passwordInput())).toContain(want));
			expect(passwordInput().getAttribute('aria-invalid')).toBe('true');
			unmount();
			history.replaceState({}, '', '/nova-senha#token=abc');
		}
	});

	it('shows the invalid link state after saving', async () => {
		stubFetch(noContent(), problem(404, 'password_reset_invalid'));
		render(Page);
		await screen.findByLabelText('Senha nova');
		await save('nova-senha');
		await expectInvalidState();
		expect(goto).not.toHaveBeenCalled();
	});

	it('disables the button while pending', async () => {
		const answer = deferred();
		stubFetch(noContent(), answer.promise);
		render(Page);
		await screen.findByLabelText('Senha nova');
		expect(saveButton().disabled).toBe(false);
		await save('nova-senha');
		expect(saveButton().disabled).toBe(true);
		answer.resolve(problem(422, 'validation_failed', [{ field: 'password', code: 'too_short' }]));
		await waitFor(() => expect(saveButton().disabled).toBe(false));
	});

	it('follows the Figma frames', async () => {
		stubFetch(noContent());
		const form = render(Page);
		await screen.findByLabelText('Senha nova');
		// Frame 8:335.
		expect(arrangement(form.container)).toEqual([
			'h1 Nova senha',
			'p As outras sessões de login vão terminar.',
			'field Senha nova',
			'button-primary Salvar e entrar'
		]);
		expect(form.container.querySelector('.field .field-helper')?.textContent).toBe('pelo menos 8 caracteres');
		form.unmount();

		stubFetch(problem(404, 'password_reset_invalid'));
		const invalid = render(Page);
		await expectInvalidState();
		// Frame 8:377.
		expect(arrangement(invalid.container)).toEqual([
			'h1 Este link não vale mais',
			'p O link expirou ou já foi usado. Peça outro para criar a senha nova.',
			'button-primary Pedir outro link'
		]);
	});
});
