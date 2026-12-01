# 0022 Histórico

## Problem

O aluno responde, vê o resultado da sessão que acabou de concluir e perde tudo. Não há
tela que liste as sessões de uma disciplina nem que mostre o que ele respondeu em cada
uma. T-06 não tem a entrada "Histórico de sessões" que o wireframe desenha, e "Ver
respostas", em T-10, está na tela desabilitada desde o item 0018, à espera desta tela.

As respostas estão no banco e a rota que lê uma sessão inteira existe desde o item 0018,
com a explicação em toda questão respondida justamente porque T-12 a mostra também no
acerto. O que falta é o caminho até elas. Quem erra uma questão lê a explicação uma vez,
no instante do erro, e nunca mais: a revisão que US-19 promete não acontece, e o aluno não
tem como saber o que já praticou numa disciplina.

O custo passa desta story. O item 0023 ("refazer as que errei") lê a mesma matéria-prima,
e o critério do piloto só fica mensurável depois dele (`docs/backlog/README.md`). O
backlog não traz número de uso: o produto não está em produção.

Quando isto subir, o aluno abre o histórico da disciplina pelo T-06, vê cada sessão com
data, tipo, estado e acertos, e abre qualquer uma para rever erro por erro, com a
explicação e a citação.

## Flow

Reusa, em vez de duplicar: o codec de cursor de `app/listing` (ADR-0014), que T-05 e T-06
já usam; o `paginated-list.svelte`, com o observer que pede a próxima página; a leitura
`QuizDetail` e a rota `GET /api/quizzes/{quiz_id}` do item 0018, que T-12 lê sem
acrescentar rota nenhuma; a rota `GET /api/subjects/{subject_id}`, para o nome da
disciplina; e o índice `quizzes_subject_id_created_at_id_idx`, criado na migração 00007.

1. T-11 abre -> `GET /api/subjects/{subject_id}` (exists) para o nome no "<", e
   `GET /api/subjects/{subject_id}/quizzes` (door 1)
2. `adapters/in/http` (exists) - resolve o `limit` ausente e repassa o cursor ->
   `app/quiz Service` (exists)
3. `app/quiz Service` (exists) - decodifica o cursor por `app/listing` (exists), limita a
   página, e dentro do `UnitOfWork` (exists) confere a posse da disciplina antes de ler
4. `adapters/out/postgres` (exists) - lê `quizzes` por `(subject_id, created_at DESC,
   id DESC)` com as contagens de respondidas e de acertos por sessão, sem as reportadas
5. out: `200` com `items` de `QuizSummary` e `next_cursor` -> T-11 (new, no door -
   placement per conventions) lista as sessões; "Retomar" leva a T-09 e a linha abre T-12
6. T-12 (new, no door - placement per conventions) -> `GET /api/quizzes/{quiz_id}`
   (exists) - mostra só as questões com `answer` e sem `reported` (door 2)

## Impact

| Front | What changes |
| --- | --- |
| domain | new term: `QuizSummary` - a sessão sem as suas questões, que é como a lista do histórico a lê; vive no contrato e na linha que o repositório devolve |
| domain | existing term: `answered_count` e `correct_count` existem hoje só dentro de `Quiz`, calculados no laço sobre as questões (item 0020); passam a existir também por sessão na lista, com a mesma definição e contados pela consulta. Quem ramifica neles hoje: T-10 e o bloco da sessão de T-06 |
| front-end | T-06 ganha a entrada "Histórico de sessões", e T-10 habilita "Ver respostas": as duas saídas que os itens 0017 e 0018 deixaram ausente e desabilitada |
| stored data | nada a migrar: `quizzes` já tem `kind`, `status` e `created_at`, e o índice da lista de T-11 já está na migração 00007 (`docs/data-model.md#índices-das-listas`) |
| stored data | uma sessão concluída pode estar sem nenhuma `quiz_questions`, porque apagar o PDF ainda não apaga a sessão que ficou vazia (item 0021); até lá o histórico mostra essa linha com 0 respondidas |

## Relations

`None - no stored-data shape change` - a leitura usa as tabelas e o índice que as
migrações 00007 e 00008 já criaram.

## Surface

