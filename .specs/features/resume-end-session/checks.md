# 0019 Retomar e encerrar sessão checks

Profile: ui
Plan: `.specs/features/resume-end-session/plan.md`

29 checks in 4 slices · 2 one-way doors · 0 open

Uma coisa mudou no plano depois de aprovado, e a mudança está lá: o AC 9 dizia que um
`status` fora do enum responde `400 malformed_request`. O código diz outra coisa. Não há
middleware de validação do contrato nesta API - quem decide é o handler -, e o precedente
da rota de responder é `422 validation_failed` com erro de campo
(`quizzes_test.go:359`, item 0018). O `400` fica com o id que não é uuid e com o corpo que
não é JSON, que é onde o `RequestErrorHandlerFunc` responde
(`api/internal/adapters/in/http/http.go:96`). O critério virou dois, e a numeração do
plano andou um.

Dois estados de M-05 não têm frame: "encerrando" e "falha ao encerrar". A decisão
registrada no plano é construí-los sobre o estado análogo de M-02, que já está desenhado e
implementado, e deixar o desenho como dívida no item 0027 - que este item estende, porque
chegou com dois estados a mais do que os seis que ele já devia.

A rodada 1 da verificação falhou, e isto foi corrigido com os achados dela:

- A composição não era afirmada em nenhuma das três superfícies novas. `arrangement()` é
  uma lista plana em ordem de documento e não distingue uma linha de duas regiões dos
  mesmos elementos empilhados - quem faz isso é `regions()`. O bloco da sessão ganhou um
  caso próprio em `session-card.test.ts`, ao lado do laço que já afirmava
  `['text','actions']` nas outras três variantes e fazendo a mesma afirmação, e M-05 e M-04
  passaram a afirmar que uma desenha as ações numa linha e a outra empilhadas.
- Onde o bloco fica na T-06 não era afirmado: a frame o põe entre o título e "Praticar", e
  agora C22 confere isso.
- O ramo "sem nenhuma resposta, apaga a sessão" não tinha caso na própria camada, só na
  borda HTTP, o que deixava uma linha de Test policy sem cumprir. C3 ganhou esse proof.
- A citação de C15 estava errada: a frame `10:709` desenha o "⋯" fechado, então quem lista
  as duas entradas e a ordem delas é o `docs/wireframes.md`, não a frame.
- Concordância quebrada em texto que o aluno lê: com uma questão sobrando, M-05 dizia "as 1
  questão sem resposta voltam". Agora o singular concorda, afirmado em C16; o plural fica
  com a prova de C17, que lê a frase da sessão sem nenhuma resposta.
- O `docs/wireframes.md` prescreve "Tentar de novo" na falha de M-05, e o código mantinha
  "Encerrar sessão". Quem estava errado era o código - e o AC 16, que o ratificou: o
  análogo que o próprio plano cita é M-02, e M-02 troca o rótulo. O critério e C20 agora
  dizem o que o wireframe diz.

As quatro frames que existem foram abertas numa sessão só (L-019), pelo navegador: o MCP
do Figma esgotou as chamadas do plano Starter na primeira leitura. A leitura trouxe o node
id que faltava - M-05 é `16:890` - e a variante que o bloco da sessão usa: o set
`SessionCard` tem `In progress`, `Preparing`, `Failed` e `Exhausted`, e a instância `9:388`
de T-06 está em `In progress` (L-001).

## Checks

### S1 - a sessão encerra · 10 files · 157 KB · ~40k

**C1** - `PATCH /api/quizzes/{quiz_id}` com `{"status":"completed"}` numa sessão em andamento com respostas responde `204`, e a sessão fica `completed` com `completed_at` preenchido (AC 1, door 1)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestUpdateQuiz/ends_a_session_with_answers' -count=1`

**C2** - Encerrar tira da sessão as `quiz_questions` sem resposta e mantém as respondidas com a resposta de cada uma (AC 2, door 2)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestUpdateQuiz/removes_the_questions_with_no_answer' -count=1`

