import { describe, expect, it } from 'vitest';
import { createApiClient, reportClientError } from './client';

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
});
