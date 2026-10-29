// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { goto } from '$app/navigation';
import { loadPage } from '#lib/navigation.js';
import { json, problem, stubFetch, user } from '#lib/testing/http.js';
import Layout from './+layout.svelte';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('#lib/navigation.js', () => ({ loadPage: vi.fn() }));

const children = createRawSnippet(() => ({ render: () => '<p>child screen</p>' }));
const renderLayout = () => render(Layout, { props: { children } as never });

beforeEach(() => history.replaceState({}, '', '/disciplinas/1?x=2'));
afterEach(() => {
	vi.unstubAllGlobals();
	vi.mocked(loadPage).mockClear();
	vi.mocked(goto).mockClear();
});

describe('logged-in layout', () => {
	it('sends to login when unauthenticated', async () => {
		stubFetch(problem(401, 'unauthenticated'));
		renderLayout();
		await waitFor(() => expect(loadPage).toHaveBeenCalledWith('/entrar?next=%2Fdisciplinas%2F1%3Fx%3D2'));
		expect(screen.queryByText('child screen')).toBeNull();
		expect(screen.queryByRole('button', { name: 'Sair' })).toBeNull();
	});

	it('retries after a load failure', async () => {
		const requests = stubFetch(
			problem(500, 'internal_error'),
			() => Promise.reject(new TypeError('Failed to fetch')),
			json(200, user)
		);
		renderLayout();
		await waitFor(() => expect(screen.getByRole('alert').textContent).toBe('Não foi possível carregar. Tente de novo.'));
		expect(screen.queryByText('child screen')).toBeNull();

		await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
		await waitFor(() => expect(requests).toHaveLength(2));
		await waitFor(() => expect(screen.getByRole('alert').textContent).toBe('Não foi possível carregar. Tente de novo.'));

		await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
		await waitFor(() => expect(screen.getByText('child screen')).toBeTruthy());
		expect(requests.map((r) => `${r.method} ${new URL(r.url).pathname}`)).toEqual([
			'GET /api/users/me',
			'GET /api/users/me',
			'GET /api/users/me'
		]);
	});

	it('shows the header', async () => {
		stubFetch(json(200, user));
		renderLayout();
		await waitFor(() => expect(screen.getByText('child screen')).toBeTruthy());
		expect(screen.getByRole('link', { name: 'IA Study' }).getAttribute('href')).toBe('/');
		expect(screen.getByRole('button', { name: 'Sair' })).toBeTruthy();
	});

	it('offers Conta before Sair', async () => {
		stubFetch(json(200, user));
		renderLayout();
		await waitFor(() => expect(screen.getByText('child screen')).toBeTruthy());
		const conta = screen.getByRole('link', { name: 'Conta' });
		expect(conta.getAttribute('href')).toBe('/conta');
		const actions = [...(conta.closest('nav') as HTMLElement).children].map((el) => el.textContent?.trim());
		expect(actions).toEqual(['Conta', 'Sair']);
	});

	it('logs out with a full page load', async () => {
		const requests = stubFetch(json(200, user), new Response(null, { status: 204 }));
		renderLayout();
		await waitFor(() => expect(screen.getByRole('button', { name: 'Sair' })).toBeTruthy());
		await fireEvent.click(screen.getByRole('button', { name: 'Sair' }));
		await waitFor(() => expect(loadPage).toHaveBeenCalledExactlyOnceWith('/entrar'));
		expect(`${requests[1].method} ${new URL(requests[1].url).pathname}`).toBe('DELETE /api/sessions/current');
		expect(goto).not.toHaveBeenCalled();
	});
});
