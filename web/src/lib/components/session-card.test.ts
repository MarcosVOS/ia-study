// @vitest-environment jsdom
import { render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { arrangement, regions } from '#lib/testing/arrangement.js';
import SessionCard from './session-card.svelte';

// The session block of T-06 (frame 9:334, instance 9:388) in the four states it has: the
// session in progress, and the three a preparation reaches. Each state is a variant of the
// `SessionCard` set: `In progress`, `Preparing`, `Failed` and `Exhausted` (node 83:1276).
// Every variant is a title, a line beneath it and the actions in one row, the ghost ones
// first and the primary one last; `In progress` carries the bar under its line.

const subjectId = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01';

/** The session in progress, as the API answers it inside the Subject. */
const inProgress = {
	id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c55',
	kind: 'new',
	question_count: 10,
	answered_count: 4,
	remaining_count: 6
};

function openSession(over: Record<string, unknown> = {}) {
	return render(SessionCard, {
		props: { subjectId, session: { ...inProgress, ...over }, end: vi.fn() } as never
	});
}

function open(status: string, requested = 10, documentIds = ['0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c91']) {
	return render(SessionCard, {
		props: {
			subjectId,
			preparation: {
				id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c77',
				status,
				requested_count: requested,
				document_ids: documentIds
			},
			retry: vi.fn(),
			close: vi.fn()
		} as never
	});
}

describe('SessionCard', () => {
	it('SessionCard draws each state as the design draws it', () => {
		// Each state its own variant, read from the block itself, so a state drawn with
		// the variant of another one fails here (L-001).
		for (const c of [
			{
				status: 'running',
				says: 'Preparando a sessão',
				arranged: [
					'h2 Preparando a sessão…',
					'p As questões estão sendo geradas a partir dos seus PDFs.',
					'button-secondary Acompanhar'
				]
			},
			{
				status: 'failed',
				says: 'Não foi possível preparar a sessão',
				arranged: [
					'h2 Não foi possível preparar a sessão',
					'p Nenhuma questão foi gerada. Tente de novo.',
					'button-ghost Fechar',
					'button-primary Tentar de novo [rotate-ccw]'
				]
			},
			{
				status: 'exhausted',
				says: 'Você já respondeu tudo o que estes PDFs rendem',
				arranged: [
					'h2 Você já respondeu tudo o que estes PDFs rendem',
					'p nenhuma questão a refazer',
					'button-ghost Fechar',
					'button-secondary Escolher outros PDFs',
					'button-primary Refazer as que errei'
				]
			}
		]) {
			const mounted = open(c.status);
			const block = screen.getByRole('region', { name: 'Sessão da disciplina' });
			expect(block.dataset.status, c.status).toBe(c.status);
			expect(block.textContent, c.status).toContain(c.says);
			expect(arrangement(block), c.status).toEqual(c.arranged);
			// Every variant is one row of two regions: the text, then the actions beside
			// it. Stacking them is a different composition, which a flat arrangement
			// cannot tell apart.
			expect(regions(block), c.status).toEqual(['text', 'actions']);
			mounted.unmount();
		}
	});

	it('SessionCard follows the preparation to the screen that watches it', () => {
		open('running', 20);
		// The shortcut to T-08, which is where the student watches it (AC 49). How many
		// questions are being generated is said there, on the screen the link leads to:
		// the variant writes the line without a count, and the design decides that.
		expect(screen.getByRole('link', { name: 'Acompanhar' }).getAttribute('href')).toBe(
			`/disciplinas/${subjectId}/preparando`
		);
		expect(screen.getByRole('status').textContent).toContain(
			'As questões estão sendo geradas'
		);
	});

	it('SessionCard draws the session in progress as the design draws it', () => {
		openSession();

		// The `In progress` variant of the set, read from the block itself (L-001).
		const block = screen.getByRole('region', { name: 'Sessão da disciplina' });
		expect(block.dataset.status).toBe('in_progress');
		expect(arrangement(block)).toEqual([
			'h2 Sessão em andamento · nova',
			'p 4 de 10 respondidas, faltam 6',
			'progress',
			'button-ghost Encerrar sessão',
			'button-primary Retomar [play]'
		]);
		// Frame 9:334 draws it as one row of two regions, like every other variant: the
		// text with the bar under it on the left, the two actions pushed to the right.
		// Stacked, it would be the same flat arrangement and a different composition.
		expect(regions(block)).toEqual(['text', 'actions']);
		// The bar belongs to the text side, under the counts line, and not to the row.
		expect(regions(block.querySelector('.text') as HTMLElement)).toEqual([
			'heading-h3',
			'body-s',
			'progress'
		]);
	});

	it('SessionCard names the kind of session it is', () => {
		const mounted = openSession({ kind: 'retry' });
		// The title says which kind the student is in, after the dot (frame 9:334).
		expect(screen.getByRole('heading').textContent?.replace(/\s+/g, ' ')).toBe(
			'Sessão em andamento · refazer'
		);
		mounted.unmount();

		openSession();
		expect(screen.getByRole('heading').textContent?.replace(/\s+/g, ' ')).toBe(
			'Sessão em andamento · nova'
		);
	});

	it('SessionCard leaves the third way out for item 0023', () => {
		open('exhausted');
		// "Refazer as que errei" waits for the count and M-07, so it is disabled with the
		// line the wireframe already prescribes for a student with nothing to refazer.
		const refazer = screen.getByRole('button', { name: 'Refazer as que errei' }) as HTMLButtonElement;
		expect(refazer.disabled).toBe(true);
		expect(screen.getByText('nenhuma questão a refazer')).toBeTruthy();
	});

	it('SessionCard offers no retry when no PDF is left', () => {
		// Apagar PDF can take every PDF a preparation chose (US-12, item 0021), and
		// "Tentar de novo" sends exactly those: with none left the API can only refuse
		// it, so the Failed composition carries the way out the Exhausted variant draws
		// instead. The state has no frame of its own and is owed by item 0027.
		open('failed', 10, []);
		const block = screen.getByRole('region', { name: 'Sessão da disciplina' });
		expect(block.dataset.status).toBe('failed');
		expect(arrangement(block)).toEqual([
			'h2 Não foi possível preparar a sessão',
			'p Os PDFs escolhidos foram apagados.',
			'button-ghost Fechar',
			'button-secondary Escolher outros PDFs'
		]);
		expect(regions(block)).toEqual(['text', 'actions']);
		expect(block.textContent).not.toContain('Tentar de novo');
		expect(
			screen.getByRole('link', { name: 'Escolher outros PDFs' }).getAttribute('href')
		).toBe(`/disciplinas/${subjectId}/nova-sessao`);
	});
});
