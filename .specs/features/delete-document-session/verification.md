# Apagar PDF com sessão em andamento verification

**Verdict**: FAIL
**Profile**: ui
**Diff range**: 311d253..b45b267
**Round**: 6 - full
**Verifier**: independent sub-agent (author != verifier)

Rodada 6, **completa**, porque o conserto `0b44d10..b45b267` mudou código de produção (`document.go`), a ordem das travas e um documento vinculante (`docs/sequence-diagrams.md`). Seções marcadas `verified at b45b267`; o que o conserto não podia tocar (telas, contrato) está `carried from 0b44d10` ou de rodada anterior, dito em cada uma.

Os 33 proofs rodaram por mim no HEAD `b45b267`, todos verdes, cada subteste nomeado em `--- PASS` no `-v` (nenhum `[no tests to run]`, L-012): `app/document` 24 (347 s, incluindo C32 e C33), `adapters/in/http` 34, `app/quiz` 22, `adapters/out/postgres` 6, `domain/quiz` 7, `migrations` 3, 86 testes de tela; `make check-generated` e o lint do Redocly passaram. As injeções rodaram **depois** das suítes, sem concorrência com elas.

O que o conserto fecha, medido por mim: G7 (C33 mata a leitura antes da trava, `adjusts_test.go:782` e `:788`) e o ciclo de `questions` com o worker (C32 mata a trava da preparação depois do delete, `:720`, `deadlock detected`). O veredito continua FAIL por **duas** coisas, e elas são de natureza diferente, como o coordenador pediu para dizer:

- **G9 é um DEFEITO**, e o G8 não foi inteiramente removido: o ciclo da deleção com o worker de questões **continua no HEAD `b45b267`, sem mutação**, por um segundo caminho que a C32 não exercita. O worker trava a preparação e depois insere `quizzes`, e esse `INSERT` toma `FOR KEY SHARE` na linha de `subjects` (chave estrangeira `quizzes.subject_id`); `Delete` segura `subjects` com `FOR UPDATE` desde o primeiro passo e espera a linha da preparação. Reproduzido por sonda descartada: `worker insert of the session: <nil>` e `delete: ERROR: deadlock detected (SQLSTATE 40P01)`.
- **G10 é uma LACUNA DE PROOF**, sem consequência observada: `LockQuizzes` movida para depois de `lockPreparation` passa os quatro proofs de ordem. O par `quizzes` -> `preparação` é o único dos seis que nenhum proof pega, e o `plan.md` (door 5) afirma que cada posição tem um.

## Binding sources

*verified at b45b267 (uma chamada ao Figma tentada e o diagrama de sequência relido) e carried from 8f6def4 (a enumeração de T-08 e T-06: nenhum dos commits do conserto tocou tela).*

Tentei **uma** chamada nesta rodada (a mesma que nas anteriores, `74:1008`), `get_screenshot` em `74:1008` (arquivo `XDERoAhkZwIy6XKTCa31Tk`), e o servidor MCP recusou com o paywall de
rate limit do plano Starter. Não tentei as outras três, como mandado. Nenhuma frame foi vista por mim, e a questão aberta 1 do plano
segue aberta. A comparação é contra o wireframe, a descrição do set `SessionCard` e o código dos dois componentes.

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| Figma `9:334` (T-06, set `SessionCard`) | no — MCP rate limit | not compared - frame not opened | - |
| Figma `74:1008` (T-08, falha na geração) | no — MCP rate limit (uma chamada tentada nesta rodada, recusada) | not compared - frame not opened | - |
| Figma `10:638` (T-08, material esgotado) | no — MCP rate limit | not compared - frame not opened | - |
| Figma `10:588` (T-08, preparando) | no — MCP rate limit | not compared - frame not opened | - |
| `docs/wireframes.md:434` — linha `Erro` de T-06 | yes - lida no repo, carried from 509cf6e | none | - |
| `docs/wireframes.md:585` — linha `Erro` de T-08 | yes - lida no repo, carried from 8f6def4 | none | - |
| `session-card.svelte:1-11` — descrição do set `SessionCard` | yes - lida no repo, carried from 509cf6e | none | - |
| `docs/sequence-diagrams.md#apagar-pdf-us-12` (conteúdo alterado por `b45b267`) | yes - relido no repo no HEAD, ver o parágrafo abaixo | a correção está certa sobre a ordem que a C32 exerce e **incompleta**: não menciona o `FOR KEY SHARE` que o worker toma em `subjects` (G9), e afirma que "uma sessão nasce sob essa trava", o que hoje só vale para a sessão retry (item 0023, ainda não construído) e não para o worker, cujo `writeSession` não trava a disciplina (`generation.go:261`) | o ciclo `subjects` / preparação com o worker, que o diagrama prescreve (G9) |

**`docs/sequence-diagrams.md#apagar-pdf-us-12`, o documento vinculante que o conserto alterou.** Julguei a correção em vez de aceitá-la. O que ela diz está certo e eu o reproduzi: a trava da preparação vem antes da cascata porque o worker trava a preparação e depois toma `FOR KEY SHARE` nas linhas de `questions`, e uma deleção que segura essas linhas e espera a preparação deadlocka (o mutante j, a ordem antiga, falha em `adjusts_test.go:720`). O que ela omite é que a ordem `subjects` -> sessões -> preparação deixa a deleção segurando `subjects` com `FOR UPDATE` enquanto espera a preparação, e o worker precisa de `FOR KEY SHARE` nessa mesma linha para inserir a sessão: o diagrama prescreve um ciclo (G9). A frase "uma sessão nasce sob essa trava" também confunde o worker, que não trava a disciplina, com a sessão retry da US-20.

