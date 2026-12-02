# 0027. Frames dos estados de tela que não foram desenhados

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 2. Sessão de questões |
| Stories    | — |
| Depende de | 0018, 0019, 0020, 0021, 0022 |

## Objetivo

Desenhar no Figma os estados de tela que foram construídos a partir dos estados análogos
já desenhados, para que toda tela tenha a sua composição fixada no arquivo que é a fonte
da verdade.

## Por que existe

O `CLAUDE.md` pede um critério EARS nomeando a frame de cada estado. O item 0017 cumpriu
isso desenhando no navegador as cinco frames que faltavam, porque o plano Starter do Figma
não dá chamadas de escrita no MCP. O item 0018 chegou com mais seis estados sem frame, e a
decisão foi construí-los a partir dos análogos que já existem — o carregamento e a falha de
leitura de T-07 e T-08 — e registrar o desenho como dívida, em vez de repetir o trabalho
manual no meio da entrega. O item 0019 trouxe mais dois, os de M-05, pela mesma decisão e
com o mesmo análogo à mão: os estados de M-02. O item 0021 trouxe mais dois, criados por
uma regra nova e não por uma tela nova: apagar o último PDF escolhido deixa a preparação
`failed` sem nenhum PDF para "Tentar de novo" reenviar, e o aviso de T-06 e a tela T-08
passam a oferecer "Escolher outros PDFs" nesse caso.

Enquanto a dívida existe, esses estados têm composição definida pelo código e pelo estado
análogo citado, e não pelo Figma. Uma mudança no design system que os atinja não aparece
numa comparação com frame, porque não há frame.

## Entrega

- As frames dos seis estados de T-09 e T-10, na página "Telas":
  - T-09 carregando, falha ao carregar e falha ao gravar a resposta;
  - T-10 carregando, falha ao carregar e "sem erro" (o aluno acertou todas).
- As frames dos dois estados de M-05, na página "Modais": encerrando e falha ao encerrar.
- As frames dos três estados que o item 0020 acrescentou:
  - M-06 gravando o reporte e M-06 com falha ao gravar, na página "Modais", construídos
    sobre os mesmos estados de M-03;
  - T-10 sem nenhuma questão respondida, construído sobre a composição de `10:980`.
- As frames dos dois estados que o item 0021 acrescentou, na página "Telas", ambos
  construídos sobre a composição análoga que já existe:
  - o bloco da sessão de T-06 com uma preparação `failed` sem nenhum PDF escolhido, sobre
    o `Status=Failed` do set `SessionCard` com a ação "Escolher outros PDFs" que o
    `Status=Exhausted` desenha;
  - T-08 com uma preparação `failed` sem nenhum PDF escolhido, sobre `74:1008` com as
    saídas de `10:638` e `10:588`.
- As frames dos oito estados que o item 0022 acrescentou, na página "Telas": T-11
  carregando, vazio, falha ao carregar e não encontrado, e os mesmos quatro de T-12,
  construídos sobre `78:1083` (carregando) e `80:1168` (falha), sobre a composição que
  `16:1012` e `16:1121` dão à lista de cada tela.
- A lista de frames do `CLAUDE.md` atualizada com os node ids.
- Os critérios 5, 6, 22, 29, 30 e 31 de `.specs/features/answer-question/plan.md` e as
  checks C11, C12, C29, C36, C37 e C38 passando a nomear a frame pelo node id; os
  critérios 15 e 16 de `.specs/features/resume-end-session/plan.md` com as checks C19 e
  C20; os critérios 5, 6 e 23 de `.specs/features/report-question/plan.md` com as
  checks C19, C20 e C31; os critérios 21 e 23 de
  `.specs/features/delete-document-session/plan.md` com as checks C25 e C27; e os
  critérios 7, 8, 9, 10, 22, 23, 24 e 25 de `.specs/features/quiz-history/plan.md` com
  as checks C18 a C21 e C28 a C31.

## Pronto quando

- [ ] Cada um dos vinte e um estados tem frame própria, e o `CLAUDE.md` traz o node id.
- [ ] As telas construídas nos itens 0018, 0019, 0020, 0021 e 0022 são comparadas com as frames novas, e
      qualquer diferença de composição é corrigida no mesmo item — a frame decide
      (`CLAUDE.md`).

## Referências

`docs/wireframes.md` (T-06, T-08, T-09, T-10, T-11, T-12, M-05, M-06);
`.specs/features/answer-question/plan.md`; `.specs/features/resume-end-session/plan.md`;
`.specs/features/report-question/plan.md`;
`.specs/features/delete-document-session/plan.md`; `.specs/features/quiz-history/plan.md`;
frames análogas do item 0017, na página "Telas": `78:1083` (carregando) e `80:1168`
(falha ao carregar). Na página "Modais", M-02 é o análogo dos dois estados de M-05, M-03
o dos dois de M-06, e M-06 é `16:955`.
