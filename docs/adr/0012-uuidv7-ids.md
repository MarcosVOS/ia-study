# 0012. UUIDv7 como id das entidades

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

## Contexto

O id de uma entidade aparece nas chaves primárias e estrangeiras de todas as tabelas (ADR-0001), nas rotas da API (ADR-0002), no contrato OpenAPI (ADR-0010) e na chave dos objetos no armazenamento (ADR-0007). Trocar o formato depois exige migrar tudo isso de uma vez.

Duas decisões anteriores restringem a escolha:

- o ADR-0007 grava o PDF no armazenamento **antes** de criar o PDF no banco, com a chave do objeto derivada do id do PDF; o id precisa existir antes do insert;
- o RF-39 exige que um aluno nunca chegue aos dados de outro, e as rotas recebem ids na URL.

## Decisão

- Toda entidade do modelo de domínio (`docs/domain-model.md`) tem como id um **UUIDv7** (RFC 9562).
- No PostgreSQL, o id é do tipo nativo `uuid`. No contrato, é `type: string, format: uuid`.
- **O id é gerado no Go**, com `uuid.NewV7` do pacote `github.com/google/uuid`, antes do insert. O banco não gera ids.
- As listas são ordenadas por colunas de data explícitas (RF-19), e não pelo id, mesmo que o UUIDv7 também seja ordenado pelo tempo.
- **Exceção:** as tabelas internas do River (ADR-0009) usam o formato de id próprio da lib. Elas nunca aparecem na API.

O isolamento entre alunos continua sendo garantido checando o dono em cada rota (RF-39, RNF-18). Um id difícil de adivinhar é uma barreira a mais, não a garantia.

## Alternativas consideradas

- **`bigint` sequencial.** Metade do tamanho e o mais rápido, mas expõe quantos registros existem, convida a tentar o id vizinho e só existe depois do insert, o que quebra a ordem do ADR-0007.
- **UUIDv4.** Não revela nada, mas é aleatório: cada insert cai num ponto qualquer do índice da chave primária, o que o fragmenta.
- **ULID.** A mesma ideia do UUIDv7, mas fora da RFC 9562 e sem tipo nativo no PostgreSQL.
- **Gerar no banco (`uuidv7()` do PostgreSQL 18).** Funciona para a maioria das tabelas, mas não para o PDF, cujo id precisa existir antes do insert. Uma regra só, gerar no Go, vale para todas.

## Consequências

- O índice da chave primária cresce sempre pelo fim, como num `bigint`.
- O id revela a data e a hora em que o registro foi criado. Para disciplinas, PDFs e sessões de um aluno, isso não é informação sensível.
- Cada id ocupa 16 bytes, contra 8 de um `bigint`; no volume do RNF-08, a diferença é desprezível.
- O código Go cria o id de toda entidade antes de gravá-la, e os testes podem montar dados com ids conhecidos.
