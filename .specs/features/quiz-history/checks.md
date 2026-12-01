# 0022 Histórico checks

Profile: ui
Plan: `.specs/features/quiz-history/plan.md`

35 checks in 2 slices · 2 one-way doors · 0 open

As frames vinculantes foram lidas nesta sessão: `16:1012` (T-11) pelo MCP do Figma e
`16:1121` (T-12) pelo navegador, porque o limite de chamadas do plano Starter se esgotou
na segunda (L-019). `9:334` (T-06) e `10:980` (T-10) continuam vinculantes para o que este
item toca nelas - a entrada do histórico e a saída "Ver respostas" - e foram lidas nos
itens 0017 e 0018; a de T-06 é reaberta na construção, como o plano registra.

Oito estados não têm frame própria: carregando, vazio, falha ao carregar e não encontrado,
em T-11 e em T-12. Cada um é construído sobre o análogo já desenhado - `78:1083`
(carregando) e `80:1168` (falha ao carregar) - sobre a composição que `16:1012` e
`16:1121` dão à lista de cada tela. O desenho dessas frames entra na dívida do item 0027,
como nos itens 0018, 0019 e 0020.

## Checks

### S1 - o aluno vê as sessões da disciplina · 11 files · 233 KB · ~58k

**C1** - `GET /api/subjects/{subject_id}/quizzes` responde `200` com as sessões da disciplina da mais recente para a mais antiga, cada uma com `id`, `kind`, `status`, `created_at`, `answered_count` e `correct_count` (AC 11)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListQuizzes/order_and_fields' -count=1`

**C2** - A página traz no máximo `limit` sessões, `next_cursor` vem preenchido exatamente quando há sessão depois dela, e a página seguinte continua da última lida, sem repetir nem pular (AC 11, AC 6, door 1)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListQuizzes/limit_and_cursor' -count=1`

**C3** - `limit` ausente vale 50, `limit=0` vale 1 e `limit=101` vale 100, sem recusar a requisição (AC 11, ADR-0014)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListQuizzes/limit_bounds' -count=1`

**C4** - `answered_count` conta só as questões com resposta e sem reporte, e `correct_count` só as acertadas sem reporte: a sessão com uma reportada respondida certo responde os dois um a menos (AC 12, RF-36)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListQuizzes/counts_leave_the_reported_out' -count=1`

**C5** - Duas sessões com o mesmo `created_at` saem pelo id decrescente, e as duas páginas lidas de novo com o mesmo cursor respondem as mesmas sessões, na mesma ordem (AC 13, door 1)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListQuizzes/same_created_at' -count=1`

**C6** - Um `cursor` que esta lista não emitiu responde `400 invalid_cursor` e nenhuma sessão (AC 14)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListQuizzes/invalid_cursor' -count=1`

**C7** - A rota responde `404 not_found` para a disciplina de outro aluno e para um id que ninguém tem (AC 15, RF-39)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListQuizzes/other_student' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractIsolation' -count=1`

**C8** - A rota responde `401 unauthenticated` sem sessão de login, no teste de segurança do contrato, que monta uma requisição para cada operação declarada (AC 16, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractSecurity' -count=1`

**C9** - Uma disciplina sem nenhuma sessão responde `200` com `items` vazio e `next_cursor` nulo, nunca `404` (AC 8)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListQuizzes/no_quizzes' -count=1`

**C10** - Uma sessão concluída que ficou sem nenhuma `quiz_questions`, porque o PDF que as gerou foi apagado, aparece na lista com `answered_count` e `correct_count` zero
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListQuizzes/quiz_left_without_questions' -count=1`

**C11** - Uma sessão criada entre a leitura da primeira página e a da segunda não faz a segunda repetir nem pular nenhuma das já lidas (door 1)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListQuizzes/a_quiz_created_between_pages' -count=1`

**C12** - Na sua própria camada, o serviço recusa o cursor que não é desta lista antes de qualquer leitura, e confere a posse da disciplina antes de ler a página (AC 14, AC 15)
Proof: `go -C api test ./internal/app/quiz -run 'TestHistory/refuses_a_cursor_from_another_list' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestHistory/checks_the_subject_before_reading' -count=1`

**C13** - `openapi.yaml` declara a rota e `QuizSummary` com os seis campos, e o servidor Go e os tipos TypeScript gerados estão em dia com ele
Proof: `scripts/check-generated.sh`
Proof: `npx --yes @redocly/cli@2.71.0 lint openapi.yaml`

