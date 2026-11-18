// jsdom 30 ships no EventSource, so the tests of the channel of ADR-0018 drive one the
// way the browser would: the test says when it connects, what it carries and when it
// drops. What a stub cannot stand in for - the real connection, and the browser's own
// reconnection - is covered by the DEV proofs in a real browser.
import { afterEach, beforeEach, vi } from 'vitest';
import { channel } from '#lib/events.svelte.js';

type Listener = (event: Event) => void;

export class StubEventSource {
	/** The sources opened since the last reset, in order. */
	static opened: StubEventSource[] = [];

	private listeners = new Map<string, Set<Listener>>();
	closed = false;

	constructor(readonly url: string) {
		StubEventSource.opened.push(this);
	}

	addEventListener(name: string, listener: Listener): void {
		const set = this.listeners.get(name) ?? new Set<Listener>();
		set.add(listener);
		this.listeners.set(name, set);
	}

	removeEventListener(name: string, listener: Listener): void {
		this.listeners.get(name)?.delete(listener);
	}

	close(): void {
		this.closed = true;
	}

	/** The connection being made, which the browser reports on every reconnection. */
	connect(): void {
		this.emit('open', new Event('open'));
	}

	/** The connection dropping; the browser comes back on its own (the `retry`). */
	drop(): void {
		this.emit('error', new Event('error'));
	}

	/** One event frame of the stream. */
	send(name: string, data: unknown): void {
		this.sendRaw(name, JSON.stringify(data));
	}

	/** One event frame whose data is written as it is, to test what cannot be read. */
	sendRaw(name: string, data: string): void {
		this.emit(name, new MessageEvent(name, { data }));
	}

	private emit(name: string, event: Event): void {
		for (const listener of [...(this.listeners.get(name) ?? [])]) listener(event);
	}
}

/** The sources opened since the last reset. */
export const sources = StubEventSource.opened;

/** Installs an EventSource the test drives, for this test file. */
export function stubEventSource(): void {
	beforeEach(() => {
		sources.length = 0;
		vi.stubGlobal('EventSource', StubEventSource);
	});

	// The channel is one per tab, so it is module state: a test that left it open would
	// hand its connection to the next one.
	afterEach(() => channel.close());
}

/** Opens the channel as the (app) layout does, without connecting it yet. */
export function openChannel(): StubEventSource {
	channel.open();
	return sources[sources.length - 1];
}

/** Opens the channel as the (app) layout does, and connects it. */
export function connectChannel(): StubEventSource {
	const source = openChannel();
	source.connect();
	return source;
}
