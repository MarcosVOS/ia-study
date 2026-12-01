# Histórico verification

**Verdict**: FAIL
**Profile**: ui
**Diff range**: 311d253..148b440
**Round**: 1 - full
**Verifier**: independent sub-agent (author != verifier)

Três achados derrubam o item: um mutante sobrevivente em T-12, que mostra que a condição
`!q.reported` nunca é exercitada por nenhum teste; a seta que a frame `16:1012` desenha na
linha concluída, que nenhuma asserção alcança; e o rótulo "Explicação" que a frame
`16:1121` fixa no painel, que o auxiliar `arrangement` não enxerga e nenhum outro teste
afirma. Tudo o mais foi provado com evidência localizada e todos os proofs rodaram verdes
no `HEAD`.

## Binding sources

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/api-map.md#histórico` (linhas 76-81) | sim - lido no repositório | nenhuma: a rota, os parâmetros e a regra de que o detalhe é `GET /api/quizzes/{quiz_id}` batem com `Surface`, com a porta 2 e com C1/C13 | - |
| `docs/api-map.md#recursos` (linha 103) | sim - lido no repositório | nenhuma: os seis campos de `QuizSummary` e a nota "os dois sem as reportadas (RF-36)" batem com C1 e C4 | - |
| `docs/data-model.md#índices-das-listas` (linha 171) | sim - lido no repositório | nenhuma: `quizzes (subject_id, created_at desc, id desc)` é a chave literal da porta 1 e a da consulta em `queries/quizzes.sql` | - |
| Figma `16:1012` (T-11 Histórico) | sim - PNG da frame lido | nenhuma | **a seta `›` da linha concluída**: a frame a desenha à direita de toda sessão `completed`, o código a produz como `::after` de CSS (`historico/+page.svelte:173-178`) e nenhuma asserção a alcança. C15 reivindica "as `completed` trazem a seta" e não a afirma |
| Figma `16:1121` (T-12 Detalhe da sessão) | sim - aberta no navegador | nenhuma | **o rótulo "Explicação" do painel**: a frame o desenha em caixa alta no topo do bloco; o código o põe num `h3` (`respostas/+page.svelte:146`) e `arrangement` só varre `h1, h2, p, .field, button, a, progress`, então o `toEqual` de C23 o omite em silêncio e nenhum outro teste o afirma |
| Figma `9:334` (T-06, a entrada do histórico) | sim - aberta no navegador | nenhuma: a frame põe "Histórico de sessões" como link abaixo das ações, dentro do bloco "Praticar", que é o que C22 afirma | - |
| Figma `10:980` (T-10, "Ver respostas") | sim - aberta no navegador | nenhuma: a frame mantém "Refazer as que errei" primário, "Ver respostas" secundário e "Voltar à disciplina" fantasma, nessa ordem, que é o que C33 afirma | - |

Enumeração por tela, do que a frame decide e um selector alcança:

- **T-11 (`16:1012`)** — volta com o nome da disciplina e chevron-left (C14) · `h1` "Histórico"
  (C14) · uma linha por sessão, da mais recente para a mais antiga (C14) · linha 1 com data
  `DD/MM/AAAA`, marca do tipo e marca do estado, nessa ordem (C14) · linha 2 "N acertos de M
  respondidas" (C14) · "Retomar" primário com o ícone play, só na sessão em andamento (C14,
  C15) · **a seta da linha concluída (sem check)** · ausentes: busca, filtro, abas, cabeçalho
  de contagem — o `toEqual` do arranjo prova a ausência de qualquer outro cabeçalho, botão,
  link ou campo.
- **T-11, arranjo** — a frame desenha a linha como um cartão de duas regiões, texto à
  esquerda e ação à direita. `arrangement` é lista plana e o próprio auxiliar avisa que não
  distingue duas regiões de elementos empilhados (`arrangement.ts:20-23`); `regions`, que é o
  que afirma isso, não é chamado em nenhum teste de T-11. A ordem relativa que C14 afirma
  deixa a composição parcialmente coberta, mas as regiões em si não têm check.