**T-06, bloco da sessão, estado `failed` sem PDF** - carried from 509cf6e: o fix não tocou `session-card.svelte` nem o seu teste, e
o proof de C25 e C26 rodou verde de novo. A enumeração completa (título, linha, duas ações em ordem, ausência de "Tentar de novo", destino da
saída, regiões `['text', 'actions']`) continua como na rodada 1.

**T-08, estado `failed` sem PDF** - carried from 8f6def4 (o passo 1 refeito na rodada 2; nenhum arquivo de tela mudou depois). O que o wireframe e o código decidem e um seletor alcança:
a marca (`<span class="mark">` com o `alert-circle`), o título "Não foi possível preparar a sessão", e a coluna `.ways-out` com a linha
"Os PDFs escolhidos foram apagados.", "Escolher outros PDFs" como primary e "Voltar à disciplina" como secondary, nessa ordem
(`preparando/+page.svelte:162-188`). Cada elemento tem asserção agora, e a **composição** também:

- lista achatada, ordem, texto e ícones: `preparando/page.test.ts:249` - `expect(arrangement(state)).toEqual(['h1 Não foi possível preparar a sessão', 'p Os PDFs escolhidos foram apagados.', 'button-primary Escolher outros PDFs', 'button-secondary Voltar à disciplina [chevron-left]'])`
- as regiões da tela, na ordem: `:258` - `expect(regions(state)).toEqual(['mark', 'heading-h2', 'ways-out'])`
- o que fica dentro da coluna: `:259-263` - `expect(regions(state.querySelector('.ways-out'))).toEqual(['body-m', 'button', 'button'])`
- a marca presente com o seu ícone: `:266` - `expect(state.querySelector('.mark img')).toBeTruthy()`
- ausência de "Tentar de novo": `:248` - `queryByRole('button', { name: 'Tentar de novo' })` nulo
- os dois destinos: `:267-272`, os dois `href`

O que o código renderiza e o desenho não tem: nada que eu ache. Registro, como na rodada 1 e sem peso, que o tamanho de 56px da marca é do `.mark`, que é
classe do design system e fora do alcance de seletor por decisão enumerada, e que a cor de perigo do título é de token.

## Checks

