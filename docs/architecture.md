# Arquitetura

Como o IA Study é montado: o contexto, os processos que rodam (containers, no sentido do C4), como conversam, o que vai para a fila, as integrações externas e a estrutura do código. Cada escolha aponta para o ADR que a decidiu; este documento junta as peças, sem decidir de novo.

O fluxo interno de cada operação está em `docs/sequence-diagrams.md`; as tabelas, em `docs/data-model.md`; as rotas, em `docs/api-map.md`.

## Contexto (C4 nível 1)

```mermaid
flowchart LR
    aluno([Aluno<br/>navegador])
    sistema[IA Study]
    ia[Provedor de IA<br/>a decidir]
    email[Provedor de e-mail<br/>a decidir com a hospedagem]
    storage[Armazenamento de PDFs<br/>compatível com S3]

    aluno -->|"envia PDFs, responde questões (HTTPS)"| sistema
    sistema -->|"texto das páginas → questões"| ia
    sistema -->|link de recuperação de senha| email
    email -->|e-mail| aluno
    sistema -->|PDF original| storage
```

O armazenamento de PDFs fica fora do sistema porque, em produção, é um serviço da hospedagem (ADR-0007). No DEV, roda como container (MinIO).

## Containers (C4 nível 2)

```mermaid
flowchart TB
    aluno([Aluno<br/>navegador])

    subgraph sistema[IA Study]
        web[Front-end<br/>SvelteKit SPA]
        api[API<br/>Go]
        wq[Worker de questões<br/>Go]
        wd[Worker de PDFs<br/>Go + extrator de texto a decidir]
        db[(PostgreSQL 18<br/>dados + fila River)]
    end

    s3[(Armazenamento de PDFs<br/>MinIO no DEV)]
    ia[Provedor de IA]
    smtp[Servidor de e-mail<br/>Mailpit no DEV]
    otel[Coletor OpenTelemetry<br/>opcional]

    aluno -->|HTTPS| web
    web -->|"HTTP JSON /api (mesmo site)"| api
    api -.->|"SSE /api/events"| web
    api -->|"SQL; LISTEN dos avisos"| db
    api -->|"S3: grava o objeto"| s3
    wq -->|"SQL; pega jobs (River)"| db
    wd -->|"SQL; pega jobs (River)"| db
    wq -->|"HTTPS: gera questões"| ia
    wd -->|"S3: lê e apaga objetos"| s3
    wd -->|SMTP| smtp
    api -.->|OTLP| otel
    wq -.->|OTLP| otel
    wd -.->|OTLP| otel
```

Seta contínua: síncrona. Seta tracejada: assíncrona ou de saída contínua (eventos para a tela, telemetria).

### Quem roda separado

| Container | Papel | No DEV | ADR |
| --------- | ----- | ------ | --- |
| Front-end | As telas (T-01 a T-13). SPA sem servidor próprio em produção. | Servidor do Vite na máquina, que repassa `/api` para a API. | 0011, 0020 |
| API | As rotas do `docs/api-map.md`, a autenticação e o canal de eventos. | `go run` na máquina (executável `api`). | 0002, 0006, 0009, 0018 |
| Worker de questões | Fila `quiz_preparation`, 10 vagas. | `go run` na máquina (executável `worker`, com as filas do `.env`). | 0008 |
| Worker de PDFs | Filas `documents` e `email`, 4 vagas, e as tarefas periódicas. | Idem, com outras filas e vagas. | 0008 |
| PostgreSQL 18 | Todos os dados, a fila (tabelas do River) e os avisos `LISTEN/NOTIFY`. | Docker Compose, com volume. | 0001, 0008, 0020 |
| Armazenamento de PDFs | Os PDFs originais, num bucket privado. | MinIO no Docker Compose. | 0007, 0020 |
| Servidor de e-mail | Envia o link de recuperação de senha. | Mailpit no Docker Compose, que só captura. | 0008, 0020 |
| Coletor OpenTelemetry | Recebe métricas, traces e logs. | `grafana/otel-lgtm`, no profile `observability` do Compose. Sem ele, a aplicação roda igual. | 0015, 0020 |

Os dois workers são o mesmo executável com configurações diferentes (ADR-0009). O profile `app` do Compose sobe a API e os workers em containers, a partir da imagem única, para testar a imagem antes do deploy (ADR-0020).

### Como conversam

