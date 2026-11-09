// jsdom 30 ships no IntersectionObserver, so a test of a list that pages on reaching its
// end drives the observer the way the browser would: it reports the sentinel visible when
// the test says so. What a stub cannot stand in for - the real intersection with the
// viewport - is covered by the DEV screenshots in a real browser.
import { afterEach, beforeEach, vi } from 'vitest';

type Reporter = (visible?: boolean) => void;

/** The sentinels observed since the last reset, in the order they were observed. */
export const sentinels: Element[] = [];

/** Reports the element of the last observer created visible (or, with false, not). */
export let reportVisible: Reporter = () => {
	throw new Error('no IntersectionObserver was created');
};

/** Installs an IntersectionObserver the test drives, for this test file. */
export function stubIntersectionObserver(): void {
	let original: typeof globalThis.IntersectionObserver | undefined;

	beforeEach(() => {
		original = globalThis.IntersectionObserver;
		sentinels.length = 0;
		reportVisible = () => {
			throw new Error('no IntersectionObserver was created');
		};

		class Stub {
			constructor(private callback: IntersectionObserverCallback) {}
			observe(element: Element) {
				sentinels.push(element);
				reportVisible = (visible = true) =>
					this.callback(
						[{ target: element, isIntersecting: visible } as IntersectionObserverEntry],
						this as unknown as IntersectionObserver
					);
			}
			unobserve() {}
			disconnect() {}
			takeRecords() {
				return [];
			}
		}

		vi.stubGlobal('IntersectionObserver', Stub);
	});

	afterEach(() => {
		if (original) globalThis.IntersectionObserver = original;
	});
}