- **T-12 (`16:1121`)** — "< Histórico" com chevron-left (C23, C32) · `h1` "Sessão de
  `DD/MM/AAAA` · `Tipo` · N acertos de M" (C23) · questões por posição, com o número no
  enunciado (C23) · marca "Errou"/"Acertou" (C24, C25) · as quatro alternativas com a
  escolhida e o gabarito marcados (C24) · **o rótulo "Explicação" (sem check)** · o corpo da
  explicação (C23, C24) · a citação "`<pdf>` · página N" com o ícone de arquivo (C23, C24) ·
  o acerto fechado com "Sua resposta: `<letra>`. `<texto>`" e "Ver explicação" (C23, C25) ·
  ausentes: qualquer ação sobre a questão (C35).
- **T-06 (`9:334`)** — "Histórico de sessões" como link dentro do bloco "Praticar", abaixo
  das ações: C22 afirma a contenção (`practice.contains(history)`) e o arranjo afirma a
  posição depois de "Nova sessão".
- **T-10 (`10:980`)** — "Ver respostas" secundário entre "Refazer as que errei" primário e
  "Voltar à disciplina" fantasma: C33 afirma o arranjo inteiro e o destino do link.

## Checks

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | `200` com as sessões da mais recente para a mais antiga e os seis campos | `go -C api test ./internal/adapters/in/http -run 'TestListQuizzes' -count=1 -v` - `--- PASS: TestListQuizzes/order_and_fields (2.19s)` | `api/internal/adapters/in/http/history_test.go:172` - `if want := []string{newest, middle, oldest}; !slices.Equal(page.ids(), want)`; `:195-196` - `want := []string{"answered_count","correct_count","created_at","id","kind","status"}` / `if !slices.Equal(keys, want)` | PASS |
| C2 | no máximo `limit`, `next_cursor` só quando há sessão depois, página seguinte sem repetir nem pular | mesma invocação - `--- PASS: TestListQuizzes/limit_and_cursor (1.43s)` | `history_test.go:235` - `if len(first.Items) != 2 \|\| first.NextCursor == nil`; `:242` - `if !slices.Equal(second.ids(), all[2:]) \|\| second.NextCursor != nil` | PASS |
| C3 | `limit` ausente 50, `limit=0` 1, `limit=101` 100 | mesma invocação - `--- PASS: TestListQuizzes/limit_bounds (1.46s)` | `history_test.go:262-273` - tabela `{"",50},{"?limit=0",1},{"?limit=101",100}` com `if got := h.listQuizzes(t, token, id, c.query); len(got.Items) != c.want` | PASS |
| C4 | as contagens deixam a reportada de fora (RF-36) | mesma invocação - `--- PASS: TestListQuizzes/counts_leave_the_reported_out (1.44s)` | `history_test.go:288` - `if got := page.Items[0]; got.AnsweredCount != 2 \|\| got.CorrectCount != 1` | PASS |
| C5 | empate de `created_at` sai pelo id decrescente e a releitura responde o mesmo | mesma invocação - `--- PASS: TestListQuizzes/same_created_at (1.40s)` | `history_test.go:310` - `if !slices.Equal(got, want)` com `want` ordenado e invertido em `:300-302`; `:317` - `if !slices.Equal(append(again.ids(), againSecond.ids()...), want)` | PASS |
| C6 | cursor de outra lista responde `400 invalid_cursor` | mesma invocação - `--- PASS: TestListQuizzes/invalid_cursor (1.40s)` | `history_test.go:341` - `if r.code != 400 \|\| r.problem.Code != InvalidCursor` | PASS |
| C7 | `404 not_found` para a disciplina de outro aluno e para id inexistente | mesma invocação - `--- PASS: TestListQuizzes/other_student (1.44s)`; `go -C api test ./internal/adapters/in/http -run TestContractIsolation -count=1 -v` - `--- PASS: TestContractIsolation (3.08s)` | `history_test.go:361` - `if r.code != 404 \|\| r.problem.Code != NotFound`; `api/internal/adapters/in/http/subjects_test.go:902` - `checkProblem(t, key+" with another student's id", r, 404, NotFound)` sobre toda operação do contrato com id | PASS |
| C8 | `401 unauthenticated` sem sessão, no teste de segurança do contrato | `go -C api test ./internal/adapters/in/http -run TestContractSecurity -count=1 -v` - `--- PASS: TestContractSecurity (2.46s)` | `api/internal/adapters/in/http/accounts_test.go:491` - `unauthenticated := r.code == 401 && r.problem.Code == Unauthenticated`; `:495` - `if !op.public && !unauthenticated` sobre `operations(t)`, que lê o contrato | PASS |
| C9 | disciplina sem sessão responde `200` com `items` vazio, nunca `404` | mesma invocação de C1 - `--- PASS: TestListQuizzes/no_quizzes (1.42s)` | `history_test.go:372` - `if len(page.Items) != 0 \|\| page.NextCursor != nil`, depois de `listQuizzes` ter falhado o teste em qualquer status diferente de `200` (`:41`) | PASS |
| C10 | sessão que ficou sem questões aparece com as contagens zeradas | mesma invocação - `--- PASS: TestListQuizzes/quiz_left_without_questions (1.44s)` | `history_test.go:394` - `if got := page.Items[0]; got.ID != quizID \|\| got.AnsweredCount != 0 \|\| got.CorrectCount != 0` | PASS |
| C11 | sessão criada entre as páginas não faz a segunda repetir nem pular | mesma invocação - `--- PASS: TestListQuizzes/a_quiz_created_between_pages (1.46s)` | `history_test.go:417` - `if !slices.Equal(second.ids(), all[2:])`, com a sessão nova inserida em `:414` entre as duas leituras | PASS |
| C12 | na própria camada: o cursor recusado antes de qualquer leitura e a posse conferida antes de ler | `go -C api test ./internal/app/quiz -run TestHistory -count=1 -v` - `--- PASS: TestHistory/refuses_a_cursor_from_another_list (9.84s)` e `--- PASS: TestHistory/checks_the_subject_before_reading (4.61s)` | `api/internal/app/quiz/history_test.go:35` - `!errors.Is(err, appquiz.ErrInvalidCursor)`; `:44` - mesma recusa com a disciplina de outro aluno, que prova a ordem; `:64` - `!errors.Is(err, subject.ErrNotFound)` com `:67` - `if len(page.Items) != 0` | PASS |
| C13 | o contrato declara a rota e `QuizSummary`, e os dois geradores estão em dia | `bash scripts/check-generated.sh` - exit 0, `Generated code is up to date.`; `npx --yes @redocly/cli@2.71.0 lint openapi.yaml` - exit 0, `Woohoo! Your API description is valid.` | `openapi.yaml:607-643` - `/subjects/{subject_id}/quizzes`, `operationId: listQuizzes`, `$ref` de `Cursor` e `Limit`, respostas `200/400/401/404`. Os dois comandos decidem a claim sozinhos | PASS |
| C14 | T-11 composta como a frame `16:1012` desenha | `npx vitest run` (suíte web inteira) - `✓ ... historico/page.test.ts > T-11 is arranged as the design draws it 125ms` | `web/src/routes/(app)/disciplinas/[subject_id]/historico/page.test.ts:60-67` - `expect(arrangement(container.ownerDocument.body)).toEqual(['a Gestão e Qualidade de Software [chevron-left]', 'h1 Histórico', 'a 24/10/2026 nova em andamento 3 acertos de 4 respondidas', 'button-primary Retomar [play]', 'a 23/10/2026 refazer concluída 5 acertos de 6 respondidas', 'a 22/10/2026 nova concluída 7 acertos de 9 respondidas'])` | PASS |
| C15 | "Retomar" só na sessão em andamento; **as concluídas trazem a seta** | mesma invocação - `✓ T-11 offers Retomar only on the session in progress 234ms` | `historico/page.test.ts:81-83` - `expect(screen.getAllByRole('link', { name: /Retomar/ })).toHaveLength(1)`, `getAllByText('concluída')).toHaveLength(2)`, `getAllByText('em andamento')).toHaveLength(1)`. **Nenhuma asserção alcança a seta**: ela é `content: '›'` num `::after` de CSS (`historico/+page.svelte:173-178`), fora do alcance de qualquer selector no jsdom | FAIL - metade da claim sem evidência |
| C16 | a linha leva a T-12 e "Retomar" leva a T-09 | mesma invocação - `✓ T-11 links each row to its session 44ms` | `historico/page.test.ts:96` - `expect(open.getAttribute('href')).toBe(\`/sessoes/${quiz(4).id}/respostas\`)`; `:97-99` - `expect(screen.getByRole('link', { name: /Retomar/ }).getAttribute('href')).toBe(\`/sessoes/${quiz(4).id}\`)` | PASS |
| C17 | a página seguinte é pedida com o cursor e acrescentada embaixo | mesma invocação - `✓ T-11 appends the next page 14ms` | `historico/page.test.ts:131` - `expect(requests[2].url).toContain('cursor=cursor-da-segunda')`; `:132` - `expect(screen.getByText(/24\/10\/2026/)).toBeTruthy()` com a segunda sessão já na tela | PASS |
| C18 | linhas de espera enquanto a primeira página é lida | mesma invocação - `✓ T-11 waits for the first page 7ms` | `historico/page.test.ts:140-141` - `expect(screen.getByLabelText('Carregando as sessões')).toBeTruthy()` e `expect(container.querySelectorAll('.waiting-row').length).toBeGreaterThan(0)` | PASS |
| C19 | sem sessão: "Crie sua primeira sessão" e "Nova sessão" para T-07 | mesma invocação - `✓ T-11 invites the first session 15ms` | `historico/page.test.ts:149` - `await screen.findByText('Crie sua primeira sessão')`; `:151` - `expect(start.getAttribute('href')).toBe(\`/disciplinas/${subjectId}/nova-sessao\`)` | PASS |
| C20 | falha: "Não foi possível carregar" e "Tentar de novo" relendo a mesma página | mesma invocação - `✓ T-11 offers a retry when the page fails to load 25ms` | `historico/page.test.ts:158` - `await screen.findByText('Não foi possível carregar')`; `:166` - `expect(requests.some((r) => r.url.includes(\`/subjects/${subjectId}/quizzes\`))).toBe(true)` depois do clique em "Tentar de novo" | PASS |
| C21 | `404`: "Não encontrado" e "Esta disciplina não existe" | mesma invocação - `✓ T-11 shows not found 3ms` | `historico/page.test.ts:173-174` - `await screen.findByText('Não encontrado')` e `expect(screen.getByText('Esta disciplina não existe.')).toBeTruthy()` | PASS |
| C22 | T-06 oferece "Histórico de sessões" no bloco "Praticar" e leva a T-11 | mesma invocação - `✓ T-06 opens the history of the subject 11ms` e `✓ T-06 draws a subject with PDFs as the design does 9ms` | `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:607` - `expect(practice.contains(history)).toBe(true)`; `:608` - `expect(history.getAttribute('href')).toBe(\`/disciplinas/${subject.id}/historico\`)`; `:662` - `'a Histórico de sessões'` logo depois de `'button-secondary Nova sessão [plus]'` no `toEqual` do arranjo | PASS |
| C23 | T-12 composta como a frame `16:1121` desenha | mesma invocação - `✓ T-12 is arranged as the design draws it 129ms` | `web/src/routes/(app)/sessoes/[quiz_id]/respostas/page.test.ts:82-91` - `expect(arrangement(...)).toEqual(['a Histórico [chevron-left]', 'h1 Sessão de 22/10/2026 · Nova · 7 acertos de 9', 'h2 1. Pergunta 1?', 'p A manutenibilidade da pergunta 1 reúne modificabilidade.', 'p aula-02-qualidade.pdf · página 14 [file-text]', 'h2 2. Pergunta 2?', 'p Sua resposta: B. Manutenibilidade Ver explicação', 'button Ver explicação'])`. **O rótulo "Explicação" do painel não entra**: é um `h3` (`respostas/+page.svelte:146`) e `KINDS` em `web/src/lib/testing/arrangement.ts:6` não inclui `h3`, então o `toEqual` passa sem vê-lo | FAIL - elemento da frame sem check |
| C24 | o erro vem aberto, com as marcas, as quatro alternativas, a explicação e a citação | mesma invocação - `✓ T-12 opens the question the student got wrong 10ms` | `respostas/page.test.ts:99` - `expect(screen.getByText('Errou')).toBeTruthy()`; `:104-109` - `expect(options).toEqual(['wrong A Usabilidade Sua resposta ✗','key B Manutenibilidade Resposta certa ✓','other C Portabilidade','other D Confiabilidade'])`; `:110-111` - explicação e `aula-02-qualidade.pdf · página 14` | PASS |
| C25 | o acerto vem fechado, com "Acertou", "Sua resposta: ..." e "Ver explicação" | mesma invocação - `✓ T-12 keeps the right answer closed 204ms` | `respostas/page.test.ts:119-121` - `getByText('Acertou')`, `getByText('Sua resposta: B. Manutenibilidade')`, `getByRole('button', { name: 'Ver explicação' })`; `:123` - `expect(screen.queryByText(/reúne modificabilidade/)).toBeNull()` | PASS |
| C26 | "Ver explicação" abre a explicação e a citação sem sair da tela | mesma invocação - `✓ T-12 opens the explanation of a right answer 55ms` | `respostas/page.test.ts:133-134` - depois do `fireEvent.click` em "Ver explicação": `expect(screen.getByText('A manutenibilidade da pergunta 2 reúne modificabilidade.')).toBeTruthy()` e `expect(screen.getByText(/aula-02-qualidade\.pdf · página 14/)).toBeTruthy()` | PASS |
| C27 | T-12 deixa de fora a sem resposta e a reportada, **com resposta gravada ou sem ela** | mesma invocação - `✓ T-12 leaves the reported and the unanswered out 22ms` | `respostas/page.test.ts:144-145` - `expect(screen.queryByText(/2\. Pergunta 2\?/)).toBeNull()` e `queryByText(/3\. Pergunta 3\?/)).toBeNull()`. O `question(2,'reported')` do fixture nasce com `answer: null` (`:20,32`), então a reportada **com** resposta nunca é montada e a conjunção `!q.reported` nunca é exercitada - confirmado pelo mutante sobrevivente abaixo | FAIL - claim de dois casos provada num só; mutante sobrevive |
| C28 | sessão sem questão respondida mostra "Nenhuma questão respondida ainda" | mesma invocação - `✓ T-12 says nothing was answered yet 23ms` | `respostas/page.test.ts:158` - `await screen.findByText('Nenhuma questão respondida ainda')` | PASS |
| C29 | linhas de espera enquanto a sessão é lida | mesma invocação - `✓ T-12 waits for the session 5ms` | `respostas/page.test.ts:166-167` - `expect(screen.getByLabelText('Carregando as respostas')).toBeTruthy()` e `expect(container.querySelectorAll('.waiting-row').length).toBeGreaterThan(0)` | PASS |
| C30 | falha: "Não foi possível carregar" e "Tentar de novo" relendo a sessão | mesma invocação - `✓ T-12 offers a retry when the session fails to load 12ms` | `respostas/page.test.ts:175` - `await screen.findByText('Não foi possível carregar')`; `:179` - `await screen.findByText(/1\. Pergunta 1\?/)` depois do clique em "Tentar de novo" | PASS |
| C31 | `404`: "Não encontrado" e "Esta sessão não existe" | mesma invocação - `✓ T-12 shows not found 4ms` | `respostas/page.test.ts:186-187` - `await screen.findByText('Não encontrado')` e `expect(screen.getByText('Esta sessão não existe.')).toBeTruthy()` | PASS |
| C32 | vindo de T-11, o "<" volta a T-11 da disciplina da sessão | mesma invocação - `✓ T-12 goes back to the history 25ms` | `respostas/page.test.ts:195-197` - `expect(screen.getByRole('link', { name: /Histórico/ }).getAttribute('href')).toBe(\`/disciplinas/${subjectId}/historico\`)` | PASS |
| C33 | T-10 traz "Ver respostas" habilitada para T-12, mantida a composição de `10:980` | mesma invocação - `✓ T-10 opens the answers of the session 53ms` e `✓ T-10 is arranged as the design draws it 85ms` | `web/src/routes/(app)/sessoes/[quiz_id]/resultado/page.test.ts:130` - `expect(screen.getByRole('link', { name: 'Ver respostas' }).getAttribute('href')).toBe(\`/sessoes/${quizId}/respostas?de=resultado\`)`; `:66-75` - o `toEqual` do arranjo mantém `'button-primary Refazer as que errei [rotate-ccw]'`, `'button-secondary Ver respostas'`, `'button-ghost Voltar à disciplina'` nessa ordem | PASS |
| C34 | vindo de "Ver respostas", o "<" volta a T-10 daquela sessão | mesma invocação - `✓ T-12 goes back to the result 20ms` | `respostas/page.test.ts:207-209` - `expect(screen.getByRole('link', { name: /Resultado/ }).getAttribute('href')).toBe(\`/sessoes/${quizId}/resultado\`)`, com `state.search = '?de=resultado'` em `:202` | PASS |
| C35 | na sessão em andamento, T-12 mostra as respondidas e não oferece ação | mesma invocação - `✓ T-12 shows a session still in progress 10ms` | `respostas/page.test.ts:224-225` - `expect(screen.queryByText(/2\. Pergunta 2\?/)).toBeNull()` e `expect(container.querySelectorAll('.option button')).toHaveLength(0)` | PASS |