**C14** - T-11 está composta como a frame `16:1012` desenha: o "<" com o nome da disciplina, o título "Histórico" e uma linha por sessão com a data em `DD/MM/AAAA`, o tipo, o estado e "N acertos de M respondidas" (AC 2, AC 3)
Proof: `npm --prefix web test -- -t "T-11 is arranged as the design draws it"`

**C15** - A sessão `in_progress` da lista traz a ação "Retomar"; as `completed` trazem a seta que abre o detalhe, e nenhuma delas traz "Retomar" (AC 4, frame `16:1012`)
Proof: `npm --prefix web test -- -t "T-11 offers Retomar only on the session in progress"`

**C16** - A linha da sessão leva a T-12 daquela sessão e "Retomar" leva a T-09 da sessão em andamento (AC 4, AC 5)
Proof: `npm --prefix web test -- -t "T-11 links each row to its session"`

**C17** - Chegar ao fim da lista com `next_cursor` preenchido pede a página seguinte com esse cursor e acrescenta as sessões embaixo, sem recarregar a tela (AC 6, ADR-0014)
Proof: `npm --prefix web test -- -t "T-11 appends the next page"`

**C18** - Enquanto a primeira página é lida, T-11 mostra linhas de espera no lugar da lista (AC 7)
Proof: `npm --prefix web test -- -t "T-11 waits for the first page"`

**C19** - Sem nenhuma sessão, T-11 mostra "Crie sua primeira sessão" e "Nova sessão", que leva a T-07 (AC 8)
Proof: `npm --prefix web test -- -t "T-11 invites the first session"`

**C20** - Com a primeira página falhando, T-11 mostra "Não foi possível carregar" e "Tentar de novo", e "Tentar de novo" relê a mesma página (AC 9)
Proof: `npm --prefix web test -- -t "T-11 offers a retry when the page fails to load"`

**C21** - Com `404` na leitura, T-11 mostra "Não encontrado" e "Esta disciplina não existe" (AC 10)
Proof: `npm --prefix web test -- -t "T-11 shows not found"`

**C22** - T-06 oferece "Histórico de sessões" no bloco "Praticar" e ela leva a T-11 da disciplina, mantida a composição da frame `9:334` (AC 1)
Proof: `npm --prefix web test -- -t "T-06 opens the history of the subject"`
Proof: `npm --prefix web test -- -t "T-06 draws a subject with PDFs as the design does"`

### S2 - o aluno revê o que respondeu numa sessão · 5 files · 32 KB · ~8k

**C23** - T-12 está composta como a frame `16:1121` desenha: o "< Histórico" e o título "Sessão de `DD/MM/AAAA` · `<Tipo>` · N acertos de M", com as questões por posição (AC 17)
Proof: `npm --prefix web test -- -t "T-12 is arranged as the design draws it"`

**C24** - A questão que o aluno errou vem aberta, com a marca "Errou", as quatro alternativas, "Sua resposta" na escolhida, "Resposta certa" no gabarito, a explicação e a citação "`<nome do PDF>` · página N" (AC 18, RF-35)
Proof: `npm --prefix web test -- -t "T-12 opens the question the student got wrong"`

**C25** - A questão que o aluno acertou vem fechada, com a marca "Acertou", "Sua resposta: `<letra>`. `<texto>`" e "Ver explicação", sem a explicação à vista (AC 19)
Proof: `npm --prefix web test -- -t "T-12 keeps the right answer closed"`

**C26** - "Ver explicação" de um acerto abre a explicação e a citação daquela questão, sem sair da tela (AC 20)
Proof: `npm --prefix web test -- -t "T-12 opens the explanation of a right answer"`

**C27** - T-12 deixa de fora a questão sem resposta e a questão reportada, com resposta gravada ou sem ela (AC 21, RF-36, door 2)
Proof: `npm --prefix web test -- -t "T-12 leaves the reported and the unanswered out"`

**C28** - Uma sessão sem nenhuma questão respondida e não reportada mostra "Nenhuma questão respondida ainda" no lugar da lista (AC 22)
Proof: `npm --prefix web test -- -t "T-12 says nothing was answered yet"`

**C29** - Enquanto a sessão é lida, T-12 mostra linhas de espera no lugar da lista (AC 23)
Proof: `npm --prefix web test -- -t "T-12 waits for the session"`

**C30** - Com a leitura falhando, T-12 mostra "Não foi possível carregar" e "Tentar de novo", e "Tentar de novo" relê a sessão (AC 24)
Proof: `npm --prefix web test -- -t "T-12 offers a retry when the session fails to load"`

