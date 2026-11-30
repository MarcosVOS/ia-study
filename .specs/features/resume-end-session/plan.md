# 0019 Retomar e encerrar sessão

## Problem

A sessão em andamento é um beco. O item 0018 deu ao aluno a tela de responder, mas só se
chega nela pelo endereço ou pelo fim da preparação: o bloco da sessão em T-06 desenha os
três avisos da preparação e nunca a sessão que existe, e M-04 abre com "Retomar sessão" e
"Encerrar e criar outra" desenhadas e desabilitadas. O menu "⋯" de T-09 repete a mesma
desabilitação em "Encerrar sessão".

Quem paga é o aluno que parou no meio. Ele volta à disciplina, lê "sessão em andamento" e
não tem como voltar às questões nem como desistir delas; e enquanto não desistir, a
invariante 8 recusa toda sessão nova na disciplina (`409 quiz_in_progress`). Uma sessão
abandonada numa disciplina a tranca, e as questões sem resposta ficam presas nela:
`UnseenQuestions` exclui as questões que uma sessão em andamento segura, então elas também
não voltam a ser inéditas.

O backlog não traz número de uso: o produto não está em produção.

Quando isto subir, o aluno retoma a sessão de onde parou por T-06 ou por M-04, ou a
encerra por M-05 - e as questões que ele não respondeu voltam a ser inéditas, a disciplina
destranca, e as respostas que ele deu ficam no histórico.

## Flow

Reusa o que os itens 0017 e 0018 deixaram: a transação do `UnitOfWork` e a trava da linha
de `quizzes` que a resposta já toma, a contagem de `QuizInProgress` que T-06 e M-04 já
leem, o `SessionCard` do design system com a variante `Status=In progress` já desenhada, o
`<dialog>` das outras confirmações, e T-09, que o item 0018 já abre na primeira questão
sem resposta. Retomar não é código novo: é um link para uma tela que já sabe onde abrir.

```mermaid
flowchart TD
    ENC["Encerrar sessão (T-06, T-09 ou M-04)"] --> M05["M-05 (new, no door - placement per conventions)"]
    M05 -->|"PATCH status: completed"| HTTP["adapters/in/http quizzes (exists)"]
    HTTP --> SVC["app/quiz Service (exists)"]
    SVC --> TX["UnitOfWork (exists): trava a linha de quizzes e lê as respostas"]
    TX --> HASANS{"a sessão tem alguma resposta?"}
    HASANS -->|"não: apaga a sessão (door 2)"| OUT["204"]
    HASANS -->|"sim: apaga as quiz_questions sem resposta (door 2) e grava completed"| OUT
    OUT --> BACK["T-06 (exists) com 'Sessão encerrada', ou T-07 quando veio de M-04"]

    RET["Retomar (T-06 ou M-04)"] --> T09["T-09 (exists, item 0018), na primeira questão sem resposta"]
```

## Impact

| Front | What changes |
| --- | --- |
| domain | existing term: `Quiz.status` chegava a `completed` só respondendo a última questão (RF-30); agora o aluno alcança `completed` desistindo, com questões sem resposta. Quem ramifica nele hoje: o índice parcial `quizzes_subject_id_in_progress_key`, `UnseenQuestions`, `QuizInProgress` (T-06 e M-04) e a recusa `quiz_not_in_progress` de responder |
| domain | existing term: "questão inédita" voltava a sê-lo só quando a sessão era apagada; agora também quando o encerramento tira dela a linha de `quiz_questions`. Quem lê: `UnseenQuestions`, na preparação do item 0017 |
| domain | existing term: uma sessão `completed` tinha sempre todas as suas questões respondidas; passa a poder ter menos questões do que `requested_count` pediu. Quem lê: T-10 (resultado), e T-11 e T-12 nos itens 0022 e 0023 |
| stored data | nada a migrar: nenhuma tabela e nenhuma coluna mudam. O que roda contra dado existente é a remoção de linhas - as `quiz_questions` sem resposta da sessão encerrada, e a própria sessão quando não tem nenhuma resposta -, e só na sessão que o aluno encerrar |

## Relations

`None - no stored-data shape change`

O encerramento apaga linhas de `quiz_questions` e, no caso sem resposta, de `quizzes`, mas
não muda entidade, cardinalidade nem restrição: as duas remoções são a door 2.

