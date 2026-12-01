# 0028. Ordem das travas do agregado Quiz

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 2. Sessão de questões |
| Stories    | US-12, US-13 (defeito) |
| Depende de | 0021 |

## Objetivo

Apagar um PDF exatamente enquanto o worker de questões grava a sessão deixa de
devolver `500`.

## Por que existe

O item 0021 fechou metade de um ciclo de travas e a verificação achou a outra metade,
reproduzida no `HEAD` sem nenhuma mutação:

- o worker de questões trava a linha de `quiz_preparations` e depois faz
  `INSERT INTO quizzes`, que toma `FOR KEY SHARE` na linha de `subjects` pela chave
  estrangeira (`CreateQuiz`, `docs/sequence-diagrams.md#preparar-sessão-us-13`);
- apagar um PDF trava `subjects` com `FOR UPDATE` no primeiro passo e só depois chega na
  preparação (`docs/sequence-diagrams.md#apagar-pdf-us-12`).

Sobrepostas, cada uma segura o que a outra espera, e o PostgreSQL encerra como
`deadlock detected` (`SQLSTATE 40P01`). Quem perde a corrida devolve `500`: na deleção, ao
aluno; no worker, ao job, que o River tenta de novo (ADR-0008).

O 0021 mediu que a janela é estreita, que o aluno repete a deleção e funciona, e que **não
há corrupção de dado** — a sessão nasce inteira ou não nasce (invariante 9). Por isso o
defeito foi registrado em vez de corrigido no meio daquele item: o conserto muda o modo de
uma trava que `quiz.Service.Prepare` e o refazer do item 0023 também usam, e muda a ordem
de duas transações. Isso é decisão de arquitetura, com ADR, e não remendo dentro de uma
fatia vertical.

## Entrega

- A decisão registrada num ADR: qual o modo e a ordem das travas de `subjects`,
  `quizzes` e `quiz_preparations` em toda transação do agregado, e o porquê.
- A ordem implementada nas transações que travam essas linhas: apagar PDF, apagar
  disciplina, criar preparação, o worker de questões, responder, reportar e encerrar.
- `docs/sequence-diagrams.md` corrigido nos fluxos que mudarem, com o modo de cada trava
  dito e não implícito.

## Pronto quando

- [ ] Apagar um PDF sobreposto à gravação da sessão pelo worker tem teste de integração e
      não devolve `500` em nenhuma das duas ordens de chegada.
- [ ] Cada par de travas de cada transação do agregado tem um teste que falha quando o
      passo é movido além do seguinte.
- [ ] Nenhuma transação do agregado toma `FOR UPDATE` numa linha-pai só para se serializar
      consigo mesma, quando `FOR NO KEY UPDATE` basta e não barra a inserção de filhos.

## Referências

`.specs/features/delete-document-session/verification.md` (G9 da rodada 6, com a sonda que
reproduz); `.specs/features/delete-document-session/plan.md` (doors 2 e 5);
`api/internal/app/document/document.go`; `api/internal/app/quiz/generation.go`;
`api/internal/adapters/out/postgres/queries/quizzes.sql` (`LockUserSubject`); ADR-0008,
ADR-0021.

## Cuidado medido no 0021

Trocar `LockUserSubject` para `FOR NO KEY UPDATE` elimina o ciclo e mantém a invariante 8,
porque esse modo ainda conflita consigo mesmo. **Mas sozinho reintroduz outro defeito:**
destravado o `FOR KEY SHARE`, o worker passa a poder inserir a linha de `quizzes` enquanto
a deleção está parada em `lockPreparation`, que acontece depois da leitura das sessões a
ajustar — a sessão nasce, fica fora do `affected` e sobra vazia e em andamento, bloqueando
a disciplina. São duas mudanças, não uma: o modo **e** a trava da preparação antes dessa
leitura.
