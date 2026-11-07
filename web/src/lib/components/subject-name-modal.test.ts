// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Problem } from '#lib/api/client.js';
import { modals, pressEsc, stubDialog } from '#lib/testing/dialog.js';
import { description } from '#lib/testing/http.js';
import Modal from './subject-name-modal.svelte';

stubDialog();

/** An API refusal the way the screens hand it to the modal. */
function refusal(status: number, code: string, errors?: { field: string; code: string }[]): Problem {
	return { type: `/errors/${code}`, title: 't', status, code, request_id: 'x', errors } as Problem;
}

/** Renders M-01 as a screen opens it, with a save the test controls. */
function open(options: { title?: string; initialName?: string; save?: Props['save'] } = {}) {
	const save = options.save ?? vi.fn(async () => ({ ok: true }));
	const onclose = vi.fn();
	const before = modals.length;
	const rendered = render(Modal, {
		props: { title: options.title ?? 'Nova disciplina', initialName: options.initialName ?? '', save, onclose }
	});
	const dialog = document.querySelector('dialog') as HTMLDialogElement;
	expect(modals.slice(before), 'opened with showModal').toEqual([dialog]);
	return { ...rendered, dialog, save, onclose };
}

type Props = { save: (name: string) => Promise<{ ok: boolean; error?: Problem }> };

const nameField = () => screen.getByLabelText('Nome') as HTMLInputElement;
const salvar = () => screen.getByRole('button', { name: 'Salvar' }) as HTMLButtonElement;

afterEach(() => document.querySelectorAll('dialog').forEach((d) => d.remove()));

describe('M-01 Nome da disciplina', () => {
	it('opens to create', async () => {
		const { dialog } = open();
		expect(dialog.open).toBe(true);
		expect(screen.getByRole('heading', { level: 2, name: 'Nova disciplina' })).toBeTruthy();

		const field = nameField();
		expect(field.value).toBe('');
		await waitFor(() => expect(document.activeElement).toBe(field));

		// "Cancelar" left, the confirming action right (docs/wireframes.md).
		const actions = [...dialog.querySelectorAll('footer button')].map((b) => b.textContent?.trim());
		expect(actions).toEqual(['Cancelar', 'Salvar']);
	});

	it('keeps Salvar disabled', async () => {
		let release!: (r: { ok: boolean }) => void;
		const save = vi.fn(() => new Promise<{ ok: boolean }>((r) => (release = r)));
		open({ save });

		// Empty, and only spaces, are the same emptiness the API answers 422 to.
		expect(salvar().disabled).toBe(true);
		await fireEvent.input(nameField(), { target: { value: '   ' } });
		expect(salvar().disabled).toBe(true);
		await fireEvent.input(nameField(), { target: { value: 'G' } });
		expect(salvar().disabled).toBe(false);

		await fireEvent.click(salvar());
		await waitFor(() => expect(salvar().disabled).toBe(true));
		expect(salvar().getAttribute('aria-busy')).toBe('true');

		// A second activation while it waits must not send a second create.
		await fireEvent.click(salvar());
		await fireEvent.submit(salvar().closest('form') as HTMLFormElement);
		expect(save).toHaveBeenCalledExactlyOnceWith('G');

		release({ ok: true });
		await waitFor(() => expect(save).toHaveBeenCalledTimes(1));
	});

	it('cancelling changes nothing', async () => {
		for (const dismiss of ['Cancelar', 'Esc'] as const) {
			const { dialog, save, onclose, unmount } = open();
			await fireEvent.input(nameField(), { target: { value: 'Gestão' } });

			if (dismiss === 'Cancelar') await fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));
			else pressEsc(dialog);

			await waitFor(() => expect(onclose).toHaveBeenCalledTimes(1));
			expect(dialog.open, dismiss).toBe(false);
			expect(save, dismiss).not.toHaveBeenCalled();
			unmount();
			dialog.remove();
		}

		// The next one to create is built fresh, so nothing typed into the last survives.
		open();
		expect(nameField().value).toBe('');
	});

	it('shows the refusals', async () => {
		const cases = [
			{ error: refusal(422, 'validation_failed', [{ field: 'name', code: 'required' }]), message: 'Preencha este campo.' },
			{ error: refusal(422, 'validation_failed', [{ field: 'name', code: 'too_long' }]), message: 'Texto longo demais.' },
			{ error: refusal(409, 'subject_name_taken'), message: 'Você já tem uma disciplina com este nome.' }
		];

		for (const { error, message } of cases) {
			const save = vi.fn(async () => ({ ok: false, error }));
			const { dialog, onclose, unmount } = open({ save });
			await fireEvent.input(nameField(), { target: { value: 'Gestão' } });
			await fireEvent.click(salvar());

			await waitFor(() => expect(nameField().getAttribute('aria-invalid'), message).toBe('true'));
			expect(description(nameField()), message).toBe(message);
			expect(dialog.open, message).toBe(true);
			expect(onclose, message).not.toHaveBeenCalled();
			// The refusal is the end of it: nothing is sent again on its own.
			expect(save, message).toHaveBeenCalledTimes(1);
			// No second message competing with the one on the field.
			expect(screen.queryByRole('alert'), message).toBeNull();

			unmount();
			dialog.remove();
		}
	});

	it('shows a failure that is not the field', async () => {
		const failures = [
			vi.fn(async () => ({ ok: false, error: refusal(500, 'internal_error') })),
			vi.fn(() => Promise.reject(new TypeError('Failed to fetch'))) as unknown as Props['save']
		];

		for (const save of failures) {
			const { dialog, onclose, unmount } = open({ save });
			await fireEvent.input(nameField(), { target: { value: 'Gestão' } });
			await fireEvent.click(salvar());

			const alert = await screen.findByRole('alert');
			expect(alert.textContent?.trim()).toBeTruthy();
			expect(dialog.open).toBe(true);
			expect(onclose).not.toHaveBeenCalled();
			expect(nameField().getAttribute('aria-invalid')).toBeNull();
			expect(description(nameField())).toBe('');
			// The student can send the same name again once the failure is theirs to retry.
			await waitFor(() => expect(salvar().disabled).toBe(false));

			unmount();
			dialog.remove();
		}
	});
});
