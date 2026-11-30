# 0020 Reportar questão

## Problem

A questão com gabarito errado fica na sessão. O item 0018 desenhou a saída e a entregou
desabilitada: "Questão com problema", no menu "⋯" da T-09, não abre nada, e o campo
`reported` do contrato é declarado sempre falso. Quem encontra uma questão fora do
material responde o que der, erra por culpa da geração, e esse erro vira uma linha do
histórico e do "refazer as que errei" - o produto cobra do aluno um defeito que é dele
mesmo.

O que isso custa é maior que a questão: o PRD diz que o risco principal é a qualidade das
questões, e mede esse risco por um número só, a proporção de questões reportadas nas
primeiras sessões, acima de 20% o problema está na geração. Esse número não existe. Não há
tabela que registre um reporte, não há métrica, não há consulta. O piloto começa depois
deste item, e sem ele começa cego.

O backlog não traz número de uso: o produto não está em produção.

Quando isto subir, o aluno reporta a questão com um motivo, ela some da sessão e das
contas na hora, e a proporção de reportadas pode ser lida do banco e do painel.

## Flow

Reusa o que o item 0018 deixou: a trava de `quizzes` e a transação do `UnitOfWork` de
responder, a ordem das recusas do `Answer`, a leitura `Quiz` que T-09 e T-10 abrem, o
`<dialog>` nativo que M-01, M-03 e M-08 usam para confirmar, e a região viva do `notice`.
Nenhuma leitura nova de tela: T-09 e T-10 já tratam `reported`, que até agora só chegava
falso.

```mermaid
flowchart TD
    REP["Reportar e pular"] --> POST["adapters/in/http (exists)"]
    POST --> SRV["app/quiz Service (exists)"]
    SRV --> TX["UnitOfWork (exists): trava quizzes, confere o estado, grava reports (door 1)"]
    TX --> DONE{"sobra questão sem resposta e sem reporte?"}
    DONE -->|"não: quizzes.status vira completed"| OUT["out: 201 { quiz_status }"]
    DONE -->|"sim: a sessão segue in_progress"| OUT
    OUT --> T09["T-09 (exists): aviso, questão marcada reportada, próxima"]
    OUT --> T10["T-10 (exists), quando a sessão concluiu"]
    POST --> MET["telemetry (exists): métrica de reportes por motivo (ADR-0015)"]

    READS["as leituras que excluem a reportada (exists)"] --> UNSEEN["UnseenQuestions: questão inédita"]
    READS --> COUNTS["adapters/out/postgres (exists): answered_count, correct_count, remaining_count"]
    READS --> ORDER["adapters/out/postgres (exists): a ordem e o fim da sessão"]
```

## Impact

| Front | What changes |
| --- | --- |
| domain | new term: `Report` - o registro de que uma questão tem problema, com o motivo, que não se desfaz; vive em `internal/domain/quiz` |
| domain | existing term: `reported` do `QuizQuestion` era sempre falso e o contrato dizia isso; passa a ser verdadeiro. Quem ramifica nele hoje: T-09 (a lista `shown` e o contador), T-10 (respondidas, acertos e a linha de reportadas) e `toQuiz` no `correct_count` |
| domain | existing term: `answered_count` contava toda questão com resposta; passa a contar só as de questão sem reporte, porque a resposta a uma reportada sai do histórico (RF-36, `docs/glossary.md` "Histórico"). Quem lê: o bloco da sessão em T-06, M-04 e, no item 0022, T-11 |
| domain | existing term: "questão inédita" já excluía as reportadas na definição (`docs/domain-model.md`), e a consulta não excluía porque a tabela não existia; passa a excluir (invariante 18) |
| stored data | `reports` é tabela nova e nasce vazia - nada para migrar. `docs/data-model.md` já traz a tabela, o ERD e a invariante 17, escritos no item 0004; nenhuma linha de documentação muda |
| stored data | `remaining_count` deixa de ser `question_count - answered_count` no serviço e passa a ser contado na consulta, porque uma questão reportada não é nem respondida nem a responder |

