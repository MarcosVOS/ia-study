# 0018 Responder questão e ver explicação

## Problem

A sessão nasce e morre sem ninguém responder nada. O item 0017 gera as questões e cria a
sessão; a partir daí o aluno encara uma disciplina que diz "sessão em andamento" e não tem
tela para responder. As questões existem no banco, custaram uma chamada de IA cada, e são
inalcançáveis: `quiz_questions` nunca sai da API, e `Subject.quiz_in_progress.answered_count`
responde zero porque nada pode ser respondido.

Quem paga é o aluno que pediu a sessão: ele viu "Preparando 10 questões", esperou, e o que
recebeu foi um bloco na tela da disciplina sem nenhuma saída que leve às questões. O produto
inteiro existe para esse momento - o PRD mede sucesso por questão respondida - e ele é o único
que ainda não acontece.

O backlog não traz número de uso: o produto não está em produção.

Quando isto subir, o aluno responde as questões uma por vez, na ordem, descobre na hora se
acertou, lê a explicação com a página do PDF quando erra, e vê o resultado da sessão ao
terminar.

## Flow

Reusa o que o item 0017 deixou: as tabelas `quiz_questions`, `questions` e `options`, a
transação do `UnitOfWork`, a trava de `quizzes` que o worker já usa, e o `AppHeader` e os
botões do design system. Nada de IA aqui (RF-28): a correção é a comparação com o gabarito.

```mermaid
flowchart TD
    OPEN[abrir a sessão] --> GET["adapters/in/http (exists)"]
    GET --> QZ["app/quiz Service (exists)"]
    QZ --> PG["adapters/out/postgres quizzes (exists)"]
    PG -->|"200 Quiz, por posição, sem gabarito nas não respondidas"| T09["T-09 (new, no door - placement per conventions)"]

    CONF[Confirmar] --> POST["adapters/in/http (exists)"]
    POST --> ANS["app/quiz Service (exists)"]
    ANS --> TX["UnitOfWork (exists): trava quizzes, confere a ordem, grava answers (door 1)"]
    TX --> DONE{"sobra questão sem resposta?"}
    DONE -->|"não: quizzes.status vira completed"| T09
    DONE -->|"sim: a sessão segue in_progress"| T09
    T09 -->|"201 AnswerResult com quiz_status, na última questão"| T10["T-10 (new, no door - placement per conventions)"]
```

## Impact

| Front | What changes |
| --- | --- |
| domain | new term: `Answer` - a resposta de uma questão da sessão, com o acerto calculado na gravação; vive em `internal/domain/quiz` |
| domain | existing term: `Quiz.status` saía de `in_progress` só por apagar a sessão; agora `completed` é um estado que o aluno alcança respondendo (RF-30). Quem ramifica nele hoje: `FindSubjectQuizInProgress` (T-06, M-04) e o índice único de sessão em andamento por disciplina |
| domain | existing term: `remaining_count` significava "questões da sessão" porque nada era respondido; passa a significar "sem resposta e sem reporte". Quem lê: T-06, M-04 e M-05 |
| stored data | `answers` é tabela nova e nasce vazia - nada para migrar. `FindSubjectQuizInProgress` passa a contar respostas, e responde 0 enquanto não houver nenhuma, que é o que ela responde hoje |

## Relations

```mermaid
erDiagram
    quiz_questions ||--o| answers : "resposta"
    options ||--o{ answers : "alternativa escolhida"
    questions ||--o{ answers : "questão respondida"
```

One-way constraints: `quiz_question_id` único em `answers` (door 1), chave composta
`(quiz_question_id, question_id)` para `quiz_questions (id, question_id)` e
`(question_id, option_id)` para `options (question_id, id)` (door 2). No columns and no types
here - `docs/data-model.md#answers` já os fixa.

## Surface