*verified at b45b267 (proofs e resultados). `b45b267` só acrescentou linhas ao fim de `adjusts_test.go` (a partir da 665) e mudou `document.go`, então as citações de `adjusts_test.go` até a linha 664 são carried from 0b44d10 e as de `document.go` estão refrescadas abaixo. As dos arquivos de borda e de tela são carried from 8f6def4.*

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | `204` e nenhuma linha nas cinco tabelas, pela rota | `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument\|...' -v` - `--- PASS: TestDeleteDocumentWithSession/takes_the_questions_the_answers_and_the_reports` | `api/internal/adapters/in/http/document_deletion_test.go:353` - `if r.code != 204`; `:366` - `if n := h.count(t, c.sql, c.args...); n != 0` sobre `questions`, `options`, `reports`, `quiz_questions` e `answers` | PASS |
| C2 | a mesma remoção na própria camada | `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession\|...' -v` - `--- PASS: .../takes_the_questions_the_answers_and_the_reports` | `api/internal/app/document/adjusts_test.go:191` - `if n := e.count(t, c.sql, args...); n != 0` | PASS |
| C3 | uma transação só | `go -C api test ./internal/adapters/out/postgres -run 'TestDocumentDeleteAndSessionAdjustmentAreOneTransaction\|TestRenumberQuizQuestions' -v` - `--- PASS: TestDocumentDeleteAndSessionAdjustmentAreOneTransaction` | `api/internal/adapters/out/postgres/quiz_deletion_test.go:172` - `!errors.Is(err, errQueueRefused)`; `:185` sessão ainda `in_progress`; `:188` preparação ainda `running`; `:192` `river_job ... != 0` (carried from 509cf6e, arquivo intocado) | PASS |
| C4 | PDF de outro aluno: `404`, nada tocado | `--- PASS: TestDeleteDocumentWithSession/other_student_keeps_the_session` e `--- PASS: TestContractIsolation` | `document_deletion_test.go:381` - `if r.code != 404`; `:394` - `quiz_questions ... != 2`; `api/internal/adapters/in/http/subjects_test.go:902` - `checkProblem(t, key+" with another student's id", r, 404, NotFound)` | PASS |
| C5 | PDF sem questão: `204`, nenhuma sessão ajustada | `--- PASS: TestDeleteDocumentWithSession/no_question_adjusts_no_session` | `adjusts_test.go:211` - `got != "in_progress"`; `:214` - `!samePositions(got, 1, 2)` | PASS |
| C6 | a rota mantém as respostas do contrato | `--- PASS: TestContractDeleteDocument` e `--- PASS: TestContractSecurity` | `document_deletion_test.go:279` - `[]string{"204", "400", "401", "404"}` com `slices.Equal`; `api/internal/adapters/in/http/accounts_test.go:491` - `if !op.public && !unauthenticated` | PASS |
| C7 | a tabela de decisão das quatro linhas | `go -C api test ./internal/domain/quiz -run 'TestAfterDocumentDeleted' -v` - 6 subtestes `--- PASS` | `api/internal/domain/quiz/deletion_test.go:18-27` - os seis casos; `:31` - `if got != c.want` (carried from 509cf6e) | PASS |
| C8 | sobra questão → `in_progress`, `completed_at` nulo | `--- PASS: .../session_carries_on_and_renumbers` | `adjusts_test.go:234` - `got != "in_progress"`; `:237` - `completed_at IS NULL ... != 1` | PASS |
| C9 | posições de 1 a n, na ordem que tinham | `--- PASS: .../session_carries_on_and_renumbers`, `.../renumbers_in_the_order_the_positions_had` e `--- PASS: TestRenumberQuizQuestions` com 4 subtestes | `adjusts_test.go:240` - `!samePositions(got, 1, 2, 3)`; `quiz_deletion_test.go:145` - `positions %v, want %v (invariant 11)` | PASS |
| C10 | o índice de posição é `DEFERRABLE INITIALLY DEFERRED` | `go -C api test ./migrations -run 'TestQuizzesMigrationIndexes' -v` - `--- PASS: .../positions_are_deferred` | `api/migrations/quizzes_test.go:182` - `"quiz_questions_quiz_id_position_key deferrable initially-deferred"`; `:190` - `!slices.Equal(got, want)` (carried from 509cf6e) | PASS |
| C11 | nada a responder e algo respondido → `completed` | `--- PASS: .../completes_when_nothing_is_left_to_answer` | `adjusts_test.go:279` - `got != "completed"`; `:282` - `completed_at IS NOT NULL ... != 1` | PASS |
| C12 | nenhuma `quiz_questions` → sessão apagada | `--- PASS: .../deletes_the_empty_session` | `adjusts_test.go:301` - `got != ""` | PASS |
| C13 | nada respondido e nada a responder → apagada, nos dois caminhos | `--- PASS: .../deletes_the_session_with_nothing_answered` e `.../deletes_the_completed_session_that_leaves_the_history` | `adjusts_test.go:318` e `:333` - `got != ""` | PASS |
| C14 | `completed` que sobrevive mantém `completed_at` | `--- PASS: .../keeps_completed_at` | `adjusts_test.go:359` - `if after != before` (`completed_at::text` antes e depois); `:362` - status ainda `completed` | PASS |
| C15 | a disciplina fica sem sessão `in_progress`, e a preparação nova é aceita com `202` em vez de `409 quiz_in_progress` | `--- PASS: .../frees_the_subject_for_another_session` (camada) e `--- PASS: TestDeleteDocumentFreesTheSubject` (borda) | `document_deletion_test.go:430` - `checkProblem(t, "a session in progress holds the subject", before, 409, QuizInProgress)`; `:442` - `if after.code != 202`; camada: `adjusts_test.go:381` - `e.subjectID); n != 0` | PASS |
| C16 | responder questão que saiu → `404` | `--- PASS: TestAnswerQuizQuestion/question_deleted_with_its_pdf` | `api/internal/adapters/in/http/quizzes_test.go:497` - `if r.code != 404`; `:499` - `checkProblem(..., r, 404, NotFound)` (carried from 509cf6e) | PASS |
| C17 | a linha da sessão é travada antes de contar | `--- PASS: TestDeleteDocumentLocksTheSession` | `adjusts_test.go:559-560` - `if n := e.count(t, "SELECT count(*) FROM documents WHERE id = $1", gone); n != 1 { t.Fatal("the PDF was deleted while the session's row was held by another transaction") }`; `:568-569` - `SELECT 1 FROM documents WHERE id = $1 FOR UPDATE NOWAIT` e `t.Fatalf("the PDF's row is already locked while the deletion waits for the session, so it deleted before locking: %v", err)`; `:575` - o laço que grava as duas respostas, a de `first` e a de `leaving`; `:593` - `got != "completed"` | PASS |
| C18 | só as questões do PDF apagado saem | `--- PASS: .../keeps_the_other_pdf_in_the_session` | `adjusts_test.go:405` - `answers ... n != 1`; `:408` - `reports ... n != 1`; `:411` - `!samePositions(got, 1, 2, 3)` | PASS |
| C19 | o PDF sai de `quiz_preparation_documents` nos três estados | `--- PASS: .../leaves_the_choice/{running,failed,exhausted}` | `adjusts_test.go:455` - `... document_id = $2` com `n != 0`; `:459` - `n != 1` para o que fica | PASS |
| C20 | `running` sem PDF → `failed` e `quiz_preparation.updated` | `--- PASS: .../fails_the_preparation_left_without_a_pdf` e `.../notifies_the_open_tabs` | `adjusts_test.go:476` - `got != "failed"`; `:495` - `payload.Event != "quiz_preparation.updated"`; `:501` - `payload.Data.SubjectID != e.subjectID` | PASS |
| C21 | `running` com PDF sobrando fica `running`, sem evento | `--- PASS: .../keeps_the_preparation_running` | `adjusts_test.go:516` - `got != "running"`; `:520` - `t.Error("the channel carried an event for a preparation that did not change")` | PASS |
| C22 | o worker escreve a sessão sem questão do PDF que saiu | `go -C api test ./internal/app/quiz -run 'TestRun\|TestPrepareRacesADocumentDeletion' -v` - `--- PASS: TestRun/a_chosen_pdf_was_deleted` | `api/internal/app/quiz/generation_test.go:529` e `:534` (carried from 509cf6e, arquivo intocado) | PASS |
| C23 | apagado o único PDF escolhido, o worker não escreve sessão | `--- PASS: TestRun/the_only_chosen_pdf_was_deleted` | `generation_test.go:566` - `FROM quizzes WHERE subject_id = $1) != 0`; `:570` - `status = 'failed'` igual a 1 | PASS |
| C24 | criar preparação sobre um PDF sendo apagado → `422 validation_failed` com `document_ids`, nunca `500`, porque as transações se serializam na linha da disciplina | `--- PASS: TestPrepareRacesADocumentDeletion`, `--- PASS: TestDeleteDocumentRacesAPreparation` e `--- PASS: TestDeleteDocumentLocksTheSubject` | `document_deletion_test.go:490-492` - `checkProblem(..., prepared, 422, ValidationFailed)` e `checkPreparationFields(..., FieldError{Field: "document_ids", Code: Required})`; `adjusts_test.go:629-630` - `if n := e.count(t, "SELECT count(*) FROM documents WHERE id = $1", docID); n != 1 { t.Fatal("the PDF was deleted while the subject's row was held by another transaction") }`; `:644-645` - `SELECT 1 FROM documents WHERE id = $1 FOR UPDATE NOWAIT` e `SELECT 1 FROM quizzes WHERE id = $1 FOR UPDATE NOWAIT` na transação que segura `subjects`, e `:648` - `t.Fatalf("%s is already locked while the deletion waits for the subject, so it took that lock first: %v", ...)`; a deleção conclui depois do commit. A trava da disciplina e a ordem dela contra `documents` e `quizzes` estão presas; a ordem dela contra a **leitura** `QuizzesOfDocument` não (G7, door 2) | PASS (para o que C24 reivindica) |
| C25 | T-06 `failed` sem PDF: título, linha, duas ações, sem "Tentar de novo" | `cd web && npx vitest run src/lib/components/session-card.test.ts ...` - `✓ SessionCard offers no retry when no PDF is left` | `web/src/lib/components/session-card.test.ts:164`, `:170`, `:171`, `:173` (carried from 509cf6e, arquivo intocado) | PASS |
| C26 | T-06 `failed` com PDF continua com "Tentar de novo" primary | `✓ SessionCard draws each state as the design draws it` | `session-card.test.ts:67` e `:86` (carried from 509cf6e) | PASS |
| C27 | T-08 `failed` sem PDF: título, primary, secondary, sem "Tentar de novo", e a composição marca, título e saídas dentro da própria coluna | `npx vitest run '...preparando/page.test.ts' -t 'T-08 offers no retry when no PDF is left'` - `✓ T-08 offers no retry when no PDF is left` | `preparando/page.test.ts:258` - `expect(regions(state)).toEqual(['mark', 'heading-h2', 'ways-out'])`; `:259-263` - `expect(regions(state.querySelector('.ways-out') as HTMLElement)).toEqual(['body-m', 'button', 'button'])`; `:266` - `expect(state.querySelector('.mark img')).toBeTruthy()`; `:249` - `expect(arrangement(state)).toEqual([...])` | PASS |
| C28 | T-08 relê a disciplina no evento e passa a esse estado | `✓ T-08 reads the subject again when the preparation ends with no PDF` | `preparando/page.test.ts:286` - `source.send('quiz_preparation.updated', ...)`; `:287` - `await screen.findByRole('heading', { name: 'Não foi possível preparar a sessão' })`; `:288` - nenhum "Tentar de novo" | PASS |
| C29 | depois do `204`, T-06 relê e o bloco mostra as contagens novas | `✓ T-06 shows the session block the deletion left` | `[subject_id]/page.test.ts:1733` e `:1741` (carried from 509cf6e, arquivo intocado) | PASS |
| C30 | deleção que falha deixa M-03 aberta | `✓ T-06 keeps M-03 open when the delete fails` | `[subject_id]/page.test.ts:1757-1763` (carried from 509cf6e) | PASS |
| C31 | `document_ids` vazio descrito no contrato, gerado batendo, lint verde | `make check-generated` - `Generated code is up to date.`; `npx --yes @redocly/cli@2.71.0 lint openapi.yaml` - `Woohoo! Your API description is valid.` | `openapi.yaml:1007`, o mesmo texto em `api.gen.go` e `web/src/lib/api/schema.d.ts:647` (carried from 509cf6e) | PASS |
| C32 | a deleção e o worker de questões se sobrepondo não dão deadlock: com o worker segurando a preparação e tomando o *key share* da questão que a sessão apresenta, a deleção responde sem erro e o PDF some (AC 18, AC 19, door 5) | `go -C api test ./internal/app/document -run 'TestDeleteDocumentDoesNotDeadlockWithTheWorker' -v` - `--- PASS: TestDeleteDocumentDoesNotDeadlockWithTheWorker (16.70s)` | `api/internal/app/document/adjusts_test.go:712` - `SELECT 1 FROM questions WHERE id = $1 FOR KEY SHARE` na transação do worker; `:720` - `t.Fatalf("delete: %v, want no error: the two transactions have to serialise, not deadlock", err)`; `:722` - `if n := e.count(t, "SELECT count(*) FROM documents WHERE id = $1", docID); n != 0`. **O proof exerce só o caminho de `questions`, e a claim diz "não dão deadlock com o worker": o caminho de `subjects` (G9) deadlocka no HEAD** | PASS (para o caminho que exerce) |
| C33 | a deleção lê as sessões a ajustar **depois** de ter a linha da disciplina: a sessão nascida sob a trava é ajustada e não fica `in_progress` com zero questões (AC 11, invariante 8, door 2) | `go -C api test ./internal/app/document -run 'TestDeleteDocumentReadsTheSessionsUnderTheSubjectLock' -v` - `--- PASS: TestDeleteDocumentReadsTheSessionsUnderTheSubjectLock (16.53s)` | `adjusts_test.go:781` - `if n := e.count(t, "SELECT count(*) FROM quizzes WHERE id = $1", quizID); n != 0 {` com a mensagem `the session born under the lock was left behind with %d question(s)` em `:782`; `:785-788` - `SELECT count(*) FROM quizzes WHERE subject_id = $1 AND status = 'in_progress'` com `n != 0` e `still hold the subject (invariant 8)` | PASS |

