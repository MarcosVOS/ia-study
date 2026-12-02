# 0021 Apagar PDF com sessão em andamento checks

Profile: ui
Plan: `.specs/features/delete-document-session/plan.md`

33 checks in 4 slices · 5 one-way doors · 1 open, of which 0 block

A rodada 1 da verificação devolveu FAIL com três lacunas, e as três eram sobre o alcance
dos proofs e não sobre as claims: C15 e C24 nomeiam um código HTTP e estavam provadas só
na camada do caso de uso, e a composição do estado novo de T-08 não tinha check - um
mutante que tirava as saídas de dentro da coluna `.ways-out` passava os treze testes da
tela. C15 e C24 ganharam um segundo proof na borda; a claim de C27 passou a nomear a
composição, que é obrigação acrescentada e não claim enfraquecida. Nada foi removido.

As rodadas 3, 4 e 5 seguiram achando folga na mesma família - cada conserto prendia uma
trava e deixava livre a ordem das outras -, e a rodada 5 achou o que estava por baixo
disso: existe uma quarta trava, a da preparação, e a ordem que o `docs/sequence-diagrams.md`
prescrevia para ela fecha um ciclo com o worker de questões. Reproduzido no HEAD **sem
mutação nenhuma**: `delete: ERROR: deadlock detected (SQLSTATE 40P01)`, um `500`. Isso é
defeito de código e de desenho, não de proof: virou a door 5, a C32 e uma correção no
diagrama. A C33 fecha a outra metade, a leitura das sessões depois da trava.

A rodada 2 fechou as três e achou uma quarta, do mesmo tipo: a trava da linha da
disciplina - que é a porta 2, e que a claim de C24 nomeia como causa - não era presa por
proof nenhum, porque as duas corridas que a exercitam continuam verdes com a chamada
removida. C24 ganhou um terceiro proof, que segura a linha numa transação à parte em vez
de correr duas goroutines.

As quatro frames vinculantes (`9:334`, `74:1008`, `10:638`, `10:588`) não foram abertas: o
plano Starter do Figma não tinha nenhuma chamada MCP sobrando hoje, e o `create_session`
gastou a última (L-019, a mesma parede do item 0013). O que elas fixam está descrito nos
ACs 21 a 25 a partir de `docs/wireframes.md`, da descrição do set `SessionCard` que o
`session-card.svelte` carrega desde o item 0017, e do código dos dois componentes. A linha
`frames vinculantes` do `Coverage` registra isso em vez de afirmar uma comparação que não
houve.

Dois estados não têm frame própria: o bloco da sessão de T-06 e a tela T-08 com uma
preparação `failed` sem nenhum PDF escolhido. Os dois são construídos sobre o que já é
desenhado — a composição `Status=Failed` com a ação "Escolher outros PDFs" que o
`Status=Exhausted` desenha, e as saídas de `10:638` e `10:588` — e entram na dívida do item
0027, como nos itens 0018, 0019 e 0020.

A rodada 6 achou o resto do ciclo: o `INSERT INTO quizzes` do worker toma `FOR KEY SHARE`
em `subjects`, que esta transação segura com `FOR UPDATE` enquanto espera a preparação.
A C32 prova a corrida sobreposta pelo caminho de `questions`, e **não** pelo de `subjects`,
que fica sem proof e sem conserto aqui por decisão do usuário: o conserto muda o modo de
uma trava que o `Prepare` e o item 0023 também usam. O item 0028 do backlog é o dono, e a
questão aberta 2 do plano diz o que isso custa a quem usa.

## Checks

### S1 - o PDF leva as questões, as respostas e os reportes · 10 files · 146 KB · ~36k

**C1** - Apagar um PDF pela rota responde `204` e deixa sem nenhuma linha as `questions` desse PDF, as `options` delas, os `reports` delas, as `quiz_questions` que as apresentavam e as `answers` dessas (AC 1, US-12)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument/takes_the_questions' -count=1`

