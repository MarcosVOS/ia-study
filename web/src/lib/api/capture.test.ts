import { describe, expect, it } from 'vitest';
import type { ClientError } from './client';
import { installCapture } from './capture';

type Target = Parameters<typeof installCapture>[0];

class FakeWindow {
	listeners: Record<string, ((e: never) => void)[]> = {};
	// A recovery link (US-04) carries its token in the query string.
	location = {
		origin: 'http://localhost:5173',
		pathname: '/redefinir-senha',
		search: '?token=secret-token',
		hash: '#step-2',
		href: 'http://localhost:5173/redefinir-senha?token=secret-token#step-2'
	};
	addEventListener(type: string, fn: (e: never) => void) {
		(this.listeners[type] ??= []).push(fn);
	}
	emit(type: string, e: unknown) {
		for (const fn of this.listeners[type] ?? []) fn(e as never);
	}
}

const flush = () => new Promise((r) => setTimeout(r, 0));

describe('capture', () => {
	it('reports unhandled errors and rejections', async () => {
		const win = new FakeWindow();
		const sent: ClientError[] = [];
		installCapture(win as unknown as Target, async (b) => void sent.push(b), () => 'feedfacefeedfacefeedfacefeedface');
		const err = new Error('boom');
		win.emit('error', { message: 'Uncaught Error: boom', error: err });
		win.emit('unhandledrejection', { reason: new Error('rejected') });
		await flush();
		expect(sent).toHaveLength(2);
		expect(sent[0]).toEqual({
			message: 'Uncaught Error: boom',
			stack: err.stack,
			url: 'http://localhost:5173/redefinir-senha',
			request_id: 'feedfacefeedfacefeedfacefeedface'
		});
		expect(sent[1].message).toBe('rejected');
		expect(sent[1].url).toBe('http://localhost:5173/redefinir-senha');
		for (const s of sent) {
			expect(s.url).not.toMatch(/[?#]/);
			expect(JSON.stringify(s)).not.toContain('secret-token');
			expect(JSON.stringify(s)).not.toContain('step-2');
		}
	});

	it('never reports its own failure and stops at 10', async () => {
		const win = new FakeWindow();
		let calls = 0;
		const send = async () => {
			calls++;
			throw new TypeError('Failed to fetch');
		};
		const unhandled: unknown[] = [];
		const onUnhandled = (r: unknown) => unhandled.push(r);
		process.on('unhandledRejection', onUnhandled);
		installCapture(win as unknown as Target, send, () => undefined);
		win.emit('error', { message: 'first', error: new Error('first') });
		await flush();
		await flush();
		expect(calls).toBe(1);
		expect(unhandled).toHaveLength(0);
		for (let i = 2; i <= 11; i++) win.emit('error', { message: `e${i}`, error: new Error(`e${i}`) });
		await flush();
		expect(calls).toBe(10);
		process.off('unhandledRejection', onUnhandled);
	});
});