## Relations

```mermaid
erDiagram
    questions ||--o| reports : "reporte"
```

One-way constraints: `question_id` único em `reports` (door 1), e o reporte pertence à
questão, não à questão da sessão (door 2). No columns and no types here -
`docs/data-model.md#reports` já os fixa.

## Surface

Only routes this adds or whose signature changes.

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `POST /api/quiz_questions/{quiz_question_id}/report` | `reason` | `quiz_status` | `201`, `400`, `401`, `404`, `409`, `422` |

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. um reporte por questão | `question_id uuid NOT NULL UNIQUE` em `reports` | conferir no serviço antes de gravar: dois reportes simultâneos passam as duas conferências e gravam dois, e a invariante 17 é do banco |
| 2. o reporte é da questão, não da questão da sessão | `question_id uuid NOT NULL REFERENCES questions (id) ON DELETE CASCADE` | chavear por `quiz_question_id`: a mesma questão voltaria como inédita noutra sessão, porque a linha da sessão é outra, e a invariante 18 diz que uma reportada nunca mais aparece |
| 3. o motivo é fechado no banco | `CONSTRAINT reports_reason CHECK (reason IN ('wrong_answer_key', 'out_of_material', 'confusing'))` | guardar texto livre: o sinal precoce do PRD é lido por motivo, e um motivo escrito à mão não agrupa |
| 4. a resposta de uma questão reportada continua gravada | `answers` não é tocada ao reportar; quem conta exclui pela junção com `reports` | apagar a resposta ao reportar: RF-36 pede que ela não conte, não que suma, e apagá-la tira do piloto justamente o par "errou e reportou", que é o sinal de gabarito errado |

## Criteria

### S1: o aluno reporta a questão pela M-06 (P1)

O aluno abre o menu da T-09, escolhe o motivo e a questão sai da frente.

**Acceptance Criteria**

1. WHEN o aluno abre o menu "⋯" de T-09, com a questão respondida ou sem resposta, THEN T-09 SHALL oferecer "Questão com problema" habilitada, que abre M-06.
2. WHEN M-06 abre THEN o modal SHALL mostrar o título "Questão com problema", os motivos "Gabarito errado", "Fora do material" e "Confusa" nessa ordem, a frase "A questão sai da sessão e do histórico e não volta a aparecer. O reporte não pode ser desfeito." e as ações "Cancelar" e "Reportar e pular" nessa ordem, composto como a frame `16:955` desenha.
3. WHILE nenhum motivo está escolhido M-06 SHALL manter "Reportar e pular" desabilitado.
4. WHEN o aluno confirma com um motivo escolhido THEN `POST /api/quiz_questions/{quiz_question_id}/report` SHALL responder `201` com `quiz_status`, e o reporte SHALL ficar gravado com o motivo escolhido.
5. WHILE o reporte está sendo gravado M-06 SHALL manter "Reportar e pular" desabilitado.
6. IF a gravação do reporte falha THEN M-06 SHALL mostrar "não foi possível reportar" e "Tentar de novo", e SHALL manter o motivo escolhido.
7. WHEN o reporte é gravado THEN T-09 SHALL fechar M-06, mostrar o aviso "Questão reportada" e abrir a primeira questão sem resposta que restou, sem reler a sessão.
8. WHEN o reporte deixa a sessão sem nenhuma questão para responder THEN T-09 SHALL levar o aluno a T-10.
9. WHEN o aluno cancela M-06 THEN nada SHALL ser gravado e T-09 SHALL continuar na mesma questão, com a alternativa escolhida mantida.
10. IF `reason` não é `wrong_answer_key`, `out_of_material` nem `confusing` THEN a API SHALL responder `422` com `invalid_format` no campo `reason` em `errors`.
11. IF a questão já tem reporte THEN a API SHALL responder `409 report_exists`.
12. IF a sessão da questão não está `in_progress` THEN a API SHALL responder `409 quiz_not_in_progress`.
13. IF o `quiz_question_id` é de outro aluno ou não existe THEN a API SHALL responder `404 not_found`.
14. WHEN o reporte é gravado THEN a transação SHALL ter travado a sessão antes de conferir o estado e de gravar (invariante 16).
15. WHEN dois reportes da mesma questão chegam ao mesmo tempo THEN a API SHALL deixar um só reporte gravado e SHALL responder `409 report_exists` ao outro.

