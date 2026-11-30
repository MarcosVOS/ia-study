# Reportar questão verification

**Verdict**: PASS
**Profile**: ui
**Diff range**: c065558..a3e8d65
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier)

A rodada 1 correu sobre `0170564..5ab41b8` e devolveu uma lacuna só, G1: a frame `16:955`
decide onde o bloco dos três motivos fica dentro de M-06, e nenhuma check alcançava essa
posição. A lacuna está fechada e eu a derrubei com a mutação exata que a nomeava. Entre as
duas rodadas o branch foi rebaseado sobre `c065558` (merge do PR #45, item 0019), então os
sete commits do item passaram a ler `8a496a1..a3e8d65` e a base antiga não leva mais ao
HEAD.

Os proofs foram re-executados por inteiro no HEAD novo, como a regra de re-verificação
manda; o resto foi reavaliado só onde o diff da correção e do rebase encosta, e cada seção
diz de onde vem.

## Binding sources

*Step 1 re-judged at `a3e8d65` for M-06 (onde a correção encosta na interface) e para a
linha do menu de T-09 (que o rebase hand-merged); as demais linhas carried from `5ab41b8`,
onde as cinco frames foram abertas no Chrome. O componente `report-question-modal.svelte`
é byte-idêntico ao da rodada 1 (`git diff 5ab41b8..a3e8d65` não traz o arquivo), então a
comparação com a frame continua valendo; o que mudou foi a asserção que a alcança.*

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/api-map.md#sessão-de-questões` | yes - lido no repo (rota, `201 { quiz_status }`, `409 quiz_not_in_progress`, `409 report_exists`, `422`) - carried from 5ab41b8 | none | - |
| `docs/api-map.md#recursos` | yes - lido no repo (`QuizQuestion.reported`, `QuizSummary.answered_count`/`correct_count`, `Subject.quiz_in_progress`) - carried from 5ab41b8 | none | - |
| `docs/api-map.md#códigos-de-erro` | yes - lido no repo (`report_exists` 409 em "Reportar"; `not_found`, `unauthenticated`, `malformed_request` valem para todas) - carried from 5ab41b8 | none | - |
| `docs/data-model.md#reports` | yes - lido no repo (4 colunas, único em `question_id`, FK `questions`, 3 motivos, invariante 17) - carried from 5ab41b8 | none | - |
| Figma `16:955` M-06, página "Modais" | yes - aberta no Chrome e fotografada em 5ab41b8 (440x302, auto-layout vertical, gap 16, padding 24); **re-julgada em a3e8d65** | none | - |
| Figma `10:709` T-09 · antes de responder | yes - aberta no Chrome, screenshot - carried from 5ab41b8 | none | - |
| Figma `10:791` T-09 · depois de um erro | yes - aberta no Chrome, screenshot - carried from 5ab41b8 | none | - |
| Figma `10:896` T-09 · depois de um acerto | yes - aberta no Chrome, screenshot; **a linha do menu re-julgada em a3e8d65** | none | - |
| Figma `10:980` T-10 Resultado | yes - aberta no Chrome, screenshot + zoom nas três fichas - carried from 5ab41b8 | none | - |

**M-06, frame `16:955`, re-julgada em `a3e8d65`.** A frame empilha quatro blocos, de cima
para baixo: título → os três motivos → a frase do aviso → as ações. Agora cada um tem
check *e* a pilha inteira tem: `report-question-modal.test.ts:38` afirma
`regions(body)` igual a `['heading-h2', 'reasons', 'body-m', 'modal-actions']`, com
`regions()` sendo o mesmo helper que `session-card.test.ts:75` usa e que o item 0019 usou
para M-05. Eu mesmo apliquei a mutação que a rodada 1 nomeou - mover o
`<ul class="reasons">` (`report-question-modal.svelte:69`) para debaixo do `<p>` do aviso -
e o teste caiu exatamente nessa linha, com `['heading-h2','body-m','reasons',
'modal-actions']` contra o esperado; as outras duas asserções (`arrangement()` em `:29` e
`reasons()` em `:39`) passaram sob a mutação, que é precisamente por que a terceira era
devida. O resto do que a frame decide continua como na rodada 1: título (C17), os três
motivos nessa ordem (C17), a frase (C17), "Cancelar" secundário antes de "Reportar e pular"
primário, nenhum dos dois com ícone (C17), e "Reportar e pular" desenhado desabilitado
(C18). Nada é renderizado a mais - o aviso vermelho e o spinner são os dois estados sem
frame, enumerados na dívida do item 0027.

**T-09, frames `10:709`, `10:791`, `10:896`, re-julgadas em `a3e8d65`.** Nenhuma das três
desenha o menu aberto: as três desenham o "⋯" fechado no fim da linha de volta, e quem
decide o conteúdo do menu é `docs/wireframes.md:655` ("Questão com problema" (M-06) e
"Encerrar sessão" (M-05), nessa ordem). Depois do rebase as duas entradas convivem na
tela, e `page.test.ts:461` afirma os dois rótulos nessa ordem, com `:465` e `:466`
afirmando as duas habilitadas. Essa é a única asserção que o item editou sem ter escrito:
ela dizia `items[0].disabled).toBe(true)` com o comentário "espera o item 0020", que é
exatamente a premissa que este item aposenta. **Julgo que não é um enfraquecimento**, e
provei: pus o `disabled` de volta no botão e o teste do item 0019 caiu em `:465`
(`expected true to be false`) junto com C16. A asserção segue concreta e segue mordendo.

**T-10, frame `10:980`**: carried from 5ab41b8 - as três fichas lidas no zoom ("7 acertos",
"2 erros", "1 reportada (não conta)") batem com o arranjo que C30 afirma, e nem a tela nem
o teste mudaram no rebase.

Nota, sem peso de veredito (carried from 5ab41b8): `docs/api-map.md#recursos` anota "(sem
as reportadas)" só em `correct_count`, enquanto o `openapi.yaml` deste item passou a anotar
também `answered_count`. A fonte não decide o contrário - ela é silenciosa -, e quem decide
é RF-36 (`docs/requirements.md:75`) com `docs/glossary.md:55`, que a implementação segue. É
documentação que ficou para trás, não uma check que contradiz a fonte.