**C3** - Encerrar uma sessão sem nenhuma resposta apaga a sessão e responde `204`: não sobra linha em `quizzes` nem em `quiz_questions`, e as questões dela voltam todas a ser inéditas (AC 3, door 2)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestUpdateQuiz/deletes_a_session_with_no_answers' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestEndQuiz/deletes_a_session_nobody_answered' -count=1`

**C4** - O encerramento trava a linha de `quizzes` antes de ler: com a linha segura por outra transação nada é apagado, e o estado que ela deixa é o que o encerramento lê e recusa (AC 4, invariante 16)
Proof: `go -C api test ./internal/app/quiz -run 'TestEndQuiz/locks_the_quiz_before_reading' -count=1`

**C5** - Dois encerramentos simultâneos da mesma sessão concluem uma vez só: um aceita e o outro recebe `ErrQuizNotInProgress` (AC 4, AC 7)
Proof: `go -C api test ./internal/app/quiz -run 'TestEndQuizRaces/same_quiz_twice' -count=1`

**C6** - As questões que ficaram sem resposta voltam a ser inéditas: `UnseenQuestions` dos mesmos PDFs volta a devolvê-las depois do encerramento, e não devolve as respondidas (AC 5, RF-32)
Proof: `go -C api test ./internal/app/quiz -run 'TestEndQuiz/unanswered_questions_become_unseen_again' -count=1`

**C7** - Depois de encerrar, a disciplina aceita uma preparação nova, sem `409 quiz_in_progress` (AC 6, invariante 8)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestUpdateQuiz/frees_the_subject_for_a_new_session' -count=1`

**C8** - Uma sessão que não está em andamento responde `409 quiz_not_in_progress` (AC 7)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestUpdateQuiz/quiz_not_in_progress' -count=1`

