# 0018 Responder questão checks

Profile: ui
Plan: `.specs/features/answer-question/plan.md`

45 checks in 3 slices · 5 one-way doors · 0 open

A rodada 2 também falhou, em trê pontos mais finos, e isto foi corrigido:

- O "⋯" era um botão secundário com caixa, e as três frames desenham os pontos soltos. A
  comparação foi feita contra um controle: a própria frame de T-06 desenha os dois tipos -
  com caixa no menu da disciplina, sem caixa nas linhas de PDF -, e T-09 ficou com o segundo.
  Virou `button-ghost`, como a linha de PDF.
- A barra de progresso andava ao confirmar, e as frames a desenham no mesmo lugar antes e
  depois. É o mesmo raciocínio do contador, do lado dele: a barra conta as questões atrás
  da que está na tela. Nenhum check conseguia ver isso, porque o `arrangement()` imprime
  `progress` sem valor - a prova lê a barra dos dois lados da confirmação.
- O mutante que sobrou no C44 mostrou que o `req.Body == nil` dos handlers é inalcançável
  por HTTP: um corpo `null` é recusado com 422 pela validação do próprio contrato, antes do
  handler. A prova afirma o 422, que é o que o cliente recebe, e a linha defensiva fica
  declarada como não coberta - os itens 0011 e 0017 têm a mesma linha, pela mesma razão.

A rodada 1 da verificação falhou, e isto foi corrigido com os seus achados:

- T-09 não tinha o menu "⋯" que as três frames desenham, e o arranjo do C10 fixava a
  composição sem ele. O menu está lá, com as duas entradas desabilitadas até os itens 0019
  e 0020, e o arranjo passou a exigi-lo.
- O estado de falha ao gravar não era o do AC 22: a tela mostrava a mensagem genérica e não
  tinha "Tentar de novo". Agora diz "Não foi possível gravar a resposta" e oferece a mesma
  confirmação, com a alternativa escolhida mantida.
- A linha de contagens de T-10 levava ✓ e ✗, que a frame `10:980` não desenha. Saíram do
  código e do `docs/wireframes.md`, que é corrigido na mesma mudança (`CLAUDE.md`).
- Dois mutantes sobreviviam: `remaining_count` voltando a ser a contagem de questões, e o
  Enter deixando de confirmar. C42 e C43 são os checks que os matam, e eu injetei os dois de
  novo para conferir.
- O `400 malformed_request` das duas rotas não tinha prova (C44), e `ErrQuestionOutOfOrder` e
  `ErrInvalidOption` não tinham caso na própria camada (C45), o que deixava duas linhas de
  Test policy sem cumprir.
- O arranjo dos estados de acerto e de erro agora é afirmado, com os cinco estados do
  `AnswerOption`, e não só os textos.
- Achado pelo próprio arranjo novo: depois de responder, o contador pulava para a questão
  seguinte enquanto a tela ainda mostrava a respondida. As frames mostram o mesmo número
  antes e depois, e o código passou a contar a questão que está na tela.

C41 was written after the plan was approved, with what the code said: the SQL of
`UnseenQuestions` carries a comment from item 0017 saying that the answered half of
"questão inédita" joins its exclusion **here**, and without it the first preparation after
a session would hand back a question the student has already answered. It is an obligation
this item creates by creating answers, not a capability nobody asked for, so it is a check
and not an `Out of scope` row.

Seis estados de tela não têm frame: T-09 carregando, falha ao carregar e falha ao gravar, e
T-10 carregando, falha ao carregar e "sem erro". A decisão do usuário foi construí-los sobre o
estado análogo que o item 0017 já desenhou - `78:1083` para o carregamento e `80:1168` para a
falha - e registrar o desenho das frames como dívida, no item 0027 do backlog. Os checks
desses seis estados comparam a tela com o análogo e com o que a tela mostra; o que eles não
alcançam é a composição que só a frame própria fixaria, e é isso que o item 0027 paga.

As quatro frames que existem foram abertas numa sessão só (L-019), e a leitura corrigiu a
lista de `CLAUDE.md`, que não rotula as três da T-09: `10:791` é **depois de um erro** e
`10:896` é **depois de um acerto**.

## Checks

### S1 - a sessão abre na questão certa · 9 files · 90 KB · ~23k

**C1** - A migração cria `answers` com índice único em `quiz_question_id`, e o banco recusa uma segunda resposta para a mesma questão da sessão (door 1, invariante 14, RF-27)
Proof: `go -C api test ./migrations -run 'TestAnswersMigrationIndexes/one_answer_per_quiz_question' -count=1`