## Surface

Only routes this adds or whose signature changes.

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `PATCH /api/quizzes/{quiz_id}` | `status` (enum de um valor: `completed`) | — (sem corpo) | `204`, `400`, `401`, `404`, `409`, `422` |

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. encerrar é um `PATCH` de `status`, com um enum de um valor só | `QuizUpdate` com `status: string`, `enum: [completed]`, `required: [status]`, e resposta `204` sem corpo | `POST /api/quizzes/{quiz_id}/end`: fecha a porta para qualquer outro estado que a sessão venha a ter, porque um verbo novo por transição multiplica rotas que o `status` já nomeia |
| 2. encerrar apaga as questões sem resposta, e a sessão inteira quando não há nenhuma | `DELETE FROM quiz_questions WHERE quiz_id = $1 AND NOT EXISTS (SELECT 1 FROM answers a WHERE a.quiz_question_id = quiz_questions.id)`, e `DELETE FROM quizzes WHERE id = $1` quando a sessão não tem resposta | manter as linhas e filtrar na leitura: a questão só volta a ser inédita se ninguém a segurar, então todo leitor de agora e de depois (`UnseenQuestions`, T-11, T-12, o item 0023) teria de repetir o mesmo filtro, e a sessão no histórico descreveria questões que o aluno nunca viu. É remoção de dado e não se desfaz, que é o que a torna uma porta |

- Nada mais nesta mudança é difícil de reverter: a composição das telas, os componentes
  novos e onde cada arquivo mora saem no diff.

## Criteria

### S1: a sessão encerra (P1)

O aluno desiste da sessão: ela passa a concluída, as respostas ficam, as questões sem
resposta voltam a ser inéditas e a disciplina destranca.

**Acceptance Criteria**

1. WHEN o aluno chama `PATCH /api/quizzes/{quiz_id}` com `{ "status": "completed" }` numa sessão sua em andamento que tem pelo menos uma resposta THEN a API SHALL responder `204` e deixar a sessão com `status` `completed` e `completed_at` preenchido.
2. WHEN uma sessão com pelo menos uma resposta é encerrada THEN a API SHALL apagar dela as questões sem resposta, e SHALL manter as respondidas com a resposta de cada uma.
3. WHEN uma sessão sem nenhuma resposta é encerrada THEN a API SHALL apagar a sessão e responder `204`.
4. The API SHALL encerrar a sessão numa única transação, com a linha de `quizzes` travada antes de qualquer leitura, que é a mesma trava da invariante 16 que a resposta toma.
5. WHEN uma sessão é encerrada THEN as questões que ficaram sem resposta SHALL voltar a ser inéditas, e uma preparação seguinte da disciplina SHALL poder escolhê-las de novo.
6. WHEN uma sessão é encerrada THEN a disciplina SHALL aceitar uma sessão nova, sem `409 quiz_in_progress`.
7. IF a sessão não está em andamento THEN a API SHALL responder `409 quiz_not_in_progress`.
8. IF o `quiz_id` é de outro aluno ou não existe THEN a API SHALL responder `404 not_found`.
9. IF o corpo não traz `status`, ou traz um valor fora do enum `completed` THEN a API SHALL responder `422 validation_failed` com `field: status`.
10. IF o `quiz_id` não é um uuid, ou o corpo não é JSON THEN a API SHALL responder `400 malformed_request`.

**Independent test:** encerrar pela rota uma sessão de 10 questões com 4 respostas e ler o banco: a sessão `completed`, 4 `quiz_questions` de pé, e as 6 questões de volta em `UnseenQuestions`.

### S2: encerrar por T-09 (P1)

O aluno está respondendo, desiste, e sai pela porta que o menu "⋯" oferece.

**Acceptance Criteria**