**C2** - A mesma remoção das cinco tabelas acontece na própria camada do caso de uso, chamado sem HTTP (AC 1)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession/takes_the_questions' -count=1`

**C3** - A remoção das linhas, o ajuste da sessão, o ajuste da preparação e o job do objeto são uma transação: uma que falha depois de tudo isso deixa o PDF, as questões, as posições da sessão, o estado da preparação e a fila como estavam (AC 2, door 2)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestDocumentDeleteAndSessionAdjustmentAreOneTransaction' -count=1`

**C4** - O `document_id` de outro aluno responde `404 not_found`, não apaga nenhuma linha dele, não ajusta nenhuma sessão dele e não cria job (AC 3, RF-39, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument/other_student_keeps_the_session' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractIsolation' -count=1`

**C5** - Apagar um PDF sem nenhuma questão - `processing` ou `rejected` - responde `204`, não ajusta nenhuma sessão da disciplina e não muda nenhuma posição (AC 4)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession/no_question' -count=1`

**C6** - A rota mantém as respostas que o contrato declara para ela, `400 malformed_request` para um id fora do formato e `401 unauthenticated` sem sessão (AC 3)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractDeleteDocument' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractSecurity' -count=1`

### S2 - a sessão que tinha as questões fica coerente · 4 files · 58 KB · ~14k (46k)

**C7** - `AfterDocumentDeleted` responde `QuizDeleted` para `remaining = 0`, `QuizCompleted` para `remaining > 0, left = 0, answered > 0`, `QuizDeleted` para `remaining > 0, left = 0, answered = 0` e `QuizKept` para `left > 0`, com um caso afirmado por linha (door 1, door 4)
Proof: `go -C api test ./internal/domain/quiz -run 'TestAfterDocumentDeleted' -count=1`

**C8** - Uma sessão que ainda tem questão que falta (sem resposta e sem reporte) depois da deleção fica `in_progress`, com `completed_at` nulo (AC 5)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession/session_carries_on' -count=1`

**C9** - A sessão que sobrevive fica com as posições de 1 a n, sem buraco e sem repetição, na mesma ordem relativa que as posições tinham antes (AC 6, invariante 11, door 3)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession/renumbers' -count=1`
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestRenumberQuizQuestions' -count=1`

**C10** - A renumeração atravessa uma posição que outra linha ainda ocupa dentro da mesma transação, porque o índice `quiz_questions_quiz_id_position_key` é `DEFERRABLE INITIALLY DEFERRED` (door 3)
Proof: `go -C api test ./migrations -run 'TestQuizzesMigrationIndexes/positions_are_deferred' -count=1`

**C11** - Uma sessão `in_progress` que fica sem nenhuma questão que falta e com pelo menos uma respondida vira `completed`, com `completed_at` preenchido (AC 7)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession/completes' -count=1`

**C12** - Uma sessão que fica sem nenhuma `quiz_questions` é apagada, e a linha de `quizzes` não existe mais (AC 8)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession/deletes_the_empty_session' -count=1`

**C13** - Uma sessão que fica sem nenhuma questão respondida e sem nenhuma que falta é apagada, nos dois caminhos: a que era `in_progress` e só tinha reportadas, e a que já era `completed` e teve todas as respondidas apagadas (AC 9, door 1)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession/deletes_the_session_with_nothing_answered' -count=1`
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession/deletes_the_completed_session' -count=1`

**C14** - Uma sessão já `completed` que sobrevive à deleção mantém o `completed_at` que tinha (AC 10)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession/keeps_completed_at' -count=1`

**C15** - Depois de a deleção concluir ou apagar a sessão, a disciplina não tem nenhuma sessão `in_progress`, e uma preparação nova é aceita com `202` em vez de `409 quiz_in_progress` (AC 11, invariante 8)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession/frees_the_subject' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocumentFreesTheSubject' -count=1` - os dois códigos que a claim nomeia, na borda: `409` antes da deleção e `202` depois

**C16** - Responder uma questão que a deleção tirou da sessão responde `404 not_found` (AC 12)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAnswerQuizQuestion/question_deleted_with_its_pdf' -count=1`

**C17** - A deleção trava a linha da sessão antes de contar: com a linha segura por outra transação que grava uma resposta, nada é ajustado até ela soltar, e o desfecho é decidido sobre a contagem que inclui essa resposta (AC 13)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentLocksTheSession' -count=1`

**C18** - Uma sessão com questões de dois PDFs perde só as do PDF apagado: as do outro ficam, com as respostas e os reportes delas (AC 14)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithSession/keeps_the_other_pdf' -count=1`

### S3 - a preparação que escolheu o PDF · 2 files · 39 KB · ~10k (56k)

**C19** - Apagar um PDF tira a linha de `quiz_preparation_documents` dele, com a preparação em qualquer um dos três estados (AC 15)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithPreparation/leaves_the_choice' -count=1`

**C20** - A deleção que deixa uma preparação `running` sem nenhum PDF escolhido a grava `failed` e publica `quiz_preparation.updated` com o id da disciplina, na mesma transação (AC 16)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithPreparation/fails_the_preparation' -count=1`
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithPreparation/notifies' -count=1`

**C21** - A deleção que deixa uma preparação `running` com pelo menos um PDF escolhido a deixa `running`, e não publica nada (AC 17)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentWithPreparation/keeps_the_preparation_running' -count=1`

**C22** - O worker de questões escreve a sessão sem nenhuma questão do PDF que saiu da escolha durante a geração (AC 18)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/a_chosen_pdf_was_deleted' -count=1`

**C23** - Apagar o único PDF escolhido durante uma preparação `running`, pelo caso de uso de apagar PDF, deixa o worker sem sessão para escrever: nenhuma linha em `quizzes` e a preparação `failed` (AC 19, item 0021 "Pronto quando")
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/the_only_chosen_pdf_was_deleted' -count=1`

**C24** - Criar uma preparação escolhendo um PDF que está sendo apagado ao mesmo tempo responde `422 validation_failed` com `document_ids` em `errors`, nunca `500`, porque as duas transações se serializam na linha da disciplina (AC 20, door 2)
Proof: `go -C api test ./internal/app/quiz -run 'TestPrepareRacesADocumentDeletion' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocumentRacesAPreparation' -count=1` - o `422 validation_failed` com `document_ids` em `errors`, na borda que a claim nomeia
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentLocksTheSubject' -count=1` - a trava que a claim nomeia como causa, presa segurando a linha e não correndo duas goroutines: a janela que ela fecha tem microssegundos, e uma corrida passa sem trava nenhuma

### S4 - o aviso de uma preparação sem nada para tentar de novo · 5 files · 105 KB · ~26k (82k)

**C25** - Com uma preparação `failed` e `document_ids` vazio, o bloco da sessão de T-06 mostra "Não foi possível preparar a sessão" na cor de perigo, a linha "Os PDFs escolhidos foram apagados", e exatamente duas ações, "Fechar" (ghost) e "Escolher outros PDFs" (secondary) nessa ordem, sem "Tentar de novo" (AC 21)
Proof: `cd web && npx vitest run src/lib/components/session-card.test.ts -t 'SessionCard offers no retry when no PDF is left'`

**C26** - Com uma preparação `failed` e pelo menos um `document_ids`, o bloco da sessão de T-06 continua mostrando "Tentar de novo" como ação primária (AC 22)
Proof: `cd web && npx vitest run src/lib/components/session-card.test.ts -t 'SessionCard draws each state as the design draws it'`

**C27** - Com uma preparação `failed` e `document_ids` vazio, T-08 mostra "Não foi possível preparar a sessão" com "Escolher outros PDFs" como ação primária e "Voltar à disciplina" como secundária, sem "Tentar de novo", e a composição é a marca, o título e as saídas dentro da própria coluna, como `10:638` e `10:588` desenham (AC 23)
Proof: `cd web && npx vitest run 'src/routes/(app)/disciplinas/[subject_id]/preparando/page.test.ts' -t 'T-08 offers no retry when no PDF is left'`

**C28** - T-08 relê a disciplina quando chega `quiz_preparation.updated` e passa a mostrar o estado do C27 sem recarregar a página (AC 24)
Proof: `cd web && npx vitest run 'src/routes/(app)/disciplinas/[subject_id]/preparando/page.test.ts' -t 'T-08 reads the subject again when the preparation ends with no PDF'`

**C29** - Depois de um `204` da deleção, T-06 relê a disciplina e o bloco da sessão mostra as contagens novas; com a sessão apagada e nenhuma preparação, o bloco não aparece (AC 25)
Proof: `cd web && npx vitest run 'src/routes/(app)/disciplinas/[subject_id]/page.test.ts' -t 'T-06 shows the session block the deletion left'`

**C30** - Uma deleção que falha deixa M-03 aberta com "não foi possível apagar" e "Tentar de novo", e nenhuma sessão é ajustada (AC 26)
Proof: `cd web && npx vitest run 'src/routes/(app)/disciplinas/[subject_id]/page.test.ts' -t 'T-06 keeps M-03 open when the delete fails'`

**C32** - A deleção e o worker de questões se sobrepondo não dão deadlock: com o worker segurando a linha da preparação e tomando o *key share* da questão que a sessão apresenta, a deleção responde sem erro e o PDF some (AC 18, AC 19, door 5)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentDoesNotDeadlockWithTheWorker' -count=1`

**C33** - A deleção lê as sessões a ajustar **depois** de ter a linha da disciplina: uma sessão nascida sob essa trava é ajustada e não fica em andamento com zero questões (AC 11, invariante 8, door 2)
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentReadsTheSessionsUnderTheSubjectLock' -count=1`

**C31** - `QuizPreparation.document_ids` no `openapi.yaml` descreve o array vazio como a preparação sem nada para tentar de novo, o código Go e os tipos TypeScript gerados batem com ele, e o contrato passa no lint do Redocly (AC 21, `docs/api-map.md`)
Proof: `make check-generated`
Proof: `npx --yes @redocly/cli@2.71.0 lint openapi.yaml`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `DELETE /api/documents/{document_id}` statuses (4) | 204 C1 · 400 C6 · 401 C6 · 404 C4 | - |
| os três desfechos da sessão do item (3) | segue renumerada C8 e C9 · concluída C11 · apagada C12 e C13 | - |
| linhas da tabela de decisão de `AfterDocumentDeleted` (4) | `remaining = 0` -> apagada C7 · `left = 0` e `answered > 0` -> concluída C7 · `left = 0` e `answered = 0` -> apagada C7 · `left > 0` -> segue C7, table-driven sobre as quatro | - |
| caminhos que levam a apagar a sessão (3) | sem nenhuma `quiz_questions` C12 · `in_progress` só com reportadas C13 · `completed` sem nenhuma resposta C13 | - |
| tabelas que a cascata do PDF leva (5) | `questions` C1 · `options` C1 · `reports` C1 · `quiz_questions` C1 · `answers` C1 | - |
| estados da preparação depois da deleção (3) | `running` sem PDF -> `failed` C20 · `running` com PDF -> `running` C21 · `failed` ou `exhausted` perde o PDF da escolha C19 | - |
| one-way doors (4) | door 1 C7 e C13 · door 2 C3 e C24 · door 3 C9 e C10 · door 4 C7 | - |
| corridas que esta transação serializa (3) | responder a mesma sessão C17 · criar preparação na mesma disciplina C24 · a geração do worker C22 e C23 | - |
| pares da ordem das quatro travas (6) | disciplina antes das sessões C24 · disciplina antes da preparação C24 · disciplina antes da deleção C24 · sessões antes da preparação C17 · sessões antes da deleção C17 · preparação antes da deleção C32, cada um por um mutante que move o passo além do seguinte e morre | - |
| a leitura das sessões, cuja posição também é fixada (1) | depois da trava da disciplina C33 | - |
| corridas com o worker de questões (3) | em sequência, a sessão nasce sem as questões do PDF C22 · em sequência, a preparação fica failed e nenhuma sessão nasce C23 · sobrepostas, sem deadlock C32 | - |
| camadas de cada decisão da deleção (3) | o desfecho da sessão: borda C1, própria camada C7 · a renumeração: caso de uso C9, consulta C9 (`TestRenumberQuizQuestions`), esquema C10 · a preparação sem PDF: caso de uso C20, worker C23 | - |
| composição dos estados novos (2 telas) | T-06: regiões do bloco C25 (`regions`) · T-08: marca, título e a coluna das saídas C27 (`regions` por dentro e por fora) | - |
| estados do bloco da sessão de T-06 que este item toca (3) | `failed` sem PDF C25 · `failed` com PDF C26 · depois do ajuste da sessão C29 | - |
| estados de T-08 que este item toca (2) | `failed` sem PDF C27 · o evento que leva a ele C28 | - |
| estados sem frame própria (2) | T-06 `failed` sem PDF C25 · T-08 `failed` sem PDF C27, cada um comparado com o análogo desenhado (`Status=Exhausted` de `9:334`, e `10:638` com `10:588`) e devido no item 0027 | - |
| frames vinculantes (4) | `9:334` C25 e C26 · `74:1008` C27 · `10:638` C27 · `10:588` C27 | - |
| documentos que esta mudança corrige (3) | `docs/wireframes.md` T-06 e T-08 C25 e C27 · `docs/sequence-diagrams.md` passo da trava C17 · `openapi.yaml` C31 | - |

- Claims naming a status code, route or response shape: C1, C4, C6, C15, C16, C24 e C31 - cada um tem um proof que cruza a borda HTTP. C15 e C24 ganharam o seu na rodada 1 da verificação, que achou os dois provados só na camada do caso de uso
- As quatro frames vinculantes estão atribuídas aos checks que descrevem a composição delas, mas nenhuma foi aberta nesta sessão: o limite MCP do plano Starter (questão aberta 1). A comparação é com o análogo desenhado e com o wireframe, não com a frame
- Marcar o item 0021 como feito em `docs/backlog/README.md` no mesmo PR é regra do `CLAUDE.md` e não tem proof automatizado: fica na revisão do PR
- Nenhum outro check reivindica mais do que o caso que o seu proof exercita

## Test policy

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decide, alcançado por uma borda | um na borda **e** um na sua própria camada | o contrato na borda; um caso afirmado por linha da tabela de decisão na própria camada |
| Decide, não alcançado por uma borda | um na sua própria camada | um caso afirmado por linha da tabela de decisão |
| Entrada que não decide nada | um na borda | a entrada aceita, cada entrada recusada, cada caminho de erro |
| Instrumentação, repasses | nenhum próprio | coberto pelo proof de quem o consome |

Evidence:

- `api/internal/domain/quiz/deletion.go` (new): decide entre os três desfechos sobre três contagens - 4 linhas de tabela, 3 pontos de ramificação -> decide, não alcançado por uma borda própria -> provado na sua própria camada com um caso por linha (C7). É a lição L-014 aplicada: a decisão fica onde é decidida, não no adaptador que a executa
- `api/internal/app/document/document.go`: `Delete` passa a decidir a ordem das travas, o laço sobre as sessões afetadas e o estado da preparação - 3 pontos de ramificação novos -> decide, alcançado pela borda HTTP (C1, C4 na borda; C2, C5, C8 a C21 na própria camada). A ordem das travas é a linha que a rodada 2 da verificação achou sem proof próprio: as duas travas são presas segurando a linha numa transação à parte, `TestDeleteDocumentLocksTheSubject` e `TestDeleteDocumentLocksTheSession`, porque uma corrida de goroutines passa com a trava removida
- `api/internal/adapters/out/postgres/queries/quizzes.sql`: a consulta de contagens e a renumeração decidem o que o caso de uso lê e a ordem resultante -> decide, alcançado pela borda -> provada também na sua própria camada (C9 `TestRenumberQuizQuestions`)
- `api/internal/adapters/out/postgres/quizzes.go`: repassa os quatro métodos novos para as consultas geradas, sem condicional -> instrumentação, coberta pelos proofs de quem a consome
- `api/internal/app/ports.go`: declarações de porta, sem corpo -> instrumentação, coberta pelo compilador e pelos proofs dos adaptadores
- `web/src/lib/components/session-card.svelte`: a variante `Failed` passa a decidir entre duas composições pelo tamanho de `document_ids` - mais uma linha na tabela que já decidia entre quatro estados -> decide, na sua própria camada (C25, C26)
- `web/src/routes/(app)/disciplinas/[subject_id]/preparando/+page.svelte`: o estado `failed` passa a decidir entre duas composições pelo mesmo campo -> decide, na sua própria camada (C27, C28)
- `web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte`: não muda; `remove()` já relê a disciplina depois do `204`. O que o C29 prova é essa releitura com o bloco da sessão mudado, que nenhum teste afirmava (L-018: o arquivo entra nas linhas mesmo sem ganhar código)
- analogia mais próxima no repositório: `api/internal/app/quiz/end.go` com `end_test.go` - mesma forma (uma transação com trava que decide entre concluir e apagar a sessão), já provada nessa camada com um caso por desfecho; e `api/internal/domain/quiz/quiz.go` `Usable`, regra pura provada por unidade

Cost: 3 proofs na própria camada em 3 arquivos além dos de borda. Sem essas linhas, a tabela de decisão dos desfechos e a renumeração ficariam provadas só por um caminho que passa por elas, e o C7 - o único check que afirma as quatro linhas - não existiria.

## Swept

- validation: C6 - o id fora do formato é `400` do contrato; a rota não tem corpo para validar
- failure modes: C3 - a transação que falha depois de apagar, ajustar e enfileirar deixa tudo como estava
- idempotency: C4 e C5 - apagar de novo é `404` e não ajusta nada; o job do objeto roda depois do commit e não toca em sessão, então repeti-lo não re-ajusta nada (item 0013, C12)
- authorization: C4 e C6 - o caminho de posse de RF-39, o teste de isolamento do contrato e o de segurança, os mesmos das outras rotas
- concurrency: C17, C23 e C24 - a trava da sessão contra responder, a geração em curso, e a criação de preparação contra a deleção
- data lifecycle: C1 e C13 - as respostas e os reportes somem com o PDF e saem do histórico, e a sessão sem nada respondido sai dele também; não há TTL, porque nada aqui expira
- dependency failure: existing - o armazenamento só é tocado pelo job, depois do commit, e uma recusa dele já é provada pelo item 0013 (C13, C24); a IA não entra neste caminho
- state transitions: C7, C11, C12, C13 e C20 - as três transições "PDF apagado" da sessão (`docs/domain-model.md`) e a transição `running` -> `failed` da preparação
- observability: existing - o log de acesso cobre a rota e o middleware com trace cobre o job (ADR-0015); este item não acrescenta métrica, e o que o piloto mede são os reportes do item 0020

## Handoff

- S1 = 36k (portas, caso de uso, consultas, adaptador e os testes de borda); S2 entra em 46k (a regra pura, a renumeração e os testes da sessão); S3 em 56k (a preparação e o worker); S4 fecha em 82k (os dois componentes e os testes de tela), e os quatro documentos a corrigir somam 30k em cima disso, 112k no total - abaixo do orçamento de 150k
- Mechanism: one builder