## Checks

*Verified at `a3e8d65`: os 37 proofs re-executados por inteiro no HEAD rebaseado, em uma
invocação por pacote e uma por runner, e as citações refrescadas nos arquivos que o rebase
mexeu (`subjects_test.go`, `document_deletion_test.go`, `testsupport/owned.go`,
`http/quizzes.go`, `openapi.yaml` e os três arquivos de teste de tela).*

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | índice único em `question_id` recusa o segundo reporte | `go -C api test ./migrations -run 'TestReportsMigrationIndexes'` - `--- PASS: .../one_report_per_question` | `api/migrations/reports_test.go:76` - `refusedBy(t, "a second report of the same question", report(conn, questionID, "confusing"), "reports_question_id_key")` | PASS |
| C2 | o banco recusa `reason` fora dos três e aceita os três | mesma invocação - `--- PASS: TestReportsMigrationConstraints/the_three_reasons` e `/reason_out_of_the_list` | `api/migrations/reports_test.go:88` - laço sobre `{"wrong_answer_key","out_of_material","confusing"}` com `t.Errorf("reason %s was refused")`; `:100` - `refusedBy(..., report(conn, questionID, "too_hard"), "reports_reason")` | PASS |
| C3 | `NOT NULL`, `now()` e cascata da questão | mesma invocação - `--- PASS: TestReportsMigrationSchema` e `TestReportsMigrationConstraints/cascade` | `api/migrations/reports_test.go:34` - `want := []string{"reports.created_at timestamp with time zone NO", "reports.id uuid NO", "reports.question_id uuid NO", "reports.reason text NO"}`; `:51` - `slices.Equal(defaults, []string{"now()"})`; `:59` - `want = []string{"FOREIGN KEY (question_id) REFERENCES questions(id) ON DELETE CASCADE"}`; `:117` - `if left != 0` depois de apagar o PDF | PASS |
| C4 | down/up apaga e recria `reports` e deixa as tabelas anteriores | mesma invocação - `--- PASS: TestDownOneThenUp` | `api/migrations/migrations_test.go:111` - `if tableExists(t, url, "reports") { t.Fatal("after down: reports still exists...") }`; `:136` - `!tableExists(t, url, "reports")` no `up` de volta, com `answers` em `:115` | PASS |
| C5 | `201` com `quiz_status` e o reporte gravado, para os três motivos | `go -C api test ./internal/adapters/in/http -run 'TestReportQuizQuestion'` - `--- PASS: .../writes_the_report` | `api/internal/adapters/in/http/reports_test.go:39` - laço sobre os três motivos; `:43` - `if r.code != 201`; `:47` - `string(got.QuizStatus) != "in_progress"`; `:52` - `count(... FROM reports r JOIN quiz_questions qq ... WHERE qq.id = $1 AND r.reason = $2) != 1` | PASS |
| C6 | `422` `invalid_format` no campo `reason`, nada gravado | mesma invocação - `--- PASS: .../invalid_reason` | `reports_test.go:86` - `if r.code != 422`; `:89` - `checkPreparationFields(t, "invalid reason", r, FieldError{Field: "reason", Code: InvalidFormat})`; `:90` - contagem `!= 0` | PASS |
| C7 | segundo reporte → `409 report_exists`, o primeiro fica | mesma invocação - `--- PASS: .../report_exists` | `reports_test.go:107` - `if r.code != 409 &#124;&#124; r.problem.Code != ReportExists`; `:110` - `count(... AND r.reason = 'wrong_answer_key') != 1` | PASS |
| C8 | sessão `completed` → `409 quiz_not_in_progress` | mesma invocação - `--- PASS: .../quiz_not_in_progress` | `reports_test.go:125` - `if r.code != 409 &#124;&#124; r.problem.Code != QuizNotInProgress`; `:128` - contagem `!= 0` | PASS |
| C9 | `404 not_found` para a questão de outro aluno, pelo contrato | `go -C api test ./internal/adapters/in/http -run 'TestContractIsolation'` - `--- PASS` | `api/internal/adapters/in/http/subjects_test.go:863` - a rota entra no mapa com `reportBody("confusing")`; `:902` - `checkProblem(t, key+" with another student's id", r, 404, NotFound)`; `:904` - `if found < 10` | PASS |
| C10 | `401 unauthenticated` sem sessão, por operação declarada | `go -C api test ./internal/adapters/in/http -run 'TestContractSecurity'` - `--- PASS` | `api/internal/adapters/in/http/accounts_test.go:483` - `unauthenticated := r.code == 401 && r.problem.Code == Unauthenticated`; `:487` - `if !op.public && !unauthenticated { t.Errorf(...) }`, sobre `operations(t)` lido do `openapi.yaml` | PASS |
| C11 | `400` para id não-uuid e corpo não-JSON, `422` sem `reason` | mesma invocação de C5 - `--- PASS: .../malformed` | `reports_test.go:139` - `checkProblem(..., 400, MalformedRequest)` para `/not-a-uuid/report`; `:142` - idem para o corpo `"{"`; `:145` - `checkProblem(..., 422, ValidationFailed)` para `"{}"` | PASS |
| C12 | a conferência roda com a linha de `quizzes` travada | `go -C api test ./internal/app/quiz -run 'TestReport'` - `--- PASS: .../locks_the_quiz_before_checking` | `api/internal/app/quiz/report_test.go:148` - `if n := e.count(t, "SELECT count(*) FROM reports"); n != 0 { t.Fatalf("...written while the session's row was held...") }`; `:159` - `if err := <-done; !errors.Is(err, domain.ErrQuizNotInProgress)` depois do commit que concluiu a sessão | PASS |
| C13 | dois reportes simultâneos: um grava, o outro `report_exists` | `go -C api test ./internal/app/quiz -run 'TestReport'` - `--- PASS: TestReportRaces/same_question_twice` | `report_test.go:229` - `if accepted != 1 &#124;&#124; refused != 1`; `:232` - `count(... FROM reports) != 1` | PASS |
| C14 | na própria camada: segundo reporte e sessão fora de `in_progress` recusados sem escrever | mesma invocação de C12 - `--- PASS: .../refuses_a_second_report` e `/refuses_a_quiz_that_is_not_in_progress` | `report_test.go:78` - `!errors.Is(err, domain.ErrReportExists)`; `:84` - `count(... FROM reports) != 1`; `:97` - `!errors.Is(err, domain.ErrQuizNotInProgress)`; `:100` - `count != 0` | PASS |
| C15 | motivo fora da lista recusado antes de ler a sessão | mesma invocação - `--- PASS: .../refuses_a_reason_out_of_the_list` | `report_test.go:112` - `!errors.Is(err, domain.ErrInvalidReason)`; `:115` - `count != 0`; `:119` - o mesmo erro para um `quizQuestionID` que não existe, o que prova a ordem | PASS |
| C16 | "Questão com problema" habilitada abre M-06, respondida ou não | `npx vitest run .../page.test.ts` - `✓ T-09 opens the report modal from the menu` | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:610` - `openReport()` clica a entrada e espera `findByRole('heading', { name: 'Questão com problema' })`; `:617` - `expect(screen.getByRole('radio', { name: 'Gabarito errado' })).toBeTruthy()`; `:632` - a mesma entrada depois de responder | PASS |
| C17 | título, três motivos em ordem, frase e ações no arranjo da frame | `npx vitest run .../report-question-modal.test.ts` - `✓ M-06 is arranged as the design draws it` | `web/src/lib/components/report-question-modal.test.ts:29` - `expect(arrangement(document.body)).toEqual(['h2 Questão com problema', 'p A questão sai da sessão e do histórico e não volta a aparecer. O reporte não pode ser desfeito.', 'button-secondary Cancelar', 'button-primary Reportar e pular'])`; `:38` - `expect(regions(body)).toEqual(['heading-h2','reasons','body-m','modal-actions'])` (a pilha que a frame desenha); `:39` - `expect(reasons()).toEqual(['Gabarito errado','Fora do material','Confusa'])`; `:41` - os três `value` dos rádios | PASS |
| C18 | sem motivo a ação fica desabilitada; escolher um habilita | mesma invocação - `✓ M-06 refuses to report with no reason chosen` | `report-question-modal.test.ts:52` - `expect(report.disabled).toBe(true)`; `:55` - `expect(report.disabled).toBe(false)` depois do clique no rádio; `:58` - `expect(confirm).toHaveBeenCalledWith('out_of_material')` | PASS |
| C19 | gravando, "Reportar e pular" fica desabilitado | mesma invocação - `✓ M-06 holds the action while the report is written` | `report-question-modal.test.ts:71` - `expect(report.disabled).toBe(true)` com a promessa pendente; `:73` - `expect(confirm).toHaveBeenCalledTimes(1)` após o segundo clique | PASS |
| C20 | falha mostra "Não foi possível reportar" e "Tentar de novo", motivo mantido | mesma invocação - `✓ M-06 reports a write that failed` | `report-question-modal.test.ts:90` - `expect(alert.textContent).toContain('Não foi possível reportar')`; `:92` - `expect((... radio 'Gabarito errado').checked).toBe(true)`; `:95` - `expect(confirm).toHaveBeenNthCalledWith(2, 'wrong_answer_key')` após "Tentar de novo" | PASS |
| C21 | M-06 fecha, aviso "Questão reportada", próxima sem reler a sessão | `npx vitest run .../page.test.ts` - `✓ T-09 moves to the next question after a report` | `page.test.ts:644` - `await screen.findByRole('heading', { name: 'Pergunta 2?' })` e `queryByRole(... 'Pergunta 1?')` nulo; `:647` - `expect(screen.getByText('Questão 1 de 1')).toBeTruthy()`; `:648` - `expect(sent).toHaveLength(2)` (sem releitura); `:652` - `expect(notice.text).toBe('Questão reportada')` | PASS |
| C22 | o reporte que fecha a sessão leva a T-10 | mesma invocação - `✓ T-09 leads to the result when the report ends the session` | `page.test.ts:669` - `expect(vi.mocked(goto)).toHaveBeenCalledWith(\`/sessoes/${quizId}/resultado\`)`, com `quiz_status: 'completed'` na resposta do reporte | PASS |
| C23 | "Cancelar" não chama a rota e a alternativa escolhida fica | mesma invocação - `✓ M-06 cancels without reporting` | `page.test.ts:681` - `expect(sent).toHaveLength(1)`; `:683` - `aria-pressed` da alternativa `'true'`; `:684` - "Confirmar" segue habilitado | PASS |
| C24 | `GET /api/quizzes/{id}` traz `reported` certo em cada questão | `go -C api test ./internal/adapters/in/http -run 'TestGetQuiz'` - `--- PASS: .../reported_question` | `api/internal/adapters/in/http/quizzes_test.go:200` - `if !got.Questions[0].Reported { t.Error("the reported question is not marked as reported") }`; `:203` - `if got.Questions[1].Reported`; `:197` - as duas questões continuam na lista | PASS |
| C25 | `answered_count`/`correct_count` sem a reportada, com e sem resposta, e a resposta fica | mesma invocação - `--- PASS: .../leaves_the_reported_out_of_the_counts` | `quizzes_test.go:236` - `if got.AnsweredCount != 1 &#124;&#124; got.CorrectCount != 1`; `:242` - `count(... FROM answers WHERE quiz_question_id = $1) != 1` para a questão respondida e depois reportada (door 4) | PASS |
| C26 | conclui na mesma transação quando nada sobra; mantém quando sobra | mesma invocação de C12 - `--- PASS: .../completes_the_quiz` e `/keeps_the_quiz_in_progress` | `report_test.go:41` - `status != domain.Completed`; `:44` - `count(... FROM quizzes WHERE id = $1 AND status = 'completed' AND completed_at IS NOT NULL) != 1`; `:58` - `status != domain.InProgress`; `:61` - `status = 'in_progress' AND completed_at IS NULL` | PASS |
| C27 | responder uma reportada → `409 question_out_of_order`; a seguinte é aceita | `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion'` - `--- PASS: .../reported_question` | `quizzes_test.go:385` - `if r.code != 409 &#124;&#124; r.problem.Code != QuestionOutOfOrder`; `:388` - nenhuma resposta gravada; `:393` - a questão seguinte responde `201` | PASS |
| C28 | `Subject.quiz_in_progress`: `remaining_count` e `answered_count` sem as reportadas | `go -C api test ./internal/adapters/out/postgres -run 'TestQuizInProgressLeavesOutTheReported'` - `--- PASS` | `api/internal/adapters/out/postgres/reports_test.go:61` - a linha de base `3, 1, 2`; `:79` - `row.QuestionCount != 3`; `:83` - `row.AnsweredCount != 0`; `:87` - `row.RemainingCount != 1` | PASS |
| C29 | a questão com reporte deixa de ser inédita | `go -C api test ./internal/adapters/out/postgres -run 'TestUnseenQuestionsLeavesOutTheReported'` - `--- PASS` | `postgres/reports_test.go:108` - `len(before) != 2`; `:123` - `len(after) != 1`; `:126` - `after[0].ID.Bytes != questions[1]` | PASS |
| C30 | T-10 mostra as reportadas na linha e as deixa fora do placar, no arranjo de `10:980` | `npx vitest run .../resultado/page.test.ts` - `✓ T-10 leaves the reported questions out of the count` | `web/src/routes/(app)/sessoes/[quiz_id]/resultado/page.test.ts:152` - `expect(arrangement(...)).toEqual([... 'p 1 de 1 acertos nas questões respondidas', 'p 1 acerto 0 erros 2 reportadas (não conta)', 'button-primary Nova sessão [plus]', ...])`, com uma reportada respondida e outra sem resposta | PASS |
| C31 | sessão concluída sem resposta diz "Nenhuma questão respondida" | mesma invocação - `✓ T-10 says nothing was answered` | `resultado/page.test.ts:171` - `expect(arrangement(...)).toEqual([... 'h1 Nenhuma questão respondida', 'p As questões desta sessão foram reportadas e não contam.', 'p 0 acertos 0 erros 2 reportadas (não conta)', ...])`; `:182` - `queryByRole(... /Refazer as que errei/)` nulo | PASS |
| C32 | apagar o PDF apaga o reporte | `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument'` - `--- PASS: .../deletes_the_reports` | `api/internal/adapters/in/http/document_deletion_test.go:80` - `count(... FROM reports) != 1` antes; `:87` - `count(... FROM reports) != 0` depois do `DELETE`; `:90` - nenhuma `questions` do PDF sobra | PASS |
| C33 | excluir a conta não deixa linha de `reports` do aluno | `go -C api test ./internal/adapters/in/http -run 'TestAccountDeletionLeavesNoRow'` - `--- PASS` | `api/internal/adapters/in/http/account_deletion_test.go:182` - `if n := testsupport.CountOwned(t, h.pool, table, id); n != 0` sobre toda tabela da caminhada, com `:166` garantindo que a contagem não passa vazia; `api/internal/testsupport/owned.go:81` põe `reports` na caminhada; `account_deletion_test.go:249` escreve a linha no fixture | PASS |
| C34 | o gerado bate com o `openapi.yaml` e o contrato passa no lint | `make check-generated` → `Generated code is up to date.` (exit 0); `npx --yes @redocly/cli@2.71.0 lint openapi.yaml` → `Woohoo! Your API description is valid.` | `openapi.yaml:731` declara `/quiz_questions/{quiz_question_id}/report` com `201/400/401/404/409/422`, `ReportRequest.reason` enum dos três e `ReportResult.quiz_status` | PASS |
| C35 | a métrica soma por motivo, em pontos diferentes | mesma invocação de C12 - `--- PASS: .../counts_the_report_by_reason` | `report_test.go:189` - `got := counter(t, reader, appquiz.ReportMetric, "reason")`; `:190` - `got["wrong_answer_key"] != 1 &#124;&#124; got["confusing"] != 1`; `:193` - `got["out_of_material"] != 0` | PASS |
| C36 | a consulta guardada responde questões, reportadas e proporção, e uma linha com o banco vazio | `go -C api test ./internal/adapters/out/postgres -run 'TestEarlySignalQuery'` - `--- PASS` | `postgres/reports_test.go:138` lê `scripts/early-signal.sql` do disco; `:160` - `quizzes != 0 &#124;&#124; questions != 0 &#124;&#124; reported != 0 &#124;&#124; percent != nil` no banco vazio; `:184` - `quizzes != 1 &#124;&#124; questions != 4 &#124;&#124; reported != 1`; `:187` - `*percent != 25.0`; `:198` - um reporte fora de toda sessão não entra | PASS |
| C37 | a mesma consulta roda contra o DEV e responde a proporção | `tests/dev/dev_env_test.sh early_signal` → `PASS: early_signal` (exit 0) | `tests/dev/dev_env_test.sh:2004` - `[ "$got" = "0&#124;0&#124;0&#124;" ]` no banco sem sessão; `:2025` - `[ "$got" = "1&#124;4&#124;1&#124;25.0" ]` depois de semear; `:1996` - `make early-signal` imprime exatamente uma linha | PASS |

## Coverage

*A linha da composição de M-06 recomputed at `a3e8d65` (é a autoridade que a correção
encosta). A linha das consultas recomputed at `a3e8d65` também, porque
`queries/quizzes.sql` e o `.sql.go` gerado foram resolvidos à mão no rebase e eu reli os
sete pontos um a um. As demais linhas carried from `5ab41b8`.*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| statuses da rota (6) | `openapi.yaml:731` + `docs/api-map.md#sessão-de-questões` | 201 C5 · 400 C11 · 401 C10 · 404 C9 e C11 · 409 C7 e C8 · 422 C6 | - |
| os dois `409` (2) | `docs/api-map.md#códigos-de-erro` | `report_exists` C7 · `quiz_not_in_progress` C8 | - |
| motivos (3) | `openapi.yaml` enum + `docs/data-model.md#reports` | `wrong_answer_key`, `out_of_material`, `confusing`: C5 table-driven (`reports_test.go:39`), C2 no banco, C15 na recusa | - |
| one-way doors (4) | `plan.md#landing` | 1 C1 e C13 · 2 C3 e C32 · 3 C2 e C6 · 4 C25 | - |
| colunas de `reports` (4) | `docs/data-model.md#reports` | `id`, `question_id`, `reason`, `created_at`: C3 (lista fechada de colunas, tipo e nulidade) | - |
| consultas que passam a excluir a reportada (7) | relidas uma a uma em `db/quizzes.sql.go` depois do merge: `:58`, `:340`, `:344`, `:400`, `:738`, `:843`, mais `http/quizzes.go:193` | `CompleteQuizIfAnswered` C26 · `FindSubjectQuizInProgress.answered_count` C28 · `.remaining_count` C28 · `FirstUnansweredQuizQuestion` C27 · `QuizQuestionsOfQuiz.reported` C24 · `UnseenQuestions` C29 · `toQuiz` answered/correct C25 | - |
| estados de M-06 (4) | `docs/wireframes.md` (M-06) + frame `16:955` | escolhendo C18 · gravando C19 · falha C20 · gravado C21 | - |
| composição de M-06 (5: 4 blocos + a pilha) | frame `16:955` | título C17 · motivos C17 · frase C17 · ações C17 · a ordem dos quatro na pilha C17 (`report-question-modal.test.ts:38`) | - |
| T-09 depois do reporte (3) | `plan.md` AC 7-9 + `docs/wireframes.md:666` | próxima C21 · resultado C22 · cancelado C23 | - |
| estados de T-10 que este item toca (2) | frame `10:980` + `docs/wireframes.md:741` | com reportada C30 · nenhuma respondida C31 | - |
| cascata do reporte (2) | `plan.md` AC 24-25 + `testsupport/owned.go:81` | PDF apagado C32 · conta excluída C33 | - |
| estados sem frame própria (3) | `checks.md` + item 0027 | M-06 gravando C19 · M-06 falha C20 · T-10 nenhuma respondida C31 | - |
| camadas de cada recusa (3) | `Test policy` + `report.go` | motivo: borda C6, camada C15 · segundo reporte: borda C7, camada C14 · sessão fora de `in_progress`: borda C8, camada C14 | - |

Varredura por conjunto sem linha (carried from 5ab41b8): os 28 critérios do plano têm check
(AC 1→C16 … AC 28→C37); a `Relations` tem uma relação só (`questions ||--o| reports`),
coberta pela door 2; a `Surface` tem uma rota só, com os seis status acima; as linhas do
`Observable` resolvem em AC já cobertos ou em `n/a`/`existente` aprovados. Nenhum membro
citado na prosa dos artefatos ficou sem prova.

Interação nova que o rebase criou, verificada e benigna: o item 0019 trouxe
`DeleteUnansweredQuizQuestions`, que apaga as linhas de `quiz_questions` sem resposta ao
encerrar a sessão - e uma questão reportada sem resposta é uma delas. O reporte sobrevive,
porque é da questão e não da linha da sessão (door 2, `reports.question_id → questions.id`),
então a invariante 18 continua de pé e a questão segue fora das inéditas. Nada a mudar
aqui; o comportamento de encerrar é do item 0019 e tem a verificação dele.

## Test policy rows

*A linha que classifica o modal re-judged at `a3e8d65` (a correção acrescentou uma
asserção à camada dele); as outras três carried from `5ab41b8`, com as citações
refrescadas.*

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decide, alcançado por uma borda | `api/internal/app/quiz/report.go` (4 ramos); `api/internal/adapters/out/postgres/queries/quizzes.sql` (6 consultas) | borda **e** própria camada, um caso por linha da tabela de decisão | yes - `report.go`: motivo C6/C15, sessão C8/C14, reporte existente C7/C14, conclui ou segue C5 e `TestReportQuizQuestion/completes_the_session` na borda com C26 na camada. `quizzes.sql`: C24-C27 na borda, C28 e C29 na camada |
| Decide, não alcançado por uma borda | `api/internal/adapters/in/http/quizzes.go` (3 linhas de mapeamento); `web/src/lib/components/report-question-modal.svelte`; `web/.../sessoes/[quiz_id]/+page.svelte`; `web/.../resultado/+page.svelte`; `scripts/early-signal.sql` | um na sua própria camada, um caso por linha da tabela | yes - mapeamento C6, C7, C8; modal C17-C20 e C23, agora com a pilha de regiões em `report-question-modal.test.ts:38`; T-09 C21 e C22; T-10 C30 e C31; a consulta C36 (recorte, divisão por zero) e C37 |
| Entrada que não decide nada | o corpo e o id da rota, em `ReportQuizQuestion` | um na borda: aceita, cada recusa, cada caminho de erro | yes - aceita C5, id não-uuid e corpo inválido C11, sem `reason` C11, id de outro aluno C9, sem sessão C10 |
| Instrumentação, repasses | `api/internal/domain/quiz/report.go`; `api/internal/adapters/out/postgres/reports.go`; o contador `ReportMetric` | nenhum próprio; coberto por quem consome | yes - o domínio por C15, o adapter por C5/C7/C13; o contador tem, acima do pedido, o seu próprio C35 |

## Faults injected

*Verified at `a3e8d65`. Escopo da rodada 2: a superfície que a correção criou (a asserção
de regiões de M-06, que nunca tinha sido feita falhar) e quatro superfícies que o rebase
resolveu à mão. Isolado em `git worktree add /tmp/verif-scratch-rq2 HEAD --detach`; a
árvore real tinha `?? .specs/features/report-question/verification.md` e mais nada antes e
depois, e o scratch foi removido com `git worktree remove --force`.*

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| `<ul class="reasons">` movido para debaixo do `<p>` do aviso (a mutação que a rodada 1 nomeou) | `web/src/lib/components/report-question-modal.svelte:69` | `M-06 is arranged as the design draws it` → `report-question-modal.test.ts:38: expected ['heading-h2','body-m','reasons','modal-actions'] to deeply equal ['heading-h2','reasons','body-m','modal-actions']` | yes |
| a entrada "Questão com problema" do menu volta a `disabled` | `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:197` | `T-09 opens the report modal from the menu` → `page.test.ts:610` não acha o título de M-06; e o teste do item 0019 `T-09 offers Encerrar sessão in the menu` → `page.test.ts:465: expected true to be false` | yes |
| removido `if (!current) await goto(... /resultado ...)` de `confirmReport` | `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:134` | `T-09 leads to the result when the report ends the session` → `page.test.ts:669` nunca vê o `goto` | yes |
| removido `AND NOT EXISTS (SELECT 1 FROM reports ...)` de `FirstUnansweredQuizQuestion` | `api/internal/adapters/out/postgres/db/quizzes.sql.go:400` (o SQL gerado, que é o que roda) | `TestAnswerQuizQuestion/reported_question` → `quizzes_test.go:386: status 201 code "", want 409 question_out_of_order` | yes |
| `if !q.Reported {` → `if true {` nas contagens do `Quiz` | `api/internal/adapters/in/http/quizzes.go:193` | `TestGetQuiz/leaves_the_reported_out_of_the_counts` → `quizzes_test.go:237: answered 2 correct 2, want 1 and 1` | yes |

Cinco superfícies distintas, uma falha cada, cinco mutantes mortos. A primeira é a que
importa nesta rodada: sob ela, `arrangement()` em `:29` e `reasons()` em `:39` continuaram
passando, e só a asserção de regiões caiu - a correção está no lugar certo, e não é uma
asserção decorativa.

Carried from 5ab41b8, cinco mutantes da rodada 1, todos mortos na época e em superfícies
que o rebase não mexeu: `UNIQUE` removido de `reports.question_id` (matou C1), o ramo de
conclusão neutralizado em `report.go:84` (matou C26), o `NOT EXISTS` de reports removido de
`FirstUnansweredQuizQuestion` (matou C27, re-injetado agora), as contagens de `toQuiz`
contando a reportada (matou C25, re-injetado agora) e `disabled={!chosen || pending}` →
`disabled={pending}` no modal (matou C18).

Observação sem peso de veredito (carried from 5ab41b8): o mapeamento de violação do índice
único em `api/internal/adapters/out/postgres/reports.go:27` não é alcançado por nenhum
proof - a trava de `quizzes` serializa os dois reportes da mesma questão, então o segundo
sempre é recusado pela leitura de `ReportExists` antes de chegar ao `INSERT`. A door 1
segue provada (C1 no banco, C13 no comportamento); a linha é defesa a mais.

## Round 1 gap, closed

**G1 - a posição do bloco de motivos de M-06 não tinha check** (round 1, FAIL, C17). A
frame `16:955` desenha título → três motivos → frase → ações; C17 afirmava a ordem achatada
`h2, p, button-secondary, button-primary` e, à parte, os três rótulos e os três `value`,
mas nenhuma das duas alcançava onde o bloco de motivos ficava: `arrangement()` só percorre
`h1, h2, p, .field, button, a, progress` (`web/src/lib/testing/arrangement.ts:6`), que não
casa com o `<ul>`, o `<li>`, o `<label class="reason">` nem o `<input type="radio">`, e
`reasons()` (`:21`) lê o documento inteiro.

**Fechada em `a3e8d65`** por `report-question-modal.test.ts:38`, que afirma
`regions(body)` igual a `['heading-h2', 'reasons', 'body-m', 'modal-actions']` - o mesmo
helper (`arrangement.ts:24`) que `session-card.test.ts:75` já usava. Verificado por
injeção, não por leitura: a mutação exata que a lacuna nomeava derruba o teste nessa linha,
e derruba só ela. O componente não mudou - `git diff 5ab41b8..a3e8d65` não traz
`report-question-modal.svelte` -, então o que a frame decide continua sendo o que a tela
desenha.

## Gate

Rodados por mim no HEAD rebaseado `a3e8d65`, uma invocação por alvo:

`go -C api test ./migrations` - 4 testes, 4 subtestes nomeados, 0 falhas (11,4 s)
`go -C api test ./internal/adapters/in/http` - 7 testes, 0 falhas (24,1 s)
`go -C api test ./internal/app/quiz` - 2 testes, 8 subtestes, 0 falhas (15,1 s)
`go -C api test ./internal/adapters/out/postgres` - 3 testes, 0 falhas (5,6 s)
`npx vitest run` (os 3 arquivos de tela) - 41 passed, 0 failed, com os 10 testes nomeados
pelas checks presentes um a um
`make check-generated` - `Generated code is up to date.`; `@redocly/cli@2.71.0 lint
openapi.yaml` - válido
`tests/dev/dev_env_test.sh early_signal` - `PASS: early_signal`, exit 0

Total: 37/37 checks com proof verde e evidência localizada; 0 falhas de teste; 5 mutantes
injetados, 5 mortos.
