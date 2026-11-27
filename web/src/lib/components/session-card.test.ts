// @vitest-environment jsdom
import { render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { arrangement } from '#lib/testing/arrangement.js';
import SessionCard from './session-card.svelte';

// The session block of T-06 (frame 9:334, instance 9:388) in the three states a
// preparation reaches. The `SessionCard` set of the design system draws Preparing and
// Failed; Exhausted has no variant, and follows docs/wireframes.md T-06 (the plan's open
// question).

const subjectId = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01';

function open(status: string, requested = 10) {
	return render(SessionCard, {
		props: {
			subjectId,
			preparation: {
				id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c77',
				status,
				requested_count: requested,
				document_ids: ['0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c91']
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
					'h2 Preparando a sessão',
					'p 10 questões estão sendo geradas.',
					'button-primary Acompanhar'
				]
			},
			{
				status: 'failed',
				says: 'Não foi possível preparar a sessão',
				arranged: [
					'h2 Não foi possível preparar a sessão',
					'button-primary Tentar de novo',
					'button-ghost Fechar'
				]
			},
			{
				status: 'exhausted',
				says: 'Você já respondeu tudo o que estes PDFs rendem',
				arranged: [
					'h2 Você já respondeu tudo o que estes PDFs rendem',
					'button-primary Refazer as que errei',
					'p nenhuma questão a refazer',
					'button-secondary Escolher outros PDFs',
					'button-ghost Fechar'
				]
			}
		]) {
			const mounted = open(c.status);
			const block = screen.getByRole('region', { name: 'Sessão da disciplina' });
			expect(block.dataset.status, c.status).toBe(c.status);
			expect(block.textContent, c.status).toContain(c.says);
			expect(arrangement(block), c.status).toEqual(c.arranged);
			mounted.unmount();
		}
	});

	it('SessionCard follows the preparation to the screen that watches it', () => {
		open('running', 20);
		// The shortcut to T-08, which is where the student watches it (AC 49).
		expect(screen.getByRole('link', { name: 'Acompanhar' }).getAttribute('href')).toBe(
			`/disciplinas/${subjectId}/preparando`
		);
		expect(screen.getByRole('status').textContent).toContain('20 questões');
	});

	it('SessionCard leaves the third way out for item 0023', () => {
		open('exhausted');
		// "Refazer as que errei" waits for the count and M-07, so it is disabled with the
		// line the wireframe already prescribes for a student with nothing to refazer.
		const refazer = screen.getByRole('button', { name: 'Refazer as que errei' }) as HTMLButtonElement;
		expect(refazer.disabled).toBe(true);
		expect(screen.getByText('nenhuma questão a refazer')).toBeTruthy();
	});
});