Todos os proofs rodaram no `HEAD` 148b440: `TestListQuizzes` com os dez subtestes nomeados
individualmente em `--- PASS` (nenhum "no tests to run", L-012), `TestHistory` com os dois,
`TestContractIsolation` e `TestContractSecurity` cada um no seu `--- PASS`, a suíte web
inteira com `Test Files 26 passed (26)` / `Tests 257 passed (257)`, e os dois comandos do
contrato em exit 0.

## Coverage

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `GET /api/subjects/{subject_id}/quizzes` statuses (4) | `openapi.yaml:631-643`, não a tabela | 200 C1 · 400 C6 · 401 C8 · 404 C7 | - |
| campos de `QuizSummary` (6) | `docs/api-map.md:103` (contrato, autoridade fora do código) | `id`, `kind`, `status`, `created_at`, `answered_count`, `correct_count` -> C1 afirma o conjunto exato de chaves; C4 afirma as duas contagens | - |
| `limit` bounds (3 edges) | ADR-0014 / `listing.Clamp` em `api/internal/app/quiz/history.go:39` | ausente, abaixo de 1, acima de 100 -> C3, table-driven sobre os três | - |
| one-way doors (2) | `plan.md#landing` | door 1 -> C2, C5, C11 | **door 2 -> C27: a questão reportada *com* resposta gravada nunca é montada; `!q.reported` sem proof** |
| new entities (0) | `Relations` é `None` | - | - |
| T-11 states (5) | `docs/wireframes.md` T-11 + frame `16:1012` | sucesso C14 · carregando C18 · vazio C19 · falha C20 · não encontrado C21 | - |
| T-12 states (5) | `docs/wireframes.md` T-12 + frame `16:1121` | sucesso C23 · carregando C29 · vazio C28 · falha C30 · não encontrado C31 | - |
| tipos de linha de questão em T-12 (4) | frame `16:1121` | errada aberta C24 · certa fechada C25 · certa aberta C26 · fora da lista C27 | **"fora da lista" só prova a sem resposta; a reportada com resposta, que é o caso que RF-36 existe para cobrir, não tem proof** |
| `kind` e `status` (4) | `openapi.yaml` (`QuizSummaryKind`, `QuizSummaryStatus`) | `new` C1 · `retry` C1, table-driven · `in_progress` C15 · `completed` C15 | - |
| entradas para as telas novas (2) | frames `9:334` e `10:980` | T-06 C22 · T-10 C33 | - |
| voltas do "<" de T-12 (2) | `docs/wireframes.md` T-12 + `respostas/+page.svelte:62-77` | de T-11 C32 · de T-10 C34 | - |
| elementos que as frames vinculantes decidem (4 frames) | as próprias frames, abertas nesta verificação | `9:334` C22 · `10:980` C33 · `16:1012` C14/C15/C16 · `16:1121` C23/C24/C25/C26 | **`16:1012`: a seta da linha concluída · `16:1121`: o rótulo "Explicação" do painel · `16:1012`: as duas regiões do cartão da linha, que `arrangement` declara não enxergar (`arrangement.ts:20-23`) e que nenhum teste de T-11 afirma com `regions`** |
| states with no frame of their own (8) | `checks.md` + os análogos `78:1083` e `80:1168` | C18, C19, C20, C21, C29, C28, C30, C31 | - |
| camadas de cada recusa da rota (2 recusas) | `Test policy` + `history.go:40-50,58-63` | cursor: borda C6, camada C12 · posse: borda C7, camada C12 | - |
| startup config: a rota nova montada (2 assemblies) | lidas direto: `api/cmd/api/main.go:102` chama `httpin.NewPublicHandler(o)` e `api/internal/adapters/in/http/accounts_test.go:80` chama `tel.Middleware(NewPublicHandler(...))` — a mesma montagem de `api/internal/adapters/in/http/http.go:74`, cujas rotas vêm do `api.gen.go` gerado do contrato | servidor e harness C1 · contrato e os dois geradores C13 | - |

