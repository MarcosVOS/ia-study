# 0020 Reportar questão checks

Profile: ui
Plan: `.specs/features/report-question/plan.md`

37 checks in 3 slices · 4 one-way doors · 0 open

O proof de C35 mudou de camada depois da verificação: o contador estava em
`app/quiz/report.go` e o `depguard` do `.golangci.yml` recusa `go.opentelemetry.io/otel`
na camada `app` (ADR-0021), o que quebrou o job "Go" da CI. O contador passou para o
adaptador HTTP, onde a métrica do worker também vive, e o proof passou a nomear o teste de
lá. A claim não mudou.

A frame de M-06, `16:955`, foi aberta nesta sessão pelo navegador, porque o MCP do Figma
esgotou o limite de chamadas do plano Starter (L-019 pede abrir todas numa sessão só; aqui
foi uma frame e uma sessão). O que ela fixa está no AC 2: título, os três motivos nessa
ordem, a frase do aviso e as duas ações. As frames de T-09 (`10:709`, `10:791`, `10:896`) e
de T-10 (`10:980`) continuam vinculantes para o que este item toca nelas - a entrada do menu
"⋯" e a linha de reportadas -, e foram lidas no item 0018.

Três estados não têm frame própria: M-06 gravando, M-06 com falha e T-10 sem nenhuma questão
respondida. Os dois de M-06 são construídos sobre o que M-03 já desenha para os mesmos
estados (botão desabilitado, aviso vermelho e "Tentar de novo"), e o de T-10 sobre a
composição que `10:980` dá ao resultado. O desenho dessas frames entra na dívida do item
0027, como no item 0018.

## Checks

### S1 - o aluno reporta a questão pela M-06 · 10 files · 105 KB · ~26k

**C1** - A migração cria `reports` com índice único em `question_id`, e o banco recusa um segundo reporte da mesma questão (door 1, invariante 17)
Proof: `go -C api test ./migrations -run 'TestReportsMigrationIndexes/one_report_per_question' -count=1`

**C2** - O banco recusa um `reason` fora de `wrong_answer_key`, `out_of_material` e `confusing`, e aceita os três (door 3, RF-33)
Proof: `go -C api test ./migrations -run 'TestReportsMigrationConstraints/reason_out_of_the_list' -count=1`
Proof: `go -C api test ./migrations -run 'TestReportsMigrationConstraints/the_three_reasons' -count=1`

**C3** - `question_id`, `reason` e `created_at` são `NOT NULL`, `created_at` tem `now()` como padrão, e apagar a questão apaga o reporte em cascata (door 2, `docs/data-model.md#reports`)
Proof: `go -C api test ./migrations -run 'TestReportsMigrationSchema' -count=1`
Proof: `go -C api test ./migrations -run 'TestReportsMigrationConstraints/cascade' -count=1`

**C4** - Desfazer e refazer a última migração apaga e recria `reports`, deixando as tabelas dos itens 0017 e 0018 de pé
Proof: `go -C api test ./migrations -run 'TestDownOneThenUp' -count=1`

**C5** - `POST /api/quiz_questions/{quiz_question_id}/report` responde `201` com `quiz_status` e deixa o reporte gravado com o motivo escolhido, para cada um dos três motivos (AC 4)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestReportQuizQuestion/writes_the_report' -count=1`

**C6** - Um `reason` fora da lista responde `422` com `invalid_format` no campo `reason` em `errors`, e nada é gravado (AC 10)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestReportQuizQuestion/invalid_reason' -count=1`

**C7** - Reportar de novo a mesma questão responde `409 report_exists` e deixa o reporte gravado como estava (AC 11)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestReportQuizQuestion/report_exists' -count=1`

**C8** - Reportar numa sessão `completed` responde `409 quiz_not_in_progress` (AC 12, invariante 16)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestReportQuizQuestion/quiz_not_in_progress' -count=1`

