# 0015. Observabilidade com OpenTelemetry

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-25 |

## Contexto

Vários requisitos só podem ser verificados com medição: o p95 das telas e das respostas (RNF-01, RNF-02, RNF-04), o tempo de preparação (RNF-03) e de processamento de PDF (RNF-05), a taxa de falha da geração (RNF-12), o custo de IA (RNF-14, RNF-15) e o gatilho de escala da fila (ADR-0008). O PRD acompanha o sinal precoce: a proporção de questões reportadas.

Uma preparação atravessa três processos: a requisição na API, o job na fila e a chamada à IA no worker, que leva até 60 s. A hospedagem, que define onde os dados de observabilidade ficam guardados, ainda não foi escolhida (ADR-0005).

## Decisão

### Instrumentação: OpenTelemetry

- A API e os workers são instrumentados com o **SDK do OpenTelemetry** para Go (ADR-0009): traces e métricas.
- **Traces:** cada requisição HTTP, cada consulta ao banco, cada job da fila e cada chamada à IA é um span. O trace de uma preparação começa na requisição e continua no job, no worker.
- **O id do trace é o `request_id`.** Ele aparece em todos os logs, na resposta de erro (ADR-0013) e no Grafana, e liga os três.
- Os dados saem por **OTLP** para um **OpenTelemetry Collector**, configurado por variável de ambiente (ADR-0005). Sem Collector configurado, nada é enviado e a aplicação roda igual.

### Logs

- Em JSON, na saída padrão, com o `log/slog` da biblioteca padrão do Go, na API e nos workers, sempre com o `request_id`.
- **Nunca vão para o log nem para os spans:** senhas, ids de sessão de login, tokens de recuperação de senha, texto dos PDFs e o conteúdo das chamadas à IA. O e-mail aparece mascarado.

### Métricas

| Métrica | Verifica |
| ------- | -------- |
| Duração das requisições HTTP, por rota e status | RNF-01, RNF-02, RNF-04 |
| Duração da preparação, por quantidade de questões | RNF-03 |
| Duração do processamento de PDF, do fim do envio até pronto ou recusado | RNF-05 |
| Preparações por resultado (sessão criada, `failed`, `exhausted`) | RNF-12 |
| Tempo na fila, por fila | Gatilho de escala do ADR-0008 |
| Tokens e custo de IA por preparação | RNF-14, RNF-15 |
| Reportes por motivo | Sinal precoce do PRD, junto dos outros painéis |

O custo de IA de cada preparação também é gravado no banco, junto da sessão que ela gerou, para somar o custo do mês (RNF-15) sem depender da retenção das métricas. A proporção de questões reportadas, o sinal precoce do PRD, continua saindo de uma consulta ao banco; a métrica de reportes só a acompanha no painel.

### Health checks

A API e cada worker expõem, numa porta interna, fora da API pública:

- `GET /healthz`: o processo está de pé e responde;
- `GET /readyz`: o processo alcança o PostgreSQL e o armazenamento de PDFs (ADR-0007); responde `503` se não alcançar.

O Compose (ADR-0020) e a hospedagem usam os dois para saber quando reiniciar o processo e quando mandar tráfego para ele.

### Erros no front-end

O front-end captura os erros de JavaScript não tratados e os envia para uma rota da API, que os registra no log com o `request_id` da última requisição da tela. A rota aceita envios sem login, porque o erro pode acontecer na tela de login, e é limitada por IP. A mensagem não leva dados digitados pelo aluno.

### Alertas

Definidos a partir dos RNFs, para quando existir produção:

| Alerta | Dispara quando |
| ------ | -------------- |
| Telas lentas | p95 das leituras acima de 500 ms por 10 min (RNF-01) |
| Preparação lenta | p95 da preparação de 10 questões acima de 60 s numa hora (RNF-03) |
| Geração falhando | Falhas acima de 5% das preparações nos últimos 7 dias (RNF-12) |
| Fila parada | Tempo na fila acima de 10 s no p95 por 10 min, em qualquer fila (ADR-0008) |
| Custo de IA | Custo do mês acima de 80% do teto (RNF-15) |
| Processo fora do ar | `/readyz` falhando por 2 min |

O canal de envio dos alertas é decidido com a hospedagem.

### Onde os dados ficam

- **No DEV:** a imagem `grafana/otel-lgtm`, num profile opcional do Compose (ADR-0020). É um container só, com o Collector, o Prometheus (métricas), o Tempo (traces), o Loki (logs) e o Grafana (painéis e alertas).
- **Em produção:** decidido com a hospedagem. Como o código só fala OTLP, trocar o destino é configuração.

## Alternativas consideradas

- **Bibliotecas próprias de cada ferramenta (cliente Prometheus para as métricas, sem tracing).** Mais simples no começo, mas prende o código ao Prometheus, exige um endpoint `/metrics` que precisaria ser protegido, e acrescentar tracing depois toca todas as rotas, consultas e jobs.
- **Jaeger em vez do Tempo, no DEV.** Tem tela própria para traces, mas separa os traces das métricas e dos logs; o Tempo os mostra juntos no Grafana.
- **Montar o Collector, o Prometheus, o Tempo, o Loki e o Grafana como containers separados no DEV.** Mais próximo de uma instalação de produção, mas são cinco serviços para configurar, onde o `grafana/otel-lgtm` sobe tudo já ligado.
- **Serviço de rastreio de erros (Sentry e similares) para o front-end.** Mais completo, mas é mais um serviço externo; fica para a hospedagem.

## Consequências

- Cada RNF de desempenho tem uma métrica e um alerta que o verificam.
- Um erro visto pelo aluno leva, pelo `request_id`, ao log e ao trace da requisição que falhou.
- O banco ganha os campos de tokens e custo da preparação, definidos no modelo de dados.
- Não existe endpoint `/metrics` para proteger.
