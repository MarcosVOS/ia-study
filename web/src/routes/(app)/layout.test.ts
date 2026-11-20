// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { goto } from '$app/navigation';
import { loadPage } from '#lib/navigation.js';
import { sources, stubEventSource } from '#lib/testing/events.js';
import { json, problem, stubFetch, user } from '#lib/testing/http.js';
import { notice } from '#lib/notice.svelte.js';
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
	notice.clear();
});

stubEventSource();

describe('logged-in layout', () => {
	// The channel belongs to the student and not to one screen (ADR-0018): the layout is
	// what opens it, so every screen after the login shares the one connection.
	it('the layout opens the events channel', async () => {
		stubFetch(json(200, user));
		renderLayout();

		await screen.findByText('child screen');
		await waitFor(() => expect(sources).toHaveLength(1));
		expect(sources[0].url).toBe('/api/events');
	});

	it('the layout opens no channel without a student', async () => {
		stubFetch(problem(401, 'unauthenticated'));
		renderLayout();

		await waitFor(() => expect(loadPage).toHaveBeenCalled());
		expect(sources).toHaveLength(0);
	});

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

	// The success notice of docs/wireframes.md lives here, once, for every screen that
	// creates, renames, deletes or reports (item 0009 door 6).
	it('carries one polite notice region', async () => {
		stubFetch(json(200, user));
		renderLayout();
		await waitFor(() => expect(screen.getByText('child screen')).toBeTruthy());

		// There before any action, and empty: a region inserted with its text is not announced.
		const regions = screen.getAllByRole('status');
		expect(regions).toHaveLength(1);
		expect(regions[0].getAttribute('aria-live')).toBe('polite');
		expect(regions[0].textContent?.trim()).toBe('');

		const focused = document.activeElement;
		notice.show('Disciplina criada');
		await waitFor(() => expect(screen.getByRole('status').textContent?.trim()).toBe('Disciplina criada'));
		// Polite, so it waits for a pause, and it never takes the focus away.
		expect(screen.getAllByRole('status')).toHaveLength(1);
		expect(document.activeElement).toBe(focused);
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