33/33 checks com proof verde e evidência localizada. C32 e C33 passam, mas a C32 prova um caminho do ciclo e a claim dela cobre dois; por isso o G9 cai no `Coverage` e no `Test policy`, e a C32 fica PASS no que exerce.

As alegações do autor sobre `b45b267`, conferidas contra o diff `0b44d10..b45b267`: (a) `lockPreparation` toma a linha antes de `Documents().Delete` (`document.go:193`, o delete em `:201`) e `failPreparation` aplica a decisão depois da cascata, sem trava própria (`:281`) - **sustentado**; (b) C32 mata a ordem antiga (mutante j: `deadlock detected`) - **sustentado, por mim**; (c) C33 mata a leitura antes da trava (mutante k: `:782` e `:788`) - **sustentado, por mim**; (d) "cada um dos seis pares tem um proof que morre quando o passo passa do seguinte" - **desmentido para um par**: `LockQuizzes` depois de `lockPreparation` passa tudo (G10); (e) "a trava da preparação antes do delete é o que remove o ciclo com `generation.go`" - **desmentido pela metade**: remove o ciclo de `questions` e deixa o de `subjects` (G9).

## Coverage

*Recomputado at b45b267 nas linhas da ordem das travas e das corridas com o worker; as outras são carried (a data de cada uma está na linha).*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| statuses de `DELETE /api/documents/{document_id}` (4) - carried from 509cf6e | `openapi.yaml` + `document_deletion_test.go:279` | 204 C1 · 400 C6 · 401 C6 · 404 C4 | - |
| linhas da tabela de decisão de `AfterDocumentDeleted` (4) - carried from 509cf6e | `deletion.go:33-42` | as quatro em C7 | - |
| os três desfechos da sessão (3) - carried from 509cf6e | `docs/domain-model.md` + `adjustQuiz` | C8 e C9 · C11 · C12 e C13 | - |
| caminhos que levam a apagar a sessão (3) - carried from 509cf6e | `adjustQuiz` + door 1 | C12 · C13 · C13 | - |
| tabelas que a cascata do PDF leva (6) - carried from 509cf6e | migrações `00007`-`00009` | cinco em C1 e C2, `pages` em C2 | - |
| estados da preparação depois da deleção (3) - carried from 509cf6e | `failPreparation` | C20 · C21 · C19 | - |
| as quatro travas de `Delete` (4) - verified at b45b267 | `document.go:181` (`LockSubject`), `:188` (`LockQuizzes`), `:193` (`lockPreparation`), mais o `Documents().Delete` em `:201`; as travas dos que correm com ela, em `quiz.go:72`, `quiz.go:129`, `answer.go:54`, `report.go:32`, `end.go:27`, `generation.go:126`, `:261`, `:318` e `documents.go` (`LockByID`) | cada uma presente: `LockSubject` C24 (a), `LockQuizzes` C17 (l), `lockPreparation` C32 (m: sem trava o `UPDATE` do status espera a do worker e deadlocka) | - |
| os seis pares ordenados entre `subjects`, as sessões, a preparação e o delete (6) - verified at b45b267 | as 4 travas acima | `subjects` antes das sessões C24 (b) · `subjects` antes da preparação C24 (c) · `subjects` antes do delete C24 (d) · as sessões antes do delete C17 (g) · a preparação antes do delete C32 (j) | **as sessões antes da preparação: `LockQuizzes` movida para depois de `lockPreparation` passa C17, C24, C32 e C33 (G10, mutante f)** |
| a leitura `QuizzesOfDocument` depois de `LockSubject` (1) - verified at b45b267 | `document.go:184` | C33 (k) | - |
| quem mais trava linhas deste agregado e pode fechar ciclo com `Delete` (8) - verified at b45b267 | os `Lock*` listados acima, lidos um a um | `Answer`, `Report`, `End`: só a linha da sessão, depois só escrevem nela e nos filhos dela, sem tocar `subjects` nem a preparação, **nenhum ciclo** · `Prepare`: `subjects` primeiro, como `Delete`, **nenhum ciclo** · `ClosePreparation`: só a linha da preparação e os filhos dela, **nenhum ciclo** · `LockByID` do worker de PDFs: só `documents` e `pages`, **nenhum ciclo** · a manutenção: só `sessions`, `password_resets`, `login_attempts` e objetos órfãos, fora do agregado, **nenhum ciclo** | **o worker de questões `writeSession` (`generation.go:261`): trava a preparação e depois `INSERT INTO quizzes`, que toma `FOR KEY SHARE` na linha de `subjects` que `Delete` segura com `FOR UPDATE` - ciclo, `40P01` no HEAD (G9)** |
| corridas com o worker de questões (3) - verified at b45b267 | `docs/sequence-diagrams.md#preparar-sessão-us-13` + `generation.go` | em sequência, sem as questões do PDF C22 · em sequência, preparação `failed` e nenhuma sessão C23 · sobrepostas, sem deadlock C32 | **sobrepostas pelo caminho de `subjects`: nenhum proof (G9)** |
| one-way doors (5) - verified at b45b267 | `plan.md#landing` | door 1 C7 e C13 · door 2 C3, C24 e C33 · door 3 C9 e C10 · door 4 C7 · door 5 C32 | **door 5, "each of those positions has a proof that fails when the step is moved past the next one" (`plan.md`): falso para o par das sessões e da preparação (G10)** |
| camadas de cada decisão (3) - carried from 8f6def4 | `Test policy` + os arquivos | desfecho C1/C7 · renumeração C9/C9/C10 · preparação C20/C23 | - |
| composição dos estados novos de T-06 e T-08 (2 telas) - carried from 8f6def4 | os dois testes | T-06 C25 (`session-card.test.ts:170`) · T-08 C27 (`page.test.ts:258`, `:259`, `:266`) | - |
| estados do bloco da sessão de T-06 (3) e de T-08 (2) - carried from 509cf6e | `docs/wireframes.md:434` e `:585` | C25 · C26 · C29 · C27 · C28 | - |
| claims que nomeiam status, rota ou shape (7: C1, C4, C6, C15, C16, C24, C31) - carried from 8f6def4 | os proofs de cada uma | todos na borda ou no contrato | - |
| frames vinculantes (4) - verified at b45b267 | `plan.md#sources` | nenhuma foi vista por mim (rate limit); o que cada uma descreve é atribuído a C25, C26, C27 | a comparação com a frame (questão aberta 1) |
| documentos que esta mudança corrige (4) - carried from 509cf6e | o diff da rodada 1 | `wireframes.md` C25 e C27 · `sequence-diagrams.md` C17, e agora C32 e C33 · `openapi.yaml` C31 · backlog `[x]` | - |

