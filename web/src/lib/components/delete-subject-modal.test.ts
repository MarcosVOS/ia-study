// @vitest-environment jsdom
import { render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import { stubDialog } from '#lib/testing/dialog.js';
import DeleteSubjectModal from './delete-subject-modal.svelte';

stubDialog();

function open(documentCount: number | undefined) {
	return render(DeleteSubjectModal, {
		props: {
			name: 'Gestão e Qualidade de Software',
			documentCount,
			confirm: vi.fn(),
			onclose: vi.fn()
		} as never
	});
}

/** What the modal says, as one line, which is what the student reads. */
const said = () => document.querySelector('dialog')?.textContent?.replace(/\s+/g, ' ').trim() ?? '';

describe('M-02 Apagar disciplina', () => {
	// The count is the subject's and the sentence follows it: the plural, the singular,
	// and a subject with no PDF, whose clause is dropped instead of reading "0 PDFs"
	// (US-09, the plan's M-02 assumption).
	it('M-02 counts what the delete takes', () => {
		const cases: { count: number; says: string }[] = [
			{ count: 5, says: 'Vão sumir 5 PDFs e as sessões' },
			{ count: 1, says: 'Vão sumir 1 PDF e as sessões' },
			{ count: 0, says: 'Vão sumir as sessões' }
		];
		for (const c of cases) {
			const mounted = open(c.count);
			expect(said(), `${c.count} PDFs`).toContain(c.says);
			expect(said(), `${c.count} PDFs`).toContain('questões, respostas e reportes');
			expect(said(), `${c.count} PDFs`).toContain('Não pode ser desfeito');
			if (c.count === 0) expect(said()).not.toContain('PDFs e');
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
		expect(said()).toContain('contando os PDFs');
		expect(said()).toContain('Não pode ser desfeito');
		// The way out of the modal is there from the first frame.
		expect(screen.getByRole('button', { name: 'Cancelar' })).toBeTruthy();
		expect(screen.getByRole('button', { name: 'Apagar disciplina' })).toBeTruthy();
	});
});
