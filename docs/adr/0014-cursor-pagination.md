# 0014. Paginação por cursor em todas as listas

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-25 |

## Contexto

Três telas mostram listas que crescem: disciplinas (T-05), PDFs de uma disciplina (T-06) e histórico de sessões (T-11). Duas têm busca (RF-18), e todas têm ordem fixa (RF-19). Acrescentar paginação depois muda o formato da resposta de todas essas rotas no contrato (ADR-0010).

## Decisão

- **Toda rota que devolve uma lista é paginada por cursor**, desde a primeira versão.
- Parâmetros: `limit` (padrão 50, máximo 100) e `cursor` (ausente na primeira página).
- Resposta: `{ "items": [...], "next_cursor": "..." }`, com `next_cursor` nulo na última página.
- **O cursor é opaco** para o front-end: codifica a chave de ordenação do último item da página e o id (ADR-0012) como desempate, para que dois itens com o mesmo nome ou a mesma data nunca se percam nem se repitam entre páginas.
- O cursor vale só para a mesma busca e a mesma ordem. Mudou a busca, a lista recomeça; um cursor que não corresponde aos parâmetros é recusado com `400` (`code: invalid_cursor`, ADR-0013).
- **Exceções:** listas limitadas pelo domínio não são paginadas. É o caso das questões de uma sessão (no máximo 20, invariante 10) e das alternativas de uma questão (4).
- As telas carregam a página seguinte ao chegar ao fim da lista. A seleção de PDFs da nova sessão (T-07) carrega todas as páginas, porque todos os PDFs vêm marcados.

## Alternativas consideradas

- **Paginação por número de página (`offset`).** Mais simples de entender, mas um item criado ou apagado entre duas páginas faz outro item repetir ou sumir, e o banco percorre todas as linhas puladas.
- **Sem paginação, com limites no domínio.** Funciona para disciplinas e PDFs, mas não para o histórico, que cresce sem limite; teria de mudar depois.

## Consequências

- Todas as listas têm o mesmo formato no contrato e o mesmo componente no front-end.
- Cada ordem de lista precisa de um índice que cubra a chave de ordenação e o id; isso entra no modelo de dados.
- Não dá para pular direto para uma página qualquer, o que nenhuma tela pede.