Only routes this adds or whose signature changes.

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `GET /api/quizzes/{quiz_id}` | — | `Quiz`: `QuizSummary` · `subject` · `requested_count` · `questions` por posição | `200`, `401`, `404` |
| `POST /api/quiz_questions/{quiz_question_id}/answer` | `option_id` | `AnswerResult`: `Answer` · `quiz_status` | `201`, `401`, `404`, `409`, `422` |

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. uma resposta por questão da sessão | `UNIQUE (quiz_question_id)` em `answers` | conferir no serviço antes de gravar: duas confirmações simultâneas passam as duas conferências e gravam duas respostas, e RF-27 diz que a resposta não muda |
| 2. a alternativa é da questão respondida | `FOREIGN KEY (question_id, option_id) REFERENCES options (question_id, id)` e `FOREIGN KEY (quiz_question_id, question_id) REFERENCES quiz_questions (id, question_id)` | FK simples em `option_id` com conferência no código: aceita a alternativa de outra questão quando a conferência erra, e a invariante 15 é do banco |
| 3. o acerto é gravado, não derivado | coluna `is_correct boolean NOT NULL`, escrita de `options.is_answer_key` na gravação | derivar na leitura com um join em `options`: o gabarito corrigido depois mudaria o passado do aluno, e RF-28 fixa o acerto no momento da resposta |
| 4. o gabarito não sai antes da resposta | `Quiz.questions[].options[]` declara `id`, `label` e `text` e **não** `is_answer_key`; `explanation` e `citation` só em questão com `answer` | devolver tudo e esconder no front-end: quem lê a resposta da API descobre o gabarito, e o contrato é lido por quem quiser |
| 5. a explicação não acompanha o acerto | `AnswerResult` com `explanation` e `citation` ausentes quando `is_correct` é verdadeiro, e presentes em toda questão respondida do `Quiz` | mandar sempre e deixar a tela decidir: RF-29 é sobre o que o aluno recebe, e T-12 (item 0022) precisa delas no acerto - os dois lugares pedem respostas diferentes |

## Criteria

### S1: a sessão abre na questão certa (P1)

O aluno chega em T-09 e vê a questão que falta responder, com o enunciado e as alternativas.

**Acceptance Criteria**

1. WHEN o aluno abre `GET /api/quizzes/{quiz_id}` de uma sessão sua THEN a API SHALL responder `200 Quiz` com as questões em ordem de `position`, até 20, sem paginação.
2. The API SHALL omitir `is_answer_key` das alternativas e `explanation` e `citation` de toda questão sem resposta, em qualquer resposta da rota.
3. IF o `quiz_id` é de outro aluno ou não existe THEN a API SHALL responder `404 not_found`.
4. WHEN T-09 abre THEN a tela SHALL mostrar a primeira questão sem resposta, com o enunciado e as quatro alternativas, composta como a frame `10:709` desenha.
5. WHILE a sessão está sendo lida T-09 SHALL mostrar linhas de espera no lugar da questão, com a forma que a frame `78:1083` dá ao mesmo estado em T-07 (item 0027).
6. IF a leitura da sessão falha THEN T-09 SHALL mostrar "não foi possível carregar" e "Tentar de novo", com a forma que a frame `80:1168` dá ao mesmo estado em T-07 (item 0027).
7. The screen T-09 SHALL mostrar "Questão N de M", com N a posição entre as não reportadas e M quantas são, e a barra de progresso nas questões atrás da que está na tela sobre essas mesmas M - uma atrás do contador, e parada enquanto o contador está parado. As frames não decidem a proporção: o preenchimento que desenham é o default do componente, 144 de 880 nas duas telas que o usam. Quem decide é o contador ao lado, que elas desenham igual antes e depois de responder.
8. The screen T-09 SHALL mostrar "< `nome da disciplina` (progresso salvo)", que volta a T-06 sem encerrar a sessão.
9. WHILE nenhuma alternativa está escolhida T-09 SHALL manter "Confirmar" desabilitado.
10. WHEN o aluno aperta 1 a 4 ou A a D THEN T-09 SHALL escolher a alternativa daquela posição, e Enter SHALL confirmar.

**Independent test:** abrir T-09 de uma sessão de 10 questões sem nenhuma resposta e ler a questão, o contador e a barra.

### S2: responder e ver a correção (P1)

