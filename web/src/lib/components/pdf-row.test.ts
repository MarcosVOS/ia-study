// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import PdfRow from './pdf-row.svelte';

type State = 'ready' | 'uploading' | 'processing' | 'rejected';

function row(state: State, handlers: { remove?: () => void; close?: () => void } = {}) {
	return render(PdfRow, {
		props: { name: 'aula-01.pdf', state, detail: 'detalhe', ...handlers } as never
	});
}

const menu = () => screen.queryByRole('button', { name: 'Ações de aula-01.pdf' });
const closeButton = () => screen.queryByRole('button', { name: 'Fechar' });

describe('PdfRow', () => {
	// The design draws the "⋯" on a ready row and the "Fechar" on a refused one, and
	// neither on a row still being sent or processed (item 0013).
	it('PdfRow carries the actions of each state', () => {
		const cases: { state: State; menu: boolean; close: boolean }[] = [
			{ state: 'ready', menu: true, close: false },
			{ state: 'rejected', menu: false, close: true },
			{ state: 'uploading', menu: false, close: false },
			{ state: 'processing', menu: false, close: false }
		];
		for (const c of cases) {
			const mounted = row(c.state, { remove: vi.fn(), close: vi.fn() });
			expect(menu() !== null, `${c.state}: the ⋯ menu`).toBe(c.menu);
			expect(closeButton() !== null, `${c.state}: the Fechar button`).toBe(c.close);
			mounted.unmount();
		}
	});

	it('offers Apagar PDF behind the ⋯ and nothing before it is opened', async () => {
		const remove = vi.fn();
		row('ready', { remove });

		const button = menu();
		expect(button?.getAttribute('aria-expanded')).toBe('false');
		expect(screen.queryByRole('button', { name: 'Apagar PDF' })).toBeNull();

		await fireEvent.click(button as HTMLElement);
		expect(button?.getAttribute('aria-expanded')).toBe('true');
		await fireEvent.click(screen.getByRole('button', { name: 'Apagar PDF' }));

		expect(remove).toHaveBeenCalledTimes(1);
		// The menu closes with the choice, so the row is not left with it open.
		expect(screen.queryByRole('button', { name: 'Apagar PDF' })).toBeNull();
	});

	it('closes a refused row through Fechar', async () => {
		const close = vi.fn();
		row('rejected', { close });

		await fireEvent.click(closeButton() as HTMLElement);

		expect(close).toHaveBeenCalledTimes(1);
	});

	// A screen that hands no action in gets no control: T-07 lists the same PDFs and
	// deletes none of them.
	it('draws no action when the screen hands none', () => {
		row('ready');
		expect(menu()).toBeNull();
		expect(closeButton()).toBeNull();
	});
});