| De → para | Tipo | Como |
| --------- | ---- | ---- |
| Navegador → front-end | Síncrono | HTTPS, arquivos estáticos. |
| Front-end → API | Síncrono | HTTP JSON (e `multipart` no envio de PDF), cookie da sessão de login, mesmo site (ADR-0006, ADR-0011). |
| API → front-end | Assíncrono | Server-Sent Events: avisos de que um PDF ou uma preparação mudou (ADR-0018). |
| API → PostgreSQL | Síncrono | SQL. Uma conexão dedicada escuta os avisos (`LISTEN`). |
| API → workers | Assíncrono | Pela fila no PostgreSQL: a API insere o job na mesma transação do dado; o River acorda o worker por `NOTIFY` (ADR-0008). Os dois nunca se chamam direto. |
| Workers → API | Assíncrono | Pelo PostgreSQL: o worker faz `NOTIFY` na transação que muda o estado, e a API repassa ao aluno (ADR-0018). |
| API, worker de PDFs → armazenamento | Síncrono | API S3 (ADR-0007). |
| Worker de questões → provedor de IA | Síncrono | HTTPS, com até 3 tentativas pela fila. |
| Worker de PDFs → servidor de e-mail | Síncrono | SMTP. |
| API, workers → coletor | Assíncrono | OTLP (ADR-0015). |

## Jobs da fila

Cada job e por que não cabe na requisição (ADR-0008).

| Job | Fila | Worker | Por quê |
| --- | ---- | ------ | ------- |
| Preparar a sessão | `quiz_preparation` | Questões | Demora até 60 s (RNF-03); precisa continuar se o aluno sai da tela (RF-22); precisa de nova tentativa quando a IA falha. |
| Processar o PDF | `documents` | PDFs | Extrair até 300 páginas gasta CPU e memória que a API precisa para responder em 500 ms (RNF-01); um PDF malformado pode derrubar o processo. |
| Apagar os objetos de PDFs excluídos | `documents` | PDFs | O armazenamento pode falhar depois do commit no banco; precisa de nova tentativa sem travar a exclusão (ADR-0007). |
| Enviar o e-mail de recuperação de senha | `email` | PDFs | A resposta precisa ser igual, inclusive no tempo, exista a conta ou não (US-04); o provedor de e-mail pode falhar. |
| Limpeza periódica (de hora em hora) | `documents` | PDFs | Sessões de login expiradas, links vencidos, tentativas de login antigas e objetos sem PDF; nenhuma requisição dispara isso. |

## Integrações externas

| Integração | Sai do sistema | Entra no sistema | Estado |
| ---------- | -------------- | ---------------- | ------ |
| Provedor de IA | O texto das páginas dos PDFs escolhidos e os enunciados das questões que já existem | Questões com 4 alternativas, gabarito, explicação e página citada; tokens usados | **Pendente:** ADR depois do teste da fase 1 do roadmap |
| Armazenamento de PDFs | O PDF original | O mesmo PDF, para extrair o texto | MinIO no DEV; serviço de produção decidido com a hospedagem |
| Provedor de e-mail | O e-mail com o link de recuperação | — | Mailpit no DEV; provedor de produção decidido com a hospedagem |
| Coletor OpenTelemetry | Métricas, traces e logs, sem dados pessoais nem conteúdo (ADR-0015) | — | `otel-lgtm` no DEV; destino de produção decidido com a hospedagem |

Nenhum dado entra no sistema por integração sem o aluno pedir: não há webhooks nem importações.

## Componentes do back-end

O módulo Go (`api/`, ADR-0016) segue a arquitetura hexagonal do ADR-0021.

```
api/
├── cmd/
│   ├── api/             # monta as dependências e sobe o HTTP e o LISTEN dos avisos
│   └── worker/          # monta as dependências e registra os workers nas filas do .env
├── migrations/          # goose, incluindo as tabelas do River (ADR-0003)
└── internal/
    ├── domain/          # entidades e regras puras, por agregado
    │   ├── user/  subject/  document/  question/  preparation/  quiz/
    ├── app/             # casos de uso, por capacidade, e as portas de saída
    │   ├── account/  subject/  document/  preparation/  quiz/
    │   └── ports.go
    └── adapters/
        ├── in/
        │   ├── http/    # implementa a interface gerada do contrato (ADR-0010)
        │   └── jobs/    # workers do River
        └── out/
            ├── postgres/  # repositórios, UnitOfWork e fila; sqlc por baixo
            ├── s3/  ai/  smtp/  events/
```

```mermaid
flowchart LR
    subgraph in[adapters/in]
        http[http]
        jobs[jobs]
    end
    subgraph app[app]
        uc[casos de uso]
        ports[portas]
    end
    domain[domain]
    subgraph out[adapters/out]
        pg[postgres]
        ext[s3, ai, smtp, events]
    end

    http --> uc
    jobs --> uc
    uc --> domain
    uc --> ports
    pg -.->|implementa| ports
    ext -.->|implementa| ports
```

A seta contínua é "chama". A tracejada é "implementa". Nenhuma seta sai de `domain/`, e nenhuma vai de `app/` para `adapters/`.

### Agregados e capacidades

