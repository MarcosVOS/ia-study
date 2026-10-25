# 0015. Observabilidade: logs estruturados e métricas dos requisitos não funcionais

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

## Contexto

Vários requisitos só podem ser verificados com medição: o p95 das telas e das respostas (RNF-01, RNF-02, RNF-04), o tempo de preparação (RNF-03) e de processamento de PDF (RNF-05), a taxa de falha da geração (RNF-12), o custo de IA (RNF-14, RNF-15) e o gatilho de escala da fila (ADR-0008). O PRD também acompanha o sinal precoce: a proporção de questões reportadas.

## Decisão

**Logs:**

- Em JSON, na saída padrão, com o `log/slog` da biblioteca padrão do Go (ADR-0009), na API e nos workers.
- Toda requisição recebe um `request_id`, que aparece em todos os logs dela, na resposta de erro (ADR-0013) e nos jobs que ela cria, para seguir um envio de PDF ou uma preparação da requisição até o worker.
- **Nunca vão para o log:** senhas, ids de sessão de login, tokens de recuperação de senha, texto dos PDFs e o conteúdo das chamadas à IA. O e-mail aparece mascarado (RNF-16).

**Métricas**, no formato Prometheus, num endpoint `/metrics` de cada processo, fora da API pública:

| Métrica | Verifica |
| ------- | -------- |
| Duração das requisições HTTP, por rota e status | RNF-01, RNF-02, RNF-04 |
| Duração da preparação, por quantidade de questões | RNF-03 |
| Duração do processamento de PDF, do fim do envio até pronto ou recusado | RNF-05 |
| Preparações por resultado (`completed`, `failed`, `exhausted`) | RNF-12 |
| Tempo na fila, por fila | Gatilho de escala do ADR-0008 |
| Tokens e custo de IA por preparação | RNF-14, RNF-15 |

**O custo de IA de cada preparação também é gravado no banco**, junto da sessão que ela gerou, para somar o custo do mês (RNF-15) sem depender da retenção das métricas.

**O sinal precoce do PRD** (proporção de questões reportadas) sai de uma consulta ao banco, a partir dos reportes e das respostas, e não de uma métrica.

Onde os logs e as métricas são coletados e guardados é decidido com a hospedagem.

## Alternativas consideradas

- **OpenTelemetry com tracing distribuído desde o início.** Mostraria cada requisição atravessando a API, a fila e o worker, mas o `request_id` nos logs cobre esse caminho com dois processos. Fica para quando o `request_id` não bastar.
- **Só logs, sem métricas.** O p95 teria de ser calculado a partir de logs, o que é lento e frágil.

## Consequências

- Cada RNF de desempenho tem uma métrica que o verifica em produção.
- O endpoint `/metrics` não pode ser público; como protegê-lo é decidido com a hospedagem.
- O banco ganha os campos de tokens e custo da preparação, definidos no modelo de dados.