**C9** - A rota responde `404 not_found` para a questão de outro aluno, no teste de isolamento do contrato, que monta as requisições a partir dele (AC 13, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractIsolation' -count=1`

**C10** - A rota responde `401 unauthenticated` sem sessão, no teste de segurança do contrato, que monta uma requisição para cada operação declarada (AC 13, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractSecurity' -count=1`

**C11** - A rota responde `400 malformed_request` para um id que não é uuid e para um corpo que não é JSON, e `422` para um corpo sem `reason`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestReportQuizQuestion/malformed' -count=1`

**C12** - A gravação trava a sessão antes de conferir o estado e de gravar: o teste registra que a conferência rodou com a linha de `quizzes` travada (AC 14, invariante 16)
Proof: `go -C api test ./internal/app/quiz -run 'TestReport/locks_the_quiz_before_checking' -count=1`

**C13** - Dois reportes simultâneos da mesma questão deixam um reporte só, e o segundo recebe `report_exists` (AC 15, door 1)
Proof: `go -C api test ./internal/app/quiz -run 'TestReportRaces/same_question_twice' -count=1`

**C14** - Na sua própria camada, o segundo reporte e o reporte numa sessão fora de `in_progress` são recusados sem escrever nada (AC 11, AC 12)
Proof: `go -C api test ./internal/app/quiz -run 'TestReport/refuses_a_second_report' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestReport/refuses_a_quiz_that_is_not_in_progress' -count=1`

**C15** - Na sua própria camada, um motivo fora da lista é recusado antes de qualquer leitura da sessão (AC 10)
Proof: `go -C api test ./internal/app/quiz -run 'TestReport/refuses_a_reason_out_of_the_list' -count=1`

**C16** - "Questão com problema" está habilitada no menu "⋯" de T-09 e abre M-06, com a questão sem resposta e com a questão já respondida (AC 1)
Proof: `npm --prefix web test -- -t "T-09 opens the report modal from the menu"`

**C17** - M-06 mostra o título "Questão com problema", os motivos "Gabarito errado", "Fora do material" e "Confusa" nessa ordem, a frase "A questão sai da sessão e do histórico e não volta a aparecer. O reporte não pode ser desfeito." e "Cancelar" antes de "Reportar e pular", no arranjo da frame `16:955` (AC 2, L-001)
Proof: `npm --prefix web test -- -t "M-06 is arranged as the design draws it"`

**C18** - Sem motivo escolhido "Reportar e pular" fica desabilitado, e escolher um o habilita (AC 3)
Proof: `npm --prefix web test -- -t "M-06 refuses to report with no reason chosen"`

**C19** - Enquanto o reporte é gravado "Reportar e pular" fica desabilitado (AC 5, com a forma que M-03 dá ao mesmo estado; item 0027)
Proof: `npm --prefix web test -- -t "M-06 holds the action while the report is written"`

**C20** - Uma gravação que falha mostra "Não foi possível reportar" e "Tentar de novo", com o motivo escolhido mantido (AC 6, com a forma que M-03 dá ao mesmo estado; item 0027)
Proof: `npm --prefix web test -- -t "M-06 reports a write that failed"`

**C21** - Gravado o reporte, M-06 fecha, o aviso diz "Questão reportada" e T-09 abre a primeira questão sem resposta que restou, sem reler a sessão (AC 7)
Proof: `npm --prefix web test -- -t "T-09 moves to the next question after a report"`

**C22** - O reporte que deixa a sessão sem questão para responder leva o aluno a T-10 (AC 8)
Proof: `npm --prefix web test -- -t "T-09 leads to the result when the report ends the session"`

**C23** - "Cancelar" fecha M-06 sem chamar a rota, e T-09 continua na mesma questão com a alternativa escolhida mantida (AC 9)
Proof: `npm --prefix web test -- -t "M-06 cancels without reporting"`

### S2 - a reportada sai da sessão, das contas e das próximas sessões · 8 files · 75 KB · ~19k

**C24** - `GET /api/quizzes/{quiz_id}` traz `reported` verdadeiro na questão reportada e falso nas outras (AC 16)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestGetQuiz/reported_question' -count=1`

**C25** - `answered_count` e `correct_count` do `Quiz` deixam a questão reportada de fora, com resposta gravada e sem resposta, e a resposta dela continua na tabela (AC 17, door 4, RF-36)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestGetQuiz/leaves_the_reported_out_of_the_counts' -count=1`

**C26** - O reporte que não deixa nenhuma questão sem resposta e sem reporte passa a sessão a `completed` na mesma transação, e o que deixa alguma a mantém `in_progress` (AC 18, RF-30)
Proof: `go -C api test ./internal/app/quiz -run 'TestReport/completes_the_quiz' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestReport/keeps_the_quiz_in_progress' -count=1`

**C27** - Responder uma questão com reporte responde `409 question_out_of_order`, e a questão seguinte sem reporte continua aceita (AC 19, RF-26)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion/reported_question' -count=1`

**C28** - Com uma questão reportada sem resposta e outra reportada com resposta, `Subject.quiz_in_progress` responde `remaining_count` sem a primeira e `answered_count` sem a segunda (AC 20)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestQuizInProgressLeavesOutTheReported' -count=1`

**C29** - Uma questão com reporte deixa de ser inédita, então a preparação seguinte não a devolve (AC 21, invariante 18)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestUnseenQuestionsLeavesOutTheReported' -count=1`

**C30** - T-10 mostra quantas foram reportadas na linha de acertos e erros, e deixa a reportada fora do placar e do total, no arranjo da frame `10:980` (AC 22, L-001)
Proof: `npm --prefix web test -- -t "T-10 leaves the reported questions out of the count"`

**C31** - A sessão que concluiu sem nenhuma questão respondida diz "Nenhuma questão respondida" no lugar do placar (AC 23, sobre a composição que `10:980` dá ao resultado; item 0027)
Proof: `npm --prefix web test -- -t "T-10 says nothing was answered"`

**C32** - Apagar o PDF que gerou a questão apaga o reporte dela (AC 24, RF-17)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument/deletes_the_reports' -count=1`

**C33** - Excluir a conta não deixa nenhuma linha de `reports` do aluno, na caminhada que parte de `users` (AC 25, RF-13)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAccountDeletionLeavesNoRow' -count=1`

**C34** - O código Go e os tipos TypeScript gerados batem com o `openapi.yaml` deste item, e o contrato passa no lint do Redocly
Proof: `make check-generated`
Proof: `npx --yes @redocly/cli@2.71.0 lint openapi.yaml`

### S3 - o sinal precoce fica medido · 4 files · 100 KB · ~25k

**C35** - Um reporte gravado soma 1 na métrica de reportes, com o motivo no atributo `reason`, e dois motivos diferentes somam em pontos diferentes (AC 26, ADR-0015)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestReportQuizQuestion/counts_the_report_by_reason' -count=1`

**C36** - A consulta guardada no repositório responde, para as 10 primeiras sessões, quantas questões elas apresentaram, quantas têm reporte e a proporção entre as duas, e responde uma linha com o banco sem nenhuma sessão (AC 27)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestEarlySignalQuery' -count=1`

**C37** - A mesma consulta roda contra o banco do DEV e responde a proporção das questões reportadas que foram gravadas (AC 28)
Proof: `tests/dev/dev_env_test.sh early_signal`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `POST /api/quiz_questions/{quiz_question_id}/report` statuses (6) | 201 C5 · 400 C11 · 401 C10 · 404 C9 · 409 C7 e C8 · 422 C6 | - |
| os dois `409` da rota (2) | `report_exists` C7 · `quiz_not_in_progress` C8 | - |
| motivos do reporte (3) | `wrong_answer_key` C5 · `out_of_material` C5 · `confusing` C5, table-driven sobre os três, e os mesmos três no banco em C2 | - |
| one-way doors (4) | door 1 C1 e C13 · door 2 C3 e C32 · door 3 C2 e C6 · door 4 C25 | - |
| new entities (1) | `reports` C1, C2 e C3 | - |
| leituras que passam a excluir a reportada (5) | `reported` do `Quiz` C24 · `answered_count` e `correct_count` do `Quiz` C25 · `remaining_count` e `answered_count` do `Subject` C28 · questão inédita C29 · a primeira sem resposta e o fim da sessão C26 e C27 | - |
| M-06 states (4) | escolhendo o motivo C18 · gravando C19 · falha ao gravar C20 · gravado C21 | - |
| o que T-09 faz depois do reporte (3) | próxima questão C21 · resultado C22 · cancelado, nada muda C23 | - |
| T-10 states que este item toca (2) | com questão reportada C30 · nenhuma respondida C31 | - |
| cascata de um reporte (2) | PDF apagado C32 · conta excluída C33 | - |
| screens compared with a binding frame (2 frames) | `16:955` C17 · `10:980` C30 | - |
| states with no frame of their own (3) | M-06 gravando C19 · M-06 falha ao gravar C20 · T-10 nenhuma respondida C31, cada um comparado com o análogo (M-03 e `10:980`) e devido no item 0027 | - |
| camadas de cada recusa da rota (3 recusas) | motivo fora da lista: borda C6, própria camada C15 · segundo reporte: borda C7, própria camada C14 · sessão fora de `in_progress`: borda C8, própria camada C14 | - |

- Claims naming a status code, route or response shape: C5 a C11, C24, C25, C27, C28 e C32 - cada um tem um proof que cruza a borda HTTP ou a do banco
- Nenhum outro check reivindica mais do que o caso que o seu proof exercita

## Test policy

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decide, alcançado por uma borda | um na borda **e** um na sua própria camada | o contrato na borda; um caso afirmado por linha da tabela de decisão na própria camada |
| Decide, não alcançado por uma borda | um na sua própria camada | um caso afirmado por linha da tabela de decisão |
| Entrada que não decide nada | um na borda | a entrada aceita, cada entrada recusada, cada caminho de erro |
| Instrumentação, repasses | nenhum próprio | coberto pelo proof de quem o consome |

Evidence:

- `api/internal/app/quiz/report.go` (new): decide sobre o motivo, sobre a sessão fora de `in_progress`, sobre o reporte que já existe e sobre concluir ou não a sessão - 4 pontos de ramificação -> decide, alcançado pela borda HTTP (C5 a C8 na borda, C14, C15 e C26 na própria camada). A métrica não vive aqui: observabilidade é do adaptador (ADR-0021), e o `depguard` do `.golangci.yml` recusa o import de `otel` nesta camada
- `api/internal/adapters/in/http/quizzes.go`: ganha o mapeamento de dois erros de domínio para `409` e de um para `422` - 3 linhas de tabela -> decide, na borda (C6, C7, C8); e a métrica de reportes, que mede só o `201` (C35)
- `api/internal/adapters/out/postgres/queries/quizzes.sql`: as consultas que passam a excluir a reportada decidem a contagem, a ordem e o fim da sessão -> decide, alcançado pela borda (C24 a C29)
- `web/src/lib/components/report-question-modal.svelte` (new): decide entre quatro estados do modal e entre três motivos -> decide, na sua própria camada (C17 a C20, C23)
- `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte`: ganha o reporte e decide entre seguir para a próxima e ir para T-10 -> decide, na sua própria camada (C21, C22), e é a mesma classificação do item 0018 (L-018)
- `web/src/routes/(app)/sessoes/[quiz_id]/resultado/+page.svelte`: ganha a linha "nenhuma respondida" - mais uma linha na tabela que já decidia entre com erro e sem erro -> decide, na sua própria camada (C30, C31)
- `api/internal/domain/quiz/report.go` (new): o motivo é uma lista fechada comparada sem ramo próprio -> instrumentação, coberto por C15
- `scripts/early-signal.sql` (new): a consulta decide o recorte e a divisão por zero -> decide, provada na sua própria camada (C36) e contra o DEV (C37)
- analogia mais próxima no repositório: `api/internal/app/quiz/answer.go` e `answer_test.go`, mesma forma (recusas numa transação com trava e a conclusão da sessão), já provado nessa camada com um caso por recusa

Cost: 5 proofs na própria camada em 5 arquivos. Sem essas linhas, 4 tabelas de decisão ficam provadas só por um caminho que passa por elas.

## Swept

- validation: C6 e C15 - o motivo fora da lista na borda e na própria camada, e C2 no banco
- failure modes: C20 - a gravação que falha, com o motivo escolhido mantido
- idempotency: C7 - reportar de novo não grava um segundo reporte nem muda o gravado, e não existe desfazer (RF-33)
- authorization: C9 e C10 - o caminho de posse e o teste de segurança do contrato, os mesmos das outras rotas
- concurrency: C12 e C13 - a trava da sessão antes das conferências e dois reportes simultâneos
- data lifecycle: C3, C32 e C33 - o reporte morre com a questão, com o PDF e com a conta; não há TTL, porque o reporte é o dado que o piloto lê
- dependency failure: n/a - não há dependência externa neste caminho; reportar é uma escrita no banco, sem IA e sem armazenamento
- state transitions: C26 - `in_progress` para `completed` pelo reporte, e o caso em que segue
- observability: C35 - a métrica de reportes por motivo (ADR-0015); a requisição já carrega `request_id` e span

## Handoff

- S1 = 26k (contrato, migração, rota, serviço e M-06); S2 entra em 45k (as leituras, T-10 e as cascatas); S3 fecha em 70k (métrica, consulta e o teste do DEV, cujo script tem 93 KB), bem abaixo do orçamento de 150k - um builder, sem corte
- Mechanism: one builder
