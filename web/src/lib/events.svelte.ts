// The channel of the states that change in the background (ADR-0018): one connection per
// open tab, opened by the layout of the screens with login, which every screen after the
// login shares. An event is a notice and never the source of truth - a screen that hears
// one reads the state from the route it already uses, and reads it again on every
// connection, so an event lost while the channel was down leaves no screen wrong.
import type { Document } from './api/client';

/** What a `document.updated` event carries (docs/api-map.md#canal-de-eventos). */
export interface DocumentUpdated {
	id: string;
	subject_id: string;
	status: Document['status'];
}

type Unsubscribe = () => void;

let source: EventSource | undefined;
let connected = $state(false);
// eslint-disable-next-line svelte/prefer-svelte-reactivity -- a registry of listeners, not state anything renders
const onDocument = new Set<(event: DocumentUpdated) => void>();
// eslint-disable-next-line svelte/prefer-svelte-reactivity -- same: only `connected` is read by a screen
const onOpen = new Set<() => void>();

export const channel = {
	/** Whether the channel is carrying events right now. */
	get connected() {
		return connected;
	},

	/**
	 * Opens the channel, or leaves the open one alone: the browser reconnects on its
	 * own after a drop, on the same EventSource, and a second one would double every
	 * event.
	 */
	open() {
		if (source || typeof EventSource === 'undefined') return;
		source = new EventSource('/api/events');
		source.addEventListener('open', () => {
			connected = true;
			for (const listener of onOpen) listener();
		});
		// The browser is already on its way back (the stream's `retry`), so the channel
		// only records that it is down: what repairs the screen is the next open.
		source.addEventListener('error', () => (connected = false));
		source.addEventListener('document.updated', (event) => {
			const data = read(event);
			if (!data) return;
			for (const listener of onDocument) listener(data);
		});
	},

	/** Closes the channel. The screen tests and nothing else need this. */
	close() {
		source?.close();
		source = undefined;
		connected = false;
		onDocument.clear();
		onOpen.clear();
	},

	/** Calls listener for every `document.updated`, until the returned function runs. */
	document(listener: (event: DocumentUpdated) => void): Unsubscribe {
		onDocument.add(listener);
		return () => {
			onDocument.delete(listener);
		};
	},

	/** Calls listener on every connection, the first one and each reconnection. */
	opened(listener: () => void): Unsubscribe {
		onOpen.add(listener);
		return () => {
			onOpen.delete(listener);
		};
	}
};

/** The event's data, or nothing when it is not the JSON this channel carries. */
function read(event: Event): DocumentUpdated | undefined {
	const data = (event as MessageEvent<string>).data;
	try {
		return JSON.parse(data) as DocumentUpdated;
	} catch {
		return undefined;
	}
}
