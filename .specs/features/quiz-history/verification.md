# Histórico verification

**Verdict**: PASS
**Profile**: ui
**Diff range**: 311d253..5b82022
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier)

A rodada 1 reprovou o item com quatro lacunas: o mutante que sobrevivia ao filtro da
questão reportada em T-12, a seta da linha concluída de T-11 que nenhuma asserção
alcançava, o rótulo "Explicação" que o auxiliar de arranjo não enxergava, e as regiões do
cartão da linha de T-11 sem check. A correção `5b82022` fecha as quatro **sem tocar em
nenhuma linha de código de produção além da marcação de T-11**: o filtro de
`respostas/+page.svelte` é byte a byte o mesmo de `148b440` - o arquivo não aparece no
diff da correção - e o que mudou foram os proofs. É a forma certa de corrigir um mutante
sobrevivente: o comportamento já estava certo, o que faltava era prova.

Escopo desta rodada, pelo diff `148b440..5b82022` e não pela descrição da correção: todos
os proofs correram inteiros no `HEAD` novo; as faults foram reinjetadas nas superfícies que
a correção tocou e nas que ela criou; as linhas de `Coverage` cuja autoridade a correção
tocou foram recomputadas; as citações dos três arquivos tocados foram refeitas; as duas
linhas de `Test policy` não cumpridas foram rejulgadas; e o passo 1 correu de novo só para
T-11 (`16:1012`) e T-12 (`16:1121`). Cada seção diz de onde vem.

## Binding sources

*T-11 e T-12 verificados em 5b82022; as demais linhas carregadas de 148b440.*

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/api-map.md#histórico` (linhas 76-81) | sim - *carregado de 148b440* | nenhuma | - |
| `docs/api-map.md#recursos` (linha 103) | sim - *carregado de 148b440* | nenhuma | - |
| `docs/data-model.md#índices-das-listas` (linha 171) | sim - *carregado de 148b440* | nenhuma | - |
| Figma `16:1012` (T-11 Histórico) | sim - PNG da frame lido nesta sessão, recomparado com a marcação nova | nenhuma | - |
| Figma `16:1121` (T-12 Detalhe da sessão) | sim - aberta no navegador nesta sessão, recomparada com a marcação nova | nenhuma | - |
| Figma `9:334` (T-06, a entrada do histórico) | sim - *carregado de 148b440* | nenhuma | - |
| Figma `10:980` (T-10, "Ver respostas") | sim - *carregado de 148b440* | nenhuma | - |

Enumeração de T-11 e T-12 refeita contra a marcação de 5b82022:

- **T-11 (`16:1012`)** — volta com o nome da disciplina e chevron-left (C14) · `h1`
  "Histórico" (C14) · uma linha por sessão, da mais recente para a mais antiga (C14) ·
  linha 1 com data `DD/MM/AAAA`, marca do tipo e marca do estado, nessa ordem (C14) · linha
  2 "N acertos de M respondidas" (C14) · "Retomar" primário com o ícone play, só na sessão
  em andamento (C14, C15) · **a seta `›` na ponta da linha concluída, e só nela (C14 no
  texto do arranjo, C15 linha a linha)** · ausentes: busca, filtro, abas, cabeçalho de
  contagem - o `toEqual` do arranjo prova a ausência de qualquer outro cabeçalho, botão,
  link ou campo.
- **T-11, arranjo** — a frame desenha a linha como texto à esquerda e, à direita, a ação ou
  a seta. **Coberto agora**: C14 afirma `regions` de cada `.quiz-row`
  (`['quiz-link','button']` na em andamento, `['quiz-link']` nas concluídas) e de cada
  `.quiz-link` (`['quiz-text']` na em andamento, `['quiz-text','chevron']` na concluída).
  A fault 4 abaixo mostra que essa asserção é a única que pega a diferença: tirar o
  invólucro `.quiz-text` deixa o arranjo plano idêntico e só `regions` falha.