**C2** - O banco recusa uma resposta cuja alternativa é de outra questão, e uma cuja questão não é a da `quiz_questions` apontada, pelas chaves compostas (door 2, invariante 15)
Proof: `go -C api test ./migrations -run 'TestAnswersMigrationConstraints/option_of_another_question' -count=1`
Proof: `go -C api test ./migrations -run 'TestAnswersMigrationConstraints/question_mismatch' -count=1`

**C3** - `answers.is_correct` e `answers.answered_at` são `NOT NULL`, e apagar o PDF da questão apaga a resposta em cascata (door 3, `docs/data-model.md#answers`)
Proof: `go -C api test ./migrations -run 'TestAnswersMigrationSchema' -count=1`
Proof: `go -C api test ./migrations -run 'TestAnswersMigrationConstraints/cascade' -count=1`

**C4** - Desfazer e refazer a última migração apaga e recria `answers`, deixando as tabelas do item 0017 de pé
Proof: `go -C api test ./migrations -run 'TestDownOneThenUp' -count=1`

**C5** - `GET /api/quizzes/{quiz_id}` responde `200` com as questões da sessão em ordem de `position`, todas de uma vez, sem cursor nem paginação (AC 1, ADR-0014)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestGetQuiz/in_position_order' -count=1`

**C6** - A resposta da rota não traz `is_answer_key` em nenhuma alternativa, nem `explanation` nem `citation` numa questão sem resposta (AC 2, door 4)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestGetQuiz/hides_the_answer_key' -count=1`

**C7** - Uma questão já respondida traz `answer` com `option_id`, `is_correct`, `answer_key_option_id`, `explanation` e `citation`, também quando a resposta está certa (door 5, AC 2)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestGetQuiz/answered_question_carries_the_explanation' -count=1`