Varredura por conjuntos sem linha nenhuma: os parâmetros de `Surface` (`cursor`, `limit`)
têm linha; o índice que a porta 1 cita é pré-existente (migração 00007) e `Relations` é
`None`, então não há forma de dado nova a provar; a linha de `Impact` sobre a sessão que
ficou sem questões tem C10. Nenhum conjunto ficou sem linha.

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decide, alcançado por uma borda | `api/internal/app/quiz/history.go` | borda C1-C11 · própria camada C12 | sim - as duas recusas que a camada decide têm caso próprio em `history_test.go:35` e `:64`, e os quatro ramos (primeira página / página com cursor, cursor recusado, `limit` limitado, há próxima página) saem em C2, C3, C6 e C12 |
| Decide, alcançado por uma borda | `api/internal/adapters/in/http/quizzes.go` (`ListQuizzes`) | borda, um caso por linha da tabela | sim - `limit` ausente C3, cursor inválido -> `400` C6, disciplina de outro aluno -> `404` C7, cada um com a sua asserção de status e `code` |
| Decide, alcançado por uma borda | `api/internal/adapters/out/postgres/queries/quizzes.sql` | borda | sim - ordem C1, keyset C2/C5/C11, contagens sem a reportada C4, sessão sem questões C10 |
| Decide, na sua própria camada | `web/.../historico/+page.svelte` | própria camada, um caso por estado e por tipo de linha | **não** - os cinco estados têm caso (C14, C18-C21) e a linha em andamento tem (C15), mas o ramo da linha concluída está provado só pelas marcas e pelo href: o indicador que a distingue na frame, a seta, não tem asserção |
| Decide, na sua própria camada | `web/.../respostas/+page.svelte` | própria camada, um caso por estado e por tipo de linha | **não** - a linha da tabela "questão reportada" não tem caso afirmado: o filtro `q.answer && !q.reported` só é exercitado pelo primeiro conjunto, e o mutante que apaga `&& !q.reported` sobrevive |
| Decide, na sua própria camada | `web/.../resultado/+page.svelte` | própria camada | sim - C33, com o href e o arranjo |
| Instrumentação, repasses | `web/.../disciplinas/[subject_id]/+page.svelte`, `api/internal/app/ports.go`, `openapi.yaml` e os dois geradores | nenhum próprio | sim - C22 cobre o link de T-06 (contenção e href), os proofs de quem consome cobrem `ports.go`, e C13 cobre o contrato |