- **T-12 (`16:1121`)** — "< Histórico" com chevron-left (C23, C32) · `h1` "Sessão de
  `DD/MM/AAAA` · `Tipo` · N acertos de M" (C23) · questões por posição, com o número no
  enunciado (C23) · **a marca "Errou"/"Acertou" acima do enunciado (C23: o texto da marca e
  a ordem das regiões da questão)** · as quatro alternativas com a escolhida e o gabarito
  marcados (C24) · **o rótulo "Explicação" do painel (C23)** · o corpo da explicação e a
  citação "`<pdf>` · página N" com o ícone de arquivo (C23, C24) · o acerto fechado com
  "Sua resposta: `<letra>`. `<texto>`" e "Ver explicação" (C23, C25) · ausentes: qualquer
  ação sobre a questão (C35).
- **T-12, arranjo** — a frame empilha marca, enunciado, alternativas e explicação dentro do
  cartão da questão. **Coberto agora**: C23 afirma
  `[...question.children] == ['badge','heading-h3','options','why']`.

## Checks

*Todos os 35 reprovados ou aprovados em 5b82022: os proofs correram inteiros neste commit,
porque verde é propriedade de um commit. As citações de C14, C15 e C23 a C35 foram refeitas
nos arquivos que a correção tocou; as demais são as de 148b440, nos arquivos que ela não
tocou.*

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | `200` com as sessões da mais recente para a mais antiga e os seis campos | `go -C api test ./internal/adapters/in/http -run TestListQuizzes -count=1 -v` - `--- PASS: TestListQuizzes/order_and_fields (2.53s)` | `api/internal/adapters/in/http/history_test.go:172` - `if want := []string{newest, middle, oldest}; !slices.Equal(page.ids(), want)`; `:195-196` - `want := []string{"answered_count","correct_count","created_at","id","kind","status"}` / `if !slices.Equal(keys, want)` | PASS |
| C2 | no máximo `limit`, `next_cursor` só quando há sessão depois, página seguinte sem repetir nem pular | mesma invocação - `--- PASS: TestListQuizzes/limit_and_cursor (1.40s)` | `history_test.go:235` - `if len(first.Items) != 2 &#124;&#124; first.NextCursor == nil`; `:242` - `if !slices.Equal(second.ids(), all[2:]) &#124;&#124; second.NextCursor != nil` | PASS |
| C3 | `limit` ausente 50, `limit=0` 1, `limit=101` 100 | mesma invocação - `--- PASS: TestListQuizzes/limit_bounds (1.38s)` | `history_test.go:262-273` - tabela `{"",50},{"?limit=0",1},{"?limit=101",100}` com `if got := h.listQuizzes(t, token, id, c.query); len(got.Items) != c.want` | PASS |
| C4 | as contagens deixam a reportada de fora (RF-36) | mesma invocação - `--- PASS: TestListQuizzes/counts_leave_the_reported_out (1.40s)` | `history_test.go:288` - `if got := page.Items[0]; got.AnsweredCount != 2 &#124;&#124; got.CorrectCount != 1` | PASS |
| C5 | empate de `created_at` sai pelo id decrescente e a releitura responde o mesmo | mesma invocação - `--- PASS: TestListQuizzes/same_created_at (1.38s)` | `history_test.go:310` - `if !slices.Equal(got, want)` com `want` ordenado e invertido em `:300-302`; `:317` - `if !slices.Equal(append(again.ids(), againSecond.ids()...), want)` | PASS |
| C6 | cursor de outra lista responde `400 invalid_cursor` | mesma invocação - `--- PASS: TestListQuizzes/invalid_cursor (1.39s)` | `history_test.go:341` - `if r.code != 400 &#124;&#124; r.problem.Code != InvalidCursor` | PASS |
| C7 | `404 not_found` para a disciplina de outro aluno e para id inexistente | mesma invocação - `--- PASS: TestListQuizzes/other_student (1.42s)`; `go -C api test ./internal/adapters/in/http -run TestContractIsolation -count=1 -v` - `--- PASS: TestContractIsolation (1.93s)` | `history_test.go:361` - `if r.code != 404 &#124;&#124; r.problem.Code != NotFound`; `api/internal/adapters/in/http/subjects_test.go:902` - `checkProblem(t, key+" with another student's id", r, 404, NotFound)` sobre toda operação do contrato com id | PASS |
| C8 | `401 unauthenticated` sem sessão, no teste de segurança do contrato | `go -C api test ./internal/adapters/in/http -run TestContractSecurity -count=1 -v` - `--- PASS: TestContractSecurity (2.25s)` | `api/internal/adapters/in/http/accounts_test.go:491` - `unauthenticated := r.code == 401 && r.problem.Code == Unauthenticated`; `:495` - `if !op.public && !unauthenticated` sobre `operations(t)`, que lê o contrato | PASS |
| C9 | disciplina sem sessão responde `200` com `items` vazio, nunca `404` | mesma invocação de C1 - `--- PASS: TestListQuizzes/no_quizzes (1.37s)` | `history_test.go:372` - `if len(page.Items) != 0 &#124;&#124; page.NextCursor != nil`, depois de `listQuizzes` ter falhado o teste em qualquer status diferente de `200` (`:41`) | PASS |
| C10 | sessão que ficou sem questões aparece com as contagens zeradas | mesma invocação - `--- PASS: TestListQuizzes/quiz_left_without_questions (1.41s)` | `history_test.go:394` - `if got := page.Items[0]; got.ID != quizID &#124;&#124; got.AnsweredCount != 0 &#124;&#124; got.CorrectCount != 0` | PASS |
| C11 | sessão criada entre as páginas não faz a segunda repetir nem pular | mesma invocação - `--- PASS: TestListQuizzes/a_quiz_created_between_pages (1.40s)` | `history_test.go:417` - `if !slices.Equal(second.ids(), all[2:])`, com a sessão nova inserida em `:414` entre as duas leituras | PASS |
| C12 | na própria camada: o cursor recusado antes de qualquer leitura e a posse conferida antes de ler | `go -C api test ./internal/app/quiz -run TestHistory -count=1 -v` - `--- PASS: TestHistory/refuses_a_cursor_from_another_list (1.85s)` e `--- PASS: TestHistory/checks_the_subject_before_reading (1.30s)` | `api/internal/app/quiz/history_test.go:35` - `!errors.Is(err, appquiz.ErrInvalidCursor)`; `:44` - mesma recusa com a disciplina de outro aluno, que prova a ordem; `:64` - `!errors.Is(err, subject.ErrNotFound)` com `:67` - `if len(page.Items) != 0` | PASS |
| C13 | o contrato declara a rota e `QuizSummary`, e os dois geradores estão em dia | `bash scripts/check-generated.sh` - exit 0, `Generated code is up to date.`; `npx --yes @redocly/cli@2.71.0 lint openapi.yaml` - exit 0, `Woohoo! Your API description is valid.` | `openapi.yaml:607-643` - `/subjects/{subject_id}/quizzes`, `operationId: listQuizzes`, `$ref` de `Cursor` e `Limit`, respostas `200/400/401/404`. Os dois comandos decidem a claim sozinhos | PASS |
| C14 | T-11 composta como a frame `16:1012` desenha | `npx vitest run` (suíte web inteira) - `✓ ... historico/page.test.ts > T-11 is arranged as the design draws it 140ms` | `web/src/routes/(app)/disciplinas/[subject_id]/historico/page.test.ts:60-67` - `expect(arrangement(...)).toEqual([... 'a 23/10/2026 refazer concluída 5 acertos de 6 respondidas ›', 'a 22/10/2026 nova concluída 7 acertos de 9 respondidas ›'])`, com a seta no texto das duas concluídas; `:73-77` - `expect(rows.map((row) => regions(row))).toEqual([['quiz-link','button'],['quiz-link'],['quiz-link']])`; `:78` - `expect(regions(rows[0].querySelector('.quiz-link'))).toEqual(['quiz-text'])`; `:79-81` - a da concluída, `['quiz-text','chevron']` | PASS |
| C15 | "Retomar" só na sessão em andamento; as concluídas trazem a seta | mesma invocação - `✓ T-11 offers Retomar only on the session in progress 164ms` | `historico/page.test.ts:96-98` - `getAllByRole('link', { name: /Retomar/ })).toHaveLength(1)`, `getAllByText('concluída')).toHaveLength(2)`, `getAllByText('em andamento')).toHaveLength(1)`; `:103-108` - `expect(rows.map((row) => [!!row.querySelector('.button'), !!row.querySelector('.chevron')])).toEqual([[true,false],[false,true],[false,true]])`, que é ação-sem-seta na em andamento e seta-sem-ação nas duas concluídas | PASS |
| C16 | a linha leva a T-12 e "Retomar" leva a T-09 | mesma invocação - `✓ T-11 links each row to its session 26ms` | `historico/page.test.ts:122` - `expect(open.getAttribute('href')).toBe(\`/sessoes/${quiz(4).id}/respostas\`)`; `:123-125` - `expect(screen.getByRole('link', { name: /Retomar/ }).getAttribute('href')).toBe(\`/sessoes/${quiz(4).id}\`)`; `:127` - a linha concluída | PASS |
| C17 | a página seguinte é pedida com o cursor e acrescentada embaixo | mesma invocação - `✓ T-11 appends the next page 11ms` | `historico/page.test.ts:157` - `expect(requests[2].url).toContain('cursor=cursor-da-segunda')`, com a primeira sessão ainda na tela logo abaixo | PASS |
| C18 | linhas de espera enquanto a primeira página é lida | mesma invocação - `✓ T-11 waits for the first page 4ms` | `historico/page.test.ts:166-167` - `expect(screen.getByLabelText('Carregando as sessões')).toBeTruthy()` e `expect(container.querySelectorAll('.waiting-row').length).toBeGreaterThan(0)` | PASS |
| C19 | sem sessão: "Crie sua primeira sessão" e "Nova sessão" para T-07 | mesma invocação - `✓ T-11 invites the first session 9ms` | `historico/page.test.ts:175` - `await screen.findByText('Crie sua primeira sessão')`; `:177` - `expect(start.getAttribute('href')).toBe(\`/disciplinas/${subjectId}/nova-sessao\`)` | PASS |
| C20 | falha: "Não foi possível carregar" e "Tentar de novo" relendo a mesma página | mesma invocação - `✓ T-11 offers a retry when the page fails to load 15ms` | `historico/page.test.ts:184` - `await screen.findByText('Não foi possível carregar')`; `:192` - `expect(requests.some((r) => r.url.includes(\`/subjects/${subjectId}/quizzes\`))).toBe(true)` depois do clique em "Tentar de novo" | PASS |
| C21 | `404`: "Não encontrado" e "Esta disciplina não existe" | mesma invocação - `✓ T-11 shows not found 3ms` | `historico/page.test.ts:199-200` - `await screen.findByText('Não encontrado')` e `expect(screen.getByText('Esta disciplina não existe.')).toBeTruthy()` | PASS |
| C22 | T-06 oferece "Histórico de sessões" no bloco "Praticar" e leva a T-11 | mesma invocação - `✓ T-06 opens the history of the subject 10ms` e `✓ T-06 draws a subject with PDFs as the design does 9ms` | *citação carregada de 148b440, arquivo não tocado pela correção:* `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:607` - `expect(practice.contains(history)).toBe(true)`; `:608` - `expect(history.getAttribute('href')).toBe(\`/disciplinas/${subject.id}/historico\`)`; `:662` - `'a Histórico de sessões'` logo depois de `'button-secondary Nova sessão [plus]'` | PASS |
| C23 | T-12 composta como a frame `16:1121` desenha | mesma invocação - `✓ T-12 is arranged as the design draws it 144ms` | `web/src/routes/(app)/sessoes/[quiz_id]/respostas/page.test.ts:89-98` - o `toEqual` do arranjo plano; `:103` - `expect(question1.querySelector('.badge')?.textContent?.trim()).toBe('Errou')`; `:104` - `expect(question1.querySelector('.why-title')?.textContent?.trim()).toBe('Explicação')`; `:106-111` - `expect([...question1.children].map((el) => el.className.split(' ')[0])).toEqual(['badge','heading-h3','options','why'])` | PASS |
| C24 | o erro vem aberto, com as marcas, as quatro alternativas, a explicação e a citação | mesma invocação - `✓ T-12 opens the question the student got wrong 34ms` | `respostas/page.test.ts:119` - `expect(screen.getByText('Errou')).toBeTruthy()`; `:124-129` - `expect(options).toEqual(['wrong A Usabilidade Sua resposta ✗','key B Manutenibilidade Resposta certa ✓','other C Portabilidade','other D Confiabilidade'])`; `:130-131` - explicação e `aula-02-qualidade.pdf · página 14` | PASS |
| C25 | o acerto vem fechado, com "Acertou", "Sua resposta: ..." e "Ver explicação" | mesma invocação - `✓ T-12 keeps the right answer closed 284ms` | `respostas/page.test.ts:139-141` - `getByText('Acertou')`, `getByText('Sua resposta: B. Manutenibilidade')`, `getByRole('button', { name: 'Ver explicação' })`; `:143` - `expect(screen.queryByText(/reúne modificabilidade/)).toBeNull()` | PASS |
| C26 | "Ver explicação" abre a explicação e a citação sem sair da tela | mesma invocação - `✓ T-12 opens the explanation of a right answer 23ms` | `respostas/page.test.ts:153-154` - depois do `fireEvent.click` de `:151`: `expect(screen.getByText('A manutenibilidade da pergunta 2 reúne modificabilidade.')).toBeTruthy()` e `expect(screen.getByText(/aula-02-qualidade\.pdf · página 14/)).toBeTruthy()` | PASS |
| C27 | T-12 deixa de fora a sem resposta e a reportada, com resposta gravada ou sem ela | mesma invocação - `✓ T-12 leaves the reported and the unanswered out 9ms` | `respostas/page.test.ts:165` - `expect(reported.answer).not.toBeNull()`, que fixa que a reportada **tem** resposta gravada (o fixture de `:30` agora é `state !== 'unanswered'`); `:166` - `queryByText(/2\. Pergunta 2\?/)).toBeNull()`; `:167` - a explicação dela fora da tela; `:168` - `expect(screen.queryByText('Acertou')).toBeNull()`, a marca que ela teria por ser uma resposta certa; `:170` - a sem resposta; `:171` - `expect(container.querySelectorAll('.question')).toHaveLength(1)` | PASS |
| C28 | sessão sem questão respondida mostra "Nenhuma questão respondida ainda" | mesma invocação - `✓ T-12 says nothing was answered yet 5ms` | `respostas/page.test.ts:184` - `await screen.findByText('Nenhuma questão respondida ainda')` | PASS |
| C29 | linhas de espera enquanto a sessão é lida | mesma invocação - `✓ T-12 waits for the session 5ms` | `respostas/page.test.ts:192-193` - `expect(screen.getByLabelText('Carregando as respostas')).toBeTruthy()` e `expect(container.querySelectorAll('.waiting-row').length).toBeGreaterThan(0)` | PASS |
| C30 | falha: "Não foi possível carregar" e "Tentar de novo" relendo a sessão | mesma invocação - `✓ T-12 offers a retry when the session fails to load 38ms` | `respostas/page.test.ts:201` - `await screen.findByText('Não foi possível carregar')`; `:205` - `await screen.findByText(/1\. Pergunta 1\?/)` depois do clique em "Tentar de novo" | PASS |
| C31 | `404`: "Não encontrado" e "Esta sessão não existe" | mesma invocação - `✓ T-12 shows not found 12ms` | `respostas/page.test.ts:212-213` - `await screen.findByText('Não encontrado')` e `expect(screen.getByText('Esta sessão não existe.')).toBeTruthy()` | PASS |
| C32 | vindo de T-11, o "<" volta a T-11 da disciplina da sessão | mesma invocação - `✓ T-12 goes back to the history 38ms` | `respostas/page.test.ts:221-223` - `expect(screen.getByRole('link', { name: /Histórico/ }).getAttribute('href')).toBe(\`/disciplinas/${subjectId}/historico\`)` | PASS |
| C33 | T-10 traz "Ver respostas" habilitada para T-12, mantida a composição de `10:980` | mesma invocação - `✓ T-10 opens the answers of the session 11ms` e `✓ T-10 is arranged as the design draws it 104ms` | *citação carregada de 148b440, arquivo não tocado pela correção:* `web/src/routes/(app)/sessoes/[quiz_id]/resultado/page.test.ts:130` - `expect(screen.getByRole('link', { name: 'Ver respostas' }).getAttribute('href')).toBe(\`/sessoes/${quizId}/respostas?de=resultado\`)`; `:66-75` - o `toEqual` do arranjo com `'button-primary Refazer as que errei [rotate-ccw]'`, `'button-secondary Ver respostas'`, `'button-ghost Voltar à disciplina'` nessa ordem | PASS |
| C34 | vindo de "Ver respostas", o "<" volta a T-10 daquela sessão | mesma invocação - `✓ T-12 goes back to the result 53ms` | `respostas/page.test.ts:233-235` - `expect(screen.getByRole('link', { name: /Resultado/ }).getAttribute('href')).toBe(\`/sessoes/${quizId}/resultado\`)`, com `state.search = '?de=resultado'` em `:228` | PASS |
| C35 | na sessão em andamento, T-12 mostra as respondidas e não oferece ação | mesma invocação - `✓ T-12 shows a session still in progress 5ms` | `respostas/page.test.ts:250-251` - `expect(screen.queryByText(/2\. Pergunta 2\?/)).toBeNull()` e `expect(container.querySelectorAll('.option button')).toHaveLength(0)` | PASS |