O aluno confirma e descobre na hora se acertou; no erro, lê a explicação com a página do PDF.

**Acceptance Criteria**

11. WHEN o aluno confirma uma alternativa THEN `POST /api/quiz_questions/{quiz_question_id}/answer` SHALL responder `201 AnswerResult` com `is_correct` igual a `options.is_answer_key` da alternativa escolhida, gravado na mesma transação.
12. IF a resposta está certa THEN o `AnswerResult` SHALL trazer `answer_key_option_id` e SHALL omitir `explanation` e `citation`.
13. IF a resposta está errada THEN o `AnswerResult` SHALL trazer `answer_key_option_id`, `explanation` e `citation` com `document_name` e `page_number`.
14. IF a questão da sessão já tem resposta THEN a API SHALL responder `409 answer_exists` e SHALL deixar a resposta gravada como está.
15. IF a questão não é a primeira sem resposta da sessão THEN a API SHALL responder `409 question_out_of_order`.
16. IF a sessão não está `in_progress` THEN a API SHALL responder `409 quiz_not_in_progress`.
17. IF a alternativa escolhida não é da questão respondida THEN a API SHALL responder `422` com `invalid_option` em `errors`.
18. WHEN a resposta é gravada THEN a transação SHALL ter travado a sessão antes de conferir o estado e a ordem (invariante 16).
19. WHEN o aluno acerta THEN T-09 SHALL marcar a alternativa com ✓ e "Você acertou", sem explicação, composta como a frame `10:896` desenha.
20. WHEN o aluno erra THEN T-09 SHALL marcar a escolhida com ✗ e "Sua resposta", a certa com ✓ e "Resposta certa", e mostrar a explicação com "Fonte: `nome do PDF` · página `n`", composta como a frame `10:791` desenha.
21. WHILE a resposta está sendo gravada T-09 SHALL manter "Confirmar" desabilitado.
22. IF a gravação da resposta falha THEN T-09 SHALL mostrar "não foi possível gravar a resposta" e "Tentar de novo", SHALL manter a alternativa escolhida, com a forma que a frame `80:1168` dá a uma falha de escrita (item 0027).
23. WHILE a questão tem resposta T-09 SHALL deixar as alternativas travadas e o foco em "Próxima", e Enter SHALL avançar.

**Independent test:** responder uma questão certa e outra errada na mesma sessão e ler as duas telas.

### S3: a sessão conclui e mostra o resultado (P2)

Respondida a última, a sessão vira concluída e o aluno vê quanto acertou.

**Acceptance Criteria**

24. WHEN a resposta gravada não deixa nenhuma questão sem resposta THEN a sessão SHALL passar a `completed` na mesma transação.
25. The `AnswerResult` SHALL trazer `quiz_status` com o estado da sessão depois da gravação.
26. WHILE a questão respondida é a última sem resposta T-09 SHALL trocar "Próxima" por "Ver resultado", que leva a T-10.
27. WHEN T-10 abre de uma sessão concluída THEN a tela SHALL mostrar "N de M acertos nas questões respondidas" e a linha com acertos, erros e reportadas, composta como a frame `10:980` desenha.
28. The screen T-10 SHALL contar como respondidas só as questões com resposta, e SHALL deixar as reportadas fora da conta, na linha e no total.
29. WHILE o resultado está sendo lido T-10 SHALL mostrar linhas de espera, com a forma que a frame `78:1083` dá ao mesmo estado em T-07 (item 0027).
30. IF a leitura do resultado falha THEN T-10 SHALL mostrar "não foi possível carregar" e "Tentar de novo", com a forma que a frame `80:1168` dá ao mesmo estado em T-07 (item 0027).
31. IF a sessão não teve nenhum erro THEN T-10 SHALL dizer "Você acertou todas", SHALL omitir "Refazer as que errei" e SHALL ter "Nova sessão" como ação principal, sobre a mesma composição que a frame `10:980` dá ao resultado com erro (item 0027).

**Independent test:** responder as questões que faltam de uma sessão de 3 e chegar em T-10.

## Out of scope

