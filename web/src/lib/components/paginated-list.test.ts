// @vitest-environment jsdom
import { render, screen, waitFor } from '@testing-library/svelte';
import { createRawSnippet, tick } from 'svelte';
import { describe, expect, it, vi } from 'vitest';
import { reportVisible, stubIntersectionObserver } from '#lib/testing/observer.js';
import List from './paginated-list.svelte';

stubIntersectionObserver();

interface Item {
	name: string;
}

const row = createRawSnippet<[Item]>((item) => ({ render: () => `<span>${item().name}</span>` }));
const waiting = createRawSnippet(() => ({ render: () => '<span class="waiting">…</span>' }));

type Page = { items: Item[]; next_cursor?: string | null };

function mount(first: Page, fetchPage: (cursor: string) => Promise<Page>) {
	return render(List, { props: { first, fetchPage, row, waiting, label: 'Itens' } as never });
}

const names = () => screen.getAllByRole('listitem').map((li) => li.textContent?.trim());
const sentinel = () => document.querySelector('.sentinel');
const waitingRows = () => document.querySelectorAll('.waiting').length;

/** What the screen calls through `bind:this` (item 0012). */
interface Replaceable {
	replace(same: (item: Item) => boolean, item: Item): boolean;
	remove(same: (item: Item) => boolean): boolean;
}

const replaceable = (list: ReturnType<typeof mount>) => list.component as unknown as Replaceable;
const named = (name: string) => (item: Item) => item.name === name;