Proofs no `HEAD` 5b82022, todos inteiros: `TestListQuizzes` com os dez subtestes nomeados
individualmente em `--- PASS` (nenhum "no tests to run", L-012), `TestHistory` com os dois,
`TestContractIsolation` e `TestContractSecurity` cada um no seu `--- PASS`, a suíte web
inteira com `Test Files 26 passed (26)` / `Tests 257 passed (257)`, e os dois comandos do
contrato em exit 0.

## Coverage

*As três linhas cuja autoridade a correção tocou foram recomputadas em 5b82022; as demais
são carregadas de 148b440 e não há no diff nada que pudesse mudá-las - a correção não toca
Go, SQL, contrato nem as telas T-06 e T-10.*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `GET /api/subjects/{subject_id}/quizzes` statuses (4) | `openapi.yaml:631-643` - *carregado de 148b440* | 200 C1 · 400 C6 · 401 C8 · 404 C7 | - |
| campos de `QuizSummary` (6) | `docs/api-map.md:103` - *carregado de 148b440* | C1 afirma o conjunto exato de chaves; C4 afirma as duas contagens | - |
| `limit` bounds (3 edges) | ADR-0014 / `listing.Clamp` - *carregado de 148b440* | ausente, abaixo de 1, acima de 100 -> C3, table-driven sobre os três | - |
| one-way doors (2) | `plan.md#landing` - **recomputado em 5b82022** | door 1 -> C2, C5, C11 · door 2 -> C27, agora com a questão reportada **com** resposta gravada no fixture (`respostas/page.test.ts:30,165`) | - |
| new entities (0) | `Relations` é `None` - *carregado de 148b440* | - | - |
| T-11 states (5) | `docs/wireframes.md` T-11 + frame `16:1012` - *carregado de 148b440* | sucesso C14 · carregando C18 · vazio C19 · falha C20 · não encontrado C21 | - |
| T-12 states (5) | `docs/wireframes.md` T-12 + frame `16:1121` - *carregado de 148b440* | sucesso C23 · carregando C29 · vazio C28 · falha C30 · não encontrado C31 | - |
| tipos de linha de questão em T-12 (4) | frame `16:1121` - **recomputado em 5b82022** | errada aberta C24 · certa fechada C25 · certa aberta C26 · fora da lista C27, que agora cobre os dois casos que a regra distingue: a reportada com resposta gravada e a questão sem resposta | - |
| `kind` e `status` (4) | `openapi.yaml` - *carregado de 148b440* | `new` C1 · `retry` C1 · `in_progress` C15 · `completed` C15 | - |
| entradas para as telas novas (2) | frames `9:334` e `10:980` - *carregado de 148b440* | T-06 C22 · T-10 C33 | - |
| voltas do "<" de T-12 (2) | `docs/wireframes.md` T-12 - *carregado de 148b440* | de T-11 C32 · de T-10 C34 | - |
| elementos que as frames vinculantes decidem (4 frames) | as próprias frames - **recomputado em 5b82022 para `16:1012` e `16:1121`** | `9:334` C22 · `10:980` C33 · `16:1012` C14 (arranjo, seta e regiões) e C15 (seta linha a linha) · `16:1121` C23 (arranjo, marca, rótulo "Explicação" e ordem das regiões da questão), C24, C25, C26 | - |
| states with no frame of their own (8) | `checks.md` + `78:1083` e `80:1168` - *carregado de 148b440* | C18, C19, C20, C21, C29, C28, C30, C31 | - |
| camadas de cada recusa da rota (2 recusas) | `Test policy` + `history.go` - *carregado de 148b440* | cursor: borda C6, camada C12 · posse: borda C7, camada C12 | - |
| startup config: a rota nova montada (2 assemblies) | *carregado de 148b440*: `api/cmd/api/main.go:102` e `api/internal/adapters/in/http/accounts_test.go:80` passam os dois por `NewPublicHandler` (`http.go:74`) | servidor e harness C1 · contrato e os dois geradores C13 | - |