11. WHEN o aluno abre o menu "⋯" de T-09 THEN a tela SHALL oferecer "Encerrar sessão" habilitada, na composição que a frame `10:709` desenha.
12. WHEN o aluno escolhe "Encerrar sessão" THEN M-05 SHALL abrir composta como a frame `16:890` desenha: o título "Encerrar a sessão?", a frase com quantas questões foram respondidas e quantas voltam a ser inéditas, a linha "Para parar e continuar depois, não precisa encerrar: só saia da tela." e as ações numa linha, "Cancelar" secundário e "Encerrar sessão" primário.
13. WHILE a sessão não tem nenhuma resposta M-05 SHALL dizer que a sessão vai ser apagada, no lugar da frase sobre o histórico.
14. WHEN o aluno confirma em M-05 aberta por T-09 THEN a tela SHALL chamar a rota e, com `204`, levar a T-06 da disciplina da sessão com o aviso "Sessão encerrada".
15. WHILE a chamada de encerramento está em curso M-05 SHALL manter "Encerrar sessão" desabilitado, com a forma que M-02 dá ao mesmo estado (item 0027).
16. IF o encerramento falha THEN M-05 SHALL mostrar "não foi possível encerrar" e SHALL oferecer "Tentar de novo" no lugar de "Encerrar sessão", sem fechar, com a forma que M-02 dá ao mesmo estado (`docs/wireframes.md` M-05; item 0027).
17. WHEN o aluno escolhe "Cancelar" ou aperta Esc THEN M-05 SHALL fechar sem chamar a rota, e "Cancelar" SHALL ter o foco inicial.

**Independent test:** abrir T-09 de uma sessão com 4 de 10 respondidas, encerrar pelo menu e cair em T-06 com o aviso e sem o bloco da sessão.

### S3: retomar e encerrar por T-06 (P1)

O aluno volta à disciplina e vê a sessão que deixou pela metade, com as duas saídas.

**Acceptance Criteria**

18. WHILE a disciplina tem uma sessão em andamento T-06 SHALL mostrar o bloco da sessão na variante `Status=In progress` do set `SessionCard`, composto como a frame `9:334` desenha na instância `9:388`: o título "Sessão em andamento · `tipo`", a linha "`respondidas` de `questões` respondidas, faltam `faltam`", a barra de progresso abaixo dela e, à direita, "Encerrar sessão" como ação fantasma e "Retomar" como primária.
19. The screen T-06 SHALL desenhar a barra do bloco em `answered_count` sobre `question_count`, na mesma proporção da linha de contagem ao lado. A frame não decide o preenchimento - o que ela desenha é o default do componente -, e quem fixa a regra é a linha de contagem que ela desenha junto.
20. WHEN o aluno escolhe "Retomar" THEN T-06 SHALL levar a T-09, que abre na primeira questão sem resposta.
21. WHEN o aluno escolhe "Encerrar sessão" no bloco THEN M-05 SHALL abrir, e o encerramento confirmado SHALL deixar o aluno em T-06, sem o bloco da sessão, com o aviso "Sessão encerrada".
22. WHILE a disciplina não tem sessão em andamento T-06 SHALL não mostrar o bloco da sessão em andamento.

**Independent test:** abrir T-06 de uma disciplina com sessão de 4 de 10 respondidas e ler o bloco, retomar, voltar e encerrar.

### S4: retomar e encerrar por M-04 (P2)

O aluno pediu uma sessão nova com uma em andamento: as duas saídas de M-04 passam a levar
a algum lugar.

**Acceptance Criteria**

23. WHEN o aluno escolhe "Nova sessão" com uma sessão em andamento THEN M-04 SHALL abrir com "Retomar sessão" e "Encerrar e criar outra" habilitadas, na composição que a frame `16:908` desenha.
24. WHEN o aluno escolhe "Retomar sessão" em M-04 THEN a tela SHALL levar a T-09, na primeira questão sem resposta.
25. WHEN o aluno escolhe "Encerrar e criar outra" THEN M-05 SHALL abrir no lugar de M-04 e, confirmado o encerramento, o aluno SHALL seguir para T-07 sem passar de novo por T-06.

**Independent test:** com uma sessão em andamento, abrir "Nova sessão", encerrar por M-04 e cair em T-07.

## Out of scope

