// The channel of the states that change in the background (ADR-0018): one connection per
// open tab, opened by the layout of the screens with login, which every screen after the
// login shares. An event is a notice and never the source of truth - a screen that hears
// one reads the state from the route it already uses, and reads it again on every
// connection, so an event lost while the channel was down leaves no screen wrong.
import type { Document } from './api/client';

/** What a `quiz_preparation.updated` event carries (docs/api-map.md#canal-de-eventos). */
export interface QuizPreparationUpdated {
	subject_id: string;
}

/** What a `document.updated` event carries (docs/api-map.md#canal-de-eventos). */
export interface DocumentUpdated {
	id: string;
	subject_id: string;
	status: Document['status'];
}

type Unsubscribe = () => void;

/**
 * How long the channel waits before opening a connection the browser gave up on. The
 * same 3 s the stream asks for in its `retry`, which is what the browser uses when it
 * comes back on its own.
 */
export const REOPEN_MS = 3000;

let source: EventSource | undefined;
let reopening: ReturnType<typeof setTimeout> | undefined;
let connected = $state(false);
// eslint-disable-next-line svelte/prefer-svelte-reactivity -- a registry of listeners, not state anything renders
const onDocument = new Set<(event: DocumentUpdated) => void>();
// eslint-disable-next-line svelte/prefer-svelte-reactivity -- same: only `connected` is read by a screen
const onOpen = new Set<() => void>();
// eslint-disable-next-line svelte/prefer-svelte-reactivity -- same, for the second event name
const onQuizPreparation = new Set<(event: QuizPreparationUpdated) => void>();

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
		clearTimeout(reopening);
		const opening = new EventSource('/api/events');
		source = opening;
		opening.addEventListener('open', () => {
			connected = true;
			for (const listener of onOpen) listener();
		});
		opening.addEventListener('error', () => {
			// An older connection, already replaced: its last error is not this one's.
			if (source !== opening) return;
			connected = false;
			// A connection that merely dropped is already coming back on its own. One
			// the browser closed for good is not: an answer that is not 200
			// text/event-stream - the api restarting behind a proxy, a 502 - ends an
			// EventSource for ever, and then nothing would ever repair the screen.
			if (opening.readyState === EventSource.CLOSED) reopen(opening);
		});
		opening.addEventListener('document.updated', (event) => {
			const data = read<DocumentUpdated>(event);
			if (!data) return;
			for (const listener of onDocument) listener(data);
		});
		// The second name the channel carries, added by item 0017. One channel for every
		// kind, so this needs no second connection (item 0012 door 1).
		opening.addEventListener('quiz_preparation.updated', (event) => {
			const data = read<QuizPreparationUpdated>(event);
			if (!data) return;
			for (const listener of onQuizPreparation) listener(data);
		});
	},

	/** Closes the channel. The screen tests and nothing else need this. */
	close() {
		clearTimeout(reopening);
		reopening = undefined;
		source?.close();
		source = undefined;
		connected = false;
		onDocument.clear();
		onOpen.clear();
		onQuizPreparation.clear();
	},

	/** Calls listener for every `document.updated`, until the returned function runs. */
	document(listener: (event: DocumentUpdated) => void): Unsubscribe {
		onDocument.add(listener);
		return () => {
			onDocument.delete(listener);
		};
	},

	/** Calls listener for every `quiz_preparation.updated`, until the returned function runs. */
	quizPreparation(listener: (event: QuizPreparationUpdated) => void): Unsubscribe {
		onQuizPreparation.add(listener);
		return () => {
			onQuizPreparation.delete(listener);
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

/** Opens a connection again after the browser closed one for good. */
function reopen(closed: EventSource): void {
	closed.close();
	source = undefined;
	clearTimeout(reopening);
	reopening = setTimeout(() => channel.open(), REOPEN_MS);
}

/** The event's data, or nothing when it is not the JSON this channel carries. */
function read<T>(event: Event): T | undefined {
	const data = (event as MessageEvent<string>).data;
	try {
		return JSON.parse(data) as T;
	} catch {
		return undefined;
	}
}