Only routes this adds or whose signature changes.

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `GET /api/subjects/{subject_id}/quizzes` | `cursor`, `limit` | `items` de `QuizSummary` (`id` · `kind` · `status` · `created_at` · `answered_count` · `correct_count`) · `next_cursor` | `200`, `400`, `401`, `404` |

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. o cursor do histórico é a data, com o id como desempate, no mesmo codec das outras listas | `listing.Encode(q.CreatedAt.Format(time.RFC3339Nano), q.ID, nil)`, lido por `WHERE subject_id = $1 AND (created_at, id) < ($2, $3) ORDER BY created_at DESC, id DESC`, que é o índice `quizzes (subject_id, created_at DESC, id DESC)` da migração 00007 | `LIMIT/OFFSET`: uma sessão criada enquanto o aluno rola empurra a página e faz a lista repetir uma linha e pular outra, que é o que ADR-0014 recusa. É porta por ser precedente: é a primeira lista ordenada por data deste repositório, e as próximas copiam a forma da chave |
| 2. o detalhe do histórico é a leitura que já existe, e quem esconde a reportada é a tela | nenhuma rota nova para T-12: `GET /api/quizzes/{quiz_id}` continua respondendo a sessão inteira, com `reported` em cada questão, e T-12 mostra `questions` com `answer` e sem `reported` | uma rota ou uma variante que já devolvesse só as respondidas e não reportadas: duplicaria a leitura, as contagens e a regra de RF-36 em dois lugares que precisam concordar. A escolha é forçada por `docs/api-map.md#histórico`, que é vinculante e fixa a rota do detalhe |

- Nada mais nesta mudança é difícil de reverter: a composição das duas telas, o recorte
  dos componentes novos, os endereços das rotas do front-end e onde cada arquivo mora
  saem no diff.

## Criteria

### S1: o aluno vê as sessões da disciplina (P1)

T-11 lista o que ele já fez naquela disciplina, da mais recente para a mais antiga.

**Acceptance Criteria**

1. WHEN o aluno abre T-06 de uma disciplina THEN T-06 SHALL oferecer "Histórico de sessões" no bloco "Praticar", como a frame `9:334` desenha, e ela SHALL levar a T-11.
2. WHEN T-11 abre uma disciplina com sessões THEN a tela SHALL mostrar o nome da disciplina no "<" de volta, o título "Histórico" e as sessões da mais recente para a mais antiga, composta como a frame `16:1012` desenha.
3. WHEN T-11 mostra uma sessão THEN a linha SHALL trazer a data em `DD/MM/AAAA`, o tipo (`nova` ou `refazer`), o estado (`em andamento` ou `concluída`) e a linha "N acertos de M respondidas", nas marcas que a frame `16:1012` desenha.
4. WHILE uma sessão da lista está `in_progress` T-11 SHALL mostrar nela a ação "Retomar", que leva a T-09, e SHALL mostrar nas demais a seta que abre T-12 (frame `16:1012`).
5. WHEN o aluno abre uma linha da lista THEN T-11 SHALL levá-lo a T-12 dessa sessão.
6. WHEN o aluno chega ao fim da lista e `next_cursor` não é nulo THEN T-11 SHALL pedir a página seguinte com esse cursor e acrescentá-la embaixo, sem recarregar a tela (ADR-0014).
7. WHILE a primeira página está sendo lida T-11 SHALL mostrar linhas de espera no lugar da lista, sobre a composição que a frame `16:1012` dá à lista.
8. IF a disciplina não tem nenhuma sessão THEN T-11 SHALL mostrar "Crie sua primeira sessão" e o atalho "Nova sessão", que leva a T-07.
9. IF a leitura da primeira página falha THEN T-11 SHALL mostrar "Não foi possível carregar" e "Tentar de novo", que relê a mesma página.
10. IF a disciplina é de outro aluno ou não existe THEN T-11 SHALL mostrar "Não encontrado" e "Esta disciplina não existe".
11. WHEN `GET /api/subjects/{subject_id}/quizzes` responde THEN a API SHALL trazer as sessões da disciplina da mais recente para a mais antiga, no máximo `limit` por página, com `limit` ausente valendo 50 e acima de 100 valendo 100, e `next_cursor` nulo na última página.
12. The API SHALL contar em `answered_count` de `QuizSummary` só as questões com resposta e sem reporte, e em `correct_count` só as acertadas sem reporte (RF-36).
13. WHEN duas sessões da mesma disciplina têm o mesmo `created_at` THEN a lista SHALL ordená-las pelo id decrescente e SHALL não repetir nem pular nenhuma entre uma página e a seguinte (door 1).
14. IF o `cursor` não foi emitido por esta lista THEN a API SHALL responder `400 invalid_cursor`.
15. IF o `subject_id` é de outro aluno ou não existe THEN a API SHALL responder `404 not_found` (RF-39).
16. IF a requisição chega sem sessão de login THEN a API SHALL responder `401 unauthenticated`.