| Excluded | Why |
| --- | --- |
| M-07 "Refazer as que errei" e a contagem do botão | item 0023; aqui ele segue desabilitado, e M-04 aberta por ele é do item que o criar |
| T-11 Histórico e T-12 Detalhe da sessão | itens 0022 e 0019 não se cruzam: a sessão encerrada entra no histórico quando o histórico existir |
| M-06 Reportar questão | item 0020; a entrada do menu "⋯" segue desabilitada |
| Apagar PDF com sessão em andamento | item 0021, que tem as transições próprias da sessão quando o PDF some |
| Encerrar a sessão sozinha, por inatividade ou por prazo | não é requisito: RF-32 é uma ação do aluno, e nada no MVP expira uma sessão |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| os estados "encerrando" e "falha ao encerrar" de M-05 não têm frame | construídos sobre o estado análogo de M-02, que já está desenhado e implementado, com o desenho registrado como dívida no item 0027 | é a mesma decisão que o usuário confirmou no item 0018 para os seis estados de T-09 e T-10, e M-02 fixa a composição enquanto a dívida não é paga | n |
| T-06 com aviso de preparação (`failed` ou `exhausted`) e sessão em andamento ao mesmo tempo | as duas aparecem, o aviso acima do bloco da sessão | nenhuma ocupa o lugar da outra (a invariante 8 só proíbe duas em andamento), cada uma é um card próprio, e a combinação só fica alcançável quando o item 0023 criar sessões `retry` | n |
| o texto do aviso depois de encerrar | "Sessão encerrada", pelo mesmo `notice` de "Disciplina renomeada" | é o que `docs/wireframes.md` M-05 escreve, e o componente de aviso já existe | n |
| o nome do esquema do corpo do `PATCH` | `QuizUpdate` | acompanha `SubjectUpdate`, do `PATCH` que já existe no contrato | n |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen `T-06` | estado vazio | AC 22 - sem sessão em andamento o bloco não aparece |
| screen `T-06` | estado de carregamento | existente - as linhas de espera do bloco e da lista, que o item 0017 já desenhou |
| screen `T-06` | estado de erro | AC 21 - a falha do encerramento fica em M-05, que é onde o aluno a pode repetir |
| screen `T-06` | estado não autorizado | existente - o grupo `(app)` manda para o login |
| screen `T-06` | densidade e ordenação | AC 18 - um bloco por sessão, acima de "Praticar", como a frame desenha |
| screen `T-06` | ação destrutiva confirma | AC 21 - "Encerrar sessão" abre M-05 antes de qualquer chamada |
| screen `T-09` | ação destrutiva confirma | AC 12 - a entrada do menu abre M-05 |
| screen `T-09` | carregamento, vazio, erro e não autorizado | existentes - são do item 0018, e nada aqui os toca |
| modal `M-05` | estado de carregamento | AC 15 |
| modal `M-05` | estado de erro | AC 16 |
| modal `M-05` | estado vazio | AC 13 - a sessão sem nenhuma resposta é o caso que muda o texto |
| modal `M-05` | foco inicial e saída sem agir | AC 17 |
| modal `M-04` | sucesso, com as duas saídas | AC 23, AC 24, AC 25 |
| API `PATCH /api/quizzes/{quiz_id}` | forma da resposta | AC 1 - `204` sem corpo |
| API `PATCH /api/quizzes/{quiz_id}` | forma do erro e seus códigos | AC 7, AC 8, AC 9, AC 10 |
| API `PATCH /api/quizzes/{quiz_id}` | quem pode chamar | AC 8 - o dono, pelo caminho de posse que as outras rotas usam |
| API `PATCH /api/quizzes/{quiz_id}` | versionamento, limite de requisições | n/a - o contrato não é versionado (ADR-0010) e não há limite por rota no MVP |

## Sources

- `docs/backlog/0019-retomar-e-encerrar-sessao.md` - a entrega e o "pronto quando"
- `docs/api-map.md#sessão-de-questões` - a rota, o corpo e os códigos (binding)
- `docs/domain-model.md#conceitos-derivados` e `#exclusões` - o que o encerramento tira da sessão, e por que a questão volta a ser inédita (binding)
- Figma `XDERoAhkZwIy6XKTCa31Tk`: `9:334` com a instância `9:388` (T-06 com a sessão em andamento) e `10:709` (T-09) na página "Telas", `16:890` (M-05) e `16:908` (M-04) na página "Modais" - a composição de cada estado (binding, abertas nesta sessão pelo navegador, porque o MCP do Figma esgotou as chamadas do plano Starter)
- `docs/wireframes.md` T-06, T-09, M-04 e M-05 - o que cada tela faz e quais estados ela tem
