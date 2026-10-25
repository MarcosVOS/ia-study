# 0002. Fundação: observabilidade

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 1. Fundação, contas, disciplinas e PDFs |
| Stories    | — |
| Depende de | 0001 |

## Objetivo

Toda requisição deixa trace, métrica e log ligados pelo mesmo `request_id`, antes de existir a primeira rota de produto.

## Entrega

- O SDK do OpenTelemetry na `api` e no `worker`: um span por requisição HTTP e a métrica de duração das requisições por rota e status. Os spans de banco, de job e de IA entram com os itens que criam esses caminhos (0004, 0007, 0017).
- Logs em JSON com `log/slog` na saída padrão, sempre com o `request_id`, que é o id do trace.
- Exportação por OTLP configurada por variável de ambiente; sem coletor configurado, nada é enviado e a aplicação roda igual.
- O profile `observability` do Compose, com o `grafana/otel-lgtm` (ADR-0020).
- A regra de dados sensíveis do ADR-0015 aplicada num lugar só: senha, id de sessão de login, link de recuperação de senha, texto de PDF e conteúdo das chamadas à IA nunca vão para log nem span; o e-mail sai mascarado.

## Pronto quando

- [ ] Com o profile `observability`, uma requisição à `api` aparece no Grafana como trace, com a métrica e o log ligados pelo mesmo `request_id`.
- [ ] Sem o profile, a `api` e o `worker` sobem e respondem sem erro.
- [ ] Um teste de unidade confere que o e-mail sai mascarado no log.

## Referências

ADR-0015, ADR-0020.