| Excluded | Why |
| --- | --- |
| M-06 Reportar questão e a tabela `reports` | item 0020; aqui a ordem das questões ignora reportes porque nenhum existe, e o item 0020 estende a consulta |
| M-05 Encerrar sessão | item 0019; a entrada fica no menu "⋯" desabilitada |
| M-07 Refazer as que errei | item 0023; o botão de T-10 fica desabilitado |
| T-12 Detalhe da sessão | item 0022; "Ver respostas" fica desabilitado |
| Retomar uma sessão por T-06 | item 0019. T-08 leva a T-06 quando a sessão nasce, que é o critério 43 do item 0017 e uma check dele; enquanto 0019 não liga o bloco da sessão a T-09, esta tela é alcançada pelo endereço e pelo fim da sessão anterior |
| `Subject.retry_question_count` | item 0023, que é quem lê |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| as entradas do menu "⋯" e as ações de T-10 que pertencem a itens posteriores | desenhadas e desabilitadas, não ausentes | é o que o item 0017 fez com "Refazer as que errei" em T-08 e T-06, e o aluno vê que a saída existe | n |
| a ordem das questões exclui as reportadas, e `reports` não existe | a consulta lê só `answers` neste item, e o item 0020 acrescenta o `reports` | a tabela chega com quem a usa; a consulta de agora é um caso particular da de depois | n |
| o endereço de T-09 e T-10 | `/sessoes/[quiz_id]` e `/sessoes/[quiz_id]/resultado` | a sessão é do `quiz`, não da disciplina, e o caminho acompanha os outros em português | n |
| as seis frames que faltam (carregando, falha e "sem erro") | construídas sobre o estado análogo que o item 0017 já desenhou, com o desenho das frames registrado como dívida no item 0027 do backlog | desenhar seis frames à mão no navegador no meio da entrega custa mais do que a fidelidade que compra agora, e o análogo fixa a composição enquanto a dívida não é paga; decisão do usuário | y |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen `T-09` | estado de carregamento | AC 5 |
| screen `T-09` | estado de erro | AC 6, AC 22 |
| screen `T-09` | estado vazio | n/a - a sessão sempre tem questão; uma sem nenhuma não é criada (item 0017) |
| screen `T-09` | estado não autorizado | existente - o grupo `(app)` manda para o login, como as outras telas |
| screen `T-09` | densidade e ordenação | AC 1, AC 7 |
| screen `T-09` | ação destrutiva confirma | n/a - responder não apaga nada; encerrar e reportar são dos itens 0019 e 0020 |
| screen `T-10` | estado de carregamento | AC 29 |
| screen `T-10` | estado de erro | AC 30 |
| screen `T-10` | estado vazio | AC 31 - sem erro nenhum é o caso que muda a tela |
| screen `T-10` | densidade e ordenação | AC 27, AC 28 |
| API `GET /api/quizzes/{quiz_id}` | forma da resposta | AC 1, AC 2 |
| API `POST /api/quiz_questions/{id}/answer` | forma do erro e seus códigos | AC 14, AC 15, AC 16, AC 17 |
| API ambas as rotas | quem pode chamar | AC 3 - o dono, pelo caminho de posse que as outras rotas já usam |
| API ambas as rotas | versionamento, limite de requisições | n/a - o contrato não é versionado (ADR-0010) e não há limite por rota no MVP |

## Sources

- `docs/backlog/0018-responder-questao.md` - a entrega e o "pronto quando"
- `docs/api-map.md#sessão-de-questões` e `#recursos` - as duas rotas, os códigos e os campos de `Quiz`, `Answer` e `AnswerResult` (binding)
- `docs/data-model.md#answers` - as colunas, a unicidade e as chaves compostas (binding)
- Figma `XDERoAhkZwIy6XKTCa31Tk`, página "Telas": `10:709`, `10:791` (erro), `10:896` (acerto) e `10:980` - a composição de cada estado (binding, abertas nesta sessão)
- `docs/sequence-diagrams.md#responder-questão-us-14-us-15` - a ordem das conferências dentro da transação
