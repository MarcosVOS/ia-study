// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { deferred, description, problem, stubFetch } from '#lib/testing/http.js';
import { arrangement } from '#lib/testing/arrangement.js';
import chevronLeft from '#lib/assets/icons/chevron-left.svg';
import Page from './+page.svelte';

beforeEach(() => history.replaceState({}, '', '/esqueci-a-senha'));
afterEach(() => vi.unstubAllGlobals());

const emailInput = () => screen.getByLabelText('E-mail') as HTMLInputElement;
const sendButton = () => screen.getByRole('button', { name: 'Enviar link' }) as HTMLButtonElement;
const accepted = () => new Response(null, { status: 202 });

async function ask(email: string) {
	await fireEvent.input(emailInput(), { target: { value: email } });
	await fireEvent.click(sendButton());
}

const sentText =
	'Se aluno@exemplo.com estiver cadastrado, enviamos um link. Ele vale por 1 hora e só pode ser usado uma vez.';

describe('T-03 Recuperar senha', () => {
	it('renders the form', () => {
		render(Page);
		expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Recuperar senha');
		expect(screen.getByText('Enviamos um link para criar uma senha nova.')).toBeTruthy();
		expect(document.activeElement).toBe(emailInput());
		expect(sendButton()).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Voltar ao login' }).getAttribute('href')).toBe('/entrar');
	});

	it('shows the sent view', async () => {
		const requests = stubFetch(accepted());
		render(Page);
		await ask('aluno@exemplo.com');
		await waitFor(() => expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Confira seu e-mail'));
		expect(screen.getByText(sentText)).toBeTruthy();
		expect(screen.getByText('Não chegou? Veja a caixa de spam ou')).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Enviar de novo' })).toBeTruthy();
		expect(screen.getByRole('link', { name: 'Voltar ao login' }).getAttribute('href')).toBe('/entrar');
		expect(screen.queryByLabelText('E-mail')).toBeNull();
		expect(new URL(requests[0].url).pathname).toBe('/api/password_resets');
		expect(await requests[0].json()).toEqual({ email: 'aluno@exemplo.com' });
	});

	it('sends again', async () => {
		const requests = stubFetch(accepted(), accepted());
		render(Page);
		await ask('aluno@exemplo.com');
		const again = await screen.findByRole('button', { name: 'Enviar de novo' });
		await fireEvent.click(again);
		await waitFor(() => expect(requests).toHaveLength(2));
		expect(new URL(requests[1].url).pathname).toBe('/api/password_resets');
		expect(await requests[1].json()).toEqual({ email: 'aluno@exemplo.com' });
		await waitFor(() => expect((screen.getByRole('button', { name: 'Enviar de novo' }) as HTMLButtonElement).disabled).toBe(false));
		expect(screen.getByRole('heading', { level: 1 }).textContent).toBe('Confira seu e-mail');
	});

	it('shows the field error', async () => {
		const cases: [string, string][] = [
			['invalid_format', 'Informe um e-mail válido.'],
			['too_long', 'Informe um e-mail válido.'],
			['required', 'Preencha este campo.']
		];
		for (const [code, want] of cases) {
			stubFetch(problem(422, 'validation_failed', [{ field: 'email', code }]));
			const { unmount } = render(Page);
			await ask('a@b');
			await waitFor(() => expect(description(emailInput())).toBe(want));
			expect(emailInput().getAttribute('aria-invalid')).toBe('true');
			unmount();
		}
	});

	it('disables the button while pending', async () => {
		const answer = deferred();
		stubFetch(answer.promise);
		render(Page);
		expect(sendButton().disabled).toBe(false);
		await ask('aluno@exemplo.com');
		expect(sendButton().disabled).toBe(true);
		answer.resolve(problem(422, 'validation_failed', [{ field: 'email', code: 'invalid_format' }]));
		await waitFor(() => expect(sendButton().disabled).toBe(false));
	});

	it('follows the Figma frames', async () => {
		stubFetch(accepted());
		const { container } = render(Page);
		const backHasChevron = () =>
			screen.getByRole('link', { name: 'Voltar ao login' }).querySelector('img')?.getAttribute('src') === chevronLeft;
		// Frame 8:283.
		expect(arrangement(container)).toEqual([
			'h1 Recuperar senha',
			'p Enviamos um link para criar uma senha nova.',
			'field E-mail',
			'button-primary Enviar link',
			'a Voltar ao login [icon]'
		]);
		expect(backHasChevron()).toBe(true);
		await ask('aluno@exemplo.com');
		await screen.findByText('Confira seu e-mail');
		// Frame 31:1240: Title, then Reenviar (the hint above a Secondary button), then Back.
		expect(arrangement(container)).toEqual([
			'h1 Confira seu e-mail',
			`p ${sentText}`,
			'p Não chegou? Veja a caixa de spam ou',
			'button-secondary Enviar de novo',
			'a Voltar ao login [icon]'
		]);
		const again = screen.getByRole('button', { name: 'Enviar de novo' });
		expect(again.parentElement).toBe(screen.getByText('Não chegou? Veja a caixa de spam ou').parentElement);
		expect(backHasChevron()).toBe(true);
	});
});
