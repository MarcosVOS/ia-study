// @vitest-environment jsdom
import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { arrangement, regions } from '#lib/testing/arrangement.js';
import { stubDialog } from '#lib/testing/dialog.js';
import ReportQuestionModal from './report-question-modal.svelte';

stubDialog();

afterEach(() => {
	document.querySelectorAll('dialog').forEach((d) => d.remove());
});

function open(confirm = vi.fn().mockResolvedValue({ ok: true })) {
	const onclose = vi.fn();
	const mounted = render(ReportQuestionModal, { props: { confirm, onclose } as never });
	return { confirm, onclose, mounted };
}

/** Os motivos na ordem em que a frame os desenha, lidos dos rótulos dos rádios. */
const reasons = () =>
	[...document.querySelectorAll('label.reason')].map((l) => l.textContent?.trim() ?? '');

describe('M-06 Reportar questão', () => {
	// Frame 16:955, em ordem de documento: o título, os três motivos, a frase do que o
	// reporte faz e "Cancelar" antes de "Reportar e pular" (AC 2, L-001).
	it('M-06 is arranged as the design draws it', () => {
		open();
		expect(arrangement(document.body)).toEqual([
			'h2 Questão com problema',
			'p A questão sai da sessão e do histórico e não volta a aparecer. O reporte não pode ser desfeito.',
			'button-secondary Cancelar',
			'button-primary Reportar e pular'
		]);
		// A ordem achatada não diz onde o bloco de motivos fica: as regiões do corpo do
		// modal dizem, e a frame as empilha nesta ordem - título, motivos, aviso, ações.
		const body = document.querySelector('.modal-body') as HTMLElement;
		expect(regions(body)).toEqual(['heading-h2', 'reasons', 'body-m', 'modal-actions']);
		expect(reasons()).toEqual(['Gabarito errado', 'Fora do material', 'Confusa']);
		// Os três motivos de RF-33, com o valor que a rota recebe.
		expect([...document.querySelectorAll<HTMLInputElement>('input[type=radio]')].map((r) => r.value)).toEqual([
			'wrong_answer_key',
			'out_of_material',
			'confusing'
		]);
	});

	// Sem motivo não há o que reportar, e escolher um habilita a ação (AC 3).
	it('M-06 refuses to report with no reason chosen', async () => {
		const { confirm } = open();
		const report = screen.getByRole('button', { name: 'Reportar e pular' }) as HTMLButtonElement;
		expect(report.disabled).toBe(true);

		await fireEvent.click(screen.getByRole('radio', { name: 'Fora do material' }));
		expect(report.disabled).toBe(false);

		await fireEvent.click(report);
		expect(confirm).toHaveBeenCalledWith('out_of_material');
	});

	// Enquanto grava, a ação fica desabilitada: um segundo clique não manda um segundo
	// reporte (AC 5, com a forma que M-03 dá ao mesmo estado).
	it('M-06 holds the action while the report is written', async () => {
		let land!: (out: { ok: boolean }) => void;
		const pending = new Promise<{ ok: boolean }>((resolve) => (land = resolve));
		const { confirm } = open(vi.fn().mockReturnValue(pending));
		await fireEvent.click(screen.getByRole('radio', { name: 'Confusa' }));
		const report = screen.getByRole('button', { name: 'Reportar e pular' }) as HTMLButtonElement;

		await fireEvent.click(report);
		expect(report.disabled).toBe(true);
		await fireEvent.click(report);
		expect(confirm).toHaveBeenCalledTimes(1);

		land({ ok: true });
	});

	// A gravação que falha diz o que houve e oferece a mesma confirmação, com o motivo
	// escolhido mantido (AC 6).
	it('M-06 reports a write that failed', async () => {
		const confirm = vi
			.fn()
			.mockResolvedValueOnce({ ok: false })
			.mockResolvedValueOnce({ ok: true });
		open(confirm);
		await fireEvent.click(screen.getByRole('radio', { name: 'Gabarito errado' }));
		await fireEvent.click(screen.getByRole('button', { name: 'Reportar e pular' }));

		const alert = await screen.findByRole('alert');
		expect(alert.textContent).toContain('Não foi possível reportar');
		// O motivo continua escolhido: "Tentar de novo" é o mesmo reporte.
		expect((screen.getByRole('radio', { name: 'Gabarito errado' }) as HTMLInputElement).checked).toBe(true);

		await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
		expect(confirm).toHaveBeenNthCalledWith(2, 'wrong_answer_key');
	});
});
