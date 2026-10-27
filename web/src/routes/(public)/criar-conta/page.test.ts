// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { goto } from '$app/navigation';
import { deferred, description, json, problem, stubFetch, user } from '#lib/testing/http.js';
import Page from './+page.svelte';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

afterEach(() => {
	vi.unstubAllGlobals();
	vi.mocked(goto).mockClear();
});

const emailInput = () => screen.getByLabelText('E-mail') as HTMLInputElement;
const passwordInput = () => screen.getByLabelText('Senha') as HTMLInputElement;
const submitButton = () => screen.getByRole('button', { name: 'Criar conta' }) as HTMLButtonElement;

async function submit(email: string, password: string) {
	await fireEvent.input(emailInput(), { target: { value: email } });
	await fireEvent.input(passwordInput(), { target: { value: password } });
	await fireEvent.click(submitButton());
}

describe('T-01 Criar conta', () => {
	it('renders the form', () => {
		render(Page);
		expect(screen.getByRole('heading', { name: 'Criar conta' })).toBeTruthy();
		expect(emailInput().type).toBe('email');
		expect(passwordInput().type).toBe('password');
		expect(screen.getByText('pelo menos 8 caracteres')).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Entrar' }).getAttribute('href')).toBe('/entrar');
	});

	it('goes to T-05 when created', async () => {
		const requests = stubFetch(json(201, user));
		render(Page);
		await submit('ana@x.com', '12345678');
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
		expect(requests[0].method).toBe('POST');
		expect(new URL(requests[0].url).pathname).toBe('/api/users');
		expect(await requests[0].json()).toEqual({ email: 'ana@x.com', password: '12345678' });
	});

	it('shows each field error under its field', async () => {
		stubFetch(
			problem(422, 'validation_failed', [
				{ field: 'email', code: 'invalid_format' },
				{ field: 'password', code: 'too_short' }
			]),
			problem(422, 'validation_failed', [
				{ field: 'email', code: 'required' },
				{ field: 'password', code: 'too_long' }
			]),
			problem(422, 'validation_failed', [
				{ field: 'email', code: 'too_long' },
				{ field: 'password', code: 'required' }
			])
		);
		render(Page);
		await submit('ana', '1234567');
		await waitFor(() => expect(description(emailInput())).toContain('Informe um e-mail válido.'));
		expect(description(passwordInput())).toContain('A senha precisa ter pelo menos 8 caracteres.');
		expect(description(emailInput())).not.toContain('senha');

		await submit('', 'x'.repeat(129));
		await waitFor(() => expect(description(emailInput())).toContain('Preencha este campo.'));
		expect(description(passwordInput())).toContain('A senha pode ter até 128 caracteres.');

		await submit(`${'a'.repeat(250)}@x.com`, '');
		await waitFor(() => expect(description(passwordInput())).toContain('Preencha este campo.'));
		expect(description(emailInput())).toContain('Informe um e-mail válido.');
		expect(goto).not.toHaveBeenCalled();
	});

	it('offers password recovery when the email is taken', async () => {
		stubFetch(problem(409, 'email_taken'));
		render(Page);
		await submit('ana@x.com', '12345678');
		await waitFor(() => expect(screen.getByText(/Este e-mail já está em uso\./)).toBeTruthy());
		expect(screen.getByRole('link', { name: 'Recuperar senha' }).getAttribute('href')).toBe('/esqueci-a-senha');
	});

	it('disables the button while pending', async () => {
		const answer = deferred();
		stubFetch(answer.promise);
		render(Page);
		expect(submitButton().disabled).toBe(false);
		await submit('ana@x.com', '12345678');
		expect(submitButton().disabled).toBe(true);
		answer.resolve(problem(409, 'email_taken'));
		await waitFor(() => expect(submitButton().disabled).toBe(false));
	});

	it('keeps the fields after an error', async () => {
		stubFetch(problem(409, 'email_taken'));
		render(Page);
		await submit('ana@x.com', '12345678');
		await waitFor(() => expect(screen.getByText(/Este e-mail já está em uso\./)).toBeTruthy());
		expect(emailInput().value).toBe('ana@x.com');
		expect(passwordInput().value).toBe('12345678');
	});
});
