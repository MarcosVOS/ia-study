// Helpers for screen tests: API answers and a stubbed fetch that records requests.
import { vi } from 'vitest';

export function json(status: number, body: unknown): Response {
	return new Response(JSON.stringify(body), {
		status,
		headers: { 'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json' }
	});
}

export function problem(status: number, code: string, errors?: { field: string; code: string }[]): Response {
	return json(status, { type: `/errors/${code}`, title: 't', status, code, request_id: 'x', errors });
}

export const user = { id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c11', email: 'ana@x.com' };

/** Stubs the global fetch with answers in order; a function answer is called (e.g. to throw). */
export function stubFetch(...answers: (Response | Promise<Response> | (() => Promise<Response>))[]): Request[] {
	const requests: Request[] = [];
	vi.stubGlobal(
		'fetch',
		vi.fn(async (input: Request) => {
			requests.push(input);
			const next = answers.shift();
			if (next === undefined) throw new Error(`unexpected request ${input.method} ${input.url}`);
			return typeof next === 'function' ? next() : next;
		})
	);
	return requests;
}

/** A response the test resolves later, to observe the pending state. */
export function deferred(): { promise: Promise<Response>; resolve: (r: Response) => void } {
	let resolve!: (r: Response) => void;
	const promise = new Promise<Response>((r) => (resolve = r));
	return { promise, resolve };
}

/** The text of the elements an input's aria-describedby points to. */
export function description(input: HTMLElement): string {
	return (input.getAttribute('aria-describedby') ?? '')
		.split(' ')
		.filter(Boolean)
		.map((id) => document.getElementById(id)?.textContent ?? '')
		.join(' ');
}