**Independent test:** abrir T-09 de uma sessão de 3 questões, reportar a primeira pelo motivo "Gabarito errado" e ver a segunda na tela, com o aviso.

### S2: a reportada sai da sessão, das contas e das próximas sessões (P1)

A questão reportada deixa de existir para o aluno: não aparece, não conta e não volta.

**Acceptance Criteria**

16. WHEN `GET /api/quizzes/{quiz_id}` responde uma sessão com questão reportada THEN a API SHALL trazer `reported` verdadeiro nessa questão.
17. The API SHALL deixar a questão reportada fora de `answered_count` e de `correct_count` do `Quiz`, tenha ela resposta gravada ou não (RF-36).
18. WHEN o reporte deixa a sessão sem nenhuma questão sem resposta e sem reporte THEN a sessão SHALL passar a `completed` na mesma transação (RF-30).
19. IF a questão de uma resposta tem reporte THEN `POST /api/quiz_questions/{quiz_question_id}/answer` SHALL responder `409 question_out_of_order`, porque a primeira questão sem resposta nunca é uma reportada (RF-26).
20. The API SHALL contar em `Subject.quiz_in_progress.remaining_count` só as questões sem resposta e sem reporte, e em `answered_count` só as respostas de questões sem reporte.
21. The preparação de uma sessão SHALL deixar fora das questões inéditas toda questão com reporte (invariante 18).
22. WHEN T-10 abre uma sessão com questão reportada THEN a tela SHALL mostrar quantas foram reportadas na linha de acertos, erros e reportadas, e SHALL deixá-las fora dos acertos e do total, composta como a frame `10:980` desenha.
23. IF a sessão concluiu sem nenhuma questão respondida THEN T-10 SHALL dizer "Nenhuma questão respondida" no lugar do placar, sobre a composição que a frame `10:980` dá ao resultado.
24. WHEN o PDF que gerou a questão é apagado THEN o reporte dela SHALL ser apagado junto (RF-17).
25. WHEN a conta do aluno é excluída THEN os reportes das questões dele SHALL ser apagados junto (RF-13).

**Independent test:** reportar a questão errada de uma sessão de 2 e ver, no resultado, 1 respondida, 1 reportada e o acerto fora da conta.

### S3: o sinal precoce fica medido (P2)

A proporção de questões reportadas sai do banco e do painel.

**Acceptance Criteria**

26. WHEN um reporte é gravado THEN a API SHALL somar 1 na métrica de reportes com o motivo no atributo `reason` (ADR-0015).
27. The repositório SHALL guardar a consulta do sinal precoce, que responde quantas questões as primeiras 10 sessões apresentaram, quantas delas têm reporte e a proporção entre as duas.
28. WHEN a consulta do sinal precoce roda contra o banco do DEV THEN ela SHALL responder uma linha, também com o banco sem nenhuma sessão.

**Independent test:** gravar dois reportes no DEV e ler a proporção que a consulta responde.

## Out of scope