**C8** - As duas rotas respondem `404 not_found` para um id de outro aluno, no teste de isolamento do contrato, que monta as requisições a partir dele (AC 3, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractIsolation' -count=1`

**C9** - As duas rotas respondem `401 unauthenticated` sem sessão, no teste de segurança do contrato, que monta uma requisição para cada operação declarada (AC 3, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractSecurity' -count=1`

**C10** - T-09 abre na primeira questão sem resposta, com o enunciado e as quatro alternativas, no arranjo da frame `10:709`, em ordem de documento e com os ícones de cada ação (AC 4, L-001, L-025)
Proof: `npm --prefix web test -- -t "T-09 opens on the question that is missing an answer"`
Proof: `npm --prefix web test -- -t "T-09 is arranged as the design draws it"`

**C11** - Enquanto a sessão é lida, T-09 mostra linhas de espera no lugar da questão e nenhuma alternativa (AC 5, com a forma que `78:1083` dá ao mesmo estado em T-07; item 0027)
Proof: `npm --prefix web test -- -t "T-09 waits for the session"`

**C12** - Uma leitura que falha mostra "não foi possível carregar" e um "Tentar de novo" que lê de novo (AC 6, com a forma que `80:1168` dá ao mesmo estado em T-07; item 0027)
Proof: `npm --prefix web test -- -t "T-09 reports a read that failed"`

**C13** - T-09 mostra "Questão N de M" com a posição entre as não reportadas, e a barra em `value` N-1 sobre `max` M - uma atrás do contador (AC 7)
Proof: `npm --prefix web test -- -t "T-09 says which question of how many"`

**C14** - O caminho de volta diz "(progresso salvo)" e leva a T-06 sem encerrar a sessão (AC 8, US-16)
Proof: `npm --prefix web test -- -t "T-09 goes back without ending the session"`

**C15** - Sem alternativa escolhida "Confirmar" fica desabilitado, e escolher uma o habilita (AC 9)
Proof: `npm --prefix web test -- -t "T-09 refuses to confirm with nothing chosen"`

**C16** - As teclas 1 a 4 e A a D escolhem a alternativa daquela posição e Enter confirma (AC 10)
Proof: `npm --prefix web test -- -t "T-09 answers from the keyboard"`

### S2 - responder e ver a correção · 6 files · 40 KB · ~10k

**C17** - `POST /api/quiz_questions/{id}/answer` responde `201` com `is_correct` igual ao `is_answer_key` da alternativa escolhida, gravado na mesma transação (AC 11, RF-28)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion/correct' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion/wrong' -count=1`

**C18** - Num acerto o `AnswerResult` traz `answer_key_option_id` e não traz `explanation` nem `citation` (AC 12, door 5, RF-29)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion/correct_carries_no_explanation' -count=1`

**C19** - Num erro o `AnswerResult` traz `answer_key_option_id`, `explanation` e `citation` com o nome do PDF e o número da página (AC 13, RF-29, US-15)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion/wrong_carries_the_citation' -count=1`

**C20** - Confirmar de novo a mesma questão responde `409 answer_exists` e deixa a resposta gravada como estava (AC 14, RF-27)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion/answer_exists' -count=1`

**C21** - Responder uma questão que não é a primeira sem resposta responde `409 question_out_of_order` (AC 15, RF-26)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion/question_out_of_order' -count=1`

**C22** - Responder numa sessão `completed` responde `409 quiz_not_in_progress` (AC 16, invariante 16)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion/quiz_not_in_progress' -count=1`

**C23** - Uma alternativa de outra questão responde `422` com `invalid_option` em `errors` (AC 17)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion/invalid_option' -count=1`

**C24** - A gravação trava a sessão antes de conferir o estado e a ordem: o teste registra que a conferência rodou com a linha de `quizzes` travada (AC 18, invariante 16)
Proof: `go -C api test ./internal/app/quiz -run 'TestAnswer/locks_the_quiz_before_checking' -count=1`

**C25** - Duas confirmações simultâneas da mesma questão gravam uma resposta só, e a segunda recebe `answer_exists` (door 1, AC 14)
Proof: `go -C api test ./internal/app/quiz -run 'TestAnswerRaces/same_question_twice' -count=1`

**C26** - Num acerto T-09 marca a alternativa com ✓ e "Você acertou", sem bloco de explicação, no arranjo da frame `10:896` (AC 19, L-001)
Proof: `npm --prefix web test -- -t "T-09 shows a correct answer as the design draws it"`

**C27** - Num erro T-09 marca a escolhida com ✗ e "Sua resposta", a certa com ✓ e "Resposta certa", e mostra a explicação com "Fonte: aula-02-qualidade.pdf · página 14", no arranjo da frame `10:791` (AC 20, US-15)
Proof: `npm --prefix web test -- -t "T-09 shows a wrong answer as the design draws it"`

**C28** - Enquanto a resposta é gravada "Confirmar" fica desabilitado (AC 21)
Proof: `npm --prefix web test -- -t "T-09 holds the confirmation while it is written"`

**C29** - Uma gravação que falha mostra "não foi possível gravar a resposta" e "Tentar de novo", com a alternativa escolhida mantida (AC 22, com a forma que `80:1168` dá a uma falha de escrita; item 0027)
Proof: `npm --prefix web test -- -t "T-09 reports an answer it could not write"`

**C30** - Depois da resposta as alternativas ficam travadas, o foco vai para "Próxima" e Enter avança (AC 23)
Proof: `npm --prefix web test -- -t "T-09 locks the options once they are answered"`

### S3 - a sessão conclui e mostra o resultado · 5 files · 30 KB · ~8k

**C31** - A resposta que não deixa nenhuma questão sem resposta passa a sessão a `completed` na mesma transação, e a anterior a deixa `in_progress` (AC 24, RF-30)
Proof: `go -C api test ./internal/app/quiz -run 'TestAnswer/completes_the_quiz' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestAnswer/keeps_the_quiz_in_progress' -count=1`

**C32** - O `AnswerResult` traz `quiz_status` com o estado da sessão depois da gravação, `in_progress` ou `completed` (AC 25)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion/carries_the_quiz_status' -count=1`

**C33** - Na última questão sem resposta "Próxima" vira "Ver resultado" e leva a T-10 (AC 26)
Proof: `npm --prefix web test -- -t "T-09 leads to the result on the last question"`

**C34** - T-10 mostra "7 de 9 acertos nas questões respondidas" e a linha com 7 acertos, 2 erros e 1 reportada, no arranjo da frame `10:980` (AC 27, L-001)
Proof: `npm --prefix web test -- -t "T-10 is arranged as the design draws it"`

**C35** - A conta de T-10 tem como denominador só as questões respondidas, e deixa as reportadas fora dela e da linha (AC 28, RF-30)
Proof: `npm --prefix web test -- -t "T-10 counts only the questions that were answered"`

**C36** - Enquanto o resultado é lido T-10 mostra linhas de espera (AC 29, com a forma que `78:1083` dá ao mesmo estado em T-07; item 0027)
Proof: `npm --prefix web test -- -t "T-10 waits for the result"`

**C37** - Uma leitura que falha mostra "não foi possível carregar" e um "Tentar de novo" que lê de novo (AC 30, com a forma que `80:1168` dá ao mesmo estado em T-07; item 0027)
Proof: `npm --prefix web test -- -t "T-10 reports a read that failed"`

**C38** - Sem nenhum erro T-10 diz "Você acertou todas", não mostra "Refazer as que errei" e tem "Nova sessão" como ação principal (AC 31, sobre a composição que `10:980` dá ao resultado com erro; item 0027)
Proof: `npm --prefix web test -- -t "T-10 says the student got them all right"`

**C39** - O código Go e os tipos TypeScript gerados batem com o `openapi.yaml` deste item, e o contrato passa no lint do Redocly
Proof: `make check-generated`
Proof: `npx --yes @redocly/cli@2.71.0 lint openapi.yaml`

**C41** - Uma questão já respondida deixa de ser inédita, então a preparação seguinte não a devolve, mesmo com a sessão que a continha já concluída (RF-21, conceito derivado "questão inédita", item 0017)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestUnseenQuestionsLeavesOutTheAnswered' -count=1`

**C42** - Com duas de três questões respondidas, `Subject.quiz_in_progress` responde `remaining_count` 1, e não a contagem de questões (Impact, M-05)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestGetSubject/with_a_session' -count=1`

**C43** - Com uma alternativa escolhida pelo teclado, Enter confirma a resposta sem passar pelo botão (AC 10)
Proof: `npm --prefix web test -- -t "T-09 confirms with Enter"`

**C44** - As duas rotas respondem `400 malformed_request` para um id que não é uuid e para um corpo que não é JSON, e `422` para um corpo sem alternativa
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion/malformed' -count=1`

**C45** - Na sua própria camada, responder fora de ordem e responder com uma alternativa de outra questão são recusados sem escrever nada, e a primeira questão continua aceita (RF-26, invariante 15)
Proof: `go -C api test ./internal/app/quiz -run 'TestAnswer/refuses_a_question_out_of_order' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestAnswer/refuses_an_option_of_another_question' -count=1`

**C40** - Com respostas gravadas, `Subject.quiz_in_progress` responde `answered_count` e `remaining_count` com os números das linhas, e não mais zero (Impact, T-06 e M-04)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestQuizInProgressCountsTheAnswers' -count=1`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `GET /api/quizzes/{quiz_id}` statuses (3) | 200 C5 · 401 C9 · 404 C8 | - |
| `POST /api/quiz_questions/{quiz_question_id}/answer` statuses (5) | 201 C17 · 401 C9 · 404 C8 · 409 C20, C21 e C22 · 422 C23 | - |
| os três `409` da rota de responder (3) | `answer_exists` C20 · `question_out_of_order` C21 · `quiz_not_in_progress` C22 | - |
| estados do `AnswerOption` que as telas usam (5) | neutra C10 · escolhida C15 · gabarito C26 · sua resposta C27 · as que sobram C26 e C27 | - |
| corpo e id recusados nas duas rotas (4 formas) | quiz id não-uuid C44 · quiz_question id não-uuid C44 · corpo não-JSON C44 · corpo sem alternativa C44 | - |
| one-way doors (5) | door 1 C1 e C25 · door 2 C2 · door 3 C3 · door 4 C6 · door 5 C7 e C18 | - |
| new entities (1) | `answers` C1, C2 e C3 | - |
| transições de `quizzes.status` (2) | `in_progress` para `completed` C31 · segue `in_progress` C31 | - |
| correção da resposta (2) | acerto C17 e C18 · erro C17 e C19 | - |
| T-09 states (6) | antes de responder C10 · depois de um acerto C26 · depois de um erro C27 · carregando C11 · falha ao carregar C12 · falha ao gravar C29 | - |
| T-10 states (4) | com erro C34 · sem erro C38 · carregando C36 · falha ao carregar C37 | - |
| screens compared with a binding frame (4 frames) | `10:709` C10 · `10:791` C27 · `10:896` C26 · `10:980` C34 | - |
| states with no frame of their own (6) | T-09 carregando C11 · T-09 falha ao carregar C12 · T-09 falha ao gravar C29 · T-10 carregando C36 · T-10 falha ao carregar C37 · T-10 sem erro C38, cada um comparado com o análogo de T-07 e devido no item 0027 | - |
| teclas que escolhem a alternativa (2) | 1 a 4 C16 · A a D C16, table-driven sobre as duas | - |

- Claims naming a status code, route or response shape: C5, C6, C7, C8, C9, C17 a C23, C32 e C40 - cada um tem um proof que cruza a borda HTTP ou a do banco
- Nenhum outro check reivindica mais do que o caso que o seu proof exercita

## Test policy

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decide, alcançado por uma borda | um na borda **e** um na sua própria camada | o contrato na borda; um caso afirmado por linha da tabela de decisão na própria camada |
| Decide, não alcançado por uma borda | um na sua própria camada | um caso afirmado por linha da tabela de decisão |
| Entrada que não decide nada | um na borda | a entrada aceita, cada entrada recusada, cada caminho de erro |
| Instrumentação, repasses | nenhum próprio | coberto pelo proof de quem o consome |

Evidence:

- `api/internal/app/quiz/answer.go` (new): decide sobre quatro recusas (sessão fora de `in_progress`, questão já respondida, fora de ordem, alternativa de outra questão) e sobre concluir ou não a sessão - 5 pontos de ramificação -> decide, alcançado pela borda HTTP
- `api/internal/adapters/in/http/quizzes.go` (new): mapeia quatro erros de domínio para `409` e `422` - 4 linhas de tabela -> decide, na borda
- `api/internal/adapters/out/postgres/quizzes.go`: ganha as consultas da resposta e do resultado; as consultas decidem a ordem e a conta -> decide, alcançado pela borda
- `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte` (new): decide entre seis estados de tela e entre acerto e erro -> decide, na sua própria camada
- `web/src/routes/(app)/sessoes/[quiz_id]/resultado/+page.svelte` (new): decide entre quatro estados, e entre com erro e sem erro -> decide, na sua própria camada
- `web/src/lib/components/question-card.svelte` (new, se existir): decide a marca de cada alternativa entre escolhida, certa, errada e neutra - 4 linhas -> decide, na sua própria camada (L-018)
- `api/internal/domain/quiz/answer.go` (new): o acerto é uma comparação sem ramo -> instrumentação, coberto por C17
- analogia mais próxima no repositório: `api/internal/app/quiz/quiz.go` e `quiz_test.go`, mesma forma (recusas numa transação com trava), já provado nessa camada com um caso por recusa

Cost: 6 proofs na própria camada em 6 arquivos. Sem essas linhas, 5 tabelas de decisão ficam provadas só por um caminho que passa por elas.

## Swept

- validation: C23, e a alternativa é da questão também pelo banco, C2
- failure modes: C12, C29, C37
- idempotency: C20 - confirmar de novo não grava uma segunda resposta nem muda a gravada
- authorization: C8 e C9 - o caminho de posse e o teste de segurança do contrato, os mesmos das outras rotas
- concurrency: C24 e C25 - a trava da sessão e duas confirmações simultâneas
- data lifecycle: existing - `answers` apaga em cascata com a questão da sessão, pelas FKs que o item 0017 criou, e C3 confere
- dependency failure: n/a - não há dependência externa neste caminho; a correção é comparação com o gabarito, sem IA (RF-28)
- state transitions: C31 - `in_progress` para `completed`, e o caso em que segue
- observability: existing - toda requisição já carrega `request_id` e span (ADR-0015); RNF-02 é alvo de serviço e não vira critério, porque nenhuma execução única o satisfaz

## Handoff

- S1 = 23k, no contrato, no banco e em T-09; S2 entra em 33k; S3 fecha em 41k, bem abaixo do orçamento de 150k - um builder, sem corte
- Mechanism: one builder

- **Boundary:** C1 a C41 fechados, de `9fb133b` (a base) ao commit que marca o item como
  pronto no backlog. Um builder do começo ao fim, como a aritmética dizia; sem handoff.
- **Settled mid-build:** o usuário decidiu construir os seis estados sem frame sobre o
  estado análogo que o item 0017 desenhou, e registrar o desenho como dívida - item 0027.
- **Abandoned:** nada.

Três coisas foram achadas pelo código e não pelo plano, e cada uma virou obrigação antes
de ser escrita: `UnseenQuestions` tinha de passar a excluir as respondidas (C41, com o
comentário do item 0017 dizendo que era aqui); a contagem de T-06 passou a ser lida das
linhas, que o item 0017 deixou como uma linha para mudar; e os tokens de sucesso existiam
no arquivo do Figma e não no `app.css`, como aconteceu com `.heading-h3` no item 0017 -
lidos do arquivo com `get_variable_defs`, não adivinhados.
