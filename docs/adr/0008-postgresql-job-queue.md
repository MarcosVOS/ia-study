# 0008. Fila de jobs no PostgreSQL com dois workers

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

> A tabela `jobs` desta decisão foi substituída pelas tabelas do River (ADR-0009). As filas, as regras e os workers continuam valendo.

## Contexto

Três trabalhos não cabem na resposta de uma requisição:

| Trabalho | Por que sai da requisição | Perfil |
| -------- | ------------------------- | ------ |
| Preparar a sessão (RF-21, RF-22) | Leva até 60 s (RNF-03), continua se o aluno sai da tela e precisa de nova tentativa quando a IA falha. | Longo, quase todo esperando a API de IA. |
| Processar o PDF (RF-13, RF-14) | Extrair o texto de até 300 páginas gasta CPU e memória no mesmo processo que precisa responder às telas em 500 ms (RNF-01), e um PDF malformado pode derrubar o processo. | Curto (RNF-05: ≤ 10 s), de CPU. O aluno espera o resultado. |
| Enviar e-mail de recuperação de senha (US-04) | A resposta precisa ser igual, inclusive no tempo, exista a conta ou não, e o provedor de e-mail pode falhar. | Curto e raro. |

Há também tarefas periódicas: apagar sessões de login expiradas e links vencidos (ADR-0006), objetos sem PDF (ADR-0007) e jobs antigos.

Volume estimado com 1.000 alunos (RNF-08): cerca de 1.000 preparações por dia, com pico de 200 por hora, e algumas centenas de PDFs por dia, concentrados no início do semestre. A carga da fila fica em torno de 1 job por segundo no pico, bem abaixo do que o PostgreSQL aguenta.

## Decisão

**A fila é uma tabela `jobs` no PostgreSQL** (ADR-0001), com três filas:

| Fila | Jobs |
| ---- | ---- |
| `quiz_preparation` | Preparar uma sessão. |
| `documents` | Processar um PDF enviado; apagar os objetos de PDFs excluídos (ADR-0007). |
| `email` | Enviar o e-mail de recuperação de senha. |

**Regras da fila:**

1. **O job nasce na mesma transação que o dado que o motiva.** Criar a preparação e o seu job, ou o PDF e o seu job, é atômico. Não existe preparação sendo preparada sem job, o que bloquearia a disciplina (invariante 8 do modelo de domínio).
2. **O worker pega o job, marca um prazo e faz o commit antes de começar o trabalho.** Nenhuma transação fica aberta durante a chamada à IA ou a extração do PDF. Um job cujo prazo venceu (porque o worker caiu) volta para a fila.
3. **Workers concorrentes nunca pegam o mesmo job:** cada um pula as linhas já travadas por outro.
4. **Os workers são acordados por `LISTEN/NOTIFY`** quando entra um job, e conferem a fila a cada 5 s, caso uma notificação se perca.
5. **Novas tentativas:** até 3 por job, com espera crescente. Esgotadas, o job falha e o dado de domínio passa ao estado de falha: a preparação vira `failed` (RF-24) e o PDF vira `rejected`, com o motivo "não foi possível processar, tente de novo".
6. **Jobs terminados são apagados depois de 7 dias.**
7. **Tarefas periódicas** são jobs agendados na fila `documents`, rodando de hora em hora.

**Dois processos worker**, com o mesmo código. As filas e as vagas de cada um vêm de variáveis de ambiente (ADR-0005):

| Worker | Filas | Vagas simultâneas | Por quê |
| ------ | ----- | ----------------- | ------- |
| Worker de questões | `quiz_preparation` | 10 | Pico típico de 3 a 4 preparações ao mesmo tempo (200/h × 60 s); 10 vagas dão folga de cerca de 3 vezes. |
| Worker de PDFs | `documents`, `email` | 4 | Jobs de segundos, limitados pela CPU. Separado para que uma rajada de preparações nunca atrase o PDF que o aluno está esperando. |

**Gatilho para escalar:** tempo na fila (do job criado até um worker pegá-lo) acima de 10 s no p95, em qualquer fila. A resposta é aumentar as vagas ou subir mais um processo daquele worker.

**Premissa a confirmar:** quantas preparações podem rodar em paralelo depende do limite de requisições e de tokens por minuto do provedor de IA, que ainda não é conhecido. O teste de qualidade da fase 1 do roadmap mede quantos tokens uma preparação usa; com esse número, as vagas do worker de questões são revistas.

No DEV, o e-mail vai para um servidor SMTP local que só captura as mensagens (como o Mailpit). O provedor de e-mail de produção é escolhido junto com a hospedagem.

## Alternativas consideradas

- **Broker separado (Redis, RabbitMQ).** Feito para volumes muito maiores. Aqui acrescenta um container, um backup e uma peça a monitorar, e perde a regra 1: gravar o dado no banco e o job no broker são dois passos, e garantir os dois exige o padrão *outbox*. Passa a valer a pena com centenas de jobs por segundo, ou se a fila sozinha passar de 10% do uso de CPU do banco.
- **Tarefa em segundo plano dentro do processo da API.** Nenhuma infraestrutura, mas um reinício da API no meio perde a preparação, que fica "sendo preparada" para sempre, e a extração de PDFs disputa CPU com as telas.
- **Um worker só para todas as filas.** Menos um processo, mas uma rajada de preparações de 60 s ocuparia as vagas, e o PDF que o aluno está esperando ficaria atrás delas.

## Consequências

- O DEV sobe a API, os dois workers, o PostgreSQL, o MinIO e o servidor SMTP local.
- Tabela que esta decisão cria: `jobs`.
- O PDF passa a ter estado (`processing`, `ready`, `rejected`), como a preparação: o envio responde na hora e o resultado aparece em seguida (US-10).
- Trocar a fila por um broker depois muda onde o job é guardado, e não os workers nem o domínio.
