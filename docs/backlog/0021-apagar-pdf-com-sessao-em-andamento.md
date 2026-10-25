# 0021. Apagar PDF com sessão em andamento

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 3. Sessão de questões |
| Stories    | US-12 (resto) |
| Depende de | 0013, 0020 |

## Objetivo

Apagar um PDF leva junto as questões geradas dele e deixa a sessão em andamento coerente.

## Entrega

- Apagar um PDF (0013) passa a apagar as questões dele, as respostas e os reportes delas, que saem do histórico.
- Na mesma transação, a sessão em andamento que tinha essas questões é ajustada: as questões saem e as restantes são renumeradas; se não sobra questão sem resposta, a sessão passa a concluída; se não sobra questão nenhuma, a sessão é apagada.
- Apagar um PDF escolhido numa preparação que ainda está rodando não deixa a sessão nascer com questões desse PDF.

## Pronto quando

- [ ] Os critérios de aceite de US-12 que envolvem sessão passam.
- [ ] Os três desfechos da sessão (segue renumerada, concluída, apagada) têm teste de integração.
- [ ] Apagar o PDF durante uma preparação `running` tem teste de integração.

## Referências

`docs/sequence-diagrams.md#apagar-pdf-us-12`; `docs/prd.md#escopo-mvp` (Material); `docs/domain-model.md#exclusões`; `docs/data-model.md#tabelas`; ADR-0021.