| Agregado (`domain/`) | Tabelas | Regras que guarda |
| -------------------- | ------- | ----------------- |
| `user` | `users`, `sessions`, `password_resets`, `login_attempts` | Senha, validade da sessão de login (RNF-22), validade e uso único do link (RNF-21), limites de tentativas (RNF-19, RNF-20) |
| `subject` | `subjects` | Nome (invariante 3) |
| `document` | `documents`, `pages` | Estados do PDF, motivos de recusa, limite de páginas |
| `question` | `questions`, `options`, `reports` | 4 alternativas e um gabarito, citação, reporte único (invariantes 5, 6, 7, 17) |
| `preparation` | `quiz_preparations`, `quiz_preparation_documents` | Estados da preparação, validação da questão gerada pela IA |
| `quiz` | `quizzes`, `quiz_questions`, `answers` | Estados da sessão, correção pelo gabarito, ordem das questões, concluir, encerrar, renumerar, questão inédita e a refazer (invariantes 9 a 16) |

| Capacidade (`app/`) | Casos de uso | Stories |
| ------------------- | ------------ | ------- |
| `account` | Criar conta, login, logout, recuperar senha, excluir conta | US-01 a US-05 |
| `subject` | Criar, listar, ler, renomear, apagar | US-06 a US-09 |
| `document` | Enviar, processar, listar, apagar, apagar objetos | US-10 a US-12 |
| `preparation` | Criar a preparação, preparar, fechar o aviso | US-13 |
| `quiz` | Ler, responder, reportar, encerrar, refazer, histórico | US-14 a US-20 |

As portas de saída (`app/ports.go`): `UnitOfWork`, que entrega os repositórios dos seis agregados e a fila de jobs dentro de uma transação; `ObjectStore`; `QuestionGenerator`; `TextExtractor`; `Mailer`; `EventPublisher`.

## Componentes do front-end

O SvelteKit em modo SPA (ADR-0011) já impõe a estrutura, e não há fronteira que mereça um ADR:

```
web/src/
├── routes/
│   ├── (public)/        # sem login: entrar/ (T-02), criar-conta/ (T-01),
│   │                    #   esqueci-a-senha/ (T-03), nova-senha/ (T-04)
│   └── (app)/           # com login; o layout chama GET /api/users/me e abre o SSE
│       ├── +page.svelte                     # T-05 Disciplinas
│       ├── conta/                           # T-13
│       └── disciplinas/[subject_id]/
│           ├── +page.svelte                 # T-06
│           ├── nova-sessao/                 # T-07
│           ├── preparando/                  # T-08
│           ├── historico/                   # T-11
│           └── sessoes/[quiz_id]/           # T-09, T-10, T-12
└── lib/
    ├── api/             # gerado: openapi-typescript + openapi-fetch
    ├── events/          # store do SSE: reconecta e relê o estado ao reconectar
    └── components/      # M-01 a M-08 e peças repetidas (lista paginada, aviso)
```

Uma rota por tela, com uma exceção: T-09, T-10 e T-12 compartilham `sessoes/[quiz_id]/`, porque leem o mesmo `GET /api/quizzes/{quiz_id}` (`docs/api-map.md`) e só mudam o que mostram conforme o estado da sessão.

As URLs das telas ficam em português, porque o aluno as vê; as rotas da API, em inglês, porque seguem o glossário (ADR-0002).

## Stack

| Peça | Escolha | ADR |
| ---- | ------- | --- |
| Banco | PostgreSQL 18 | 0001, 0020 |
| API | HTTP REST, contrato OpenAPI 3.0 escrito antes, exibido no Scalar | 0002, 0010 |
| Erros e listas | Problem Details; paginação por cursor | 0013, 0014 |
| Back-end | Go, `net/http`, `pgx` + `sqlc`, `goose`, River | 0009 |
| Estrutura do back-end | Hexagonal | 0021 |
| Autenticação | Sessão no servidor com cookie; Argon2id | 0006 |
| Ids | UUIDv7 | 0012 |
| Arquivos | Armazenamento compatível com S3; texto no PostgreSQL | 0007 |
| Fila | River no PostgreSQL, dois workers | 0008, 0009 |
| Tempo real | Server-Sent Events | 0018 |
| Front-end | Svelte + TypeScript + Vite, SvelteKit SPA | 0011 |
| Observabilidade | OpenTelemetry, `slog`, health checks | 0015 |
| Testes | Unidade + integração com Testcontainers | 0017 |
| Repositório e CI | Monorepo; GitHub Actions | 0016, 0019 |
| Containers | Compose para dependências no DEV; imagem única para `api` e `worker` | 0020 |
| Diagramas | Mermaid | 0004 |
| Configuração | Variáveis de ambiente, só DEV até o deploy | 0005 |

## Pendências

| Pendência | Bloqueia | Quando |
| --------- | -------- | ------ |
| Provedor e modelo de IA (ADR) | O adaptador `ai` e as vagas do worker de questões (ADR-0008) | Depois do teste de qualidade da fase 1 do roadmap |
| Extração de texto do PDF (ADR) | O adaptador `TextExtractor`; o `pdftotext` é a candidata (ADR-0009) | Depois de um teste com PDFs reais da disciplina |
| Hospedagem (ADR) | Produção: domínio, armazenamento, e-mail, coletor, registry da imagem | Fase 5 do roadmap |