**C9** - A rota responde `404 not_found` para um `quiz_id` de outro aluno, no teste de isolamento do contrato, que monta a requisição a partir da operação declarada (AC 8, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractIsolation' -count=1`

**C10** - A rota responde `401 unauthenticated` sem sessão de login, no teste de segurança do contrato (RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractSecurity' -count=1`

**C11** - Um corpo sem `status`, e um com um valor fora do enum `completed`, são recusados com `422 validation_failed` e `field: status` (AC 9, door 1)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestUpdateQuiz/refuses_a_status_it_does_not_implement' -count=1`

**C12** - Um `quiz_id` que não é uuid e um corpo que não é JSON são recusados com `400 malformed_request` (AC 10)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestUpdateQuiz/malformed' -count=1`

**C13** - Na sua própria camada, o encerramento recusa uma sessão fora de `in_progress` e uma de outro aluno sem escrever nem apagar nada (AC 7, AC 8, Test policy)
Proof: `go -C api test ./internal/app/quiz -run 'TestEndQuiz/refuses_a_session_that_is_not_in_progress' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestEndQuiz/refuses_a_session_of_another_student' -count=1`

**C14** - Na camada do Postgres, a remoção tira só as questões da sessão que não têm resposta, e deixa de pé as respondidas e as de outra sessão (door 2, Test policy)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestDeleteUnansweredQuizQuestions' -count=1`

### S2 - encerrar por T-09 · 4 files · 39 KB · ~10k

**C15** - O menu "⋯" de T-09, que a frame `10:709` desenha fechado no fim da linha de volta, oferece "Encerrar sessão" habilitada e "Questão com problema" ainda desabilitada, nessa ordem (AC 11, `docs/wireframes.md` T-09, que é quem lista as duas entradas)
Proof: `npm --prefix web test -- -t "T-09 offers Encerrar sessão in the menu"`

**C16** - M-05 abre no arranjo da frame `16:890`: o título "Encerrar a sessão?", a frase com as respondidas e as que voltam a ser inéditas, a linha "Para parar e continuar depois, não precisa encerrar: só saia da tela." e as ações numa linha, "Cancelar" secundário e "Encerrar sessão" primário (AC 12, L-001)
Proof: `npm --prefix web test -- -t "M-05 is arranged as the design draws it"`
Proof: `npm --prefix web test -- -t "M-05 agrees with how many questions are left"`

**C17** - Numa sessão sem nenhuma resposta, M-05 diz que a sessão vai ser apagada, no lugar da frase sobre o histórico (AC 13)
Proof: `npm --prefix web test -- -t "M-05 says the session goes away when nothing was answered"`

**C18** - Confirmado o encerramento por T-09, a tela chama `PATCH /api/quizzes/{quiz_id}` com `{"status":"completed"}` uma vez e leva a T-06 da disciplina da sessão com o aviso "Sessão encerrada" (AC 14)
Proof: `npm --prefix web test -- -t "T-09 ends the session and lands on T-06"`

**C19** - Enquanto a chamada está em curso, "Encerrar sessão" fica desabilitado e um segundo clique não manda uma segunda requisição (AC 15, com a forma que M-02 dá ao mesmo estado; item 0027)
Proof: `npm --prefix web test -- -t "M-05 disables the end while it is in flight"`

**C20** - Um encerramento que falha mostra "não foi possível encerrar" e troca a ação por "Tentar de novo", habilitada e sem fechar a modal, que é a forma que M-02 dá ao mesmo estado e o que `docs/wireframes.md` M-05 prescreve (AC 16; item 0027)
Proof: `npm --prefix web test -- -t "M-05 reports an end that failed"`

**C21** - "Cancelar" e Esc fecham M-05 sem chamar a rota, e "Cancelar" tem o foco inicial (AC 17)
Proof: `npm --prefix web test -- -t "M-05 closes without ending"`

### S3 - retomar e encerrar por T-06 · 4 files · 99 KB · ~25k

**C22** - Com uma sessão em andamento, T-06 mostra o bloco no arranjo da frame `9:334` (instância `9:388`, variante `Status=In progress`): o título "Sessão em andamento · `tipo`", a linha "`respondidas` de `questões` respondidas, faltam `faltam`", a barra, e à direita "Encerrar sessão" fantasma e "Retomar" primária (AC 18, L-001)
Proof: `npm --prefix web test -- -t "T-06 shows the session in progress"`
Proof: `npm --prefix web test -- -t "T-06 arranges the session block as the design draws it"`
Proof: `npm --prefix web test -- -t "SessionCard draws the session in progress as the design draws it"`
Proof: `npm --prefix web test -- -t "SessionCard names the kind of session it is"`

**C23** - A barra do bloco marca `answered_count` sobre `question_count`: numa sessão de 4 de 10 respondidas, `value` 4 e `max` 10, a mesma proporção da linha de contagem (AC 19)
Proof: `npm --prefix web test -- -t "T-06 draws the session bar on what is answered"`

**C24** - "Retomar" leva a `/sessoes/{quiz_id}`, que abre na primeira questão sem resposta (AC 20)
Proof: `npm --prefix web test -- -t "T-06 resumes the session"`

**C25** - "Encerrar sessão" no bloco abre M-05 e, confirmado, deixa o aluno em T-06 sem o bloco da sessão e com o aviso "Sessão encerrada" (AC 21)
Proof: `npm --prefix web test -- -t "T-06 ends the session from the block"`

**C26** - Sem sessão em andamento, T-06 não mostra o bloco da sessão, e "Nova sessão" segue levando a T-07 (AC 22)
Proof: `npm --prefix web test -- -t "T-06 shows no session block without a session"`

### S4 - retomar e encerrar por M-04 · 1 file · 3 KB · ~1k

**C27** - Com uma sessão em andamento, M-04 abre com "Retomar sessão" e "Encerrar e criar outra" habilitadas, no arranjo da frame `16:908` (AC 23, L-001)
Proof: `npm --prefix web test -- -t "M-04 offers both ways out of the session"`

**C28** - "Retomar sessão" em M-04 leva a `/sessoes/{quiz_id}` (AC 24)
Proof: `npm --prefix web test -- -t "M-04 resumes the session"`

**C29** - "Encerrar e criar outra" abre M-05 no lugar de M-04 e, confirmado o encerramento, leva a T-07 sem passar por T-06 (AC 25)
Proof: `npm --prefix web test -- -t "M-04 ends the session and goes on to T-07"`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `PATCH /api/quizzes/{quiz_id}` statuses (6) | 204 C1 · 400 C12 · 401 C10 · 404 C9 · 409 C8 · 422 C11 | - |
| one-way doors (2) | door 1 C1 e C11 · door 2 C2, C3 e C14 | - |
| o que o encerramento faz com as linhas (3) | as sem resposta saem C2 e C14 · as respondidas ficam C2 · a sessão sem nenhuma resposta some C3 | - |
| transições de `quizzes.status` (2) | `in_progress` para `completed` C1 · a sessão sem resposta deixa de existir, em vez de transitar C3 | - |
| as três portas de entrada do encerramento (3) | T-09 C18 · T-06 C25 · M-04 C29 | - |
| destinos depois de encerrar (2) | T-06 com o aviso C18 e C25 · T-07 vindo de M-04 C29 | - |
| M-05 states (5) | sucesso C16 · sessão sem nenhuma resposta C17 · encerrando C19 · falha ao encerrar C20 · fechada sem agir C21 | - |
| T-06 states que este item acrescenta (2) | com sessão em andamento C22 · sem sessão em andamento C26 | - |
| M-04 states que este item muda (1) | sessão em andamento, com as duas saídas C27 | - |
| screens compared with a binding frame (4 frames) | `9:334` com a instância `9:388` C22 · `10:709` C15 · `16:890` C16 · `16:908` C27 | - |
| states with no frame of their own (2) | M-05 encerrando C19 · M-05 falha ao encerrar C20, cada um comparado com o análogo de M-02 e devido no item 0027 | - |
| recusas na própria camada (2) | sessão fora de `in_progress` C13 · sessão de outro aluno C13 | - |
| ramos do encerramento na própria camada (2) | com resposta, conclui e tira as sem resposta C6 · sem nenhuma resposta, apaga a sessão C3 | - |
| composição das superfícies novas (3) | bloco da T-06, uma linha de duas regiões C22 · M-05, ações numa linha C16 · M-04, ações empilhadas C27 - cada uma afirmada com `regions()`, que é o que distingue uma linha de dois blocos empilhados | - |
| onde o bloco da sessão fica na T-06 (1) | entre o título da disciplina e "Praticar" C22 | - |

- Claims naming a status code, route or response shape: C1, C2, C3, C7, C8, C9, C10, C11, C12 - cada um tem um proof que cruza a borda HTTP, e C2, C3 e C14 leem o banco depois
- Nenhum outro check reivindica mais do que o caso que o seu proof exercita

## Test policy

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decide, alcançado por uma borda | um na borda **e** um na sua própria camada | o contrato na borda; um caso afirmado por linha da tabela de decisão na própria camada |
| Decide, não alcançado por uma borda | um na sua própria camada | um caso afirmado por linha da tabela de decisão |
| Entrada que não decide nada | um na borda | a entrada aceita, cada entrada recusada, cada caminho de erro |
| Instrumentação, repasses | nenhum próprio | coberto pelo proof de quem o consome |

Evidence:

- `api/internal/app/quiz/end.go` (new): decide entre recusar (fora de `in_progress`, de outro aluno) e, aceitando, entre apagar a sessão e concluí-la tirando as questões sem resposta - 4 pontos de ramificação -> decide, alcançado pela borda HTTP, com um caso afirmado por linha na própria camada (C13 as duas recusas, C6 o ramo com resposta, C3 o ramo sem nenhuma, C4 e C5 a trava)
- `api/internal/adapters/in/http/quizzes.go`: ganha o handler do `PATCH`, que decide entre `204`, `409`, `404` e `422` por `status` - 4 linhas de tabela -> decide, na borda (C1, C8, C9, C11)
- `api/internal/adapters/out/postgres/quizzes.go` e `queries/quizzes.sql`: a remoção decide quais linhas saem, pelo `NOT EXISTS` da resposta -> decide, alcançado pela borda (C14)
- `web/src/lib/components/end-session-modal.svelte` (new): decide entre quatro estados - texto com respostas, texto sem nenhuma, encerrando e falha -> decide, na sua própria camada (C16, C17, C19, C20)
- `web/src/lib/components/session-card.svelte`: ganha a variante `In progress`, que é uma quarta linha da tabela que ele já decide -> decide, na sua própria camada, com o caso novo da variante em `session-card.test.ts` (C22, L-018)
- `web/src/lib/components/quiz-in-progress-modal.svelte`: as duas ações deixam de ser `disabled` e passam a decidir destino -> decide, na sua própria camada (C27, C28, C29)
- `api/internal/domain/quiz/quiz.go`: nenhum erro novo - `ErrQuizNotInProgress` e `ErrQuizNotFound` já existem -> sem código novo que decida
- analogia mais próxima no repositório: `api/internal/app/quiz/answer.go` e `answer_test.go`, mesma forma (recusas numa transação com a linha de `quizzes` travada), já provado nessa camada com um caso por recusa

Cost: 6 proofs na própria camada em 4 arquivos. Sem essas linhas, 4 tabelas de decisão ficam provadas só por um caminho que passa por elas.

## Swept

- validation: C11 - o `status` fora do enum, e C12 para o que nem chega a decodificar
- failure modes: C20 - a falha do encerramento na tela, e C8 na API
- idempotency: C5 e C8 - encerrar duas vezes conclui uma vez só, e a segunda chamada recebe `409 quiz_not_in_progress`; C19 impede a segunda requisição pela tela
- authorization: C9 e C10 - o caminho de posse e o teste de segurança do contrato, os mesmos das outras rotas
- concurrency: C4 e C5 - a trava da linha da sessão, e dois encerramentos simultâneos
- data lifecycle: C2, C3 e C6 - o que o encerramento apaga, e o que volta a ser inédito por não estar mais preso a uma sessão em andamento
- dependency failure: n/a - não há dependência externa neste caminho: encerrar não chama IA, não lê PDF e não mexe no objeto armazenado
- state transitions: C1 e C3 - `in_progress` para `completed`, e a sessão sem resposta que some em vez de transitar
- observability: existing - toda requisição já carrega `request_id` e span (ADR-0015), e nada aqui pede métrica nova

## Handoff

- S1 = 40k, no contrato, na API e no banco; S2 entra em 50k; S3 em 75k; S4 fecha em 76k, abaixo do orçamento de 150k - um builder, sem corte
- Mechanism: one builder

Fora dos checks, mas dentro da entrega, porque o `CLAUDE.md` pede: o item 0027 do backlog
ganha os dois estados de M-05 que não têm frame, e `docs/backlog/README.md` marca o 0019
como feito no mesmo pull request.
