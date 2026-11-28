# IA Study

Sessões de questões de múltipla escolha geradas por IA a partir dos PDFs de uma disciplina. A documentação do produto está em `docs/`, começando por `docs/prd.md`.

## Como rodar localmente

No ambiente DEV, as dependências (PostgreSQL, SeaweedFS e Mailpit) rodam no Docker Compose, e a aplicação roda direto na máquina (ADR-0020).

### Pré-requisitos

- Docker 28 ou mais recente, com o Docker Compose v2
- Go 1.27
- Node.js 24, a versão de `web/.nvmrc` (com o nvm: `nvm use` dentro de `web/`)
- Um shell POSIX (bash ou zsh), para carregar o `.env`

### 1. Configurar e subir as dependências

Na raiz do repositório, copie as variáveis de exemplo e suba as dependências. O comando só termina quando todas estão saudáveis.

```sh
cp .env.example .env
docker compose up -d --wait
```

Os valores do `.env.example` servem para o DEV como estão. O `.env` nunca vai para o Git.

### 2. Aplicar as migrations

Na raiz do repositório, leve o banco à versão mais recente do esquema (ADR-0003). Rode de novo sempre que entrar uma migration nova; o que já foi aplicado não roda outra vez.

```sh
set -a; . ./.env; set +a
go -C api tool goose -dir migrations postgres "$DATABASE_URL" up
```

Para desfazer só a última, troque `up` por `down`.

### 3. Subir a API

Num terminal, na raiz do repositório:

```sh
set -a; . ./.env; set +a
go -C api run ./cmd/api
```

### 4. Subir os workers

São dois processos, cada um em seu terminal, na raiz do repositório. O worker de PDFs
extrai o texto dos arquivos enviados; o de questões serve a fila `quiz_preparation`
sozinho (ADR-0008), para que uma geração longa nunca ponha na fila atrás de si o PDF que
alguém está esperando.

```sh
set -a; . ./.env; set +a
go -C api run ./cmd/worker
```

```sh
set -a; . ./.env; set +a
WORKER_QUEUES="$WORKER_QUESTIONS_QUEUES" WORKER_HEALTH_ADDR="$WORKER_QUESTIONS_HEALTH_ADDR" \
	go -C api run ./cmd/worker
```

### 5. Subir o front-end

Em outro terminal:

```sh
cd web
npm install
npm run dev
```

### Conferir

- Front-end: http://localhost:5173
- Saúde da API: http://localhost:8081/readyz, do worker de PDFs: http://localhost:8082/readyz e do worker de questões: http://localhost:8083/readyz. Respondem `200` quando alcançam o PostgreSQL e o armazenamento de PDFs, e `503` dizendo qual dependência falhou.
- E-mails capturados (Mailpit): http://localhost:8025
- Contrato da API no Scalar (só no DEV, com `API_DOCS_ENABLED=true`): http://localhost:8080/api/docs

Para parar as dependências, `docker compose down`; os dados ficam nos volumes. Para apagá-los também, `docker compose down -v`.

### Observabilidade (opcional)

A API e o worker sempre escrevem logs em JSON na saída padrão. Para ver traces, métricas e logs juntos no Grafana (ADR-0015), suba o profile `observability`:

```
docker compose --profile observability up -d --wait
```

No `.env`, preencha `OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318` e reinicie a API e o worker. O Grafana fica em http://localhost:3000; cada requisição tem um `request_id`, que liga o log ao trace. Com a variável vazia, nada é enviado.

### A aplicação em containers (opcional)

O profile `app` constrói a imagem da aplicação (ADR-0020) e roda a partir dela o `migrate`, que leva o banco à versão mais recente e termina, e depois a API e o worker. Serve para testar a imagem antes do deploy. Pare antes a API e o worker que rodam na máquina, porque as portas são as mesmas:

```
docker compose --profile app up -d --build --wait
```

Para parar só os containers da aplicação: `docker compose --profile app rm -sf migrate api worker`.

### Claude nos pull requests

Dois workflows usam o Claude nos pull requests, pela action oficial `anthropics/claude-code-action`:

- `.github/workflows/claude-code-review.yml`: quando um PR é aberto, reaberto ou sai de rascunho, o Claude revisa o diff com o plugin oficial `code-review` e comenta no PR, inclusive nas linhas. A review não é um check obrigatório.
- `.github/workflows/claude.yml`: um comentário com `@claude` num PR, numa review, num comentário de linha ou numa issue faz o Claude atender o pedido do comentário. Por exemplo, `@claude revise este PR de novo` pede uma nova review.

Os dois precisam de:

1. o app do Claude instalado no repositório: https://github.com/apps/claude;
2. o segredo `CLAUDE_CODE_OAUTH_TOKEN` no repositório (Settings → Secrets and variables → Actions), com o valor gerado por `claude setup-token`, que usa a sua assinatura do Claude.

O comando `/install-github-app`, dentro do Claude Code, faz os dois passos.

### Atalhos com make

O `Makefile` da raiz roda os mesmos comandos, carregando o `.env` sozinho. `make` lista os alvos:

```
make dev          # sobe tudo: dependências, migrations, API, os dois workers e front-end; Ctrl-C para os quatro
make up           # cria o .env, se faltar, e sobe as dependências
make migrate      # aplica as migrations pendentes
make migrate-down # desfaz a última migration
make api          # sobe a API
make worker       # sobe o worker de PDFs
make worker-questions # sobe o worker de questões
make web          # sobe o front-end
make down         # para as dependências, mantendo os dados
make stop         # para todos os containers (qualquer profile, mantendo os dados) e o que estiver nas portas da API, do worker e do front-end
make generate     # regenera o código Go e os tipos TypeScript a partir do openapi.yaml
```

### Testes

```
go -C api test ./...                        # unidade e integração (precisa do Docker)
tests/dev/dev_env_test.sh <teste>           # ambiente DEV; sem argumento, lista os testes
tests/ci/ci_test.sh <teste>                 # CI, imagem e release, localmente; sem argumento, lista os testes
```

Todo pull request para o `main` roda o CI (`.github/workflows/ci.yml`, ADR-0019): contrato, código gerado, Go, vulnerabilidades, testes Go, migrations, front-end, imagem e o título do PR. O GitHub só aceita merge commit e apaga o branch depois do merge. Ele não bloqueia o merge com check falhando: num repositório privado no plano Free não existe proteção de branch. Por isso, só faça merge com todos os checks verdes.
