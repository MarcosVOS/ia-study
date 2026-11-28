// @vitest-environment jsdom
import { render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { stubDialog } from '#lib/testing/dialog.js';
import DeleteSubjectModal from './delete-subject-modal.svelte';

stubDialog();

function open(documentCount: number | undefined, quizCount: number | undefined = 8) {
	return render(DeleteSubjectModal, {
		props: {
			name: 'Gestão e Qualidade de Software',
			documentCount,
			quizCount,
			confirm: vi.fn(),
			onclose: vi.fn()
		} as never
	});
}

/** What the modal says, as one line, which is what the student reads. */
const said = () => document.querySelector('dialog')?.textContent?.replace(/\s+/g, ' ').trim() ?? '';

describe('M-02 Apagar disciplina', () => {
	// Both counts are the subject's and the sentence follows them: the plural, the
	// singular, and a count of zero whose clause is dropped instead of reading "0 PDFs"
	// or "0 sessões" (US-09, item 0017 AC 55).
	it('M-02 counts what the delete takes', () => {
		const cases: { count: number; quizzes: number; says: string }[] = [
			{ count: 5, quizzes: 8, says: 'Vão sumir 5 PDFs e 8 sessões' },
			{ count: 1, quizzes: 1, says: 'Vão sumir 1 PDF e 1 sessão' },
			{ count: 0, quizzes: 3, says: 'Vão sumir 3 sessões' },
			{ count: 2, quizzes: 0, says: 'Vão sumir 2 PDFs' },
			{ count: 0, quizzes: 0, says: 'Vão sumir as questões' }
		];
		for (const c of cases) {
			const mounted = open(c.count, c.quizzes);
			const label = `${c.count} PDFs and ${c.quizzes} sessions`;
			expect(said(), label).toContain(c.says);
			expect(said(), label).toContain('questões, respostas e reportes');
			expect(said(), label).toContain('Não pode ser desfeito');
			if (c.count === 0) expect(said(), label).not.toContain('PDF');
			if (c.quizzes === 0) expect(said(), label).not.toContain('sess');
			mounted.unmount();
			document.querySelectorAll('dialog').forEach((d) => d.remove());
		}
	});

	// While the screen is reading the subject again the count waits: a number that is
	// about to change is worse than a line holding its place (AC 12).
	it('M-02 waits for the count', () => {
		open(undefined);
		expect(document.querySelector('.waiting-count')).toBeTruthy();
		// No number while it is unknown: the waiting line holds its place.
		expect(said()).not.toMatch(/Vão sumir \d/);
		// The sentence is still readable without the number, for whoever hears it.
		expect(said()).toContain('contando os PDFs e as sessões');
		expect(said()).toContain('Não pode ser desfeito');
		// The way out of the modal is there from the first frame.
		expect(screen.getByRole('button', { name: 'Cancelar' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Apagar disciplina' })).toBeTruthy();
	});
});