**C31** - Com `404` na leitura, T-12 mostra "Não encontrado" e "Esta sessão não existe" (AC 25)
Proof: `npm --prefix web test -- -t "T-12 shows not found"`

**C32** - Aberta a partir de T-11, o "<" de T-12 leva de volta a T-11 da disciplina da sessão (AC 26)
Proof: `npm --prefix web test -- -t "T-12 goes back to the history"`

**C33** - Com a sessão concluída, T-10 traz "Ver respostas" habilitada, que leva a T-12 dessa sessão, e a composição da frame `10:980` segue a mesma (AC 27)
Proof: `npm --prefix web test -- -t "T-10 opens the answers of the session"`
Proof: `npm --prefix web test -- -t "T-10 is arranged as the design draws it"`

**C34** - Aberta por "Ver respostas" de T-10, o "<" de T-12 leva de volta a T-10 daquela sessão (AC 28)
Proof: `npm --prefix web test -- -t "T-12 goes back to the result"`

**C35** - Numa sessão `in_progress`, T-12 mostra as questões já respondidas e não oferece nenhuma ação sobre elas (AC 29)
Proof: `npm --prefix web test -- -t "T-12 shows a session still in progress"`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `GET /api/subjects/{subject_id}/quizzes` statuses (4) | 200 C1 · 400 C6 · 401 C8 · 404 C7 | - |
| campos de `QuizSummary` (6) | `id` C1 · `kind` C1 · `status` C1 · `created_at` C1 · `answered_count` C1 e C4 · `correct_count` C1 e C4 | - |
| `limit` bounds (3 edges) | ausente C3 · abaixo de 1 C3 · acima de 100 C3, table-driven sobre os três | - |
| one-way doors (2) | door 1 C2, C5 e C11 · door 2 C27 | - |
| new entities (0) | - nenhuma: `Relations` é `None - no stored-data shape change` | - |
| T-11 states (5) | sucesso C14 · carregando C18 · vazio C19 · falha ao carregar C20 · não encontrado C21 | - |
| T-12 states (5) | sucesso C23 · carregando C29 · vazio C28 · falha ao carregar C30 · não encontrado C31 | - |
| tipos de linha de questão em T-12 (4) | errada, aberta C24 · certa, fechada C25 · certa, aberta por "Ver explicação" C26 · reportada e sem resposta, fora C27 | - |
| `kind` e `status` de uma sessão na lista (4) | `new` C1 · `retry` C1, table-driven sobre os dois · `in_progress` C15 · `completed` C15 | - |
| entradas para as telas novas (2) | T-06 "Histórico de sessões" C22 · T-10 "Ver respostas" C33 | - |
| voltas do "<" de T-12 (2) | de T-11 C32 · de T-10 C34 | - |
| screens compared with a binding frame (4 frames) | `16:1012` C14 · `16:1121` C23 · `9:334` C22 · `10:980` C33 | - |
| states with no frame of their own (8) | T-11 carregando C18 · T-11 vazio C19 · T-11 falha ao carregar C20 · T-11 não encontrado C21 · T-12 carregando C29 · T-12 vazio C28 · T-12 falha ao carregar C30 · T-12 não encontrado C31 | - |
| camadas de cada recusa da rota (2 recusas) | cursor que não é desta lista: borda C6, própria camada C12 · disciplina de outro aluno: borda C7, própria camada C12 | - |
| startup config: a rota nova montada (2 assemblies) | o servidor de `cmd/api` e o harness dos testes montam o mesmo `http.New` C1 · o contrato declarado, lido pelos dois geradores C13 | - |

- Cada um dos oito estados sem frame é comparado com o análogo já desenhado (`78:1083`
  para carregando, `80:1168` para a falha ao carregar), sobre a composição de `16:1012` e
  `16:1121`, e o desenho da frame própria é devido no item 0027
- Os dois proofs de C13 não nomeiam um teste porque cada um é um comando que decide essa
  claim sozinho: `check-generated.sh` falha quando o gerado difere do contrato, e o lint
  do Redocly falha quando o contrato não é válido
- Claims naming a status code, route or response shape: C1 a C11 e C13 - cada um tem um proof que cruza a borda HTTP ou a do contrato
- Nenhum outro check reivindica mais do que o caso que o seu proof exercita

