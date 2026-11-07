// @vitest-environment jsdom
import { render, screen, waitFor } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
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
