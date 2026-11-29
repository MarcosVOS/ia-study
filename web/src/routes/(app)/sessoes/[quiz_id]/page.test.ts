// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { arrangement } from '#lib/testing/arrangement.js';
import { deferred, json, problem, stubFetch } from '#lib/testing/http.js';
import { goto } from '$app/navigation';
import Page from './+page.svelte';

// T-09 Questão (US-14, US-15): a questão aberta, a correção e a explicação do erro. A
// composição vem das frames 10:709 (antes de responder), 10:896 (acerto) e 10:791 (erro);
// o carregamento e as duas falhas seguem o mesmo desenho que T-07 tem em 78:1083 e
// 80:1168, e as frames próprias são a dívida do item 0027.

const quizId = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4d01';
const subjectId = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4c01';

function option(id: string, label: string, text: string) {
	return { id, label, text };
}

/** Uma questão da sessão, sem resposta por padrão. */
function question(n: number, over: Record<string, unknown> = {}) {
	return {
		id: `0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4e0${n}`,
		position: n,
		statement: `Pergunta ${n}?`,
		options: [
			option(`0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f${n}1`, 'A', 'Usabilidade'),
			option(`0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f${n}2`, 'B', 'Manutenibilidade'),
			option(`0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f${n}3`, 'C', 'Portabilidade'),
			option(`0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f${n}4`, 'D', 'Confiabilidade')
		],
		reported: false,
		answer: null,
		...over
	};
}