**Unproven**: G9 (corrida com o worker pelo caminho de `subjects`) e G10 (o par sessões/preparação). A linha de frames vinculantes é limite externo, e não um membro de código sem proof. Os cinco `Lock*` que não são da deleção foram lidos um a um por mim (lista na linha acima), e a busca por uma quinta trava achou uma: o *key share* de chave estrangeira que o worker toma em `subjects` (uma trava de linha implícita, e é a que fecha o ciclo de G9).

## Test policy rows

*verified at b45b267 na linha "Decide, alcançado por uma borda" (classifica `document.go`); as outras carried from 8f6def4.*

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decide, alcançado por uma borda | `api/internal/app/document/document.go`; `api/internal/adapters/out/postgres/queries/quizzes.sql` | um na borda **e** um na sua própria camada; um caso por linha da tabela | **no**. `document.go` decide a ordem das quatro travas e a da leitura. Cinco dos seis pares têm proof próprio que morre quando o passo se move (b, c, d, g, j), a leitura tem o seu (k), e cada trava ausente morre (a, l, m). **O par sessões antes da preparação não tem (f, G10)**, e a decisão de **segurar `subjects` com `FOR UPDATE` enquanto espera a preparação** (G9) é uma decisão desse arquivo que fecha um ciclo com o worker e que nenhum proof exerce pelo caminho do `INSERT INTO quizzes` (L-014: o proof alcança um dos dois caminhos do ciclo). Os outros ramos da linha: yes, borda C1, C4, C15; camada C2, C5, C8 a C21. `quizzes.sql`: yes - C1 e C9 |
| Decide, não alcançado por uma borda | `deletion.go`; `session-card.svelte`; `preparando/+page.svelte` - carried from 8f6def4 | um na sua própria camada, um caso por linha | yes - C7, C25 e C26, C27 e C28 |
| Entrada que não decide nada | o `document_id` do caminho - carried from 509cf6e | um na borda | yes - C1, C4, C6 e `TestDeleteDocument/malformed_id` |
| Instrumentação, repasses | `quiz_deletion.go`; `ports.go`; os gerados; `[subject_id]/+page.svelte` - carried from 509cf6e | nenhum próprio | yes - C1 a C21, o compilador, C31 e C29 |