Varredura por conjuntos sem linha nenhuma: refeita, nenhum conjunto novo. A correção não
acrescentou ramo nenhum ao código de produção fora da marcação de T-11, cuja decisão
(`quiz.status !== 'in_progress'` para a seta) é o mesmo par de membros que a linha
"`kind` e `status`" já cobre com C15.

## Test policy rows

*As duas linhas não cumpridas em 148b440 rejulgadas em 5b82022; as demais carregadas.*

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decide, alcançado por uma borda | `api/internal/app/quiz/history.go` | borda C1-C11 · própria camada C12 | sim - *carregado de 148b440* |
| Decide, alcançado por uma borda | `api/internal/adapters/in/http/quizzes.go` | borda, um caso por linha da tabela | sim - *carregado de 148b440* |
| Decide, alcançado por uma borda | `api/internal/adapters/out/postgres/queries/quizzes.sql` | borda | sim - *carregado de 148b440* |
| Decide, na sua própria camada | `web/.../historico/+page.svelte` | própria camada, um caso por estado e por tipo de linha | **sim, rejulgado** - os cinco estados têm caso (C14, C18-C21) e as duas linhas da tabela têm agora o seu indicador afirmado: a em andamento com ação e sem seta, as concluídas com seta e sem ação (`historico/page.test.ts:103-108`), mais as regiões de cada uma (`:73-81`) |
| Decide, na sua própria camada | `web/.../respostas/+page.svelte` | própria camada, um caso por estado e por tipo de linha | **sim, rejulgado** - a linha "questão reportada" tem caso afirmado com resposta gravada (`respostas/page.test.ts:165-171`), e a fault 1 abaixo confirma que esse caso mata o mutante que sobrevivia |
| Decide, na sua própria camada | `web/.../resultado/+page.svelte` | própria camada | sim - *carregado de 148b440* |
| Instrumentação, repasses | `web/.../disciplinas/[subject_id]/+page.svelte`, `api/internal/app/ports.go`, `openapi.yaml` e os dois geradores | nenhum próprio | sim - *carregado de 148b440* |

