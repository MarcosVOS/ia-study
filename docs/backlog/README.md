# Backlog

A ordem de execução do MVP, tirada de `docs/roadmap.md`. Cada item é uma fatia vertical que cabe numa branch `feature/<nome>` e num pull request (`CLAUDE.md`), e diz o que existe quando está pronto, não a lista de arquivos a mexer.

O número é a ordem. Um item só começa quando os itens de "Depende de" estão prontos. Os spikes (0010, 0016) e a decisão de hospedagem (0025) não escrevem código do produto e podem andar em paralelo, desde que terminem antes do item que bloqueiam.

## Pré-requisito: fase 1 do roadmap

O teste manual da qualidade das questões (`docs/prd.md#risco-principal`) vem antes de tudo: um PDF real da disciplina, 10 questões geradas num chat comum, cada uma conferida à mão. Não é item porque não produz código; o resultado decide se o backlog segue como está ou se melhorar a geração vira o projeto. O spike 0016 parte dele.

## Itens

| Nº | Item | Fase do roadmap | Stories | Feito |
| -- | ---- | --------------- | ------- | ----- |
| 0001 | [Fundação: monorepo e ambiente DEV](0001-fundacao-monorepo-e-ambiente-dev.md) | 2 | — | [ ] |
| 0002 | [Fundação: observabilidade](0002-fundacao-observabilidade.md) | 2 | — | [ ] |
| 0003 | [Fundação: contrato e erros](0003-fundacao-contrato-e-erros.md) | 2 | — | [ ] |
| 0004 | [Fundação: banco e migrations](0004-fundacao-banco-e-migrations.md) | 2 | — | [ ] |
| 0005 | [Fundação: CI e imagem](0005-fundacao-ci-e-imagem.md) | 2 | — | [ ] |
| 0006 | [Criar conta, login e logout](0006-criar-conta-login-e-logout.md) | 2 | US-01, US-02, US-03 | [ ] |
| 0007 | [Recuperar senha](0007-recuperar-senha.md) | 2 | US-04 | [ ] |
| 0008 | [Excluir conta](0008-excluir-conta.md) | 2 | US-05 | [ ] |
| 0009 | [Disciplinas: criar, listar, buscar e renomear](0009-disciplinas.md) | 2 | US-06, US-07, US-08 | [ ] |
| 0010 | [Spike: extração de texto do PDF](0010-spike-extracao-de-texto-do-pdf.md) | 2 | — | [ ] |
| 0011 | [Enviar e listar PDFs](0011-enviar-e-listar-pdfs.md) | 2 | US-10, US-11 | [ ] |
| 0012 | [Canal de eventos](0012-canal-de-eventos.md) | 2 | US-10 | [ ] |
| 0013 | [Apagar PDF](0013-apagar-pdf.md) | 2 | US-12 (parte), US-10 | [ ] |
| 0014 | [Apagar disciplina](0014-apagar-disciplina.md) | 2 | US-09 | [ ] |
| 0015 | [Tarefas periódicas](0015-tarefas-periodicas.md) | 2 | — | [ ] |
| 0016 | [Spike: provedor e modelo de IA](0016-spike-provedor-e-modelo-de-ia.md) | 3 | — | [ ] |
| 0017 | [Preparar sessão](0017-preparar-sessao.md) | 3 | US-13 | [ ] |
| 0018 | [Responder questão e ver explicação](0018-responder-questao.md) | 3 | US-14, US-15 | [ ] |
| 0019 | [Retomar e encerrar sessão](0019-retomar-e-encerrar-sessao.md) | 3 | US-16, US-17 | [ ] |
| 0020 | [Reportar questão](0020-reportar-questao.md) | 3 | US-18 | [ ] |
| 0021 | [Apagar PDF com sessão em andamento](0021-apagar-pdf-com-sessao-em-andamento.md) | 3 | US-12 (resto) | [ ] |
| 0022 | [Histórico](0022-historico.md) | 4 | US-19 | [ ] |
| 0023 | [Refazer as que errei](0023-refazer-as-que-errei.md) | 4 | US-20 | [ ] |
| 0024 | [Teste de carga no DEV](0024-teste-de-carga.md) | 5 | — | [ ] |
| 0025 | [Decisão: hospedagem](0025-decisao-hospedagem.md) | 5 | — | [ ] |
| 0026 | [Deploy em produção](0026-deploy-em-producao.md) | 5 | — | [ ] |

Marcos do roadmap: 0001 a 0005 são a fundação da fase 2 (o projeto sobe no DEV seguindo o README, com contrato, migrations, erros, observabilidade, testes e CI); depois de 0020, o piloto começa e o sinal precoce passa a ser medido; depois de 0023, o critério do piloto fica mensurável; 0026 é o critério de lançamento.

## Valem para todos os itens

Não são repetidos nos itens; um item só está pronto quando também cumpre estes:

- **Contrato antes do código.** Rota nova ou alterada começa no `openapi.yaml`, a partir do `docs/api-map.md` (ADR-0010).
- **Migration com documentação.** Tabela nova ou alterada sai numa migration, com o ERD e o dicionário de `docs/data-model.md` atualizados na mesma mudança (ADR-0003).
- **Isolamento.** Toda rota com id de disciplina, PDF, sessão ou questão da sessão responde `404` para o id de outro aluno, e entra no teste do RNF-18 (a partir de 0009).
- **Exclusão em cascata.** Toda tabela nova que pertence ao aluno entra no teste de integração de excluir conta (0008).
- **Estados das telas.** Cada estado da tela em `docs/wireframes.md` (carregando, vazio, erro, sucesso) existe no front-end, com a resposta da API de `docs/api-map.md#estados-das-telas`.
- **Testes e CI.** Testes de unidade para as regras puras e de integração contra serviços reais (ADR-0017); CI verde a partir de 0005.
- **Glossário.** Os nomes no código, nas rotas e nas telas são os de `docs/glossary.md`.

## Cobertura

Toda story do MVP está em pelo menos um item.

| Story | Itens |
| ----- | ----- |
| US-01, US-02, US-03 | 0006 |
| US-04 | 0007 |
| US-05 | 0008, 0013 (objetos do armazenamento) |
| US-06, US-07, US-08 | 0009 |
| US-09 | 0014 |
| US-10 | 0011, 0012, 0013 ("Fechar" de um recusado) |
| US-11 | 0011 |
| US-12 | 0013, 0021 |
| US-13 | 0017 |
| US-14, US-15 | 0018 |
| US-16, US-17 | 0019 |
| US-18 | 0020 |
| US-19 | 0022 |
| US-20 | 0023 |

## Formato de um item

```markdown
# NNNN. Título

| Campo      | Valor                       |
| ---------- | --------------------------- |
| Fase       | Fase do roadmap             |
| Stories    | US-NN ou —                  |
| Depende de | Itens que precisam estar prontos |

## Objetivo
Uma ou duas frases: o que fica possível quando o item termina.

## Entrega
O que existe quando está pronto: tabelas, rotas, telas, jobs, regras.

## Fora do escopo
Só quando algo próximo fica para outro item.

## Pronto quando
Checklist verificável, além dos critérios de aceite das stories e de "Valem para todos os itens".

## Referências
```

Spikes trocam "Entrega" por a pergunta que respondem, o que cada resposta muda e quando param.