L-018, os arquivos que o conserto muda: `document.go` (a linha acima), `adjusts_test.go` (teste), `docs/sequence-diagrams.md` (documento vinculante, relido), `plan.md` e `checks.md` (artefatos).

## Faults injected

*verified at b45b267. Worktrees isolados (`/tmp/vt-a` a `m`, `git worktree add ... HEAD --detach`), removidos com `git worktree remove --force` e `git worktree prune`; nenhum `git stash`; nenhuma mutação na árvore real. Injeções sequenciadas depois das suítes. Cada mutante rodou `TestDeleteDocumentLocksTheSession`, `TestDeleteDocumentLocksTheSubject`, `TestDeleteDocumentDoesNotDeadlockWithTheWorker` e `TestDeleteDocumentReadsTheSessionsUnderTheSubjectLock` na mesma invocação.*

Baseline de `git status --porcelain` da árvore real, antes e depois: ` M .specs/LESSONS.md`, ` M .specs/lessons.json`, `?? .specs/features/delete-document-session/verification.md`, **idênticos** (`diff` vazio, conferido depois de cada bloco).

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| `LockSubject` removida (a) | `api/internal/app/document/document.go:181` | `TestDeleteDocumentLocksTheSubject` - `adjusts_test.go:630`; também `TestDeleteDocumentReadsTheSessionsUnderTheSubjectLock` (`:770`, violação de chave estrangeira) | yes |
| `LockSubject` depois de `LockQuizzes` (b) | `document.go:181` | `TestDeleteDocumentLocksTheSubject` - `:648`, `55P03` em `quizzes`; e C33 em `:782` | yes |
| `LockSubject` depois de `lockPreparation` (c) | `document.go:181` | `TestDeleteDocumentLocksTheSubject` - `:648`, `55P03` em `quizzes`; e C33 em `:782` | yes |
| `LockSubject` depois de `Documents().Delete` (d) | `document.go:181` | `TestDeleteDocumentLocksTheSubject` - `:648`, `55P03` em `documents`; e C33, `delete: ERROR: deadlock detected` em `:777` | yes |
| `LockQuizzes` depois de `lockPreparation` (f) | `document.go:188` | os quatro proofs acima | **no** (os quatro `--- PASS`) |
| `LockQuizzes` depois de `Documents().Delete` (g) | `document.go:188` | `TestDeleteDocumentLocksTheSession` - `:569`, `55P03` em `documents` | yes |
| `lockPreparation` depois de `Documents().Delete`, a ordem antiga (j) | `document.go:193` | C32 - `adjusts_test.go:720: delete: ERROR: deadlock detected (SQLSTATE 40P01), want no error` | yes |
| `QuizzesOfDocument` antes de `LockSubject` (k) | `document.go:184` | C33 - `adjusts_test.go:782` e `:788` | yes |
| `LockQuizzes` removida (l) | `document.go:188` | `TestDeleteDocumentLocksTheSession` - `:560` | yes |
| a preparação lida sem trava, só `FindPreparation` (m) | `document.go:193` | C32 - `:720`, `deadlock detected` (o `UPDATE` do status espera a linha que o worker segura) | yes |

