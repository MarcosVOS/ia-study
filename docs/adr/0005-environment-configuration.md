# 0005. Configuração por variáveis de ambiente e só o ambiente DEV até o deploy

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

## Contexto

O PRD tira a hospedagem do escopo durante a construção: enquanto o MVP é construído, existe apenas o ambiente de desenvolvimento local, e o deploy é o último passo da ordem de entrega (`docs/prd.md`, `docs/roadmap.md`, fase 5). A aplicação precisa de segredos (senha do banco, chave da API de IA, credenciais de e-mail), e o RNF-24 proíbe segredos versionados.

## Decisão

- Existe um só ambiente, o DEV local, até a fase 5 do roadmap. A hospedagem vira um ADR quando existir um ambiente além do DEV.
- Toda configuração que muda entre ambientes, e todo segredo, é lida de variáveis de ambiente.
- No DEV, as variáveis ficam num arquivo `.env`, fora do controle de versão. O repositório traz um `.env.example` com todas as variáveis e valores de exemplo, sem segredos reais.

## Alternativas consideradas

- **Arquivo de configuração versionado por ambiente.** Cedo ou tarde leva um segredo para o repositório.
- **Cofre de segredos (Vault e similares) já no DEV.** Resolve um problema de produção que ainda não existe.

## Consequências

- Subir o projeto pela primeira vez é copiar o `.env.example` para `.env` e preencher os segredos; a seção "Como rodar localmente" do `readme.md` descreve isso.
- Em produção, as mesmas variáveis vêm do serviço de hospedagem, a ser decidido.