| Excluded | Why |
| --- | --- |
| O painel do Grafana com a métrica de reportes | ADR-0015 deixa os painéis para quando existir produção; este item entrega a métrica e a consulta, que é o que a revisão do piloto lê |
| A sessão em andamento ajustada ao apagar um PDF | item 0021. Aqui o reporte só segue a cascata da questão |
| T-12, que esconde as reportadas no detalhe da sessão | item 0022, que cria a tela |
| "Refazer as que errei" sem as reportadas | item 0023, que cria a consulta das questões a refazer |
| Desfazer um reporte | RF-33 diz que não se desfaz |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| os estados de carregando e de falha de M-06 não têm frame | seguem a forma que M-03 já dá aos mesmos estados, com o aviso vermelho e "Tentar de novo" no lugar da ação | é o modal de confirmação que este produto já tem, e o wireframe de M-06 descreve os dois estados com as mesmas palavras | n |
| "Nenhuma questão respondida" não está nos wireframes nem no Figma | a frase entra na tabela de estados de T-10 em `docs/wireframes.md` nesta mesma mudança, sobre a composição da frame `10:980`, e a frame própria fica na dívida do item 0027 | reportar todas as questões é alcançável a partir deste item, e sem a frase a tela diria "Você acertou todas" para quem não respondeu nada | n |
| o recorte da consulta do sinal precoce | as 10 primeiras sessões por `created_at` de todo o banco, sem filtrar aluno | é o recorte que o PRD revisa ("depois das primeiras 10 sessões") e o piloto tem um aluno só | n |
| ler as frames do Figma pelo MCP | as frames são abertas pelo navegador, porque o MCP do Figma esgotou o limite de chamadas do plano Starter nesta sessão | é o caminho que o item 0017 já usou pelo mesmo motivo; o que o plano cita de `16:955` foi lido na frame aberta | y |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| modal `M-06` | o que diz e o que oferece | AC 2 |
| modal `M-06` | estado de carregamento | AC 5 |
| modal `M-06` | estado de erro | AC 3, AC 6 |
| modal `M-06` | estado vazio | n/a - o modal é três opções fixas, que não dependem de leitura nenhuma |
| modal `M-06` | ação destrutiva confirma | AC 2 - o modal é a confirmação de RF-40, e a frase diz que não se desfaz |
| modal `M-06` | estado não autorizado | existente - o grupo `(app)` manda para o login, como as outras telas |
| screen `T-09` | o que muda depois do reporte | AC 7, AC 8, AC 9 |
| screen `T-09` | densidade e ordenação | existente - "Questão N de M" já conta entre as não reportadas (item 0018) |
| screen `T-10` | densidade e ordenação | AC 22 |
| screen `T-10` | estado vazio | AC 23 |
| screen `T-10` | estados de carregamento e de erro | existente - são os do item 0018, que o reporte não muda |
| API `POST /api/quiz_questions/{id}/report` | forma da resposta | AC 4 |
| API `POST /api/quiz_questions/{id}/report` | forma do erro e seus códigos | AC 10, AC 11, AC 12, AC 13 |
| API `POST /api/quiz_questions/{id}/report` | quem pode chamar | AC 13 - o dono, pelo caminho de posse que as outras rotas já usam |
| API `POST /api/quiz_questions/{id}/report` | versionamento, limite de requisições | n/a - o contrato não é versionado (ADR-0010) e não há limite por rota no MVP |
| consulta do sinal precoce | formato da saída e o que faz quando não há sessão | AC 27, AC 28 |

## Sources

- `docs/backlog/0020-reportar-questao.md` - a entrega e o "pronto quando"
- `docs/api-map.md#sessão-de-questões` e `#recursos` - a rota, os códigos e o `reported` de `QuizQuestion` (binding)
- `docs/data-model.md#reports` - as colunas, a unicidade e a invariante 17 (binding)
- Figma `XDERoAhkZwIy6XKTCa31Tk`, página "Modais": `16:955` - a composição de M-06 (binding, aberta nesta sessão pelo navegador)
- Figma `XDERoAhkZwIy6XKTCa31Tk`, página "Telas": `10:709`, `10:791`, `10:896` (o menu "⋯" de T-09) e `10:980` (a linha de reportadas de T-10) - (binding)
- `docs/domain-model.md#reporte` e `docs/requirements.md` RF-33, RF-36 - o que um reporte muda no histórico e na sessão
- ADR-0015 - a métrica de reportes por motivo e a consulta do sinal precoce
