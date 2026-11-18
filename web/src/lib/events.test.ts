// @vitest-environment jsdom
import { describe, expect, it, vi } from 'vitest';
import { channel } from '#lib/events.svelte.js';
import { sources, stubEventSource } from '#lib/testing/events.js';

stubEventSource();

describe('the channel store', () => {
	it('opens one connection for the tab', () => {
		channel.open();
		channel.open();

		expect(sources).toHaveLength(1);
		expect(sources[0].url).toBe('/api/events');
		expect(channel.connected).toBe(false);
	});

	it('the channel store reports a reconnection', () => {
		const opened = vi.fn();
		channel.opened(opened);
		channel.open();
		const source = sources[0];

		source.connect();
		expect(opened).toHaveBeenCalledTimes(1);
		expect(channel.connected).toBe(true);

		// The connection drops: the browser is already coming back on its own, so the
		// store only records that the channel is down.
		source.drop();
		expect(channel.connected).toBe(false);
		expect(source.closed).toBe(false);

		source.connect();
		expect(opened).toHaveBeenCalledTimes(2);
		expect(channel.connected).toBe(true);
		// One EventSource and not two: a second would double every event.
		expect(sources).toHaveLength(1);
	});

	it('hands each document.updated to its listeners', () => {
		const first = vi.fn();
		const second = vi.fn();
		const stop = channel.document(first);
		channel.document(second);
		channel.open();
		const source = sources[0];

		const event = { id: 'a', subject_id: 'b', status: 'ready' };
		source.send('document.updated', event);
		expect(first).toHaveBeenCalledWith(event);
		expect(second).toHaveBeenCalledWith(event);

		stop();
		source.send('document.updated', event);
		expect(first).toHaveBeenCalledTimes(1);
		expect(second).toHaveBeenCalledTimes(2);
	});

	it('drops an event whose data it cannot read', () => {
		const listener = vi.fn();
		channel.document(listener);
		channel.open();

		sources[0].sendRaw('document.updated', 'not json');
		expect(listener).not.toHaveBeenCalled();

		// And the next event still arrives.
		sources[0].send('document.updated', { id: 'a', subject_id: 'b', status: 'ready' });
		expect(listener).toHaveBeenCalledTimes(1);
	});
});
