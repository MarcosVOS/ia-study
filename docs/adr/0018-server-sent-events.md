# 0018. Server-Sent Events para os estados em segundo plano

| Campo  | Valor      |
| ------ | ---------- |
| Status | Proposto   |
| Data   | 2026-10-24 |

## Contexto

Dois estados mudam em segundo plano, nos workers (ADR-0008), enquanto o aluno olha a tela:

- o PDF passa de "processando" a pronto ou recusado (US-10), em até 10 s (RNF-05);
- a preparação passa de "sendo preparada" a sessão pronta, falha ou material esgotado (US-13), em até 60 s para 10 questões (RNF-03), e o resultado aparece na disciplina mesmo que o aluno tenha saído de T-08 (RF-22).

O front-end precisa saber da mudança sem que o aluno recarregue a página. Os workers já usam `LISTEN/NOTIFY` do PostgreSQL (ADR-0008), e a API autentica pelo cookie da sessão de login (ADR-0006).

## Decisão

- **A API mantém um canal de Server-Sent Events por aba aberta**, numa rota `GET /api/events` (`text/event-stream`), autenticada pelo mesmo cookie.
- **Quando um worker muda o estado de um PDF ou de uma preparação, ele notifica pelo `NOTIFY` do PostgreSQL** na mesma transação da mudança. A API escuta (`LISTEN`) e repassa o aviso só às conexões do aluno dono do dado.
- **Os eventos são avisos, não a fonte de verdade.** Cada evento diz o que mudou (`document.updated` ou `quiz_preparation.updated`, com o id e o novo estado); a tela busca o estado atual pela rota `GET` de sempre.
- **Ao conectar e ao reconectar, a tela busca o estado atual.** Um aviso perdido durante uma queda de conexão nunca deixa a tela errada.
- A API envia um comentário de manutenção a cada 25 s, para que proxies não fechem a conexão parada.
- Se o canal não conectar, a tela busca o estado de novo quando a aba volta ao foco, e o aluno nunca fica preso num estado antigo.

## Alternativas consideradas

- **Polling a cada 2 s enquanto há algo em andamento.** Mais simples e suficiente para 50 alunos simultâneos (RNF-09), mas atrasa o resultado em até 2 s e faz cerca de 30 requisições durante uma preparação de 60 s. É a alternativa caso o SSE dê problema na hospedagem.
- **WebSocket.** Bidirecional, mas nada vai do navegador para o servidor por esse canal, e ele exige o upgrade de protocolo em toda a cadeia de proxies.
- **Long polling.** Junta o atraso do polling à complexidade de conexões longas.

## Consequências

- Cada aba aberta mantém uma conexão HTTP longa com a API. Com 50 alunos simultâneos, são algumas dezenas de conexões, que o Go mantém com goroutines baratas.
- A hospedagem precisa aceitar conexões longas e não pode acumular a resposta (`text/event-stream`) em buffer. Isso entra como restrição na escolha da hospedagem.
- A API escuta os avisos do PostgreSQL com uma conexão dedicada.