**Independent test:** numa disciplina com duas sessões concluídas e uma em andamento, abrir T-11 pelo "Histórico de sessões" de T-06 e ver as três na ordem, com "Retomar" só na que está em andamento.

### S2: o aluno revê o que respondeu numa sessão (P1)

T-12 mostra, questão por questão, o que ele marcou, o gabarito e por quê.

**Acceptance Criteria**

17. WHEN T-12 abre THEN a tela SHALL mostrar "< Histórico", o título "Sessão de `DD/MM/AAAA` · `<Tipo>` · N acertos de M" e as questões por posição, composta como a frame `16:1121` desenha.
18. WHEN T-12 mostra uma questão que o aluno errou THEN a tela SHALL mostrá-la aberta, com a marca "Errou", as quatro alternativas, "Sua resposta" na escolhida, "Resposta certa" no gabarito, a explicação e a citação "`<nome do PDF>` · página N" (frame `16:1121`, RF-35).
19. WHEN T-12 mostra uma questão que o aluno acertou THEN a tela SHALL mostrá-la fechada, com a marca "Acertou", a linha "Sua resposta: `<letra>`. `<texto>`" e "Ver explicação" (frame `16:1121`).
20. WHEN o aluno aciona "Ver explicação" de um acerto THEN T-12 SHALL abrir a explicação e a citação daquela questão, sem sair da tela.
21. The T-12 SHALL deixar de fora toda questão sem resposta e toda questão reportada, com resposta gravada ou sem ela (RF-36, door 2).
22. IF a sessão não tem nenhuma questão respondida e não reportada THEN T-12 SHALL mostrar "Nenhuma questão respondida ainda" no lugar da lista.
23. WHILE a sessão está sendo lida T-12 SHALL mostrar linhas de espera no lugar da lista, sobre a composição que a frame `16:1121` dá à lista.
24. IF a leitura da sessão falha THEN T-12 SHALL mostrar "Não foi possível carregar" e "Tentar de novo", que relê a sessão.
25. IF o `quiz_id` é de outro aluno ou não existe THEN T-12 SHALL mostrar "Não encontrado" e "Esta sessão não existe".
26. WHEN o aluno chega a T-12 a partir de T-11 THEN o "<" SHALL levá-lo de volta a T-11 da disciplina da sessão.
27. WHEN a sessão de T-10 concluiu THEN T-10 SHALL oferecer "Ver respostas" habilitada, que leva a T-12 dessa sessão, mantida a composição da frame `10:980`.
28. WHEN o aluno chega a T-12 por "Ver respostas" de T-10 THEN o "<" SHALL levá-lo de volta a T-10 dessa sessão.
29. WHILE a sessão está `in_progress` T-12 SHALL mostrar as questões já respondidas e SHALL não oferecer nenhuma ação sobre elas.

**Independent test:** abrir, pelo histórico, uma sessão de 3 questões com um erro, um acerto e uma reportada, e ver duas questões - o erro aberto com a explicação e o acerto fechado.

## Out of scope