## Faults injected

| Mutation | Location | Killed |
| --- | --- | --- |
| `ORDER BY z.created_at DESC, z.id DESC` -> `ASC, z.id ASC` | `api/internal/adapters/out/postgres/db/quizzes.sql.go:430` | sim - `--- FAIL: TestListQuizzes/order_and_fields`, `history_test.go:173` ordem invertida |
| `if len(rows) == page.Limit` -> `if len(rows) > page.Limit` (nunca emite `next_cursor`) | `api/internal/app/quiz/history.go:71` | sim - `--- FAIL: TestListQuizzes/limit_and_cursor`, `history_test.go:236` `3 items, next_cursor <nil>` |
| a conferência de posse desativada: `} else if !found {` -> `} else if false && !found {` | `api/internal/app/quiz/history.go:61` | sim - `--- FAIL: TestHistory/checks_the_subject_before_reading`, `history_test.go:65` nas duas linhas da tabela |
| `AND NOT EXISTS (... reports ...)` do `answered_count` -> `AND true` | `api/internal/adapters/out/postgres/db/quizzes.sql.go:420` | sim - `--- FAIL: TestListQuizzes/counts_leave_the_reported_out`, `history_test.go:289` `counts 1 of 3, want 1 of 2` |
| "Retomar" em toda linha: `{#if quiz.status === 'in_progress'}` -> `{#if true}` | `web/src/routes/(app)/disciplinas/[subject_id]/historico/+page.svelte:123` | sim - 3 de 8 testes de T-11 falharam (C14, C15, C16) |
| o filtro da reportada apagado: `(q) => q.answer && !q.reported` -> `(q) => q.answer` | `web/src/routes/(app)/sessoes/[quiz_id]/respostas/+page.svelte:29` | **não - `Tests 12 passed (12)`, C27 inclusive** |

