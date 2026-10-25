# 0012. Canal de eventos

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 1. Fundação, contas, disciplinas e PDFs |
| Stories    | US-10 |
| Depende de | 0011 |

## Objetivo

A tela fica sabendo, sem recarregar, que um PDF mudou de estado. O mesmo canal leva os avisos da preparação em 0017.

## Entrega

- A rota `GET /api/events` (Server-Sent Events), com o evento `document.updated` (`{ id, subject_id, status }`) e um comentário de manutenção a cada 25 s.
- O worker faz `NOTIFY` na transação que muda o estado do PDF; a API escuta numa conexão dedicada e repassa só ao aluno dono (ADR-0018).
- No `web`, o store do canal, aberto pelo layout das telas com login: reconecta e relê o estado ao reconectar. A T-06 relê o PDF ao receber o evento.

## Pronto quando

- [ ] Um PDF enviado passa de _processando_ a _pronto_ na T-06 sem recarregar a página.
- [ ] Derrubar e subir a `api` de novo: o store reconecta, e a T-06 mostra o estado certo.
- [ ] O evento de um PDF de outro aluno não chega.

## Referências

`docs/sequence-diagrams.md#canal-de-eventos-adr-0018`; `docs/api-map.md#canal-de-eventos`; ADR-0018.
