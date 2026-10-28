// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { goto } from '$app/navigation';
import { deferred, json, problem, stubFetch, user } from '#lib/testing/http.js';
import Page from './+page.svelte';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

beforeEach(() => history.replaceState({}, '', '/entrar'));
afterEach(() => {
	vi.unstubAllGlobals();
	vi.mocked(goto).mockClear();
});

const emailInput = () => screen.getByLabelText('E-mail') as HTMLInputElement;
const passwordInput = () => screen.getByLabelText('Senha') as HTMLInputElement;
const submitButton = () => screen.getByRole('button', { name: 'Entrar' }) as HTMLButtonElement;

async function submit(email: string, password: string) {
	await fireEvent.input(emailInput(), { target: { value: email } });
	await fireEvent.input(passwordInput(), { target: { value: password } });
	await fireEvent.click(submitButton());
}

describe('T-02 Login', () => {
	it('disables the button while pending', async () => {
		const answer = deferred();
		stubFetch(answer.promise);
		render(Page);
		expect(submitButton().disabled).toBe(false);
		await submit('ana@x.com', '12345678');
		expect(submitButton().disabled).toBe(true);
		answer.resolve(problem(401, 'invalid_credentials'));
		await waitFor(() => expect(submitButton().disabled).toBe(false));
	});

	it('shows invalid credentials', async () => {
		const requests = stubFetch(problem(401, 'invalid_credentials'));
		render(Page);
		await submit('ana@x.com', 'wrong-pass');
		await waitFor(() => expect(screen.getByRole('alert').textContent).toBe('E-mail ou senha inválidos.'));
		expect(new URL(requests[0].url).pathname).toBe('/api/sessions');
		expect(goto).not.toHaveBeenCalled();
	});

	it('shows too many attempts', async () => {
		stubFetch(problem(429, 'too_many_attempts'));
		render(Page);
		await submit('ana@x.com', '12345678');
		await waitFor(() =>
			expect(screen.getByRole('alert').textContent).toBe('Muitas tentativas. Tente de novo em 15 minutos.')
		);
	});

	it('keeps the email and clears the password after an error', async () => {
		stubFetch(
			problem(401, 'invalid_credentials'),
			problem(429, 'too_many_attempts'),
			problem(422, 'validation_failed', [{ field: 'password', code: 'required' }])
		);
		render(Page);
		for (const password of ['wrong-pass', '12345678', 'x']) {
			await submit('ana@x.com', password);
			await waitFor(() => expect(passwordInput().value).toBe(''));
			expect(emailInput().value).toBe('ana@x.com');
		}
	});

	it('goes to next after login', async () => {
		const cases: [string, string][] = [
			['/entrar?next=%2Fdisciplinas%2F1%3Fx%3D2', '/disciplinas/1?x=2'],
			['/entrar', '/'],
			['/entrar?next=%2F%2Fevil.com', '/'],
			['/entrar?next=https%3A%2F%2Fevil.com', '/']
		];
		for (const [url, want] of cases) {
			history.replaceState({}, '', url);
			stubFetch(json(201, user));
			const { unmount } = render(Page);
			await submit('ana@x.com', '12345678');
			await waitFor(() => expect(goto).toHaveBeenCalledWith(want));
			vi.mocked(goto).mockClear();
			unmount();
		}
	});

	it('links to password recovery', () => {
		render(Page);
		expect(screen.getByRole('link', { name: 'Esqueci a senha' }).getAttribute('href')).toBe('/esqueci-a-senha');
		// The route renders T-03 rather than the not-found page (item 0007).
		expect(Object.keys(import.meta.glob('../esqueci-a-senha/+page.svelte'))).toHaveLength(1);
	});
});