Isolamento: `git worktree add /Users/marck/.claude/jobs/2d535f49/tmp/mutant HEAD --detach`,
nenhuma mutação na árvore real e nenhum `git stash`. `git status --porcelain` da árvore real
antes: vazio, `HEAD` 148b440. Depois de remover o worktree de rascunho: vazio, `HEAD`
148b440. Iguais.

## Gaps

Em ordem de gravidade:

1. **Mutante sobrevivente em T-12 (C27, door 2, RF-36)** -
   `web/src/routes/(app)/sessoes/[quiz_id]/respostas/+page.svelte:29`. Apagar `&& !q.reported`
   deixa os doze testes de T-12 verdes. O fixture do teste
   (`web/src/routes/(app)/sessoes/[quiz_id]/respostas/page.test.ts:20,31-32`) monta a questão
   reportada sempre com `answer: null`, então a primeira conjunção já a exclui e a segunda
   nunca decide nada. A claim de C27 diz "com resposta gravada ou sem ela" e só a segunda
   metade está provada. É exatamente o caso que a porta 2 e RF-36 existem para garantir: uma
   questão reportada que o aluno já tinha respondido.
2. **A seta da linha concluída de T-11 não tem check (C15, AC 4, frame `16:1012`)** -
   `web/src/routes/(app)/disciplinas/[subject_id]/historico/+page.svelte:173-178`. A frame
   desenha a seta à direita de toda sessão `completed`; o código a produz como
   `content: '›'` num `::after`, que nenhum selector alcança, e nenhuma asserção a cita.
   De passagem: o comentário em `:151-152` diz que a seta "é a da `row-link` do sistema de
   design", mas `.quiz-link` não usa `row-link` - a regra de `web/src/lib/styles/app.css:432`
   foi recriada localmente em vez de reusada.
3. **O rótulo "Explicação" do painel de T-12 não tem check (C23, frame `16:1121`)** -
   `web/src/routes/(app)/sessoes/[quiz_id]/respostas/+page.svelte:146`. É um `h3`, e `KINDS`
   em `web/src/lib/testing/arrangement.ts:6` varre `h1, h2, p, .field, button, a, progress`,
   sem `h3`: o `toEqual` de C23 passa sem vê-lo. Um `toEqual` exato de arranjo dá a impressão
   de cobrir a tela inteira, e aqui ele não cobre. Para comparação, T-09 põe o mesmo título
   num `h2` e o arranjo dele o afirma (`web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:314`).
4. **As duas regiões do cartão da linha de T-11 não têm check (C14, frame `16:1012`)** -
   a frame desenha a linha como texto à esquerda e ação à direita; `arrangement` é lista plana
   e o próprio auxiliar avisa, em `web/src/lib/testing/arrangement.ts:20-23`, que não distingue
   duas regiões de elementos empilhados, e indica `regions` como o que afirma isso. Nenhum
   teste de T-11 chama `regions`.

## Gate

`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py quiz-history`