Dos 10 mutantes, 9 mortos e 1 sobrevivente (f, G10). Sobre `f`: não há ciclo observável hoje, porque nenhuma outra transação toma uma sessão afetada e depois a preparação, ou o contrário (a leitura das 8 travas está na linha de `Coverage`); é a promessa do `plan.md` que não tem proof.

**G9 por sonda descartada, no HEAD sem mutação**: uma transação segura `quiz_preparations ... FOR UPDATE` (o que `generation.go:261` faz primeiro), `Delete` roda em segundo plano, e depois de 500 ms a transação insere em `quizzes` com o `subject_id` da disciplina (o que `CreateQuiz` faz em `quizzes.go:212`). `Delete` devolve `ERROR: deadlock detected (SQLSTATE 40P01)`. Com `LockUserSubject` trocado por `FOR NO KEY UPDATE` num worktree (que continua conflitando com ele mesmo, então `Prepare` e `Delete` se serializam, e não conflita com o `FOR KEY SHARE` da chave estrangeira), a mesma sonda termina com `delete: <nil>`, e `TestDeleteDocumentLocksTheSubject` continua passando. Não apliquei isso: é uma pista para quem decidir.

**Perguntas do coordenador, respondidas**
1. *A nova ordem.* Quatro travas, seis pares: cinco mortos, um não (G10). Mover a preparação para antes de `LockQuizzes` é o mutante `f` (sem consequência hoje); para antes de `LockSubject`, não injetei, mas a leitura dos outros trava mostra o risco: `Prepare` segura `subjects` e apaga uma preparação terminada (`DeleteFinishedPreparations`), então `Delete` segurando a preparação e esperando `subjects` fecharia um ciclo com ele. A quinta trava existe e é o *key share* de `subjects` do worker (G9). `Answer`, `Report`, `End`, `Prepare`, `ClosePreparation`, o worker de PDFs e a manutenção: nenhum fecha ciclo com `Delete`.
2. *O ciclo apenas mudou de lugar?* Parcialmente. O de `questions` foi embora (C32 e o mutante j o provam), e o de `subjects` já existia na ordem antiga e **continua**: `lockPreparation` roda com `subjects` ainda seguro.
3. *C32 prova o que diz?* Prova um interleaving: o do `FOR KEY SHARE` em `questions`. Os 300 ms de `:710` têm a fraqueza que o coordenador apontou (uma deleção que não tivesse chegado à preparação passaria por qualquer ordem), mas todos os mutantes de ordem morreram nele, então é um falso-pass possível e nunca observado. O que ele não prova é o caminho de `subjects`.
4. *Test policy e Coverage*: re-julgados acima; a linha "Decide, alcançado por uma borda" continua `no`.

**Nota de precisão, sem peso**: o comentário de C33 (`adjusts_test.go:736`) diz que o worker escreve a sessão "in the transaction that holds the subject"; o `writeSession` (`generation.go:261`) trava só a preparação. A sessão que nasce sob a trava da disciplina é a retry da US-20 (item 0023, não construído), então C33 prova uma garantia para um escritor futuro, e o plano e o diagrama deveriam dizer isso.

## Ranked gaps