## Faults injected

*Reinjetadas em 5b82022 nas superfícies que a correção tocou (o filtro de T-12) e nas que
ela criou (a seta de T-11, o rótulo de T-12, as regiões das duas telas). As cinco faults do
Go e do SQL são carregadas de 148b440, onde foram mortas: a correção não toca arquivo Go,
SQL nem de contrato.*

| Mutation | Location | Killed |
| --- | --- | --- |
| **(reinjetada)** o filtro da reportada apagado: `(q) => q.answer && !q.reported` -> `(q) => q.answer` | `web/src/routes/(app)/sessoes/[quiz_id]/respostas/+page.svelte:29` | **sim** - `Tests 2 failed \| 10 passed (12)`: `× T-12 leaves the reported and the unanswered out` (o proof de C27) e `× T-12 says nothing was answered yet`. Em 148b440 este mutante sobrevivia com 12 de 12 verdes |
| **(superfície nova)** a seta em toda linha: `{#if quiz.status !== 'in_progress'}` -> `{#if true}` | `web/src/routes/(app)/disciplinas/[subject_id]/historico/+page.svelte:124` | sim - `× T-11 is arranged as the design draws it` e `× T-11 offers Retomar only on the session in progress` (C14 e C15) |
| **(superfície nova)** o rótulo do painel: `<h3 class="label-m why-title">Explicação</h3>` -> `Por quê` | `web/src/routes/(app)/sessoes/[quiz_id]/respostas/+page.svelte:146` | sim - `× T-12 is arranged as the design draws it` (C23) |
| **(superfície nova)** o invólucro `.quiz-text` removido, deixando as duas linhas de texto direto no link | `web/src/routes/(app)/disciplinas/[subject_id]/historico/+page.svelte:110,123` | sim - `× T-11 is arranged as the design draws it`, `expected [ 'head', 'body-s' ] to deeply equal [ 'quiz-text' ]`. **O arranjo plano continuou idêntico**: só a asserção de `regions` pegou, que é exatamente o que ela existe para pegar |
| **(superfície nova)** a marca abaixo do enunciado: `<span class="badge">` e o `<h2>` trocados de ordem | `web/src/routes/(app)/sessoes/[quiz_id]/respostas/+page.svelte:108-111` | sim - `× T-12 is arranged as the design draws it`, `expected [ 'heading-h3', 'badge', …(2) ] to deeply equal [ 'badge', 'heading-h3', …(2) ]` (C23) |
| *(carregada de 148b440)* `ORDER BY z.created_at DESC, z.id DESC` -> `ASC, z.id ASC` | `api/internal/adapters/out/postgres/db/quizzes.sql.go:430` | sim - `--- FAIL: TestListQuizzes/order_and_fields` |
| *(carregada de 148b440)* `if len(rows) == page.Limit` -> `>` (nunca emite `next_cursor`) | `api/internal/app/quiz/history.go:71` | sim - `--- FAIL: TestListQuizzes/limit_and_cursor` |
| *(carregada de 148b440)* a conferência de posse desativada | `api/internal/app/quiz/history.go:61` | sim - `--- FAIL: TestHistory/checks_the_subject_before_reading` |
| *(carregada de 148b440)* `AND NOT EXISTS (... reports ...)` do `answered_count` -> `AND true` | `api/internal/adapters/out/postgres/db/quizzes.sql.go:420` | sim - `--- FAIL: TestListQuizzes/counts_leave_the_reported_out` |
| *(carregada de 148b440)* "Retomar" em toda linha | `web/.../historico/+page.svelte:123` | sim - 3 de 8 testes de T-11 falharam |

