# 0026. Deploy em produção

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 4. Deploy em produção |
| Stories    | — |
| Depende de | 0024, 0025 |

## Objetivo

O produto no ar, cumprindo os requisitos não funcionais. É o critério de lançamento do PRD.

## Entrega

- O ambiente de produção como o ADR de 0025 decidiu: a imagem publicada no registry, as migrations aplicadas, as variáveis de ambiente e os segredos fora do repositório.
- O CI publica a imagem e faz o deploy a partir de uma tag (ADR-0019, ADR-0020).
- HTTPS em todas as requisições (RNF-17); backups do banco e dos PDFs (RNF-13); os alertas do ADR-0015 ligados ao canal decidido.
- O provedor de e-mail e o armazenamento de produção no lugar do Mailpit e do SeaweedFS.

## Pronto quando

- [ ] Uma restauração do backup é feita de ponta a ponta em até 4 horas.
- [ ] Cada alerta do ADR-0015 dispara pelo menos uma vez num teste provocado.
- [ ] O caminho completo funciona em produção: criar conta, enviar PDF, preparar sessão, responder, reportar, ver o histórico, refazer as que errei, excluir conta.
- [ ] A disponibilidade mensal (RNF-11) passa a ser medida.
- [ ] A revisão da métrica de produto está marcada para quatro semanas após o lançamento (`docs/prd.md#sucesso`).

## Referências

`docs/prd.md#ordem`; `docs/roadmap.md#mvp`; ADR-0005, ADR-0015, ADR-0019, ADR-0020; RNF-11, RNF-13, RNF-17.