describe('paginated list', () => {
	it('asks for the next page once', async () => {
		let release!: (page: Page) => void;
		const fetchPage = vi.fn(() => new Promise<Page>((r) => (release = r)));
		mount({ items: [{ name: 'Banco de Dados' }], next_cursor: 'c1' }, fetchPage);

		// A page to fetch: the sentinel is there and reaching it asks for that page.
		expect(sentinel()).toBeTruthy();
		expect(waitingRows()).toBe(0);
		reportVisible();
		await waitFor(() => expect(fetchPage).toHaveBeenCalledExactlyOnceWith('c1'));

		// Waiting rows while it is in flight, and a second report asks for nothing more.
		await waitFor(() => expect(waitingRows()).toBeGreaterThan(0));
		reportVisible();
		reportVisible();
		expect(fetchPage).toHaveBeenCalledTimes(1);

		release({ items: [{ name: 'Gestão' }], next_cursor: 'c2' });
		await waitFor(() => expect(names()).toEqual(['Banco de Dados', 'Gestão']));
		expect(waitingRows()).toBe(0);

		// Still a cursor, so reaching the end again asks for the page after it.
		reportVisible();
		await waitFor(() => expect(fetchPage).toHaveBeenCalledTimes(2));
		expect(fetchPage).toHaveBeenLastCalledWith('c2');
	});

	it('stops when no page is left', async () => {
		const fetchPage = vi.fn(async () => ({ items: [{ name: 'Redes' }], next_cursor: null }));
		mount({ items: [{ name: 'Banco de Dados' }], next_cursor: 'c1' }, fetchPage);

		reportVisible();
		await waitFor(() => expect(names()).toEqual(['Banco de Dados', 'Redes']));

		// The last page took the sentinel with it, so nothing can ask again.
		await waitFor(() => expect(sentinel()).toBeNull());
		expect(fetchPage).toHaveBeenCalledTimes(1);
	});

	it('never asks when the first page is the last', () => {
		const fetchPage = vi.fn(async () => ({ items: [], next_cursor: null }));
		mount({ items: [{ name: 'Banco de Dados' }], next_cursor: null }, fetchPage);

		expect(sentinel()).toBeNull();
		expect(fetchPage).not.toHaveBeenCalled();
		expect(names()).toEqual(['Banco de Dados']);
	});

	// `replace` is how the channel of ADR-0018 changes one row: the rows live in this
	// component, including the pages it appended itself, so the screen cannot reach them.
	it('replaces one loaded row and leaves the others alone', async () => {
		const list = mount(
			{ items: [{ name: 'Banco de Dados' }, { name: 'Gestão' }], next_cursor: null },
			vi.fn(async () => ({ items: [], next_cursor: null }))
		);

		expect(replaceable(list).replace(named('Gestão'), { name: 'Gestão e Qualidade' })).toBe(true);
		await tick();
		expect(names()).toEqual(['Banco de Dados', 'Gestão e Qualidade']);
	});

	it('replaces a row of a page it appended', async () => {
		const list = mount({ items: [{ name: 'Banco de Dados' }], next_cursor: 'c1' }, async () => ({
			items: [{ name: 'Redes' }],
			next_cursor: null
		}));
		reportVisible();
		await waitFor(() => expect(names()).toEqual(['Banco de Dados', 'Redes']));

		expect(replaceable(list).replace(named('Redes'), { name: 'Redes de Computadores' })).toBe(true);
		await tick();
		expect(names()).toEqual(['Banco de Dados', 'Redes de Computadores']);
	});

	it('changes nothing for an item it never loaded', async () => {
		const list = mount({ items: [{ name: 'Banco de Dados' }], next_cursor: null }, vi.fn());

		// An event for a PDF outside the pages this list holds (another tab sent it): the
		// list has no keyset position for it, so it answers false and puts nothing on the
		// screen - a row appended here would sit in an order no cursor accounts for.
		expect(replaceable(list).replace(named('Estatística'), { name: 'Estatística' })).toBe(false);
		await tick();
		expect(names()).toEqual(['Banco de Dados']);
	});

	// `remove` is the counterpart of `replace` for the delete of item 0013: the row the
	// screen deleted lives in this list, including on the pages it appended itself.
	it('takes one loaded row out', async () => {
		const list = mount(
			{ items: [{ name: 'Banco de Dados' }, { name: 'Gestão' }], next_cursor: null },
			vi.fn(async () => ({ items: [], next_cursor: null }))
		);

		expect(replaceable(list).remove(named('Banco de Dados'))).toBe(true);
		await tick();
		expect(names()).toEqual(['Gestão']);
	});

	it('takes out a row of a page it appended', async () => {
		const list = mount({ items: [{ name: 'Banco de Dados' }], next_cursor: 'c1' }, async () => ({
			items: [{ name: 'Redes' }],
			next_cursor: null
		}));
		reportVisible();
		await waitFor(() => expect(names()).toEqual(['Banco de Dados', 'Redes']));

		expect(replaceable(list).remove(named('Redes'))).toBe(true);
		await tick();
		expect(names()).toEqual(['Banco de Dados']);
	});

	it('changes nothing when the row to take out is not loaded', async () => {
		const list = mount({ items: [{ name: 'Banco de Dados' }], next_cursor: null }, vi.fn());

		// A PDF deleted elsewhere, on no page this list holds: there is no row to take
		// out, and the answer says so instead of taking out the wrong one.
		expect(replaceable(list).remove(named('Estatística'))).toBe(false);
		await tick();
		expect(names()).toEqual(['Banco de Dados']);
	});

	it('keeps the pages it has when one fails', async () => {
		const fetchPage = vi.fn(() => Promise.reject(new TypeError('Failed to fetch')));
		mount({ items: [{ name: 'Banco de Dados' }], next_cursor: 'c1' }, fetchPage);

		reportVisible();
		await waitFor(() => expect(fetchPage).toHaveBeenCalledTimes(1));
		await waitFor(() => expect(waitingRows()).toBe(0));
		expect(names()).toEqual(['Banco de Dados']);

		// Reaching the end again retries, instead of leaving the list stuck.
		reportVisible();
		await waitFor(() => expect(fetchPage).toHaveBeenCalledTimes(2));
	});
});