function quiz(over: Record<string, unknown> = {}) {
	return {
		id: quizId,
		kind: 'new',
		status: 'in_progress',
		created_at: '2026-11-29T10:00:00Z',
		answered_count: 0,
		correct_count: 0,
		subject: { id: subjectId, name: 'Gestão e Qualidade de Software' },
		requested_count: 10,
		questions: [question(1), question(2)],
		...over
	};
}

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('$app/state', () => ({ page: { params: { quiz_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4d01' } } }));

afterEach(() => {
	vi.unstubAllGlobals();
	vi.mocked(goto).mockClear();
});

/** Abre a tela e espera a questão que deve abrir. */
async function open(body: unknown = quiz(), opening = 'Pergunta 1?'): Promise<Request[]> {
	const sent = stubFetch(json(200, body));
	render(Page);
	await screen.findByRole('heading', { name: opening });
	return sent;
}

it('T-09 opens on the question that is missing an answer', async () => {
	// A primeira sem resposta é a que abre, não a primeira da sessão (AC 4).
	await open(
		quiz({
			questions: [
				question(1, {
					answer: {
						option_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f11',
						is_correct: true,
						answer_key_option_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f11'
					}
				}),
				question(2)
			]
		}),
		'Pergunta 2?'
	);
	expect(screen.getByRole('heading', { name: 'Pergunta 2?' })).toBeTruthy();
	expect(screen.queryByRole('heading', { name: 'Pergunta 1?' })).toBeNull();
	// As quatro alternativas, cada uma clicável inteira.
	expect(screen.getAllByRole('button', { name: /Usabilidade|Manutenibilidade|Portabilidade|Confiabilidade/ }))
		.toHaveLength(4);
});

it('T-09 is arranged as the design draws it', async () => {
	stubFetch(json(200, quiz()));
	const { container } = render(Page);
	await screen.findByRole('heading', { name: 'Pergunta 1?' });
	// Frame 10:709, em ordem de documento: o caminho de volta com "(progresso salvo)", o
	// contador, a barra, o enunciado, as quatro alternativas e só "Confirmar" preenchido.
	expect(arrangement(container.ownerDocument.body)).toEqual([
		'a Gestão e Qualidade de Software (progresso salvo) [chevron-left]',
		'p Questão 1 de 2',
		'progress',
		'h1 Pergunta 1?',
		'button A Usabilidade',
		'button B Manutenibilidade',
		'button C Portabilidade',
		'button D Confiabilidade',
		'button-primary Confirmar'
	]);
});

it('T-09 waits for the session', async () => {
	// Enquanto lê, as linhas de espera que T-07 usa, e nenhuma alternativa (AC 5).
	const pending = deferred();
	stubFetch(pending.promise);
	const { container } = render(Page);
	await waitFor(() => expect(screen.getByRole('status')).toBeTruthy());
	expect(screen.getByRole('status').textContent).toContain('Carregando');
	expect(container.querySelectorAll('.waiting-row').length).toBeGreaterThan(0);
	expect(screen.queryByRole('button', { name: /Confirmar/ })).toBeNull();
	pending.resolve(json(200, quiz()));
});

it('T-09 reports a read that failed', async () => {
	stubFetch(problem(500, 'internal_error'), json(200, quiz()));
	render(Page);
	const alert = await screen.findByRole('alert');
	expect(alert.textContent).toContain('Não foi possível carregar');

	await fireEvent.click(screen.getByRole('button', { name: 'Tentar de novo' }));
	await screen.findByRole('heading', { name: 'Pergunta 1?' });
});

it('T-09 says which question of how many', async () => {
	// A posição é entre as não reportadas, e a barra anda com as respondidas (AC 7).
	await open(
		quiz({
			questions: [
				question(1, { reported: true }),
				question(2, {
					answer: {
						option_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f21',
						is_correct: true,
						answer_key_option_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f21'
					}
				}),
				question(3)
			]
		}),
		'Pergunta 3?'
	);
	expect(screen.getByText('Questão 2 de 2')).toBeTruthy();
	const bar = document.querySelector('progress') as HTMLProgressElement;
	expect(bar.max).toBe(2);
	expect(bar.value).toBe(1);
});

it('T-09 goes back without ending the session', async () => {
	await open();
	// US-16: sair da tela não encerra, e "(progresso salvo)" diz isso antes de sair.
	const back = screen.getByRole('link', { name: /Gestão e Qualidade de Software/ });
	expect(back.getAttribute('href')).toBe(`/disciplinas/${subjectId}`);
	expect(back.textContent).toContain('(progresso salvo)');
});

it('T-09 refuses to confirm with nothing chosen', async () => {
	await open();
	const confirm = screen.getByRole('button', { name: 'Confirmar' }) as HTMLButtonElement;
	expect(confirm.disabled).toBe(true);

	await fireEvent.click(screen.getByRole('button', { name: /Manutenibilidade/ }));
	await waitFor(() => expect(confirm.disabled).toBe(false));
});

it('T-09 answers from the keyboard', async () => {
	await open();
	const confirm = screen.getByRole('button', { name: 'Confirmar' }) as HTMLButtonElement;

	// 1 a 4 e A a D escolhem a alternativa daquela posição (AC 10).
	await fireEvent.keyDown(window, { key: '2' });
	await waitFor(() =>
		expect(screen.getByRole('button', { name: /Manutenibilidade/ }).getAttribute('aria-pressed')).toBe('true')
	);
	await fireEvent.keyDown(window, { key: 'c' });
	await waitFor(() =>
		expect(screen.getByRole('button', { name: /Portabilidade/ }).getAttribute('aria-pressed')).toBe('true')
	);
	expect(confirm.disabled).toBe(false);
});

it('T-09 shows a correct answer as the design draws it', async () => {
	const key = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f11';
	stubFetch(
		json(200, quiz()),
		json(201, {
			option_id: key,
			is_correct: true,
			answer_key_option_id: key,
			quiz_status: 'in_progress'
		})
	);
	const { container } = render(Page);
	await screen.findByRole('heading', { name: 'Pergunta 1?' });

	await fireEvent.click(screen.getByRole('button', { name: /Usabilidade/ }));
	await fireEvent.click(screen.getByRole('button', { name: 'Confirmar' }));

	// Frame 10:896: a marca com "Você acertou", nenhuma explicação, e "Próxima".
	await screen.findByRole('button', { name: /Próxima/ });
	expect(screen.getByText(/Você acertou/)).toBeTruthy();
	expect(container.querySelector('.why')).toBeNull();
	expect(screen.getByRole('button', { name: /Usabilidade/ }).dataset.state).toBe('key');
});

it('T-09 shows a wrong answer as the design draws it', async () => {
	const key = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f11';
	const chosen = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f12';
	stubFetch(
		json(200, quiz()),
		json(201, {
			option_id: chosen,
			is_correct: false,
			answer_key_option_id: key,
			explanation: 'A manutenibilidade reúne modificabilidade e testabilidade.',
			citation: { document_name: 'aula-02-qualidade.pdf', page_number: 14 },
			quiz_status: 'in_progress'
		})
	);
	render(Page);
	await screen.findByRole('heading', { name: 'Pergunta 1?' });

	await fireEvent.click(screen.getByRole('button', { name: /Manutenibilidade/ }));
	await fireEvent.click(screen.getByRole('button', { name: 'Confirmar' }));

	// Frame 10:791: a escolhida como erro, a certa marcada, e a explicação com a fonte.
	await screen.findByRole('button', { name: /Próxima/ });
	expect(screen.getByText(/Sua resposta/)).toBeTruthy();
	expect(screen.getByText(/Resposta certa/)).toBeTruthy();
	expect(screen.getByText(/A manutenibilidade reúne/)).toBeTruthy();
	expect(screen.getByText(/aula-02-qualidade\.pdf · página 14/)).toBeTruthy();
	expect(screen.getByRole('button', { name: /Manutenibilidade/ }).dataset.state).toBe('wrong');
	expect(screen.getByRole('button', { name: /Usabilidade/ }).dataset.state).toBe('key');
});

it('T-09 holds the confirmation while it is written', async () => {
	const key = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f11';
	const pending = deferred();
	stubFetch(json(200, quiz()), pending.promise);
	render(Page);
	await screen.findByRole('heading', { name: 'Pergunta 1?' });

	await fireEvent.click(screen.getByRole('button', { name: /Usabilidade/ }));
	const confirm = screen.getByRole('button', { name: 'Confirmar' }) as HTMLButtonElement;
	await fireEvent.click(confirm);
	await waitFor(() => expect(confirm.disabled).toBe(true));

	pending.resolve(
		json(201, { option_id: key, is_correct: true, answer_key_option_id: key, quiz_status: 'in_progress' })
	);
});

it('T-09 reports an answer it could not write', async () => {
	stubFetch(json(200, quiz()), problem(500, 'internal_error'));
	render(Page);
	await screen.findByRole('heading', { name: 'Pergunta 1?' });

	await fireEvent.click(screen.getByRole('button', { name: /Manutenibilidade/ }));
	await fireEvent.click(screen.getByRole('button', { name: 'Confirmar' }));

	const alert = await screen.findByRole('alert');
	expect(alert.textContent).toBeTruthy();
	// A alternativa escolhida fica, para o aluno só confirmar de novo (AC 22).
	expect(screen.getByRole('button', { name: /Manutenibilidade/ }).getAttribute('aria-pressed')).toBe('true');
	expect(screen.getByRole('button', { name: 'Confirmar' })).toBeTruthy();
});

it('T-09 locks the options once they are answered', async () => {
	const key = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f11';
	stubFetch(
		json(200, quiz()),
		json(201, { option_id: key, is_correct: true, answer_key_option_id: key, quiz_status: 'in_progress' })
	);
	render(Page);
	await screen.findByRole('heading', { name: 'Pergunta 1?' });

	await fireEvent.click(screen.getByRole('button', { name: /Usabilidade/ }));
	await fireEvent.click(screen.getByRole('button', { name: 'Confirmar' }));
	const next = await screen.findByRole('button', { name: /Próxima/ });

	// A resposta não pode mais ser trocada (RF-27), e o foco vai para "Próxima".
	for (const text of ['Usabilidade', 'Manutenibilidade', 'Portabilidade', 'Confiabilidade']) {
		expect((screen.getByRole('button', { name: new RegExp(text) }) as HTMLButtonElement).disabled).toBe(true);
	}
	expect(document.activeElement).toBe(next);

	// E Enter avança para a seguinte.
	await fireEvent.keyDown(window, { key: 'Enter' });
	await screen.findByRole('heading', { name: 'Pergunta 2?' });
});

it('T-09 leads to the result on the last question', async () => {
	const key = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f11';
	stubFetch(
		json(200, quiz({ questions: [question(1)] })),
		json(201, { option_id: key, is_correct: true, answer_key_option_id: key, quiz_status: 'completed' })
	);
	render(Page);
	await screen.findByRole('heading', { name: 'Pergunta 1?' });

	await fireEvent.click(screen.getByRole('button', { name: /Usabilidade/ }));
	await fireEvent.click(screen.getByRole('button', { name: 'Confirmar' }));

	// Na última, "Próxima" vira "Ver resultado" e leva a T-10 (AC 26).
	const see = await screen.findByRole('button', { name: 'Ver resultado' });
	await fireEvent.click(see);
	await waitFor(() => expect(vi.mocked(goto)).toHaveBeenCalledWith(`/sessoes/${quizId}/resultado`));
});