1. **G9 - DEFEITO: a deleção ainda deadlocka com o worker de questões, pelo caminho de `subjects`** (AC 18, AC 19, C32, door 5, `docs/sequence-diagrams.md`) - `api/internal/app/document/document.go:181` (a trava de `subjects` com `FOR UPDATE`, seguida da espera em `:193`) contra `api/internal/app/quiz/generation.go:261` e `api/internal/adapters/out/postgres/quizzes.go:212` (o `INSERT INTO quizzes`, que toma `FOR KEY SHARE` na linha de `subjects`). `40P01` reproduzido no HEAD, sem mutação. Não é conserto de teste: é a ordem de travas do desenho, e o `docs/sequence-diagrams.md` corrigido por `b45b267` ainda a prescreve. Uma pista medida: `LockUserSubject` com `FOR NO KEY UPDATE` (`api/internal/adapters/out/postgres/queries/quizzes.sql:8`) elimina o ciclo na sonda, e quem decidir deve avaliar os outros chamadores dessa trava.
2. **G10 - LACUNA DE PROOF: o par sessões antes da preparação não tem proof** (door 5 do `plan.md`, `Test policy`) - `api/internal/app/document/document.go:188-193`. Mutante `f` sobrevivente, provado, sem consequência observada. Conserto de teste, se o usuário quiser: no teste das sessões (`adjusts_test.go:529`), sondar `SELECT 1 FROM quiz_preparations WHERE id = $1 FOR UPDATE NOWAIT` na transação que segura a sessão: a deleção ainda não pode ter tomado a preparação. Ou estreitar a frase de door 5 em `plan.md` a "a preparação antes do delete".

Resumo para a decisão do usuário: **G9 é um defeito de código** (e de desenho), e a decisão que ele exige é de projeto. **G10 é uma lacuna de proof**, isolada, e pode ser fechada com uma linha de teste ou com uma frase do plano.

## Gate

*verified at b45b267. Uma invocação por pacote, com `-v`, sem mutação concorrente.*

`go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument|TestContractDeleteDocument|TestContractIsolation|TestContractSecurity|TestAnswerQuizQuestion' -count=1 -v` - 34 `--- PASS`, 0 falhas (28,7 s)
`go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession|TestDeleteDocumentWithPreparation|TestDeleteDocumentLocksTheSession|TestDeleteDocumentLocksTheSubject|TestDeleteDocumentDoesNotDeadlockWithTheWorker|TestDeleteDocumentReadsTheSessionsUnderTheSubjectLock' -count=1 -v` - 24 `--- PASS`, 0 falhas (347,0 s)
`go -C api test ./internal/app/quiz -run 'TestRun|TestPrepareRacesADocumentDeletion' -count=1 -v` - 22 `--- PASS`, 0 falhas (33,0 s)
`go -C api test ./internal/adapters/out/postgres -run 'TestDocumentDeleteAndSessionAdjustmentAreOneTransaction|TestRenumberQuizQuestions' -count=1 -v` - 6 `--- PASS`, 0 falhas (24,2 s)
`go -C api test ./internal/domain/quiz -run 'TestAfterDocumentDeleted' -count=1 -v` - 7 `--- PASS`, 0 falhas
`go -C api test ./migrations -run 'TestQuizzesMigrationIndexes' -count=1 -v` - 3 `--- PASS`, 0 falhas
`npx vitest run` nos 3 arquivos de tela - 86 passed, 0 failed, com os 6 testes nomeados pelas checks presentes um a um
`make check-generated` - `Generated code is up to date.`; `@redocly/cli@2.71.0 lint openapi.yaml` - válido

Total: 33/33 proofs verdes e 33/33 checks provadas no que exercem; 10 mutantes injetados, 9 mortos, 1 sobrevivente; 1 defeito (G9) e 1 lacuna de proof (G10).

## Nota do autor, depois do intervalo verificado

Escrita por mim, o autor, e não pelo Verifier: o relatório acima cobre
`311d253..b45b267`, e dois commits pousaram depois dele.

- `19fb51f test(api): prove the sixth pair of the lock order` fecha o **G10** que este
  relatório lista. A transação que segura a sessão passou a sondar a linha da preparação
  com `FOR UPDATE NOWAIT`, e o mutante f morre com `55P03` em `quiz_preparations`
  (medido por mim, numa worktree descartada). Os seis pares da ordem das travas passam a
  ter proof, que é o que a door 5 afirma. Não verificado de forma independente.
- `2534e4c docs(backlog): own the lock-order defect as item 0028` não toca código.

O **G9** segue aberto e sem conserto, por decisão do usuário: o item
[0028](../../../docs/backlog/0028-ordem-das-travas-do-agregado-quiz.md) é o dono, e a
questão aberta 2 do plano diz o que custa a quem usa. Seguindo a pista que o Verifier
mediu, achei que ela é insuficiente sozinha - trocar só o modo da trava reintroduz a
sessão vazia que a C33 prova -, e isso está escrito no item 0028 para quem o pegar.

Os ids das lições mudaram na mesclagem com a `main`: o item 0022 já tinha tomado `L-044`
a `L-047`, então as oito desta feature foram re-registradas pelo `lessons.py` como `L-048`
a `L-055`, com o mesmo texto, sinal, escopo e evidência. Onde o relatório acima as chama
de `L-044` a `L-051`, leia `L-048` a `L-055`.

O veredito acima continua valendo como está: **FAIL**, por G9.