## Test policy

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decide, alcançado por uma borda | um na borda **e** um na sua própria camada | o contrato na borda; um caso afirmado por linha da tabela de decisão na própria camada |
| Decide, não alcançado por uma borda | um na sua própria camada | um caso afirmado por linha da tabela de decisão |
| Entrada que não decide nada | um na borda | a entrada aceita, cada entrada recusada, cada caminho de erro |
| Instrumentação, repasses | nenhum próprio | coberto pelo proof de quem o consome |

Evidence:

- `api/internal/app/quiz/history.go` (new): decide entre primeira página e página com cursor, recusa o cursor de outra lista, limita o `limit` e decide se há próxima página - 4 pontos de ramificação -> decide, alcançado pela borda HTTP (C1 a C11 na borda, C12 na própria camada)
- `api/internal/adapters/in/http/quizzes.go`: ganha `ListQuizzes`, que resolve o `limit` ausente e mapeia o cursor inválido para `400` e a disciplina de outro aluno para `404` - 3 linhas de tabela -> decide, na borda (C3, C6, C7)
- `api/internal/adapters/out/postgres/queries/quizzes.sql`: a consulta nova decide a ordem, a posição do keyset e as duas contagens sem as reportadas - é onde a decisão mora, e não no adaptador que a executa (L-014) -> decide, alcançado pela borda (C1, C2, C4, C5, C10, C11)
- `web/src/routes/(app)/disciplinas/[subject_id]/historico/+page.svelte` (new): decide entre cinco estados da tela e entre a linha da sessão em andamento e a das concluídas -> decide, na sua própria camada (C14 a C21)
- `web/src/routes/(app)/sessoes/[quiz_id]/respostas/+page.svelte` (new): decide entre cinco estados e entre três tipos de linha de questão, e decide o destino do "<" pela origem -> decide, na sua própria camada (C23 a C32, C34, C35)
- `web/src/routes/(app)/sessoes/[quiz_id]/resultado/+page.svelte`: "Ver respostas" deixa de ser botão desabilitado e vira link - mais uma linha na tabela que a tela já decide -> decide, na sua própria camada (C33)
- `web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte`: ganha um link dentro do bloco "Praticar" que já existe, sem ramo novo -> instrumentação, coberto por C22 (L-018)
- `api/internal/app/ports.go`: declara o método e a linha de página do repositório, sem corpo -> instrumentação, coberto pelos proofs de quem o consome
- `openapi.yaml` e os dois geradores: contrato, sem corpo próprio -> instrumentação, coberto por C13
- analogia mais próxima no repositório: `api/internal/app/document/document.go` com `document_test.go`, mesma forma (lista por keyset com conferência de posse antes de ler), já provada nessa camada com um caso por recusa

Cost: 2 proofs na própria camada no Go, em 1 arquivo, e as telas provadas na própria camada. Sem essas linhas, a tabela de recusas do serviço fica provada só pelo caminho HTTP que passa por ela.

## Swept

- validation: C3 - o `limit` fora da faixa é limitado e não recusado; C6 - o cursor que não é desta lista
- failure modes: C20 e C30 - a leitura que falha em cada tela, com "Tentar de novo" relendo a mesma página
- idempotency: C5 - as duas páginas lidas de novo com o mesmo cursor respondem as mesmas sessões, na mesma ordem; as duas rotas são `GET` e não gravam nada
- authorization: C7, C8 e C12 - o caminho de posse na borda e na própria camada, e o teste de segurança do contrato
- concurrency: C11 - uma sessão criada entre a primeira e a segunda página não faz a segunda repetir nem pular
- data lifecycle: C10 - a sessão que ficou sem questões porque o PDF foi apagado continua legível no histórico, com as contagens em zero; apagá-la é do item 0021 e não há TTL, porque o histórico é o dado que US-19 lê
- dependency failure: n/a - o caminho é uma leitura no banco; não há IA, armazenamento de PDFs nem serviço externo neste fluxo
- state transitions: C15 e C35 - a sessão `in_progress` aparece com "Retomar" e a `completed` com a seta, e nenhuma das duas telas grava transição nenhuma
- observability: n/a - US-19 não pede métrica nova, e a requisição já carrega `request_id` e span como as demais rotas (ADR-0015)

## Handoff

- S1 = 233 KB / 4 = ~58k (contrato, porta, serviço, consulta, rota e T-11, com `openapi.yaml` a 46 KB, `schema.d.ts` a 58 KB e `ports.go` a 27 KB); S2 entra em ~66k (T-12 nova, T-10 e o teste dela), bem abaixo do orçamento de 150k
- Mechanism: one builder
