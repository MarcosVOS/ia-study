# 0009. Go no back-end e nos workers

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

## Contexto

O back-end tem dois papéis: a API REST (ADR-0002), que responde às telas em até 500 ms (RNF-01), e os workers (ADR-0008), que passam quase todo o tempo esperando a API de IA ou extraindo texto de PDFs. As decisões anteriores fixam PostgreSQL (ADR-0001), migrations em SQL (ADR-0003), sessão no servidor com Argon2id (ADR-0006), armazenamento compatível com S3 (ADR-0007) e fila no PostgreSQL com regras precisas (ADR-0008).

## Decisão

**Go** para a API e os workers: um só módulo, com dois executáveis, `api` e `worker`. Os dois workers do ADR-0008 são o mesmo executável `worker`, rodando duas vezes com filas e vagas diferentes nas variáveis de ambiente (ADR-0005).

Libs que fazem parte desta decisão, porque moldam o código inteiro:

| Papel | Escolha | Por quê |
| ----- | ------- | ------- |
| HTTP | Biblioteca padrão (`net/http`) | Rotas por método e caminho já existem na biblioteca padrão; as interfaces das rotas vêm do contrato (ADR-0010). |
| Acesso ao banco | `pgx` com `sqlc` | SQL escrito à mão, com código Go tipado gerado dele. As invariantes ficam no banco (ADR-0001), e as consultas ficam explícitas. |
| Migrations | `goose` | Migrations em SQL puro, versionadas (ADR-0003). |
| Fila de jobs | River | Fila em PostgreSQL feita para Go. Atende as regras do ADR-0008: job criado na mesma transação que o dado, workers sem disputa pelo mesmo job, `LISTEN/NOTIFY`, novas tentativas com espera crescente, filas com vagas separadas e jobs periódicos. Cria as próprias tabelas, que ocupam o lugar da tabela `jobs` do ADR-0008. |
| Hash de senha | `golang.org/x/crypto/argon2` | Argon2id (ADR-0006). |

**Extração de texto do PDF** fica para um ADR próprio, depois de um teste com PDFs reais da disciplina. A candidata é o `pdftotext` (Poppler), chamado pelo worker como processo separado: as libs em Go puro extraem mal slides e colunas, e a alternativa com boa extração (MuPDF) tem licença AGPL.

## Alternativas consideradas

- **Python.** Tem as melhores libs de extração de PDF e de IA. Mas a concorrência dos workers e a tipagem são mais fracas, e a escolha foi aprender e usar Go. A extração, onde o Python é mais forte, fica isolada num processo à parte.
- **Node.js com TypeScript.** Uma linguagem só nos dois lados. Mas o processamento de PDF, que usa muita CPU, disputa o único fio de execução, e o contrato OpenAPI já garante os tipos entre o front e o back (ADR-0010).
- **ORM (GORM, ent) em vez de `sqlc`.** Menos SQL escrito à mão, mas esconde as consultas que garantem as invariantes, e os índices parciais e por expressão ficam de fora do modelo do ORM.
- **Implementar a fila à mão.** É possível com uma tabela e algumas consultas, mas o River já resolve prazo vencido, nova tentativa e jobs periódicos, os pontos em que uma fila caseira costuma falhar.

## Consequências

- O DEV precisa da toolchain do Go, e o container do worker precisa do Poppler, se o ADR de extração confirmar o `pdftotext`.
- O código gerado (`sqlc`, `oapi-codegen`) é versionado, e o build falha se ele estiver desatualizado.
- As tabelas da fila seguem o formato do River, e não um desenho próprio. O modelo de dados as cita, mas não as redesenha.