Isolamento desta rodada:
`git worktree add /Users/marck/.claude/jobs/2d535f49/tmp/mutant2 HEAD --detach`, com
`npm ci` dentro do rascunho (ligar `web/node_modules` por symlink quebra a resolução
`/@fs` do Vite). Nenhuma mutação na árvore real e nenhum `git stash`.
`git status --porcelain` da árvore real antes: vazio, `HEAD` 5b82022. Depois de remover o
worktree de rascunho: vazio, `HEAD` 5b82022. Iguais.

Nota sobre a mutação que o orquestrador relatou ter aplicado na árvore real e revertido com
`git checkout --`: reestabelecida de forma independente, não aceita de segunda mão. O
arquivo `respostas/+page.svelte` **não aparece** em `git diff --name-only 148b440..5b82022`
- a correção toca só o teste - e em `HEAD` a linha 29 lê
`(quiz?.questions ?? []).filter((q) => q.answer && !q.reported)`, idêntica à de 148b440,
com a árvore limpa. A reversão não deixou resíduo, e a fault 1 acima foi reinjetada por
esta verificação, num worktree de rascunho próprio.

## Gaps

Nenhum. As quatro lacunas da rodada 1 estão fechadas, cada uma com asserção localizada e
com um mutante morto na sua superfície:

1. C27 / door 2 / RF-36 - fechada: o fixture monta a reportada com resposta gravada e o
   mutante que sobrevivia agora morre em dois testes.
2. C15 / AC 4 / frame `16:1012` - fechada: a seta é um elemento, afirmada no arranjo e linha
   a linha, e o `::after` junto com o comentário enganoso saíram.
3. C23 / frame `16:1121` - fechada: o rótulo "Explicação" é afirmado diretamente, sem
   depender do varredor de `arrangement`.
4. C14 / frame `16:1012` - fechada: as regiões do cartão e do link são afirmadas com
   `regions`, e a fault 4 mostra que essa asserção pega o que o arranjo plano não pega.

## Gate

`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py quiz-history`
