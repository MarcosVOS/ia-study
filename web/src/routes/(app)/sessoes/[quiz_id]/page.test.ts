// @vitest-environment jsdom
import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { arrangement, regions } from '#lib/testing/arrangement.js';
import { modals, pressEsc, stubDialog } from '#lib/testing/dialog.js';
import { deferred, json, problem, stubFetch } from '#lib/testing/http.js';
import { notice } from '#lib/notice.svelte.js';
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

stubDialog();

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));
vi.mock('$app/state', () => ({ page: { params: { quiz_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4d01' } } }));

afterEach(() => {
	vi.unstubAllGlobals();
	vi.mocked(goto).mockClear();
	// O aviso é estado de módulo: limpo aqui, um teste não lê o que o anterior escreveu.
	notice.clear();
	document.querySelectorAll('dialog').forEach((d) => d.remove());
});

/** Abre a tela e espera a questão que deve abrir. */
async function open(
	body: unknown = quiz(),
	opening = 'Pergunta 1?',
	...answers: (Response | Promise<Response>)[]
): Promise<Request[]> {
	const sent = stubFetch(json(200, body), ...answers);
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
		'button-ghost ⋯',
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
	// A posição é entre as não reportadas (AC 7).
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
	// A barra fica uma atrás do contador: na questão 2 de 2 ela marca 1, porque a que
	// está na tela ainda não foi respondida (AC 7).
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

	// As oito teclas das duas famílias, uma por alternativa (AC 10).
	const texts = ['Usabilidade', 'Manutenibilidade', 'Portabilidade', 'Confiabilidade'];
	for (const [key, text] of [
		['1', texts[0]],
		['2', texts[1]],
		['3', texts[2]],
		['4', texts[3]],
		['a', texts[0]],
		['b', texts[1]],
		['C', texts[2]],
		['D', texts[3]]
	]) {
		await fireEvent.keyDown(window, { key });
		await waitFor(() =>
			expect(
				screen.getByRole('button', { name: new RegExp(text) }).getAttribute('aria-pressed'),
				`a tecla ${key}`
			).toBe('true')
		);
	}
	expect(confirm.disabled).toBe(false);
});

it('T-09 confirms with Enter', async () => {
	const key = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f11';
	const sent = stubFetch(
		json(200, quiz()),
		json(201, { option_id: key, is_correct: true, answer_key_option_id: key, quiz_status: 'in_progress' })
	);
	render(Page);
	await screen.findByRole('heading', { name: 'Pergunta 1?' });

	// Escolhida pelo teclado, Enter confirma sem passar pelo botão (AC 10).
	await fireEvent.keyDown(window, { key: '1' });
	await fireEvent.keyDown(window, { key: 'Enter' });
	await screen.findByRole('button', { name: /Próxima/ });
	await waitFor(() => expect(sent).toHaveLength(2));
	expect(sent[1].method).toBe('POST');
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

	// Frame 10:896: a marca com "Você acertou", nenhuma explicação, e "Próxima".
	const bar = container.querySelector('progress') as HTMLProgressElement;
	const before = bar.value;
	await fireEvent.click(screen.getByRole('button', { name: 'Confirmar' }));

	await screen.findByRole('button', { name: /Próxima/ });
	// Frames 10:791 e 10:896 desenham o mesmo preenchimento de 10:709: responder não
	// anda a barra, que acompanha o contador e só anda em "Próxima" (AC 7).
	expect(bar.value).toBe(before);
	expect(container.querySelector('.why')).toBeNull();
	// Frame 10:896 em ordem de documento: a marca na alternativa certa, as outras sem
	// marca, e "Próxima" no lugar de "Confirmar".
	expect(arrangement(container.ownerDocument.body)).toEqual([
		'a Gestão e Qualidade de Software (progresso salvo) [chevron-left]',
		'button-ghost ⋯',
		'p Questão 1 de 2',
		'progress',
		'h1 Pergunta 1?',
		'button A Usabilidade Você acertou ✓',
		'button B Manutenibilidade',
		'button C Portabilidade',
		'button D Confiabilidade',
		'button-primary Próxima →'
	]);
	// Os cinco estados do AnswerOption: a certa, e as que sobraram em "other".
	expect(screen.getByRole('button', { name: /Usabilidade/ }).dataset.state).toBe('key');
	for (const text of ['Manutenibilidade', 'Portabilidade', 'Confiabilidade']) {
		expect(screen.getByRole('button', { name: new RegExp(text) }).dataset.state).toBe('other');
	}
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
	// Frame 10:791: as duas marcas, o bloco da explicação com a fonte, e "Próxima".
	expect(arrangement(screen.getByRole('heading', { level: 1 }).ownerDocument.body)).toEqual([
		'a Gestão e Qualidade de Software (progresso salvo) [chevron-left]',
		'button-ghost ⋯',
		'p Questão 1 de 2',
		'progress',
		'h1 Pergunta 1?',
		'button A Usabilidade Resposta certa ✓',
		'button B Manutenibilidade Sua resposta ✗',
		'button C Portabilidade',
		'button D Confiabilidade',
		'h2 Por que é A',
		'p A manutenibilidade reúne modificabilidade e testabilidade.',
		'p Fonte: aula-02-qualidade.pdf · página 14 [file-text]',
		'button-primary Próxima →'
	]);
	expect(screen.getByRole('button', { name: /Manutenibilidade/ }).dataset.state).toBe('wrong');
	expect(screen.getByRole('button', { name: /Usabilidade/ }).dataset.state).toBe('key');
	expect(screen.getByRole('button', { name: /Portabilidade/ }).dataset.state).toBe('other');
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
	expect(alert.textContent).toContain('Não foi possível gravar a resposta');
	// A alternativa escolhida fica, e "Tentar de novo" é a mesma confirmação (AC 22).
	expect(screen.getByRole('button', { name: /Manutenibilidade/ }).getAttribute('aria-pressed')).toBe('true');
	const retry = screen.getByRole('button', { name: 'Tentar de novo' });
	stubFetch(
		json(201, {
			option_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f12',
			is_correct: false,
			answer_key_option_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f11',
			explanation: 'Porque sim.',
			citation: { document_name: 'aula-01.pdf', page_number: 1 },
			quiz_status: 'in_progress'
		})
	);
	await fireEvent.click(retry);
	await screen.findByRole('button', { name: /Próxima/ });
});

it('T-09 says nothing is here when the session does not exist', async () => {
	stubFetch(problem(404, 'not_found'));
	render(Page);
	await screen.findByRole('heading', { name: 'Não encontrado' });
	expect(screen.queryByRole('button', { name: 'Confirmar' })).toBeNull();
});

it('T-09 sends a session already completed to the result', async () => {
	// Abrir pelo endereço uma sessão que já acabou não mostra questão nenhuma: o lugar
	// dela é T-10.
	stubFetch(json(200, quiz({ status: 'completed', questions: [] })));
	render(Page);
	await waitFor(() => expect(vi.mocked(goto)).toHaveBeenCalledWith(`/sessoes/${quizId}/resultado`));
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

// ---- encerrar a sessão por T-09 (item 0019, US-17) ---------------------------

/** Abre o menu "⋯" e escolhe "Encerrar sessão", que é como M-05 chega. */
async function chooseEnd(): Promise<HTMLDialogElement> {
	await fireEvent.click(screen.getByRole('button', { name: 'Ações da sessão' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Encerrar sessão' }));
	await waitFor(() => expect(modals.length).toBeGreaterThan(0));
	return modals[modals.length - 1];
}

/** Uma sessão de duas questões com a primeira respondida. */
function halfAnswered() {
	return quiz({
		questions: [
			question(1, {
				answer: {
					option_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f11',
					is_correct: true,
					answer_key_option_id: '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f11'
				}
			}),
			question(2)
		],
		answered_count: 1,
		correct_count: 1
	});
}

it('T-09 offers Encerrar sessão in the menu', async () => {
	await open();

	await fireEvent.click(screen.getByRole('button', { name: 'Ações da sessão' }));

	// As duas entradas que as frames desenham, na ordem delas, as duas habilitadas:
	// "Encerrar sessão" chegou no item 0019 e "Questão com problema" no item 0020.
	const items = [...document.querySelectorAll('.menu-items button')] as HTMLButtonElement[];
	expect(items.map((b) => b.textContent?.trim())).toEqual([
		'Questão com problema',
		'Encerrar sessão'
	]);
	expect(items[0].disabled).toBe(false);
	expect(items[1].disabled).toBe(false);
});

it('M-05 is arranged as the design draws it', async () => {
	const requests = await open(halfAnswered(), 'Pergunta 2?');

	const dialog = await chooseEnd();

	// Frame 16:890, em ordem de documento: o título, a frase do que foi respondido e do
	// que volta a ser inédito, a linha que lembra que sair não encerra, e as duas ações
	// numa linha, "Cancelar" primeiro.
	expect(arrangement(dialog)).toEqual([
		'h2 Encerrar a sessão?',
		'p Você respondeu 1 de 2. As respostas ficam no histórico; a questão sem resposta volta a ser inédita.',
		'p Para parar e continuar depois, não precisa encerrar: só saia da tela.',
		'button-secondary Cancelar',
		'button-primary Encerrar sessão'
	]);
	expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Cancelar' }));
	// A frame desenha as duas ações numa linha só, alinhadas à direita, e não empilhadas
	// como as três de M-04: um arranjo plano não distingue as duas composições.
	const body = dialog.querySelector('.modal-body') as HTMLElement;
	expect(regions(body)).toEqual(['heading-h2', 'body-m', 'body-m', 'modal-actions']);
	const actions = body.querySelector('.modal-actions') as HTMLElement;
	expect(actions.className).not.toContain('stacked');
	expect(regions(actions)).toEqual(['button', 'button']);
	// Abrir a modal não chama rota nenhuma.
	expect(requests).toHaveLength(1);
});

it('M-05 agrees with how many questions are left', async () => {
	// A frase é lida justamente quando falta pouco: uma questão sozinha é singular.
	await open(halfAnswered(), 'Pergunta 2?');

	const dialog = await chooseEnd();

	expect(dialog.textContent?.replace(/\s+/g, ' ')).toContain(
		'a questão sem resposta volta a ser inédita'
	);
});

it('M-05 says the session goes away when nothing was answered', async () => {
	await open();

	const dialog = await chooseEnd();

	// docs/wireframes.md M-05: sem nenhuma resposta não há histórico a guardar, e o
	// texto diz que a sessão vai ser apagada (RF-32).
	const text = dialog.textContent?.replace(/\s+/g, ' ') ?? '';
	expect(text).toContain('a sessão vai ser apagada');
	expect(text).not.toContain('ficam no histórico');
	// Duas ou mais concordam no plural, que é o outro lado da concordância acima.
	expect(text).toContain('as 2 questões sem resposta voltam a ser inéditas');
});

it('T-09 ends the session and lands on T-06', async () => {
	const requests = await open(
		halfAnswered(),
		'Pergunta 2?',
		new Response(null, { status: 204 })
	);

	await chooseEnd();
	await fireEvent.click(screen.getByRole('button', { name: 'Encerrar sessão' }));

	await waitFor(() => expect(vi.mocked(goto)).toHaveBeenCalledWith(`/disciplinas/${subjectId}`));
	const ending = requests.find((r) => r.method === 'PATCH');
	expect(ending).toBeTruthy();
	expect(new URL(ending!.url).pathname).toBe(`/api/quizzes/${quizId}`);
	expect(await ending!.clone().json()).toEqual({ status: 'completed' });
	// Alcançada sem recarregar a página, T-06 ainda tem o aviso para ser lido.
	expect(notice.text).toBe('Sessão encerrada');
});

it('M-05 disables the end while it is in flight', async () => {
	const pending = deferred();
	const requests = await open(halfAnswered(), 'Pergunta 2?', pending.promise);

	const dialog = await chooseEnd();
	const confirm = screen.getByRole('button', { name: 'Encerrar sessão' });
	await fireEvent.click(confirm);

	await waitFor(() => expect(confirm.getAttribute('aria-busy')).toBe('true'));
	expect((confirm as HTMLButtonElement).disabled).toBe(true);
	// Um segundo clique enquanto a chamada corre não manda uma segunda requisição.
	await fireEvent.click(confirm);
	expect(requests.filter((r) => r.method === 'PATCH')).toHaveLength(1);

	pending.resolve(new Response(null, { status: 204 }));
	await waitFor(() => expect(dialog.open).toBe(false));
});

it('M-05 reports an end that failed', async () => {
	const requests = await open(
		halfAnswered(),
		'Pergunta 2?',
		problem(500, 'internal_error'),
		new Response(null, { status: 204 })
	);

	const dialog = await chooseEnd();
	await fireEvent.click(screen.getByRole('button', { name: 'Encerrar sessão' }));

	// A modal fica aberta com a falha, e o aluno continua na questão.
	const alert = await within(dialog).findByRole('alert');
	expect(alert.textContent).toContain('Não foi possível encerrar');
	expect(dialog.open).toBe(true);
	expect(screen.getByRole('heading', { name: 'Pergunta 2?' })).toBeTruthy();
	expect(vi.mocked(goto)).not.toHaveBeenCalled();
	expect(notice.text).toBe('');

	// A ação vira "Tentar de novo", como em M-02 e como o wireframe prescreve, manda de
	// novo, e desta vez vai.
	expect(within(dialog).queryByRole('button', { name: 'Encerrar sessão' })).toBeNull();
	const confirm = within(dialog).getByRole('button', { name: 'Tentar de novo' });
	expect((confirm as HTMLButtonElement).disabled).toBe(false);
	await fireEvent.click(confirm);
	await waitFor(() => expect(requests.filter((r) => r.method === 'PATCH')).toHaveLength(2));
	await waitFor(() => expect(vi.mocked(goto)).toHaveBeenCalledWith(`/disciplinas/${subjectId}`));
});

it('M-05 closes without ending', async () => {
	const requests = await open(halfAnswered(), 'Pergunta 2?');

	const dialog = await chooseEnd();
	await fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));

	await waitFor(() => expect(dialog.open).toBe(false));
	expect(requests.some((r) => r.method === 'PATCH')).toBe(false);
	expect(vi.mocked(goto)).not.toHaveBeenCalled();

	// Esc faz o mesmo: o navegador fecha, e nada é encerrado.
	const again = await chooseEnd();
	pressEsc(again);
	await waitFor(() => expect(again.open).toBe(false));
	expect(requests.some((r) => r.method === 'PATCH')).toBe(false);
});

// ---- M-06 Reportar questão (item 0020) --------------------------------------

/** Abre o menu "⋯" e escolhe "Questão com problema". */
async function openReport(): Promise<void> {
	await fireEvent.click(screen.getByRole('button', { name: 'Ações da sessão' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Questão com problema' }));
	await screen.findByRole('heading', { name: 'Questão com problema' });
}

it('T-09 opens the report modal from the menu', async () => {
	// Antes de responder (AC 1).
	await open();
	await openReport();
	expect(screen.getByRole('radio', { name: 'Gabarito errado' })).toBeTruthy();
	await fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));

	// E depois de responder, com a correção na tela: a entrada é a mesma.
	const key = '0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4f11';
	stubFetch(
		json(200, quiz()),
		json(201, { option_id: key, is_correct: true, answer_key_option_id: key, quiz_status: 'in_progress' })
	);
	render(Page);
	await screen.findAllByRole('heading', { name: 'Pergunta 1?' });
	await fireEvent.click(screen.getAllByRole('button', { name: /Usabilidade/ })[0]);
	await fireEvent.click(screen.getAllByRole('button', { name: 'Confirmar' })[0]);
	await screen.findByRole('button', { name: /Próxima/ });
	await fireEvent.click(screen.getAllByRole('button', { name: 'Ações da sessão' })[0]);
	expect(screen.getAllByRole('button', { name: 'Questão com problema' })[0]).toBeTruthy();
});

it('T-09 moves to the next question after a report', async () => {
	const sent = stubFetch(json(200, quiz()), json(201, { quiz_status: 'in_progress' }));
	render(Page);
	await screen.findByRole('heading', { name: 'Pergunta 1?' });
	await openReport();
	// A sessão não é relida: o que a tela precisa saber vem da resposta do reporte.
	await fireEvent.click(screen.getByRole('radio', { name: 'Fora do material' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Reportar e pular' }));

	await screen.findByRole('heading', { name: 'Pergunta 2?' });
	expect(screen.queryByRole('heading', { name: 'Pergunta 1?' })).toBeNull();
	// O contador passa a ser de uma só: a reportada saiu da sessão (invariante 18).
	expect(screen.getByText('Questão 1 de 1')).toBeTruthy();
	expect(sent).toHaveLength(2);
	expect(sent[1].method).toBe('POST');
	expect(sent[1].url).toContain('/report');
	// O aviso de sucesso é a região viva do layout, que a tela só escreve (item 0009).
	expect(notice.text).toBe('Questão reportada');
	expect(vi.mocked(goto)).not.toHaveBeenCalled();
});

it('T-09 leads to the result when the report ends the session', async () => {
	// A última sem resposta reportada conclui a sessão, e a resposta do reporte diz isso
	// (AC 8, RF-30).
	stubFetch(
		json(200, quiz({ questions: [question(1)] })),
		json(201, { quiz_status: 'completed' })
	);
	render(Page);
	await screen.findByRole('heading', { name: 'Pergunta 1?' });
	await openReport();
	await fireEvent.click(screen.getByRole('radio', { name: 'Confusa' }));
	await fireEvent.click(screen.getByRole('button', { name: 'Reportar e pular' }));

	await waitFor(() => expect(vi.mocked(goto)).toHaveBeenCalledWith(`/sessoes/${quizId}/resultado`));
});

it('M-06 cancels without reporting', async () => {
	const sent = await open();
	await fireEvent.click(screen.getByRole('button', { name: /Usabilidade/ }));
	await openReport();
	await fireEvent.click(screen.getByRole('radio', { name: 'Confusa' }));

	await fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));

	// Nada foi gravado, a questão é a mesma e a alternativa escolhida continua escolhida.
	expect(sent).toHaveLength(1);
	expect(screen.getByRole('heading', { name: 'Pergunta 1?' })).toBeTruthy();
	expect(screen.getByRole('button', { name: /Usabilidade/ }).getAttribute('aria-pressed')).toBe('true');
	expect((screen.getByRole('button', { name: 'Confirmar' }) as HTMLButtonElement).disabled).toBe(false);
});