| Excluded | Why |
| --- | --- |
| "Refazer as que errei" em T-06 e a contagem de questões a refazer | item 0023, que cria a consulta e M-07 |
| Apagar a sessão concluída que ficou sem nenhuma questão depois de o PDF ser apagado | item 0021. Aqui a tela só mostra a linha com 0 respondidas, sem quebrar |
| As frames próprias dos estados de T-11 e T-12 que não foram desenhados | item 0027, que já recolhe essa dívida dos itens 0018, 0019 e 0020 |
| Buscar ou filtrar no histórico | US-19 não pede, o Figma não desenha, e a lista é a de uma disciplina só |
| Exportar ou compartilhar o histórico | fora do escopo do MVP (`docs/prd.md`) |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| de onde T-11 tira o nome da disciplina do "<" | lê `GET /api/subjects/{subject_id}`, a rota que T-06 já usa, junto com a primeira página da lista | a frame põe o nome no caminho de volta e `QuizSummary` não o traz; a rota existe e não muda de assinatura, então não é uma linha de `Surface` | n |
| a frame `9:334` não pôde ser reaberta nesta sessão | AC 1 põe a entrada no bloco "Praticar", onde o wireframe a desenha; na construção a frame é aberta e, se ela desenhar a entrada noutro lugar, vale a frame e o wireframe é corrigido na mesma mudança (`CLAUDE.md`) | o limite de chamadas do MCP do Figma no plano Starter se esgotou depois da primeira frame; o item 0017 leu `9:334` e não trouxe a entrada porque T-11 não existia | n |
| a disciplina sem nenhum PDF não mostra o bloco "Praticar" e, com ele, a entrada do histórico | fica como o wireframe desenha: sem PDF, sem bloco | apagar o último PDF apaga as questões e, com o item 0021, as sessões que ficaram vazias; e T-11 continua alcançável pelo endereço | n |
| os estados de carregando, vazio, erro e não encontrado de T-11 e T-12 não têm frame | seguem o que `78:1083` (carregando) e `80:1168` (falha ao carregar) já fixaram para os mesmos estados, sobre a composição de `16:1012` e `16:1121`, e o desenho entra na dívida do item 0027 | é a decisão que os itens 0018, 0019 e 0020 tomaram para os seus estados sem frame, com o mesmo análogo à mão | n |
| o rótulo do "<" de T-12 quando o aluno vem de T-10 | "Resultado" | o wireframe diz que o "<" volta à tela de onde o aluno veio, e a frame só desenha a origem T-11, cujo rótulo é "Histórico" | n |
| o fuso da data mostrada em T-11 e T-12 | formatada no fuso do navegador, em `pt-BR` | `created_at` é `timestamptz` e a data que o aluno reconhece é a do relógio dele | n |
| ler as frames vinculantes | `16:1012` foi lida pelo MCP do Figma e `16:1121` pelo navegador, nesta sessão | o plano Starter esgotou o limite de chamadas na segunda frame; é o caminho que os itens 0017 e 0020 já usaram pelo mesmo motivo (L-019) | y |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen `T-11` | o que a lista mostra, e em que ordem | AC 2, AC 3 |
| screen `T-11` | estado vazio | AC 8 |
| screen `T-11` | estado de carregamento | AC 7 |
| screen `T-11` | estado de erro | AC 9 |
| screen `T-11` | não encontrado | AC 10 |
| screen `T-11` | densidade e paginação | AC 6, AC 11 |
| screen `T-11` | ação destrutiva confirma | n/a - a tela só lê; não há nada para apagar nela |
| screen `T-11` | estado não autorizado | existente - o grupo `(app)` manda para o login, como as outras telas |
| screen `T-12` | o que cada questão mostra, aberta e fechada | AC 17, AC 18, AC 19, AC 20 |
| screen `T-12` | estado vazio | AC 22 |
| screen `T-12` | estado de carregamento | AC 23 |
| screen `T-12` | estado de erro | AC 24 |
| screen `T-12` | não encontrado | AC 25 |
| screen `T-12` | densidade e ordenação | AC 17, AC 21 |
| screen `T-12` | ação destrutiva confirma | n/a - a tela só lê; a sessão não é alterada daqui (AC 29) |
| screen `T-12` | estado não autorizado | existente - o grupo `(app)` manda para o login |
| screen `T-06` | a entrada nova para o histórico | AC 1 |
| screen `T-10` | a saída "Ver respostas", hoje desabilitada | AC 27 |
| API `GET /api/subjects/{subject_id}/quizzes` | forma da resposta e paginação | AC 11, AC 12 |
| API `GET /api/subjects/{subject_id}/quizzes` | forma do erro e seus códigos | AC 14, AC 15, AC 16 |
| API `GET /api/subjects/{subject_id}/quizzes` | quem pode chamar | AC 15, AC 16 - o mesmo caminho de posse das outras rotas da disciplina |
| API `GET /api/subjects/{subject_id}/quizzes` | versionamento, limite de requisições | n/a - o contrato não é versionado (ADR-0010) e não há limite por rota no MVP |

## Sources

- `docs/backlog/0022-historico.md` - a entrega e o "pronto quando"
- `docs/api-map.md#histórico` e `#recursos` - a rota nova, os campos de `QuizSummary` e a regra de que o detalhe é `GET /api/quizzes/{quiz_id}` (binding)
- `docs/user-stories.md` US-19 e `docs/requirements.md` RF-19, RF-34, RF-35, RF-36, RF-39 - o que a story cobra
- Figma `XDERoAhkZwIy6XKTCa31Tk`, página "Telas": `16:1012` (T-11) e `16:1121` (T-12) - a composição das duas telas (binding, lidas nesta sessão); `9:334` (T-06, a entrada do histórico) e `10:980` (T-10, "Ver respostas") - (binding, lidas nos itens 0017 e 0018)
- `docs/wireframes.md` T-11 e T-12 - os estados de cada tela e o caminho de volta
- `docs/data-model.md#índices-das-listas` e ADR-0014 - o índice da lista e o cursor opaco
