// @vitest-environment jsdom
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { loadPage } from '../navigation';
import { createApiClient, reportClientError } from './client';

vi.mock('../navigation', () => ({ loadPage: vi.fn() }));

function problem(status: number, code: string): Response {
	return new Response(JSON.stringify({ type: `/errors/${code}`, title: 't', status, code, request_id: 'x' }), {
		status,
		headers: { 'Content-Type': 'application/problem+json' }
	});
}

describe('client', () => {
	it('posts client errors through the generated client', async () => {
		const calls: Request[] = [];
		const fetchStub = async (input: Request) => {
			calls.push(input);
			return new Response(null, {
				status: 204,
				headers: { 'X-Request-Id': 'abcdefabcdefabcdefabcdefabcdefab' }
			});
		};
		const client = createApiClient({ baseUrl: 'http://localhost/api', fetch: fetchStub });
		await reportClientError({ message: 'boom', url: 'http://localhost/x' }, client.api);
		expect(calls).toHaveLength(1);
		expect(calls[0].method).toBe('POST');
		expect(new URL(calls[0].url).pathname).toBe('/api/client_errors');
		expect(await calls[0].json()).toEqual({ message: 'boom', url: 'http://localhost/x' });
		expect(client.lastRequestId()).toBe('abcdefabcdefabcdefabcdefabcdefab');
	});

	beforeEach(() => vi.mocked(loadPage).mockClear());

	it('redirects to login on unauthenticated', async () => {
		const answer = { response: problem(401, 'unauthenticated') };
		const client = createApiClient({ fetch: async () => answer.response.clone() });

		history.replaceState({}, '', '/disciplinas/1?x=2');
		await client.api.GET('/users/me');
		expect(loadPage).toHaveBeenCalledExactlyOnceWith('/entrar?next=%2Fdisciplinas%2F1%3Fx%3D2');

		// Not from the public screens, where a 401 is the form's own answer.
		for (const path of ['/entrar', '/criar-conta']) {
			vi.mocked(loadPage).mockClear();
			history.replaceState({}, '', path);
			await client.api.GET('/users/me');
			expect(loadPage, path).not.toHaveBeenCalled();
		}

		// Not for a 401 that is not about the session.
		vi.mocked(loadPage).mockClear();
		history.replaceState({}, '', '/disciplinas');
		answer.response = problem(401, 'invalid_credentials');
		await client.api.POST('/sessions', { body: { email: 'a@x.com', password: 'x' } });
		expect(loadPage).not.toHaveBeenCalled();
	});
});

